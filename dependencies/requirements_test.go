package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const requirements = `---
collections:
  # keep   this comment
  - name: ansible.posix
    version: "1.0.0"   # why


  - name: f5networks.f5_modules
    version: 1.9.0
  - {name: community.crypto, version: 3.7.0}
  - name: community.general
    version: ">=1.0.0"
  - community.docker
  - name: https://example.com/other.tar.gz
  - name: https://github.com/acme/ansible/releases/download/acme-baseos-26.9.1/acme-baseos-26.9.1.tar.gz
`

// fakeRegistry answers for Galaxy and GitHub. The first page only has releases
// of another collection.
func fakeRegistry(t *testing.T) *registry {
	t.Helper()
	galaxy := map[string]string{"ansible/posix": "2.2.2", "f5networks/f5_modules": "1.10.0", "community/crypto": "3.6.9"}
	asset := func(name, version, extra string) string {
		file := name + "-" + version + ".tar.gz"
		return fmt.Sprintf(`{%s"assets":[{"name":"%s.sha256"},{"name":"%s","browser_download_url":"https://dl/%s"}]}`, extra, file, file, file)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v3/plugin/ansible/content/published/collections/index/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v3/plugin/ansible/content/published/collections/index/"), "/")
		version, found := galaxy[name]
		if !found {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprintf(w, `{"highest_version":{"version":%q}}`, version)
	})
	mux.HandleFunc("/repos/acme/ansible/releases", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token" {
			http.Error(w, "", http.StatusUnauthorized)
			return
		}
		if r.URL.Query().Get("page") == "1" {
			_, _ = fmt.Fprint(w, "["+strings.Repeat(asset("acme-baseos-extra", "99.0.0", "")+",", 99)+asset("acme-rke", "1.0.0", "")+"]")
			return
		}
		_, _ = fmt.Fprint(w, "["+strings.Join([]string{
			asset("acme-baseos", "27.1.1", `"draft":true,`),
			asset("acme-baseos", "27.1.0", `"prerelease":true,`),
			asset("acme-baseos", "26.10.2", ""),
			asset("acme-baseos", "26.10.10", ""),
		}, ",")+"]")
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return &registry{galaxy: server.URL, github: server.URL, token: "token", waits: []time.Duration{0, 0}} // pragma: allowlist secret
}

func TestUpdate(t *testing.T) {
	collections, err := parseRequirements(requirements)
	if err != nil {
		t.Fatal(err)
	}
	if err := fakeRegistry(t).lookUp(context.Background(), collections); err != nil {
		t.Fatal(err)
	}

	var report []string
	for _, c := range collections {
		report = append(report, c.String())
	}
	want := `outdated     ansible.posix 1.0.0 -> 2.2.2
outdated     f5networks.f5_modules 1.9.0 -> 1.10.0
up to date   community.crypto 3.7.0
not checked  community.general (no exact version)
not checked  community.docker (no exact version)
not checked  https://example.com/other.tar.gz (neither from Galaxy nor a GitHub release)
outdated     acme-baseos 26.9.1 -> 26.10.10`
	if got := strings.Join(report, "\n"); got != want {
		t.Errorf("report:\n%s\nwant:\n%s", got, want)
	}

	wantFile := strings.NewReplacer(
		`"1.0.0"`, `"2.2.2"`,
		"1.9.0", "1.10.0",
		"https://github.com/acme/ansible/releases/download/acme-baseos-26.9.1/acme-baseos-26.9.1.tar.gz",
		"https://dl/acme-baseos-26.10.10.tar.gz",
	).Replace(requirements)
	if got := apply(requirements, collections); got != wantFile {
		t.Errorf("file:\n%s\nwant:\n%s", got, wantFile)
	}
}

func TestLookUpFails(t *testing.T) {
	attempts := 0
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		http.Error(w, "<html>maintenance</html>", http.StatusServiceUnavailable)
	}))
	defer down.Close()
	unknown := fakeRegistry(t)

	for name, test := range map[string]struct {
		registry *registry
		entry    string
		want     string
	}{
		"server down":        {&registry{galaxy: down.URL, waits: []time.Duration{0, 0}}, "ansible.posix", "503"},
		"unknown collection": {unknown, "acme.unknown", "404"},
		"unknown release":    {unknown, "https://github.com/acme/ansible/releases/download/x/acme-gone-1.0.tar.gz", "no release of acme/ansible"},
	} {
		collections, err := parseRequirements("collections:\n- name: " + test.entry + "\n  version: 1.0.0\n")
		if err != nil {
			t.Fatal(err)
		}
		err = test.registry.lookUp(context.Background(), collections)
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: got %v, want an error with %q", name, err, test.want)
		}
	}
	if attempts != 3 {
		t.Errorf("got %d attempts for a server error, want 3", attempts)
	}
}

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseAndRender(t *testing.T) {
	for name, test := range map[string]struct{ template, data, want string }{
		"sprig":                {`{{ .name | upper }}`, `{"name":"app"}`, "APP"},
		"large JSON number":    {`{{ .n }}`, `{"n":1000000}`, "1000000"},
		"nested JSON number":   {`{{ index .l 0 }} {{ .m.n }}`, `{"l":[5000000],"m":{"n":1.5}}`, "5000000 1.5"},
		"JSON escapes":         {`{{ .v }}`, `{"v":"a\/b \ud83d\ude00"}`, "a/b 😀"},
		"YAML":                 {`{{ .n }} {{ if not .debug }}off{{ end }}`, "n: 1000000\ndebug: false\n", "1000000 off"},
		"YAML starting with {": {`{{ .a }}`, `{a: b}`, "b"},
		"no data":              {`x{{ .missing }}`, "", "x<no value>"},
		"null":                 {`x{{ .missing }}`, "null", "x<no value>"},
	} {
		t.Run(name, func(t *testing.T) {
			data, err := parseData(test.data)
			if err != nil {
				t.Fatal(err)
			}
			if got, err := render("t", test.template, data, false); err != nil || got != test.want {
				t.Errorf("got %q, %v, want %q", got, err, test.want)
			}
		})
	}
	if _, err := render("t", `{{ .missing }}`, map[string]any{}, true); err == nil {
		t.Error("strict mode accepts a missing variable")
	}
	for _, data := range []string{"- list", "text"} {
		if _, err := parseData(data); err == nil {
			t.Errorf("%q is accepted as an object", data)
		}
	}
}

func TestParseVariables(t *testing.T) {
	got, err := parseVariables(" a = b=c , on=true,off=false,n=3,")
	if err != nil || len(got) != 4 || got["a"] != "b=c" || got["on"] != true || got["off"] != false || got["n"] != "3" {
		t.Errorf("got %#v, %v", got, err)
	}
	if got, err = parseVariables(`{"list":"a,b"}`); err != nil || got["list"] != "a,b" {
		t.Errorf("JSON: got %#v, %v", got, err)
	}
	if _, err = parseVariables("list=a,b"); err == nil || !strings.Contains(err.Error(), "JSON object") {
		t.Errorf("unexpected error %v", err)
	}
}

func TestFileName(t *testing.T) {
	for file, want := range map[string]string{
		"dir/a.yaml.tmpl": "dir/a.yaml.tmpl",
		"https://example.com/x/a.yaml.tmpl?token=1": "a.yaml.tmpl",
	} {
		if got := fileName(file); got != want {
			t.Errorf("%s: got %s, want %s", file, got, want)
		}
	}
}

func TestDownloadRetries(t *testing.T) {
	waits := retryWaits
	retryWaits = []time.Duration{0, 0, 0}
	defer func() { retryWaits = waits }()
	calls := map[string]int{}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls[r.URL.Path]++
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
		} else if calls[r.URL.Path] < 3 {
			http.Error(w, "busy", http.StatusServiceUnavailable)
		} else {
			_, _ = w.Write([]byte("ok"))
		}
	}))
	defer server.Close()
	client := httpClient
	httpClient = server.Client()
	defer func() { httpClient = client }()

	if got, err := read(context.Background(), nil, server.URL+"/busy"); err != nil || got != "ok" {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := read(context.Background(), nil, server.URL+"/missing"); err == nil || calls["/missing"] != 1 {
		t.Errorf("a missing file: %v after %d calls", err, calls["/missing"])
	}
}

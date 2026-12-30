package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRegistryOf(t *testing.T) {
	for ref, want := range map[string]string{
		"nginx:1.29":               "docker.io",
		"user/app:1":               "docker.io",
		"docker.io/user/app":       "docker.io",
		"ghcr.io/org/app@sha256:a": "ghcr.io",
		"registry:5000/app":        "registry:5000",
		"localhost/app":            "localhost",
	} {
		if got := registryOf(ref); got != want {
			t.Errorf("%s: got %s, want %s", ref, got, want)
		}
	}
}

func TestAddLogin(t *testing.T) {
	config, err := addLogin(`{"auths":{"a.io":{"auth":"x"}},"other":1}`, "docker.io", "u", "p")
	want := `{"auths":{"a.io":{"auth":"x"},"https://index.docker.io/v1/":{"auth":"dTpw"}},"other":1}` // pragma: allowlist secret
	if err != nil || config != want {
		t.Errorf("got %s, %v", config, err)
	}
	if _, err := addLogin("no JSON", "a.io", "u", "p"); err == nil {
		t.Error("want an error")
	}
}

func TestRetry(t *testing.T) {
	waits := retryWaits
	retryWaits = []time.Duration{0, 0}
	defer func() { retryWaits = waits }()

	for name, test := range map[string]struct {
		message  string
		failures int
		calls    int
		ok       bool
	}{
		"reset":           {"read tcp 1.2.3.4:1->5.6.7.8:443: read: connection reset by peer", 1, 2, true},
		"unavailable":     {"GET https://ghcr.io/v2/: unexpected status code 503 Service Unavailable", 2, 3, true},
		"rate limit":      {"TOOMANYREQUESTS: You have reached your pull rate limit", 1, 2, true},
		"gives up":        {"i/o timeout", 9, 3, false},
		"missing":         {"MANIFEST_UNKNOWN: manifest unknown", 1, 1, false},
		"refused login":   {"UNAUTHORIZED: authentication required", 1, 1, false},
		"digits in a ref": {"MANIFEST_UNKNOWN: ghcr.io/org/app:503", 1, 1, false},
	} {
		calls := 0
		_, err := retry(context.Background(), name, func() (string, error) {
			calls++
			if calls <= test.failures {
				return "", errors.New(test.message)
			}
			return "", nil
		})
		if (err == nil) != test.ok || calls != test.calls {
			t.Errorf("%s: %d calls, %v", name, calls, err)
		}
	}
}

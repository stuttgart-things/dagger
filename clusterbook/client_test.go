package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestConflicts(t *testing.T) {
	for name, test := range map[string]struct {
		body     string
		failures int
		attempts int
		ok       bool
	}{
		"concurrent change is tried again": {"network config changed concurrently, retry the request", 2, 3, true},
		"attempts are limited":             {"network config changed concurrently, retry the request", 99, maxAttempts, false},
		"other conflicts are final":        {`{"error":"no available IPs in network"}`, 1, 1, false},
	} {
		t.Run(name, func(t *testing.T) {
			attempts := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				attempts++
				if attempts <= test.failures {
					http.Error(w, test.body, http.StatusConflict)
					return
				}
				_, _ = fmt.Fprint(w, `{"status":"ok"}`)
			}))
			defer server.Close()

			_, err := New(false).ReleaseIP(context.Background(), server.URL, "10.0.0", "10.0.0.1")
			if (err == nil) != test.ok || attempts != test.attempts {
				t.Errorf("got error %v after %d attempts, want success %t after %d", err, attempts, test.ok, test.attempts)
			}
		})
	}
}

// A server without support for "ip" ignores it and takes any free address.
func TestReserveIPOnOldServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = fmt.Fprint(w, "[]")
			return
		}
		_, _ = fmt.Fprint(w, `{"ip":"10.0.0.7","digit":"7"}`)
	}))
	defer server.Close()

	_, err := New(false).ReserveIP(context.Background(), server.URL, "10.0.0", "c", "ASSIGNED", false, 0, "10.0.0.5")
	if err == nil || !strings.Contains(err.Error(), "10.0.0.7 instead of 10.0.0.5") {
		t.Errorf("got %v", err)
	}
}

func TestEmptyPathElement(t *testing.T) {
	if _, err := New(false).DeleteNetwork(context.Background(), "127.0.0.1:1", ""); err == nil || !strings.Contains(err.Error(), "must not be empty") {
		t.Errorf("got %v", err)
	}
}

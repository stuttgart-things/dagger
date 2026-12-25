package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func testClient(t *testing.T, handler http.HandlerFunc) *client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return &client{baseURL: server.URL + "/", token: "t", http: server.Client()}
}

func TestListReadsAllPages(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("PRIVATE-TOKEN"); got != "t" {
			t.Errorf("PRIVATE-TOKEN = %q", got)
		}
		if got := r.URL.Query().Get("state"); got != "opened" {
			t.Errorf("state = %q", got)
		}
		switch page := r.URL.Query().Get("page"); page {
		case "1":
			w.Header().Set("X-Next-Page", "2")
			_, _ = fmt.Fprint(w, `[{"id":1},{"id":2}]`)
		case "2":
			_, _ = fmt.Fprint(w, `[{"id":3}]`)
		default:
			t.Errorf("unexpected page %q", page)
		}
	})

	got, err := c.listJSON(context.Background(), "projects", url.Values{"state": {"opened"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := `[{"id":1},{"id":2},{"id":3}]`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestListEmptyIsAnArray(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `[]`)
	})

	got, err := c.listJSON(context.Background(), "projects", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != "[]" {
		t.Errorf("got %s, want []", got)
	}
}

func TestErrorStatusIsReported(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = fmt.Fprint(w, `{"message":"404 Project Not Found"}`)
	})

	_, err := c.listJSON(context.Background(), "projects/1/pipelines", nil)
	if err == nil || !strings.Contains(err.Error(), "404 Project Not Found") {
		t.Errorf("err = %v", err)
	}
}

func TestMergeRequestStateRequests(t *testing.T) {
	tests := []struct{ action, path, body string }{
		{"merge", "/projects/group%2Fproject/merge_requests/7/merge", ""},
		{"close", "/projects/group%2Fproject/merge_requests/7", `{"state_event":"close"}`},
	}
	for _, tt := range tests {
		t.Run(tt.action, func(t *testing.T) {
			called := false
			c := testClient(t, func(_ http.ResponseWriter, r *http.Request) {
				called = true
				body := make([]byte, 100)
				n, _ := r.Body.Read(body)
				if r.Method != http.MethodPut || r.URL.EscapedPath() != tt.path || string(body[:n]) != tt.body {
					t.Errorf("got %s %s %q", r.Method, r.URL.EscapedPath(), body[:n])
				}
			})
			if err := c.updateMergeRequestState(context.Background(), "group/project", "7", tt.action); err != nil {
				t.Fatal(err)
			}
			if !called {
				t.Error("no request sent")
			}
		})
	}
}

func TestMergeRequestStateRejectsUnknownAction(t *testing.T) {
	c := testClient(t, func(_ http.ResponseWriter, _ *http.Request) {
		t.Error("unexpected request")
	})
	if err := c.updateMergeRequestState(context.Background(), "1", "7", "reopen"); err == nil {
		t.Error("expected an error")
	}
}

func TestEscapePath(t *testing.T) {
	for in, want := range map[string]string{
		"14160":           "14160",
		"group/project":   "group%2Fproject",
		"a/b/c":           "a%2Fb%2Fc",
		"group%2Fproject": "group%2Fproject",
		"group%2fproject": "group%2fproject",
	} {
		if got := escapePath(in); got != want {
			t.Errorf("escapePath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWaitForPipeline(t *testing.T) {
	calls := 0
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if want := "/projects/group%2Fproject/pipelines/5"; r.URL.EscapedPath() != want {
			t.Errorf("path = %s, want %s", r.URL.EscapedPath(), want)
		}
		calls++
		status := "running"
		if calls == 3 {
			status = "failed"
		}
		_, _ = fmt.Fprintf(w, `{"id":5,"status":%q}`, status)
	})

	got, err := c.waitForPipeline(context.Background(), "group/project", "5", time.Millisecond, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"id":5,"status":"failed"}`; got != want || calls != 3 {
		t.Errorf("got %s after %d calls, want %s after 3", got, calls, want)
	}
}

func TestWaitForPipelineTimesOut(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"status":"running"}`)
	})

	_, err := c.waitForPipeline(context.Background(), "1", "5", time.Millisecond, 20*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), `still in status "running"`) {
		t.Errorf("err = %v", err)
	}
}

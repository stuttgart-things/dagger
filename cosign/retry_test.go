// The generated client panics at init without a Dagger session, so run these
// with a placeholder: DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The error cosign 2.6 ends with when Rekor fails every upload of one call.
const rekorGaveUp = `Error: signing [ttl.sh/x@sha256:00]: signing digest: ` +
	`POST https://rekor.sigstore.dev/api/v1/log/entries giving up after 4 attempt(s)`

// fakeCosign puts a cosign on PATH that prints msg and fails for the first
// `failures` calls, then succeeds, counting its calls in a file. Before the
// error it prints cosign's notice about transparency logs, which must not
// count as a transient error by itself.
func fakeCosign(t *testing.T, failures int, msg string) (dir, counter string) {
	t.Helper()
	msgs := make([]string, failures)
	for i := range msgs {
		msgs[i] = msg
	}
	return fakeCosignSeq(t, msgs...)
}

// fakeCosignSeq is fakeCosign with one error message per failing call, so
// that attempts can fail differently.
func fakeCosignSeq(t *testing.T, msgs ...string) (dir, counter string) {
	t.Helper()
	dir = t.TempDir()
	counter = filepath.Join(dir, "calls")
	cases := ""
	for i, msg := range msgs {
		cases += "  " + strconv.Itoa(i+1) + ") echo \"" + msg + "\" >&2; exit 3 ;;\n"
	}
	body := `#!/bin/sh
n=$(cat ` + counter + ` 2>/dev/null || echo 0); n=$((n+1)); echo $n > ` + counter + `
echo "This information will be stored in public transparency logs (rekor)." >&2
case "$n" in
` + cases + `esac
echo "tlog entry created with index: 42" >&2
`
	if err := os.WriteFile(filepath.Join(dir, "cosign"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir, counter
}

// runScript runs cosignScript as withRetry sets it up, without waiting.
func runScript(t *testing.T, bin string, attempts int) (exitCode int, stderr string) {
	t.Helper()
	c := exec.Command("sh", "-c", cosignScript, "cosign", "sign", "--yes", "ttl.sh/x@sha256:00")
	c.Env = append(os.Environ(),
		"PATH="+bin+":"+os.Getenv("PATH"),
		"RETRY_ATTEMPTS="+strconv.Itoa(attempts),
		"RETRY_DELAY=0",
		"RETRY_MAX_DELAY=0",
		"RETRY_PATTERN="+transientError,
	)
	var errBuf strings.Builder
	c.Stderr = &errBuf
	err := c.Run()
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode(), errBuf.String()
	} else if err != nil {
		t.Fatal(err)
	}
	return 0, errBuf.String()
}

func calls(t *testing.T, counter string) int {
	t.Helper()
	b, err := os.ReadFile(counter)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return n
}

// A Rekor outage that outlasts cosign's own retries, then recovers.
func TestCosignScript_RetriesRekorFailure(t *testing.T) {
	bin, counter := fakeCosign(t, 2, rekorGaveUp)
	code, stderr := runScript(t, bin, 4)
	if code != 0 {
		t.Fatalf("exit %d, want 0:\n%s", code, stderr)
	}
	if n := calls(t, counter); n != 3 {
		t.Fatalf("cosign ran %d times, want 3", n)
	}
	if got := strings.Count(stderr, "retrying in"); got != 2 {
		t.Fatalf("%d retry lines, want 2:\n%s", got, stderr)
	}
	if !strings.Contains(stderr, "tlog entry created") {
		t.Fatalf("the successful attempt's output is missing:\n%s", stderr)
	}
	for i := 1; i <= 3; i++ {
		if !strings.Contains(stderr, "Z attempt "+strconv.Itoa(i)+" of 4\n") {
			t.Fatalf("no marker line for attempt %d:\n%s", i, stderr)
		}
	}
}

// A transient error first, then one that every further attempt would repeat:
// the run ends there, and the error reported is the last one, not the Rekor
// error the first attempt failed with.
func TestCosignScript_MixedFailureReportsLastError(t *testing.T) {
	expired := `Error: signing [x]: getting key from Fulcio: verifying identity token: oidc: token is expired (Token Expiry: 2026-12-11 15:00:00 +0000 UTC)`
	bin, counter := fakeCosignSeq(t, rekorGaveUp, expired, expired, expired)
	code, stderr := runScript(t, bin, 4)
	if code == 0 {
		t.Fatalf("succeeded:\n%s", stderr)
	}
	if n := calls(t, counter); n != 2 {
		t.Fatalf("cosign ran %d times, want 2:\n%s", n, stderr)
	}
	if got := cosignFailure(stderr); !strings.Contains(got, "token is expired") {
		t.Fatalf("cosignFailure = %q, want the expired token", got)
	}
}

func TestCosignScript_GivesUpAfterAllAttempts(t *testing.T) {
	bin, counter := fakeCosign(t, 4, rekorGaveUp)
	code, stderr := runScript(t, bin, 4)
	if code != 3 {
		t.Fatalf("exit %d, want cosign's 3:\n%s", code, stderr)
	}
	if n := calls(t, counter); n != 4 {
		t.Fatalf("cosign ran %d times, want 4", n)
	}
	m := gaveUp.FindStringSubmatch(stderr)
	if m == nil || m[1] != "4" {
		t.Fatalf("no give-up line for 4 attempts:\n%s", stderr)
	}
	if got := cosignFailure(stderr); !strings.Contains(got, "giving up after 4 attempt(s)") {
		t.Fatalf("cosignFailure = %q, want cosign's Rekor error", got)
	}
}

// An error that every attempt would repeat fails on the first one.
func TestCosignScript_DoesNotRetryOtherErrors(t *testing.T) {
	for _, msg := range []string{
		`Error: signing [x]: getting key from Fulcio: verifying identity token: oidc: malformed jwt: go-jose/go-jose: compact JWS format must have three parts`,
		`Error: signing [x]: GET https://ghcr.io/v2/x/manifests/sha256:00: MANIFEST_UNKNOWN: manifest unknown`,
		`Error: signing [x]: PUT https://ghcr.io/v2/x/manifests/sha256-00.sig: DENIED: permission_denied`,
		`Error: signing [x]: [POST /api/v1/log/entries][400] createLogEntryBadRequest  &{Code:400 Message:error processing entry}`,
		`Error: no signatures found`,
		`Error: no matching signatures: none of the expected identities matched what was in the certificate, got subjects [https://github.com/x/y/.github/workflows/ci.yml@refs/heads/main]`,
		`Error: attesting [x]: reading predicate: unexpected EOF`,
	} {
		bin, counter := fakeCosign(t, 99, msg)
		code, stderr := runScript(t, bin, 4)
		if code == 0 {
			t.Fatalf("%q: succeeded", msg)
		}
		if n := calls(t, counter); n != 1 {
			t.Fatalf("%q: cosign ran %d times, want 1:\n%s", msg, n, stderr)
		}
		if strings.Contains(stderr, "retrying") || gaveUp.MatchString(stderr) {
			t.Fatalf("%q: retried:\n%s", msg, stderr)
		}
	}
}

func TestCosignScript_TransientErrors(t *testing.T) {
	for _, msg := range []string{
		rekorGaveUp,
		`Error: signing [x]: [POST /api/v1/log/entries][502] createLogEntry default`,
		`Error: signing [x]: getting key from Fulcio: POST https://fulcio.sigstore.dev/api/v2/signingCert giving up after 4 attempt(s)`,
		`Error: signing [x]: PUT https://ghcr.io/v2/x/blobs/uploads/1: unexpected status code 503 Service Unavailable`,
		`Error: GET https://ghcr.io/token?scope=x: unexpected status code 429 Too Many Requests`,
		`Error: Get "https://ghcr.io/v2/": dial tcp 10.0.0.2:443: connect: connection refused`,
		`main.go:74: error during command execution: signing [x]: read tcp 10.0.0.1:1->10.0.0.2:443: read: connection reset by peer`,
	} {
		bin, counter := fakeCosign(t, 1, msg)
		if code, stderr := runScript(t, bin, 2); code != 0 || calls(t, counter) != 2 {
			t.Fatalf("%q: not retried (exit %d):\n%s", msg, code, stderr)
		}
	}
}

func TestCosignScript_OneAttemptDisablesRetry(t *testing.T) {
	for _, attempts := range []int{0, 1} {
		bin, counter := fakeCosign(t, 99, rekorGaveUp)
		code, stderr := runScript(t, bin, attempts)
		if code == 0 || calls(t, counter) != 1 {
			t.Fatalf("attempts=%d: exit %d after %d runs, want a failure after 1", attempts, code, calls(t, counter))
		}
		if strings.Contains(stderr, "retrying") || gaveUp.MatchString(stderr) {
			t.Fatalf("attempts=%d: retried:\n%s", attempts, stderr)
		}
	}
}

// Without RETRY_* (Version) cosign runs once.
func TestCosignScript_NoRetryByDefault(t *testing.T) {
	bin, counter := fakeCosign(t, 99, rekorGaveUp)
	c := exec.Command("sh", "-c", cosignScript, "cosign", "verify", "x")
	c.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"))
	if err := c.Run(); err == nil {
		t.Fatal("succeeded")
	}
	if n := calls(t, counter); n != 1 {
		t.Fatalf("cosign ran %d times, want 1", n)
	}
}

func TestRetryWaits(t *testing.T) {
	tests := []struct {
		attempts, delay, maxDelay int
		want                      string
	}{
		{defaultAttempts, defaultRetryDelaySeconds, maxRetryDelaySeconds, "15s, 30s, 60s (105s in total)"},
		{5, 15, 60, "15s, 30s, 60s, 60s (165s in total)"},
		{2, 5, 60, "5s (5s in total)"},
		{3, 90, 90, "90s, 90s (180s in total)"},
	}
	for _, tt := range tests {
		if got, _ := retryWaits(tt.attempts, tt.delay, tt.maxDelay); got != tt.want {
			t.Errorf("retryWaits(%d, %d, %d) = %q, want %q", tt.attempts, tt.delay, tt.maxDelay, got, tt.want)
		}
	}
	if _, total := retryWaits(defaultAttempts, defaultRetryDelaySeconds, maxRetryDelaySeconds); total != 105 {
		t.Errorf("default total wait = %ds, want 105s", total)
	}
}

// Refusals return before the container is touched, so nil stands in for it.
func TestWithRetry_Bounds(t *testing.T) {
	tests := []struct {
		attempts, delay int
		wantErr         string
	}{
		{11, 0, "attempts must be at most 10"},
		{10, 60, "more than 300s"}, // 9 x 60s
		{3, 200, "more than 300s"}, // 200s + 200s
		{2, -1, "must not be negative"},
	}
	for _, tt := range tests {
		_, err := withRetry(nil, tt.attempts, tt.delay)
		if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
			t.Errorf("withRetry(%d, %d) = %v, want %q", tt.attempts, tt.delay, err, tt.wantErr)
		}
	}
}

package main

import (
	"fmt"
	"regexp"
	"strconv"

	"dagger/cosign/internal/dagger"
)

// Retries of cosign itself. Those of the image pulls are in pull.go.
//
// Sign and Attest upload an entry to Rekor, and cosign's Rekor client retries a failed
// upload three times without waiting in between. A Rekor outage of a few
// seconds therefore fails the call within a second, as
//
//	POST https://rekor.sigstore.dev/api/v1/log/entries giving up after 4 attempt(s)
//
// although the same call succeeds a minute later. The script below runs cosign
// again after a wait that doubles each time, up to maxRetryDelaySeconds (or the
// first wait, when that is longer).
// With the defaults (4 attempts, 15s) that is 15s + 30s + 60s = 105s.
//
// The loop runs inside the one exec that runs cosign, so no attempt can be
// answered from Dagger's cache, and a failure only fails the function after
// the last attempt.
//
// Keyless signing hands cosign a short-lived OIDC token (a GitHub Actions
// token is valid for minutes), and every attempt uses the same token, so the
// total wait has to stay well inside its lifetime. A failed attempt does not
// use the token up; an expired one fails with a non-transient error, which
// ends the loop.
//
// Running cosign again is safe. An upload that failed may have reached Rekor
// after all; the next attempt signs again, so the log and the registry may
// then hold two signatures for the digest, and either verifies. Attest with
// replace drops what an earlier attempt attached.
const (
	defaultAttempts          = 4
	defaultRetryDelaySeconds = 15
	maxRetryDelaySeconds     = 60

	// Upper bounds of what a caller may ask for. More waiting than this
	// outlives any CI identity token, so it could only fail later.
	maxAttempts         = 10
	maxTotalWaitSeconds = 300
)

// transientError matches the error lines of a cosign failure that is worth
// another attempt: a Sigstore client (such as the Rekor upload) that gave up
// after its own retries, a server error, or a dropped connection.
//
// Anything else (an invalid or expired token, a refused push, a missing
// image) fails on the first attempt, as it would fail on every other.
// Only cosign's error lines are matched, not its progress messages, whose
// notice about transparency logs would otherwise match everything.
//
// A Rekor answer other than a server error, e.g.
// "[POST /api/v1/log/entries][400] createLogEntryBadRequest", is a rejection
// and fails on the first attempt too.
const transientError = `giving up after [0-9]+ attempt|` +
	`\]\[5[0-9][0-9]\]|status code:? 5[0-9][0-9]|` +
	`(500 Internal Server Error|502 Bad Gateway|503 Service Unavailable|504 Gateway Timeout)|` +
	`status code:? 429|TOOMANYREQUESTS|connection refused|` +
	`connection reset by peer|i/o timeout|TLS handshake timeout`

// gaveUp matches the line cosignScript ends a run of failed attempts with.
var gaveUp = regexp.MustCompile(`transient error, giving up after ([0-9]+) attempts`)

// cosignScript logs in to the registry when credentials are set, then runs
// cosign with the arguments it was given, RETRY_ATTEMPTS times at most while it
// fails with a transientError. Both happen in one exec, with the docker config
// on a temporary mount, so the credentials never become part of a cached
// layer.
//
// When retrying is on, each attempt starts with a line that names it, and each
// failed attempt's stderr is followed by one that says when the next one runs,
// so a report after a successful retry tells the attempts apart. Nothing else is echoed: the identity token
// and the registry password are environment variables cosign reads, and the
// script never prints the environment or traces itself.
const cosignScript = `set -e
if [ -n "${REGISTRY_USERNAME:-}" ]; then
  printenv REGISTRY_PASSWORD \
    | cosign login "${REGISTRY}" --username "${REGISTRY_USERNAME}" --password-stdin >/dev/null
fi
attempts=${RETRY_ATTEMPTS:-1}
delay=${RETRY_DELAY:-0}
maxDelay=${RETRY_MAX_DELAY:-0}
[ "${attempts}" -ge 1 ] || attempts=1
err=$(mktemp)
attempt=1
while :; do
  if [ "${attempts}" -gt 1 ]; then
    echo "cosign: $(date -u +%H:%M:%SZ) attempt ${attempt} of ${attempts}" >&2
  fi
  if cosign "$@" 2>"${err}"; then
    cat "${err}" >&2
    exit 0
  else
    code=$?
  fi
  cat "${err}" >&2
  if ! grep -E '^Error: |error during command execution' "${err}" | grep -qE "${RETRY_PATTERN:-^$}"; then
    exit "${code}"
  fi
  if [ "${attempt}" -ge "${attempts}" ]; then
    if [ "${attempts}" -gt 1 ]; then
      echo "cosign: $(date -u +%H:%M:%SZ) transient error, giving up after ${attempts} attempts" >&2
    fi
    exit "${code}"
  fi
  echo "cosign: $(date -u +%H:%M:%SZ) transient error on attempt ${attempt} of ${attempts}, retrying in ${delay}s" >&2
  sleep "${delay}"
  attempt=$((attempt + 1))
  delay=$((delay * 2))
  if [ "${delay}" -gt "${maxDelay}" ]; then delay=${maxDelay}; fi
done`

// withRetry sets ctr up so that cosignScript runs cosign up to attempts times
// while it fails with a transientError, waiting delaySeconds before the
// first retry and twice as long before each further one, at most
// maxRetryDelaySeconds (or delaySeconds, when that is longer).
//
// attempts below 2 disables retrying. More than maxAttempts attempts, or
// waits that add up to more than maxTotalWaitSeconds, are refused.
func withRetry(ctr *dagger.Container, attempts, delaySeconds int) (*dagger.Container, error) {
	if delaySeconds < 0 {
		return nil, fmt.Errorf("retryDelay must not be negative, got %d", delaySeconds)
	}
	if attempts < 1 {
		attempts = 1
	}
	if attempts > maxAttempts {
		return nil, fmt.Errorf("attempts must be at most %d, got %d", maxAttempts, attempts)
	}

	maxDelay := max(maxRetryDelaySeconds, delaySeconds)
	waits, total := retryWaits(attempts, delaySeconds, maxDelay)
	if total > maxTotalWaitSeconds {
		return nil, fmt.Errorf(
			"attempts %d with retryDelay %d would wait %s, more than %ds: "+
				"every attempt uses the same identity token, which would expire first",
			attempts, delaySeconds, waits, maxTotalWaitSeconds)
	}
	if attempts > 1 {
		fmt.Printf("Retrying transient Sigstore errors: %d attempts, waiting %s\n", attempts, waits)
	}

	return ctr.
		WithEnvVariable("RETRY_ATTEMPTS", strconv.Itoa(attempts)).
		WithEnvVariable("RETRY_DELAY", strconv.Itoa(delaySeconds)).
		WithEnvVariable("RETRY_MAX_DELAY", strconv.Itoa(maxDelay)).
		WithEnvVariable("RETRY_PATTERN", transientError), nil
}

// retryWaits describes the waits between attempts, e.g. "15s, 30s, 60s (105s
// in total)", as cosignScript computes them, and returns their total in
// seconds.
func retryWaits(attempts, delay, maxDelay int) (string, int) {
	waits, total := "", 0
	for i := 1; i < attempts; i++ {
		if waits != "" {
			waits += ", "
		}
		waits += strconv.Itoa(delay) + "s"
		total += delay
		delay = min(delay*2, maxDelay)
	}
	return fmt.Sprintf("%s (%ds in total)", waits, total), total
}

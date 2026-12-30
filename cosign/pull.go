package main

import (
	"context"
	"fmt"
	"regexp"
	"time"
)

// pullWaits are the waits before the second and every further attempt.
var pullWaits = []time.Duration{5 * time.Second, 15 * time.Second, 45 * time.Second}

// transientPullError matches failures of the connection or the server. Everything
// else is an answer that stays the same, e.g. a refused login or a missing
// image. See #386.
var transientPullError = regexp.MustCompile(`(?i)connection reset by peer|connection refused|i/o timeout|TLS handshake timeout|` +
	`unexpected EOF|toomanyrequests|too many requests|` +
	`(status code:? |unexpected status[^:]*: |HTTP )(429|50[0234])|` +
	`500 Internal Server Error|502 Bad Gateway|503 Service Unavailable|504 Gateway Time-?out`)

// retryPull runs an operation again after a transient error. It has to be one that
// is safe to repeat.
func retryPull[T any](ctx context.Context, name string, operation func() (T, error)) (T, error) {
	for attempt := 0; ; attempt++ {
		result, err := operation()
		if err == nil || attempt == len(pullWaits) || !transientPullError.MatchString(err.Error()) {
			return result, err
		}
		fmt.Printf("%s: attempt %d failed, retrying in %s: %s\n", name, attempt+1, pullWaits[attempt], err)
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		case <-time.After(pullWaits[attempt]):
		}
	}
}

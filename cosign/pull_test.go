package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryPull(t *testing.T) {
	waits := pullWaits
	pullWaits = []time.Duration{0, 0, 0}
	defer func() { pullWaits = waits }()

	const reset = `failed to resolve image: read tcp 172.17.0.2:46078->185.199.110.154:443: read: connection reset by peer`
	for _, test := range []struct {
		message         string
		failures, calls int
		fails           bool
	}{
		{reset, 1, 2, false},
		{reset, 9, 4, true},
		{"docker.io/library/debian:0: not found", 9, 1, true},
	} {
		calls := 0
		_, err := retryPull(context.Background(), "pull", func() (string, error) {
			if calls++; calls <= test.failures {
				return "", errors.New(test.message)
			}
			return "", nil
		})
		if calls != test.calls || (err != nil) != test.fails {
			t.Errorf("%q: %d calls, %v", test.message, calls, err)
		}
	}
}

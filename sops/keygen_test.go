package main

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestKeyFile(t *testing.T) {
	for postQuantum, pattern := range map[bool]string{
		false: `^# created: 2026-01-02T03:04:05Z\n# public key: (age1[0-9a-z]{58})\nAGE-SECRET-KEY-1[0-9A-Z]{58}\n$`,
		true:  `^# created: 2026-01-02T03:04:05Z\n# public key: (age1pq1[0-9a-z]+)\nAGE-SECRET-KEY-PQ-1[0-9A-Z]+\n$`,
	} {
		content, err := newKeyFile(postQuantum, time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
		if err != nil {
			t.Fatal(err)
		}
		match := regexp.MustCompile(pattern).FindStringSubmatch(content)
		if match == nil {
			t.Fatalf("post-quantum %v: unexpected key file", postQuantum)
		}
		if got, err := publicKeys(content); err != nil || got != match[1] {
			t.Errorf("post-quantum %v: got %q, %v, want %q", postQuantum, got, err, match[1])
		}
	}
}

func TestPublicKeysDoesNotRepeatTheKey(t *testing.T) {
	_, err := publicKeys("AGE-SECRET-KEY-1TYPO")
	if err == nil || strings.Contains(err.Error(), "TYPO") {
		t.Errorf("got %v", err)
	}
}

func TestSourcePath(t *testing.T) {
	for name, valid := range map[string]bool{
		"a.yaml": true, "clusters/dev/a.enc.yaml": true, "/etc/a.yaml": false, "../a.yaml": false, "a": false,
	} {
		if err := checkFilePath(name); (err == nil) != valid {
			t.Errorf("%q: got %v", name, err)
		}
	}
}

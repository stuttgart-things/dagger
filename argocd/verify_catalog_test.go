package main

import (
	"slices"
	"strings"
	"testing"
)

func TestApplicationNames(t *testing.T) {
	const manifests = `# no content
---
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata: {name: b}
---
apiVersion: v1
kind: ConfigMap
metadata: {name: config}
---
apiVersion: app.k8s.io/v1beta1
kind: Application
metadata: {name: other}
---
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata: {name: a}
`
	got, err := applicationNames(manifests)
	if err != nil || !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("got %v, %v", got, err)
	}
	if _, err := applicationNames("a: b: c"); err == nil {
		t.Error("invalid YAML has to be an error, the names after it are missing")
	}
}

func TestWithDestination(t *testing.T) {
	for name, test := range map[string]struct{ values, want string }{
		"empty":    {"", "destination:\n    server: s\n"},
		"comment":  {"# only a comment", "destination:\n    server: s\n"},
		"replaced": {"destination: {server: x, namespace: ns}\na: 1", "a: 1\ndestination:\n    namespace: ns\n    server: s\n"},
	} {
		if got, err := withDestination(test.values, "s"); err != nil || got != test.want {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
	}
	if _, err := withDestination("- a list", "s"); err == nil {
		t.Error("a list has to be an error")
	}
}

func TestUniqueNames(t *testing.T) {
	if err := uniqueNames([]chart{{"a", "x"}, {"b", "y"}}); err != nil {
		t.Error(err)
	}
	err := uniqueNames([]chart{{"a", "x"}, {"b", "y"}, {"c", "x"}})
	if err == nil || !strings.Contains(err.Error(), "x: a, c") {
		t.Errorf("got %v", err)
	}
}

func TestIntersection(t *testing.T) {
	if got := intersection([]string{"a", "b"}, []string{"b", "c"}); !slices.Equal(got, []string{"b"}) {
		t.Errorf("got %v", got)
	}
}

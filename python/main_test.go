package main

import (
	"slices"
	"testing"
)

func TestSplitArgs(t *testing.T) {
	for args, want := range map[string][]string{
		".[dev]":                       {".[dev]"},
		"-r requirements-dev.txt":      {"-r", "requirements-dev.txt"},
		"pytest  pytest-mock":          {"pytest", "pytest-mock"},
		"pytest >= 8, < 9 ruff ~= 1.0": {"pytest>=8,<9", "ruff~=1.0"},
		"pytest == 8.0 .[a, b]":        {"pytest==8.0", ".[a,b]"},
	} {
		if got := splitArgs(args); !slices.Equal(got, want) {
			t.Errorf("%q: got %q, want %q", args, got, want)
		}
	}
}

func TestSplitList(t *testing.T) {
	if got := splitList("src/, tests/,"); !slices.Equal(got, []string{"src/", "tests/"}) {
		t.Errorf("got %q", got)
	}
}

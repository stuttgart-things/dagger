package main

import (
	"slices"
	"testing"
)

func TestBuildArgs(t *testing.T) {
	got := buildArgs("a.pkr.hcl", "name=x, url=https://a?b=c,", true, true, true)
	want := []string{"-force", "-var-file=/vars/vars.json", "-var-file=/vars/sops.json",
		"-var", "name=x", "-var", "url=https://a?b=c", "a.pkr.hcl"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestGovcArgs(t *testing.T) {
	for _, test := range []struct {
		operation, source, target string
		want                      []string
	}{
		{"move", "/dc/vm/a", "/dc/vm/golden", []string{"/govc", "object.mv", "/dc/vm/a", "/dc/vm/golden"}},
		{"rename", "/dc/vm/a", "b", []string{"/govc", "vm.change", "-vm", "/dc/vm/a", "-name", "b"}},
		{"delete", "/dc/vm/a", "template", []string{"/govc", "vm.destroy", "/dc/vm/a"}},
		{"delete", "", "", nil},
		{"delete", "/dc/vm/a", "folder", nil},
		{"rename", "/dc/vm/a", "", nil},
		{"copy", "/dc/vm/a", "b", nil},
	} {
		got, err := govcArgs(test.operation, test.source, test.target)
		if !slices.Equal(got, test.want) || (err == nil) != (test.want != nil) {
			t.Errorf("%s %q %q: got %q, %v", test.operation, test.source, test.target, got, err)
		}
	}
}

func TestLastLines(t *testing.T) {
	if got := lastLines("a\nb\nc\n", 2); got != "b\nc" {
		t.Errorf("got %q", got)
	}
	if got := lastLines("a", 2); got != "a" {
		t.Errorf("got %q", got)
	}
}

package main

import (
	"slices"
	"testing"
)

func TestManifestFiles(t *testing.T) {
	got := manifestFiles([]string{
		"a.yaml", "sub/", "sub/deep/b.yml", "c.JSON", "README.md", "yaml",
		"kustomization.yaml", "sub/Kustomization.yml", ".github/workflow.yaml", "sub/.hidden/d.yaml",
	})
	if want := []string{"a.yaml", "sub/deep/b.yml", "c.JSON"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCheckedSomething(t *testing.T) {
	for out, passes := range map[string]bool{
		"\nApplying 3 policy rule(s) to 10 resource(s)...\n": true,
		"\nApplying 0 policy rule(s) to 1 resource(s)...\n":  false,
		"\nApplying 3 policy rule(s) to 0 resource(s)...\n":  false,
		"": false,
	} {
		if err := checkedSomething(out); (err == nil) != passes {
			t.Errorf("%q: got %v", out, err)
		}
	}
}

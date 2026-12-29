package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestKustomizeFiles(t *testing.T) {
	files, err := kustomizeFiles(`---
apiVersion: v1
kind: ConfigMap
metadata: {name: a.b--C}
data:
  script: |
    line1

    line3
---
# nothing
---
value: 1
---
apiVersion: v1
kind: ConfigMap
metadata: {name: a-b-c, namespace: other}
`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"configmap-a-b-c-3.yaml", "configmap-a-b-c.yaml", "kustomization.yaml"}
	if got := slices.Sorted(maps.Keys(files)); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if !strings.Contains(files["configmap-a-b-c.yaml"], "line1\n\n    line3") {
		t.Errorf("the empty line is gone:\n%s", files["configmap-a-b-c.yaml"])
	}
	if !strings.HasSuffix(files["kustomization.yaml"], "resources:\n  - configmap-a-b-c-3.yaml\n  - configmap-a-b-c.yaml\n") {
		t.Errorf("got %s", files["kustomization.yaml"])
	}

	for name, manifests := range map[string]string{
		"no resources": "value: 1",
		"no name":      "kind: Pod\nmetadata: {generateName: x-}",
		"invalid":      "a: b: c",
	} {
		if _, err := kustomizeFiles(manifests); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

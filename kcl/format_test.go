package main

import "testing"

func TestSplitResources(t *testing.T) {
	const two = "---\napiVersion: v1\nkind: A\n---\napiVersion: v1\nkind: B\n"
	for name, test := range map[string]struct {
		in, want string
		split    bool
	}{
		"items":            {"items:\n- apiVersion: v1\n  kind: A\n- apiVersion: v1\n  kind: B\n", two, true},
		"other name":       {"manifests:\n- apiVersion: v1\n  kind: A\n-\n- apiVersion: v1\n  kind: B\n", two, true},
		"next to values":   {"a: 1\nb: [1]\nx:\n- {apiVersion: v1, kind: A}\nc: 2\n", "---\n{apiVersion: v1, kind: A}\n", true},
		"list":             {"- a: 1\n- b: 2\n", "---\na: 1\n---\nb: 2\n", true},
		"items win":        {"all:\n- {apiVersion: v1, kind: A}\nitems:\n- {apiVersion: v1, kind: A}\n", "---\n{apiVersion: v1, kind: A}\n", true},
		"empty lines":      {"items:\n- text: |\n    a\n\n    b\n", "---\ntext: |\n  a\n\n  b\n", true},
		"no items":         {"items: []\n", "", true},
		"values":           {"app: x\nports:\n- a: 1\n", "", false},
		"mixed list":       {"x:\n- {apiVersion: v1, kind: A}\n- {a: 1}\n", "", false},
		"resource":         {"apiVersion: v1\nkind: List\nitems:\n- {apiVersion: v1, kind: A}\n", "", false},
		"stream":           {two, "", false},
		"nothing":          {"", "", false},
		"not a map at all": {"text\n", "", false},
	} {
		got, split, err := splitResources(test.in)
		if err != nil || got != test.want || split != test.split {
			t.Errorf("%s: got %q, %v, %v", name, got, split, err)
		}
	}
	if _, _, err := splitResources("a: b: c"); err == nil {
		t.Error("invalid YAML has to be an error")
	}
}

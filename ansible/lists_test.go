package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestSplitList(t *testing.T) {
	if got := splitList(" a.yaml, ,sthings.baseos.setup,"); !reflect.DeepEqual(got, []string{"a.yaml", "sthings.baseos.setup"}) {
		t.Errorf("splitList = %q", got)
	}
	if got := splitList(" , "); got != nil {
		t.Errorf("splitList of nothing = %q", got)
	}
}

func TestParseDotenv(t *testing.T) {
	got, err := parseDotenv("# comment\n\nA=1\r\n B = x=y \nEMPTY=\n")
	want := []pair{{"A", "1"}, {"B", " x=y"}, {"EMPTY", ""}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("parseDotenv = %q, %v", got, err)
	}

	_, err = parseDotenv("A=1\ntopsecret\n")
	if err == nil || !strings.Contains(err.Error(), "line 2") || strings.Contains(err.Error(), "topsecret") {
		t.Errorf("err = %v, want the line number without the content", err)
	}
}

func TestExportNames(t *testing.T) {
	got, err := exportNames("/etc/kubeconfig, /tmp/token")
	if err != nil || !reflect.DeepEqual(got, []pair{{"kubeconfig", "/etc/kubeconfig"}, {"token", "/tmp/token"}}) {
		t.Errorf("exportNames = %q, %v", got, err)
	}
	for _, paths := range []string{"", " , ", "/a/config,/b/config"} {
		if _, err := exportNames(paths); err == nil {
			t.Errorf("exportNames(%q) did not fail", paths)
		}
	}
}

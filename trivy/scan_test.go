package main

import (
	"slices"
	"strings"
	"testing"
)

func TestAddSummary(t *testing.T) {
	const report = `{"SchemaVersion":2,"Size":12345678901234567890,"Results":[
{"Target":"go.sum","Class":"lang-pkgs","Vulnerabilities":[
 {"VulnerabilityID":"CVE-1","PkgName":"a","InstalledVersion":"1","FixedVersion":"2","Severity":"HIGH"},
 {"VulnerabilityID":"CVE-2","PkgName":"b","InstalledVersion":"1","Severity":"CRITICAL"}]},
{"Target":"key","Class":"secret","Secrets":[{"Severity":"HIGH","Title":"Key","StartLine":3}]}]}` // pragma: allowlist secret
	vulnerabilities := []string{
		"[HIGH] CVE-1 in a 1 (fixed in 2) -- go.sum",
		"[CRITICAL] CVE-2 in b 1 (fixed in no fix available) -- go.sum",
	}

	out, findings, err := addSummary(report, false)
	if err != nil || !slices.Equal(findings, vulnerabilities) {
		t.Errorf("got %q, %v", findings, err)
	}
	if !strings.Contains(out, "12345678901234567890") {
		t.Errorf("the report has changed:\n%s", out)
	}

	_, findings, err = addSummary(report, true)
	if want := append(vulnerabilities, "[SECRET] HIGH: Key (in key at line 3)"); err != nil || !slices.Equal(findings, want) {
		t.Errorf("got %q, %v", findings, err)
	}

	if out, _, err := addSummary(`{}`, true); err != nil || !strings.Contains(out, `"ParsedSummary": []`) {
		t.Errorf("got %s, %v", out, err)
	}
	if _, _, err := addSummary("", true); err == nil {
		t.Error("an empty report has to be an error, it does not mean that nothing was found")
	}
}

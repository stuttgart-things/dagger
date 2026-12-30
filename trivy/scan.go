package main

import (
	"context"
	"dagger/trivy/internal/dagger"
	"encoding/json"
	"fmt"
	"strings"
)

// ScanImage scans an image in a registry and returns the JSON report of trivy.
// Its ParsedSummary has one line per vulnerability.
//
// Secrets in the image are in the report, but not in the summary, and they do
// not fail the call.
// +cache="session"
func (m *Trivy) ScanImage(
	ctx context.Context,
	// Image, e.g. ghcr.io/stuttgart-things/app:1.0.0
	imageRef string,
	// User for the registry
	// +optional
	registryUser *dagger.Secret,
	// Password for the registry
	// +optional
	registryPassword *dagger.Secret,
	// Severities, separated by commas: UNKNOWN, LOW, MEDIUM, HIGH, CRITICAL
	// +optional
	// +default="HIGH,CRITICAL"
	severity string,
	// Version of trivy
	// +optional
	// renovate: datasource=docker depName=ghcr.io/aquasecurity/trivy
	// +default="0.77.0"
	trivyVersion string,
	// Fail for vulnerabilities. The error lists them, there is no report then
	// +optional
	// +default=false
	failOnFinding bool,
	// Leave out vulnerabilities without a fix
	// +optional
	// +default=false
	ignoreUnfixed bool,
	// Platform of the image. Default: that of the engine
	// +optional
	platform string,
) (*dagger.File, error) {
	ctr, err := container(ctx, trivyVersion, registryUser, registryPassword)
	if err != nil {
		return nil, err
	}
	args := []string{"image", "--image-src", "remote"}
	if platform != "" {
		args = append(args, "--platform", platform)
	}
	return scan(ctx, ctr, "trivy-image-report.json", append(args, scanArgs(severity, ignoreUnfixed)...), imageRef, false, failOnFinding)
}

// ScanFilesystem scans a directory and returns the JSON report of trivy. Its
// ParsedSummary has one line per vulnerability of a dependency and per secret.
// +cache="session"
func (m *Trivy) ScanFilesystem(
	ctx context.Context,
	// Directory to scan
	src *dagger.Directory,
	// Severities, separated by commas: UNKNOWN, LOW, MEDIUM, HIGH, CRITICAL
	// +optional
	// +default="HIGH,CRITICAL"
	severity string,
	// Version of trivy
	// +optional
	// renovate: datasource=docker depName=ghcr.io/aquasecurity/trivy
	// +default="0.77.0"
	trivyVersion string,
	// Fail for vulnerabilities and secrets. The error lists them, there is no
	// report then
	// +optional
	// +default=false
	failOnFinding bool,
	// Leave out vulnerabilities without a fix
	// +optional
	// +default=false
	ignoreUnfixed bool,
) (*dagger.File, error) {
	ctr, err := container(ctx, trivyVersion, nil, nil)
	if err != nil {
		return nil, err
	}
	// The working directory, so trivy finds a .trivyignore.
	ctr = ctr.WithDirectory("/src", src).WithWorkdir("/src")
	return scan(ctx, ctr, "trivy-fs-report.json", append([]string{"fs"}, scanArgs(severity, ignoreUnfixed)...), "/src", true, failOnFinding)
}

func scanArgs(severity string, ignoreUnfixed bool) []string {
	args := []string{"--format", "json", "--severity", severity}
	if ignoreUnfixed {
		args = append(args, "--ignore-unfixed")
	}
	return args
}

func scan(ctx context.Context, ctr *dagger.Container, name string, args []string, target string, secrets, failOnFinding bool) (*dagger.File, error) {
	// After --, a target cannot be read as a flag.
	file, err := trivy(ctx, ctr, "/tmp/"+name, append(args, "--", target)...)
	if err != nil {
		return nil, err
	}
	content, err := file.Contents(ctx)
	if err != nil {
		return nil, err
	}
	report, findings, err := addSummary(content, secrets)
	if err != nil {
		return nil, err
	}
	if failOnFinding && len(findings) > 0 {
		return nil, fmt.Errorf("trivy has %d findings in %s:\n%s", len(findings), target, strings.Join(findings, "\n"))
	}
	return dag.Directory().WithNewFile(name, report).File(name), nil
}

// addSummary adds the findings as ParsedSummary to a report and returns both.
// trivy has already filtered them. The format of the lines is also used by
// call-dagger-trivy-image-scan.yaml in github-workflow-templates.
func addSummary(content string, secrets bool) (string, []string, error) {
	var parsed struct {
		Results []struct {
			Target          string
			Vulnerabilities []struct {
				VulnerabilityID, PkgName, InstalledVersion, FixedVersion, Severity string
			}
			Secrets []struct {
				Severity, Title string
				StartLine       int
			}
		}
	}
	report := map[string]json.RawMessage{}
	for _, target := range []any{&parsed, &report} {
		if err := json.Unmarshal([]byte(content), target); err != nil {
			return "", nil, fmt.Errorf("the report of trivy is not valid: %w", err)
		}
	}

	vulnerabilityLines, secretLines := []string{}, []string{}
	for _, result := range parsed.Results {
		for _, v := range result.Vulnerabilities {
			fixed := v.FixedVersion
			if fixed == "" {
				fixed = "no fix available"
			}
			vulnerabilityLines = append(vulnerabilityLines, fmt.Sprintf("[%s] %s in %s %s (fixed in %s) -- %s",
				v.Severity, v.VulnerabilityID, v.PkgName, v.InstalledVersion, fixed, result.Target))
		}
		if !secrets {
			continue
		}
		for _, s := range result.Secrets { // pragma: allowlist secret
			secretLines = append(secretLines, fmt.Sprintf("[SECRET] %s: %s (in %s at line %d)",
				s.Severity, s.Title, result.Target, s.StartLine))
		}
	}
	findings := append(vulnerabilityLines, secretLines...)

	summary, err := json.Marshal(findings)
	if err != nil {
		return "", nil, err
	}
	report["ParsedSummary"] = summary
	out, err := json.MarshalIndent(report, "", "  ")
	return string(out), findings, err
}

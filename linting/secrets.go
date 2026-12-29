package main

import (
	"context"
	"dagger/linting/internal/dagger"
	"encoding/json"
	"fmt"
)

// ScanSecrets looks for secrets with detect-secrets and returns its JSON
// report.
func (m *Linting) ScanSecrets(
	ctx context.Context,
	// Directory to scan
	src *dagger.Directory,
	// Name of the report
	// +optional
	// +default="secret-findings.json"
	outputFile string,
	// Regular expression for paths to leave out
	// +optional
	excludeFiles string,
	// Fail if something is found. The error contains the report
	// +optional
	// +default=false
	failOnFinding bool,
) (*dagger.File, error) {
	args := []string{"detect-secrets", "scan", "--all-files"}
	if excludeFiles != "" {
		args = append(args, "--exclude-files", excludeFiles)
	}

	r, err := run(ctx, source(python("detect-secrets=="+detectSecretsVersion, "git"), src), append(args, "."))
	if err != nil {
		return nil, err
	}
	var findings struct {
		Results map[string]any `json:"results"`
	}
	if r.code != 0 || json.Unmarshal([]byte(r.stdout), &findings) != nil {
		return nil, fmt.Errorf("detect-secrets failed with exit code %d:\n%s", r.code, r.combined)
	}
	return report("detect-secrets", outputFile, r.stdout, len(findings.Results) > 0, failOnFinding)
}

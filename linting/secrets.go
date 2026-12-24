package main

import (
	"context"
	"dagger/linting/internal/dagger"
)

// ScanSecrets runs detect-secrets scan on the provided directory and returns a JSON findings report.
func (m *Linting) ScanSecrets(
	ctx context.Context,
	src *dagger.Directory,
	// +optional
	// +default="secret-findings.json"
	outputFile string,
	// +optional
	excludeFiles string,
) (*dagger.File, error) {
	if outputFile == "" {
		outputFile = "secret-findings.json"
	}

	ctr := m.container().
		WithMountedDirectory("/mnt", src).
		WithWorkdir("/mnt")

	cmd := "detect-secrets scan --all-files ."
	if excludeFiles != "" {
		cmd += " --exclude-files '" + excludeFiles + "'"
	}
	cmd += " > /tmp/" + outputFile + " 2>&1 || true"

	ctr = ctr.WithExec([]string{"sh", "-c", cmd})

	return ctr.File("/tmp/" + outputFile), nil
}

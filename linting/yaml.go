package main

import (
	"context"
	"dagger/linting/internal/dagger"
	"fmt"
)

// LintYAML lints YAML files with yamllint and returns the findings.
func (m *Linting) LintYAML(
	ctx context.Context,
	// Directory to lint
	src *dagger.Directory,
	// Configuration in the source. Without the default one, yamllint uses its own rules
	// +optional
	// +default=".yamllint"
	configPath string,
	// Name of the report
	// +optional
	// +default="yamllint-findings.txt"
	outputFile string,
	// Fail for errors, not for warnings. The error contains the report
	// +optional
	// +default=false
	failOnFinding bool,
) (*dagger.File, error) {
	config, err := configArgs(ctx, src, "-c", configPath, ".yamllint")
	if err != nil {
		return nil, err
	}

	r, err := run(ctx, source(python("yamllint=="+yamllintVersion), src),
		append(append([]string{"yamllint", "--format", "standard"}, config...), "."))
	if err != nil {
		return nil, err
	}
	// 1 stands for findings and for a crash, which only writes to stderr.
	if r.code > 1 || (r.code == 1 && r.stdout == "") {
		return nil, fmt.Errorf("yamllint failed with exit code %d:\n%s", r.code, r.combined)
	}
	return report("yamllint", outputFile, r.stdout, r.code == 1, failOnFinding)
}

func source(ctr *dagger.Container, src *dagger.Directory) *dagger.Container {
	return ctr.WithDirectory("/mnt", src).WithWorkdir("/mnt")
}

package main

import (
	"context"
	"dagger/linting/internal/dagger"
	"fmt"
)

// LintMarkdown lints Markdown files with mdl and returns the findings.
func (m *Linting) LintMarkdown(
	ctx context.Context,
	// Directory to lint
	src *dagger.Directory,
	// Configuration in the source. Without the default one, mdl uses all its rules
	// +optional
	// +default=".mdlrc"
	configPath string,
	// Name of the report
	// +optional
	// +default="markdown-findings.txt"
	outputFile string,
	// Fail if something is found. The error contains the report
	// +optional
	// +default=false
	failOnFinding bool,
) (*dagger.File, error) {
	config, err := configArgs(ctx, src, "-c", configPath, ".mdlrc")
	if err != nil {
		return nil, err
	}

	// The compiler is for gems with native extensions.
	ctr := alpine("ruby", "ruby-dev", "build-base", "git").
		WithExec([]string{"gem", "install", "mdl", "--no-document", "--version", mdlVersion})

	r, err := run(ctx, source(ctr, src), append(append([]string{"mdl"}, config...), "."))
	if err != nil {
		return nil, err
	}
	// 1 stands for findings and for a crash, which only writes to stderr.
	if r.code > 1 || (r.code == 1 && r.stdout == "") {
		return nil, fmt.Errorf("mdl failed with exit code %d:\n%s", r.code, r.combined)
	}
	return report("mdl", outputFile, r.stdout, r.code == 1, failOnFinding)
}

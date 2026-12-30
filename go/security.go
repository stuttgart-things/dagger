package main

import (
	"context"
	"dagger/go/internal/dagger"
	"fmt"
	"strings"
)

// SecurityScan looks for unsafe code with gosec and returns the report. It
// fails if the code cannot be analysed: an empty report would look clean.
func (m *Go) SecurityScan(
	ctx context.Context,
	// Directory with the go.mod
	src *dagger.Directory,
	// Tag of the gosec image
	// renovate: datasource=docker depName=ghcr.io/securego/gosec
	// +optional
	// +default="2.31.0"
	secureGoVersion string,
	// Fail if something is found. The error contains the report
	// +optional
	// +default=false
	failOnFinding bool,
) (*dagger.File, error) {
	ctr := withGoCache(dag.Container().From("ghcr.io/securego/gosec:"+secureGoVersion)).
		WithDirectory("/src", src).
		WithWorkdir("/src").
		WithExec(
			[]string{"gosec", "-color=false", "./..."},
			dagger.ContainerWithExecOpts{Expect: dagger.ReturnTypeAny},
		)

	report, err := ctr.Stdout(ctx)
	if err != nil {
		return nil, err
	}
	code, err := ctr.ExitCode(ctx)
	if err != nil {
		return nil, err
	}

	if code != 0 {
		// The exit code is the same for findings and for code it cannot read.
		switch {
		case strings.Contains(report, "Golang errors in file"), !strings.Contains(report, "Summary:"):
			log, err := ctr.Stderr(ctx)
			if err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("gosec could not analyse the code:\n%s\n%s", report, log)
		case failOnFinding:
			return nil, fmt.Errorf("gosec found issues:\n%s", report)
		}
	}

	return textFile("security-report.txt", report), nil
}

package main

import (
	"context"
	"dagger/docker/internal/dagger"
	"fmt"
)

// Lint checks a Dockerfile with hadolint and returns the findings. It fails if
// one of them reaches the threshold. A .hadolint.yaml in the source is used.
func (m *Docker) Lint(
	ctx context.Context,
	// Directory with the Dockerfile
	src *dagger.Directory,
	// Path of the Dockerfile in the source
	// +optional
	// +default="Dockerfile"
	dockerfile string,
	// Lowest severity that fails: error, warning, info, style, ignore or none
	// +optional
	// +default="error"
	threshold string,
) (string, error) {
	ctr := m.HadolintContainer.
		WithDirectory("/project", src).
		WithWorkdir("/project").
		WithExec(
			[]string{"/bin/hadolint", "--no-color", "--failure-threshold", threshold, dockerfile},
			dagger.ContainerWithExecOpts{Expect: dagger.ReturnTypeAny},
		)

	code, err := ctr.ExitCode(ctx)
	if err != nil {
		return "", err
	}
	findings, err := ctr.Stdout(ctx)
	if err != nil {
		return "", err
	}
	if code != 0 {
		stderr, err := ctr.Stderr(ctx)
		if err != nil {
			return "", err
		}
		return "", fmt.Errorf("hadolint failed for %s (threshold %s):\n%s%s", dockerfile, threshold, findings, stderr)
	}

	return findings, nil
}

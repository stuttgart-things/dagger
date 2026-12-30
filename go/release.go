package main

import (
	"context"
	"dagger/go/internal/dagger"
	"errors"
	"fmt"
)

// Release releases with goreleaser and returns its log. If it fails, the error
// contains the log.
// +cache="session"
func (m *Go) Release(
	ctx context.Context,
	// Repository to release, including .git with all tags
	src *dagger.Directory,
	// GitHub token that can create releases
	token *dagger.Secret,
	// Tag of the goreleaser image
	// renovate: datasource=docker depName=goreleaser/goreleaser
	// +optional
	// +default="v2.20.7"
	releaserVersion string,
	// Build everything, but publish nothing
	// +optional
	// +default=false
	snapshot bool,
	// Skip validation checks, e.g. for a dirty repository
	// +optional
	// +default=false
	skipValidate bool,
	// Only check the configuration
	// +optional
	// +default=false
	checkOnly bool,
) (*dagger.File, error) {
	if checkOnly && (snapshot || skipValidate) {
		return nil, errors.New("check-only cannot be combined with snapshot or skip-validate")
	}

	args := []string{"goreleaser", "release", "--clean"}
	if checkOnly {
		args = []string{"goreleaser", "check"}
	}
	if snapshot {
		args = append(args, "--snapshot")
	}
	if skipValidate {
		args = append(args, "--skip=validate")
	}

	ctr := uncached(m.GetReleaserContainer(releaserVersion).
		WithDirectory("/src", src).
		WithWorkdir("/src").
		WithSecretVariable("GITHUB_TOKEN", token)).
		WithExec(args, dagger.ContainerWithExecOpts{Expect: dagger.ReturnTypeAny})

	log, err := ctr.CombinedOutput(ctx)
	if err != nil {
		return nil, err
	}
	code, err := ctr.ExitCode(ctx)
	if err != nil {
		return nil, err
	}
	// check exits with 2 if the configuration is valid, but uses deprecated
	// options. The log names them.
	if code != 0 && (!checkOnly || code != 2) {
		return nil, fmt.Errorf("goreleaser failed with exit code %d:\n%s", code, log)
	}

	return textFile("goreleaser.log", log), nil
}

func textFile(name, content string) *dagger.File {
	return dag.Directory().WithNewFile(name, content).File(name)
}

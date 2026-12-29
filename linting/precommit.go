package main

import (
	"context"
	"dagger/linting/internal/dagger"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// hookFailed matches the status line of a failed hook. Without one, exit code
// 1 means that pre-commit itself failed, e.g. because of its configuration.
var hookFailed = regexp.MustCompile(`(?m)\.Failed$`)

// RunPreCommit runs all pre-commit hooks and returns their output. A hook that
// fixes files fails, the output contains the diff.
func (m *Linting) RunPreCommit(
	ctx context.Context,
	// Git repository, including .git
	src *dagger.Directory,
	// Configuration in the source
	// +optional
	// +default=".pre-commit-config.yaml"
	configPath string,
	// Name of the report
	// +optional
	// +default="pre-commit-findings.txt"
	outputFile string,
	// IDs of hooks to skip
	// +optional
	skipHooks []string,
	// Fail if a hook fails. The error contains the report
	// +optional
	// +default=false
	failOnFinding bool,
	// Longest run time of all hooks together, e.g. 90s or 15m. Without the
	// installation of pre-commit
	// +optional
	// +default="15m"
	timeout string,
	// Show the ID and duration of every hook
	// +optional
	// +default=false
	hookDetails bool,
) (*dagger.File, error) {
	limit, err := time.ParseDuration(timeout)
	if err != nil || limit < time.Second {
		return nil, fmt.Errorf("invalid timeout %q: use a duration such as 90s or 15m", timeout)
	}

	// hadolint is static, so it runs without the Docker daemon that its own
	// pre-commit hooks need. See #302.
	hadolint := dag.Container().
		From("ghcr.io/hadolint/hadolint:" + hadolintVersion).
		File("/bin/hadolint")

	args := []string{
		"timeout", "-k", "10", fmt.Sprint(int(limit.Seconds())),
		"pre-commit", "run", "--all-files",
		"--config", configPath, "--color", "never", "--show-diff-on-failure",
	}
	if hookDetails {
		args = append(args, "--verbose")
	}

	// The cache keeps the environments of the hooks. They are bound to the
	// Python of the image, so a new image gets a new cache.
	ctr := python("pre-commit=="+preCommitVersion, "git", "bash", "coreutils", "shellcheck", "jq").
		WithFile("/usr/local/bin/hadolint", hadolint).
		WithMountedCache("/root/.cache/pre-commit", dag.CacheVolume("linting-pre-commit-alpine-"+alpineVersion)).
		WithEnvVariable("SKIP", strings.Join(skipHooks, ","))

	r, err := run(ctx, source(ctr, src), args)
	if err != nil {
		return nil, err
	}
	switch {
	case r.code == 0:
	case r.code == 124 || r.code == 137:
		return nil, fmt.Errorf("pre-commit did not finish within %s:\n%s", timeout, r.combined)
	case r.code != 1 || !hookFailed.MatchString(r.combined):
		return nil, fmt.Errorf("pre-commit failed with exit code %d:\n%s", r.code, r.combined)
	}
	return report("pre-commit", outputFile, r.combined, r.code != 0, failOnFinding)
}

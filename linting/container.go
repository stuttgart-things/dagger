package main

import (
	"context"
	"dagger/linting/internal/dagger"
	"fmt"
)

// renovate: datasource=docker depName=alpine
const alpineVersion = "3.25.1"

// renovate: datasource=docker depName=ghcr.io/hadolint/hadolint
const hadolintVersion = "v2.17.0"

// renovate: datasource=pypi depName=pre-commit
const preCommitVersion = "4.7.0"

// renovate: datasource=pypi depName=detect-secrets
const detectSecretsVersion = "1.5.0"

// renovate: datasource=pypi depName=yamllint
const yamllintVersion = "1.38.0"

// renovate: datasource=rubygems depName=mdl
const mdlVersion = "0.18.1"

func alpine(packages ...string) *dagger.Container {
	return dag.Container().
		From("alpine:" + alpineVersion).
		WithExec(append([]string{"apk", "add", "--no-cache"}, packages...))
}

// python returns a container with a tool from PyPI.
func python(tool string, packages ...string) *dagger.Container {
	return alpine(append([]string{"py3-pip"}, packages...)...).
		WithExec([]string{"pip", "install", "--break-system-packages", "--no-cache-dir", tool})
}

// result is what a linter did. The exit code alone does not tell findings from
// a linter that could not run.
type result struct {
	code     int
	stdout   string
	combined string
}

func run(ctx context.Context, ctr *dagger.Container, args []string) (*result, error) {
	ctr = ctr.WithExec(args, dagger.ContainerWithExecOpts{Expect: dagger.ReturnTypeAny})

	var r result
	var err error
	if r.code, err = ctr.ExitCode(ctx); err != nil {
		return nil, err
	}
	if r.stdout, err = ctr.Stdout(ctx); err != nil {
		return nil, err
	}
	if r.combined, err = ctr.CombinedOutput(ctx); err != nil {
		return nil, err
	}
	return &r, nil
}

// report returns the findings as a file, or as an error if they are to fail
// the call.
func report(tool, name, content string, findings, failOnFinding bool) (*dagger.File, error) {
	if findings && failOnFinding {
		return nil, fmt.Errorf("%s found problems:\n%s", tool, content)
	}
	return dag.Directory().WithNewFile(name, content).File(name), nil
}

// configArgs returns the arguments for a configuration file. The default one
// may be missing, any other one may not.
func configArgs(ctx context.Context, src *dagger.Directory, flag, path, defaultPath string) ([]string, error) {
	if path == "" {
		return nil, nil
	}
	exists, err := src.Exists(ctx, path)
	if err != nil {
		return nil, err
	}
	if !exists {
		if path == defaultPath {
			return nil, nil
		}
		return nil, fmt.Errorf("configuration %s does not exist in the source", path)
	}
	return []string{flag, path}, nil
}

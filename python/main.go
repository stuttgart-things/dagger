// Python lints, tests and scans Python projects, and builds their images.
package main

import (
	"context"
	"dagger/python/internal/dagger"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type Python struct{}

// Lint runs the linter of ruff.
func (m *Python) Lint(
	ctx context.Context,
	// Directory of the project
	src *dagger.Directory,
	// Tag of the image python
	// +optional
	// renovate: datasource=docker depName=python
	// +default="3.14.11-slim"
	pythonVersion string,
	// Version of ruff
	// +optional
	// renovate: datasource=pypi depName=ruff
	// +default="0.17.8"
	ruffVersion string,
	// Paths to lint, separated by commas
	// +optional
	// +default="src/,tests/"
	paths string,
) (string, error) {
	args := append([]string{"ruff", "check"}, splitList(paths)...)
	return withTool(src, pythonVersion, "ruff=="+ruffVersion).WithExec(args).Stdout(ctx)
}

// FormatCheck checks the format with ruff, without changing anything.
func (m *Python) FormatCheck(
	ctx context.Context,
	// Directory of the project
	src *dagger.Directory,
	// Tag of the image python
	// +optional
	// renovate: datasource=docker depName=python
	// +default="3.14.11-slim"
	pythonVersion string,
	// Version of ruff
	// +optional
	// renovate: datasource=pypi depName=ruff
	// +default="0.17.8"
	ruffVersion string,
	// Paths to check, separated by commas
	// +optional
	// +default="src/,tests/"
	paths string,
) (string, error) {
	args := append([]string{"ruff", "format", "--check"}, splitList(paths)...)
	return withTool(src, pythonVersion, "ruff=="+ruffVersion).WithExec(args).Stdout(ctx)
}

// Test installs the project and runs pytest.
func (m *Python) Test(
	ctx context.Context,
	// Directory of the project
	src *dagger.Directory,
	// Tag of the image python
	// +optional
	// renovate: datasource=docker depName=python
	// +default="3.14.11-slim"
	pythonVersion string,
	// Path of the tests
	// +optional
	// +default="tests/"
	testPath string,
	// What to install, as arguments of pip install separated by spaces, e.g.
	// "-r requirements-dev.txt". Has to include pytest
	// +optional
	// +default=".[dev]"
	installExtra string,
) (string, error) {
	return withProject(src, pythonVersion, installExtra).
		WithExec([]string{"pytest", testPath, "-v", "--tb=short"}).
		Stdout(ctx)
}

// TestWithCoverage installs the project, runs pytest and reports the coverage.
func (m *Python) TestWithCoverage(
	ctx context.Context,
	// Directory of the project
	src *dagger.Directory,
	// Tag of the image python
	// +optional
	// renovate: datasource=docker depName=python
	// +default="3.14.11-slim"
	pythonVersion string,
	// Path of the tests
	// +optional
	// +default="tests/"
	testPath string,
	// What to install, as arguments of pip install separated by spaces, e.g.
	// "-r requirements-dev.txt". Has to include pytest
	// +optional
	// +default=".[dev]"
	installExtra string,
	// Path of the code whose coverage is measured
	// +optional
	// +default="src/"
	coveragePath string,
) (string, error) {
	// pytest-cov has no version, so that the project can choose one.
	return withProject(src, pythonVersion, installExtra, "pytest-cov").
		WithExec([]string{"pytest", testPath, "-v", "--tb=short",
			"--cov=" + coveragePath, "--cov-report=term-missing"}).
		Stdout(ctx)
}

// SecurityScan searches for insecure code with bandit. Findings from medium
// severity on are an error.
func (m *Python) SecurityScan(
	ctx context.Context,
	// Directory of the project
	src *dagger.Directory,
	// Tag of the image python
	// +optional
	// renovate: datasource=docker depName=python
	// +default="3.14.11-slim"
	pythonVersion string,
	// Version of bandit
	// +optional
	// renovate: datasource=pypi depName=bandit
	// +default="1.9.4"
	banditVersion string,
	// Path to scan
	// +optional
	// +default="src/"
	scanPath string,
) (string, error) {
	// bandit only skips a missing path, and reports success.
	exists, err := src.Exists(ctx, scanPath)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", fmt.Errorf("%s does not exist, nothing would be scanned. Use --scan-path", scanPath)
	}
	return withTool(src, pythonVersion, "bandit=="+banditVersion).
		WithExec([]string{"bandit", "-r", scanPath, "-f", "txt", "--severity-level", "medium"}).
		Stdout(ctx)
}

// BuildImage builds an image from a Dockerfile.
func (m *Python) BuildImage(
	// Build context
	src *dagger.Directory,
	// Path of the Dockerfile in the build context
	// +optional
	// +default="Dockerfile"
	dockerfile string,
	// Build argument VERSION
	// +optional
	// +default="dev"
	version string,
	// Build argument COMMIT
	// +optional
	// +default="unknown"
	commit string,
	// Build argument DATE
	// +optional
	// +default="unknown"
	date string,
) *dagger.Container {
	return src.DockerBuild(dagger.DirectoryDockerBuildOpts{
		Dockerfile: dockerfile,
		BuildArgs: []dagger.BuildArg{
			{Name: "VERSION", Value: version},
			{Name: "COMMIT", Value: commit},
			{Name: "DATE", Value: date},
		},
	})
}

// BuildAndPushImage builds an image from a Dockerfile and pushes it. It returns
// the reference with its digest.
// +cache="never"
func (m *Python) BuildAndPushImage(
	ctx context.Context,
	// Build context
	src *dagger.Directory,
	// Reference of the image, e.g. ghcr.io/org/image:tag
	imageRef string,
	// Password for the registry. Needs a username
	// +optional
	token *dagger.Secret,
	// Path of the Dockerfile in the build context
	// +optional
	// +default="Dockerfile"
	dockerfile string,
	// Build argument VERSION
	// +optional
	// +default="dev"
	version string,
	// Build argument COMMIT
	// +optional
	// +default="unknown"
	commit string,
	// Build argument DATE
	// +optional
	// +default="unknown"
	date string,
	// Registry to log in to, by default that of the image
	// +optional
	registryUrl string,
	// User for the registry
	// +optional
	username string,
) (string, error) {
	// With only one of them the push would silently be anonymous.
	if (username == "") != (token == nil) {
		return "", errors.New("--username and --token have to be set together")
	}
	image := m.BuildImage(src, dockerfile, version, commit, date)
	if username != "" {
		if registryUrl == "" {
			registryUrl = imageRef
		}
		image = image.WithRegistryAuth(registryUrl, username, token)
	}
	return image.Publish(ctx, imageRef)
}

// python returns a container with pip.
func python(version string) *dagger.Container {
	return dag.Container().
		From("python:"+version).
		WithEnvVariable("PIP_DISABLE_PIP_VERSION_CHECK", "1").
		WithEnvVariable("PIP_ROOT_USER_ACTION", "ignore").
		WithMountedCache("/root/.cache/pip", dag.CacheVolume("python-pip-cache")).
		WithWorkdir("/src")
}

// withTool returns a container with the source and a tool that does not need
// the project to be installed.
func withTool(src *dagger.Directory, version, tool string) *dagger.Container {
	return python(version).
		WithExec([]string{"pip", "install", "-q", tool}).
		WithMountedDirectory("/src", src)
}

// withProject returns a container with the source and the installed project.
func withProject(src *dagger.Directory, version, install string, more ...string) *dagger.Container {
	args := append([]string{"pip", "install", "-q"}, splitArgs(install)...)
	return python(version).
		WithMountedDirectory("/src", src).
		WithExec(append(args, more...))
}

// splitList splits a list separated by commas.
func splitList(list string) []string {
	var items []string
	for item := range strings.SplitSeq(list, ",") {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}
	return items
}

var versionOperator = regexp.MustCompile(`\s*([<>=!~]=?=?|,)\s*`)

// splitArgs splits arguments of pip install at spaces, but keeps versions like
// "pytest >= 8, < 9" together.
func splitArgs(args string) []string {
	return strings.Fields(versionOperator.ReplaceAllString(args, "$1"))
}

package main

import (
	"dagger/go/internal/dagger"
)

// Lint runs golangci-lint and returns its container. Reading the output fails
// if there are findings. A .golangci.yml in the source is used.
func (m *Go) Lint(
	// Directory with the go.mod
	src *dagger.Directory,
	// Longest run time
	// +optional
	// +default="500s"
	timeout string,
	// Tag of the golangci-lint image. It must be built with a Go that is not
	// older than the go directive in go.mod
	// renovate: datasource=docker depName=golangci/golangci-lint
	// +optional
	// +default="v2.16.0"
	lintVersion string,
	// Version of Go the linter runs with, by default the one pinned in the module
	// +optional
	goVersion string,
) *dagger.Container {
	linter := dag.Container().
		From("golangci/golangci-lint:" + lintVersion).
		File("/usr/bin/golangci-lint")

	return m.GetGoLangContainer(goVersion, "").
		WithFile("/usr/local/bin/golangci-lint", linter).
		WithMountedCache("/root/.cache/golangci-lint", dag.CacheVolume("golangci-lint")).
		WithDirectory("/src", src).
		WithWorkdir("/src").
		WithExec([]string{"golangci-lint", "run", "--timeout", timeout})
}

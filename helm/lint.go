package main

import (
	"context"
	"dagger/helm/internal/dagger"
)

// Lint updates the dependencies of a chart and runs helm lint.
func (m *Helm) Lint(
	ctx context.Context,
	src *dagger.Directory,
	// Docker config.json for dependencies in private registries
	// +optional
	registrySecret *dagger.Secret,
) (string, error) {
	return m.container(m.DependencyUpdate(ctx, src, registrySecret), nil).
		WithExec([]string{"helm", "lint", "."}).
		Stdout(ctx)
}

package main

import (
	"context"
	"dagger/helm/internal/dagger"
)

// DependencyUpdate updates the dependencies of a chart and returns the chart.
func (m *Helm) DependencyUpdate(
	ctx context.Context,
	src *dagger.Directory,
	// Docker config.json for dependencies in private registries
	// +optional
	registrySecret *dagger.Secret,
) *dagger.Directory {
	return m.container(src, registrySecret).
		WithExec([]string{"helm", "dependency", "update"}).
		Directory(workDir)
}

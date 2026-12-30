package main

import (
	"context"
	"dagger/helm/internal/dagger"
	"fmt"
)

// Package updates the dependencies of a chart and packages it as .tgz.
func (m *Helm) Package(
	ctx context.Context,
	src *dagger.Directory,
	// Docker config.json for dependencies in private registries
	// +optional
	registrySecret *dagger.Secret,
) (*dagger.File, error) {
	// An own directory: src can contain .tgz files of earlier runs.
	out := m.container(m.DependencyUpdate(ctx, src, registrySecret), nil).
		WithExec([]string{"helm", "package", ".", "--destination", "/out"}).
		Directory("/out")

	charts, err := out.Entries(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to package chart: %w", err)
	}
	if len(charts) != 1 {
		return nil, fmt.Errorf("expected one packaged chart, got %v", charts)
	}

	return out.File(charts[0]), nil
}

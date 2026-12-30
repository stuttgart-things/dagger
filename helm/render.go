package main

import (
	"context"
	"dagger/helm/internal/dagger"
)

// Render updates the dependencies of a chart and returns the rendered manifests.
func (m *Helm) Render(
	ctx context.Context,
	src *dagger.Directory,
	// +optional
	valuesFile *dagger.File,
	// +optional
	registrySecret *dagger.Secret,
) (string, error) {

	ctr := m.container(m.DependencyUpdate(ctx, src, registrySecret), nil)
	args := []string{"helm", "template", "."}

	if valuesFile != nil {
		ctr = ctr.WithMountedFile(valuesPath, valuesFile)
		args = append(args, "--values", valuesPath)
	}

	return ctr.WithExec(args).Stdout(ctx)
}

// RenderHelmfile returns the rendered manifests of all releases of a helmfile.
func (m *Helm) RenderHelmfile(
	ctx context.Context,
	src *dagger.Directory,
	// +optional
	// +default="./"
	pathHelmfile string,
	// +optional
	// +default="helmfile.yaml"
	helmfileName string,
	// Comma-separated key=value pairs for --state-values-set
	// (mirrors HelmfileOperation's stateValues surface).
	// +optional
	stateValues string,
	// +optional
	registrySecret *dagger.Secret,
) (string, error) {

	return m.container(src.Directory(pathHelmfile), registrySecret).
		WithExec(append([]string{"helmfile", "-f", helmfileName, "template"}, stateValuesArgs(stateValues)...)).
		Stdout(ctx)
}

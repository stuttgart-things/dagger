package main

import (
	"context"
	"dagger/kcl/internal/dagger"
)

// RenderClusterbookCluster renders the module clusterbook-cluster-gen.
func (m *Kcl) RenderClusterbookCluster(
	ctx context.Context,
	// Module in a registry
	// +optional
	// +default="ghcr.io/stuttgart-things/clusterbook-cluster-gen:0.1.0"
	ociSource string,
	// Parameters as key=value, separated by commas
	// +optional
	parameters string,
	// YAML or JSON file with parameters
	// +optional
	parametersFile *dagger.File,
	// yaml or json
	// +optional
	// +default="yaml"
	outputFormat string,
) (*dagger.File, error) {
	return m.run(ctx, renderInput{ociSource: ociSource, parameters: parameters, parametersFile: parametersFile}, true, outputFormat)
}

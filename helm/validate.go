package main

import (
	"context"
	"dagger/helm/internal/dagger"
)

// ValidateChart renders a chart, audits it with Polaris and returns the report as JSON.
func (m *Helm) ValidateChart(
	ctx context.Context,
	src *dagger.Directory,
	// +optional
	valuesFile *dagger.File,
	// +optional
	registrySecret *dagger.Secret,
	// +optional
	// +default="error"
	severity string,
) (*dagger.File, error) {

	// Render the Helm chart to get the manifests
	renderedManifests, err := m.Render(
		ctx,
		src,
		valuesFile,
		registrySecret,
	)
	if err != nil {
		return nil, err
	}

	// Create a container to run Polaris
	polarisContainer := m.withPolaris(m.container(nil, nil)).
		WithWorkdir("/manifests").
		WithNewFile("rendered.yaml", renderedManifests)

	// Run Polaris and capture the output. Polaris is run in
	// report-only mode: severity violations are surfaced in the
	// returned JSON file but do not fail the call. Callers parse
	// the report to enforce policy.
	polarisContainer = polarisContainer.
		WithExec([]string{
			"polaris",
			"audit",
			"--audit-path",
			"/manifests/rendered.yaml",
			"--severity",
			severity,
			"--format",
			"json",
			"--output-file",
			"/manifests/validation.json",
		})

	return polarisContainer.File("/manifests/validation.json"), nil
}

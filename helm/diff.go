package main

import (
	"context"
	"dagger/helm/internal/dagger"
)

// Diff runs `helmfile diff` against the cluster pointed to by
// kubeConfig, showing what would change for the releases declared
// in the helmfile. Read-only; does not apply changes.
//
// +cache="never"
func (m *Helm) Diff(
	ctx context.Context,
	// +optional
	src *dagger.Directory,
	// +optional
	// +default="helmfile.yaml"
	helmfileRef string,
	// Comma-separated key=value pairs for --state-values-set
	// +optional
	stateValues string,
	// +optional
	registrySecret *dagger.Secret,
	kubeConfig *dagger.Secret,
) (string, error) {

	ctr := m.container(src, registrySecret).
		WithEnvVariable("HELMFILE_INTERACTIVE", "false").
		WithMountedSecret(kubeConfigPath, kubeConfig)

	return uncached(ctr).
		WithExec(append([]string{"helmfile", "-f", helmfileRef, "diff"}, stateValuesArgs(stateValues)...)).
		Stdout(ctx)
}

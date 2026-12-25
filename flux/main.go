// Flux packages directories as OCI artifacts and pushes them with the Flux CLI.
//
// It is meant for GitOps workflows that keep Kubernetes manifests, Kustomize
// overlays or other configuration as OCI artifacts.
package main

import (
	"dagger/flux/internal/dagger"
)

// defaultFluxVersion is used when fluxVersion is empty. Keep it in step with
// the +default of New, which has to be a literal.
//
// renovate: datasource=github-releases depName=fluxcd/flux2 extractVersion=^v(?<version>.*)$
const defaultFluxVersion = "2.10.2"

// Flux builds and pushes OCI artifacts using the Flux CLI
type Flux struct {
	// +private
	FluxVersion string
}

func New(
	// Flux version, a tag of ghcr.io/fluxcd/flux-cli without the leading v
	// +optional
	// renovate: datasource=github-releases depName=fluxcd/flux2 extractVersion=^v(?<version>.*)$
	// +default="2.10.2"
	fluxVersion string,
) *Flux {
	if fluxVersion == "" {
		fluxVersion = defaultFluxVersion
	}
	return &Flux{FluxVersion: fluxVersion}
}

// container returns the official Flux CLI image. It runs as root because
// mounted secrets and directories belong to root.
func (m *Flux) container() *dagger.Container {
	return dag.Container().
		From("ghcr.io/fluxcd/flux-cli:v" + m.FluxVersion).
		WithUser("root")
}

package main

import "dagger/sops/internal/dagger"

// renovate: datasource=docker depName=ghcr.io/getsops/sops
const sopsVersion = "v3.13.3"

// container returns sops from its own release image.
func (m *Sops) container() *dagger.Container {
	return dag.Container().
		From("ghcr.io/getsops/sops:" + sopsVersion).
		WithWorkdir("/src")
}

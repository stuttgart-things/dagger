// Docker lints Dockerfiles, builds images from them and pushes them to a
// registry. It also collects Alpine packages for an offline installation.
//
// Pushing is never cached: a cached call would report a push that was never
// made.
package main

import (
	"dagger/docker/internal/dagger"
)

type Docker struct {
	// +private
	HadolintContainer *dagger.Container
}

func New(
	// Version of hadolint
	// renovate: datasource=docker depName=ghcr.io/hadolint/hadolint
	// +optional
	// +default="v2.17.0"
	hadolintVersion string,
	// Container with /bin/hadolint to use instead of the official image
	// +optional
	baseHadolintContainer *dagger.Container,
) *Docker {
	if baseHadolintContainer == nil {
		baseHadolintContainer = dag.Container().
			From("ghcr.io/hadolint/hadolint:" + hadolintVersion)
	}

	return &Docker{HadolintContainer: baseHadolintContainer}
}

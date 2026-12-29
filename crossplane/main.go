// Crossplane builds, verifies and pushes packages of Crossplane.
package main

import (
	"dagger/crossplane/internal/dagger"
)

type Crossplane struct {
	// +private
	XplaneContainer *dagger.Container
	// +private
	CliVersion string
	// +private
	CoreVersion string
}

func New(
	// Container with all tools to use instead of the default one
	// +optional
	xplaneContainer *dagger.Container,
	// Version of the crossplane CLI, from v2.3.0
	// +optional
	// renovate: datasource=github-releases depName=crossplane/cli
	// +default="v2.4.1"
	cliVersion string,
	// Version of the Crossplane core that renders compositions, from v2.3.0
	// +optional
	// renovate: datasource=docker depName=xpkg.crossplane.io/crossplane/crossplane
	// +default="v2.4.0"
	coreVersion string,
) *Crossplane {
	m := &Crossplane{XplaneContainer: xplaneContainer, CliVersion: cliVersion, CoreVersion: coreVersion}
	if xplaneContainer == nil {
		m.XplaneContainer = m.GetXplaneContainer()
	}
	return m
}

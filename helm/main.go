// Lint, render, validate, package, push and deploy Helm charts and helmfiles.
//
// The container is the official helmfile image, which ships helm, kubectl,
// sops and the helm plugins helmfile needs in matching versions.

package main

// Helm lints, renders, validates, packages and deploys charts and helmfiles
type Helm struct {
	// +private
	HelmfileVersion string
}

func New(
	// Tag of ghcr.io/helmfile/helmfile without the leading v. It also sets
	// the versions of helm and kubectl, see the version function
	// +optional
	// renovate: datasource=github-releases depName=helmfile/helmfile
	// +default="1.9.0"
	helmfileVersion string,
) *Helm {
	return &Helm{HelmfileVersion: helmfileVersion}
}

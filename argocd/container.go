package main

import (
	"dagger/argocd/internal/dagger"
	"fmt"
)

// Has kubectl, curl and git.
// renovate: datasource=docker depName=alpine/k8s
const kubectlVersion = "1.36.8"

// BaseContainer returns a container with argocd, kubectl, curl and git.
func (m *Argocd) BaseContainer(
	// Version of the argocd CLI
	// +optional
	// renovate: datasource=github-releases depName=argoproj/argo-cd
	// +default="v3.6.7"
	argocdVersion string,
	// URL of the argocd CLI, e.g. of a mirror. Replaces the version
	// +optional
	argocdDownloadURL string,
) *dagger.Container {
	if argocdDownloadURL == "" {
		argocdDownloadURL = fmt.Sprintf(
			"https://github.com/argoproj/argo-cd/releases/download/%s/argocd-linux-amd64", argocdVersion)
	}

	return dag.Container().
		From("alpine/k8s:" + kubectlVersion).
		WithExec([]string{"curl", "-fsSL", "--retry", "3", "-o", "/usr/local/bin/argocd", argocdDownloadURL}).
		WithExec([]string{"chmod", "+x", "/usr/local/bin/argocd"})
}

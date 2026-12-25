// Run kubectl against a cluster: query, apply and delete resources.

package main

// Kubernetes runs kubectl against a cluster
type Kubernetes struct {
	// +private
	KubectlVersion string
}

func New(
	// Version of kubectl, a tag of alpine/k8s. Supported are clusters that are
	// at most one minor version older or newer
	// +optional
	// renovate: datasource=docker depName=alpine/k8s
	// +default="1.36.8"
	kubectlVersion string,
) *Kubernetes {
	return &Kubernetes{KubectlVersion: kubectlVersion}
}

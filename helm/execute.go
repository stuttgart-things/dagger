package main

import (
	"context"
	"dagger/helm/internal/dagger"
	"fmt"
)

// Execute installs, upgrades or uninstalls a release.
//
// +cache="never"
func (m *Helm) Execute(
	ctx context.Context,
	// +optional
	src *dagger.Directory,
	releaseName string,
	// Chart path (not needed for uninstall operation)
	// +optional
	chartPath string,
	// +optional
	valuesFile *dagger.File,
	// install and upgrade do the same: install the release or upgrade an
	// existing one. uninstall removes it
	// +optional
	// +default="install"
	operation string,
	// +optional
	registrySecret *dagger.Secret,
	namespace string,
	// +optional
	kubeConfig *dagger.Secret,
	// Comma-separated values (e.g., "key1=val1,key2=val2")
	// +optional
	values string,
	// Helm repository URL for traditional charts (e.g., "https://helm.cilium.io")
	// Not needed for OCI charts (oci://...) or local charts
	// +optional
	repoURL string,
	// Repository name for traditional charts (e.g., "cilium")
	// +optional
	repoName string,
	// Chart version (e.g., "1.2.3")
	// +optional
	version string,
	// Wait for resources to be ready (--wait)
	// +optional
	wait bool,
	// Timeout for --wait, e.g. "5m", "300s" (--timeout)
	// +optional
	timeout string,
	// Roll back the release if the install/upgrade fails (--rollback-on-failure)
	// +optional
	atomic bool,
	// Render templates and validate against the cluster but do not
	// apply changes (--dry-run=server)
	// +optional
	dryRun bool,
) error {

	ctr := m.container(src, registrySecret)
	if kubeConfig != nil {
		ctr = ctr.WithMountedSecret(kubeConfigPath, kubeConfig)
	}

	var args []string

	switch operation {
	case "install", "upgrade":
		if chartPath == "" {
			return fmt.Errorf("chart-path is required for %s", operation)
		}
		if repoURL != "" && repoName != "" {
			ctr = ctr.WithExec([]string{"helm", "repo", "add", repoName, repoURL})
		}

		args = []string{"helm", "upgrade", "--install", releaseName, chartPath, "--namespace", namespace, "--create-namespace"}
		if version != "" {
			args = append(args, "--version", version)
		}
		if valuesFile != nil {
			// Outside of src, where it could replace the values.yaml of the chart.
			ctr = ctr.WithMountedFile(valuesPath, valuesFile)
			args = append(args, "--values", valuesPath)
		}
		for _, pair := range splitValues(values) {
			args = append(args, "--set", pair)
		}
		if wait {
			args = append(args, "--wait")
		}
		if timeout != "" {
			args = append(args, "--timeout", timeout)
		}
		if atomic {
			args = append(args, "--rollback-on-failure")
		}
		if dryRun {
			args = append(args, "--dry-run=server")
		}

	case "uninstall":
		args = []string{"helm", "uninstall", releaseName, "--namespace", namespace}
		if wait {
			args = append(args, "--wait")
		}
		if timeout != "" {
			args = append(args, "--timeout", timeout)
		}
		if dryRun {
			args = append(args, "--dry-run")
		}

	default:
		return fmt.Errorf("invalid operation %q: use install, upgrade or uninstall", operation)
	}

	_, err := uncached(ctr).WithExec(args).Sync(ctx)

	return err
}

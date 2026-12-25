package main

import (
	"context"
	"dagger/helm/internal/dagger"
)

// HelmfileOperation runs helmfile, e.g. apply, sync or destroy, against a cluster.
//
// +cache="never"
func (m *Helm) HelmfileOperation(
	ctx context.Context,
	// +optional
	src *dagger.Directory,
	// +optional
	// +default="helmfile.yaml"
	helmfileRef string,
	// +optional
	// +default="apply"
	operation string,
	// Comma-separated key=value pairs for --state-values-set
	// (e.g., "issuerName=cluster-issuer-approle,domain=demo.example.com")
	// +optional
	stateValues string,
	// +optional
	registrySecret *dagger.Secret,
	// +optional
	kubeConfig *dagger.Secret,
	// +optional
	vaultAppRoleID *dagger.Secret,
	// +optional
	vaultSecretID *dagger.Secret,
	// +optional
	vaultUrl *dagger.Secret,
	// +optional
	secretPathKubeconfig string,
	// +optional
	// +default="approle"
	vaultAuthMethod string,
) error {

	ctr := m.container(src, registrySecret).
		WithEnvVariable("VAULT_SKIP_VERIFY", "TRUE").
		WithEnvVariable("VAULT_AUTH_METHOD", vaultAuthMethod).
		WithEnvVariable("HELMFILE_INTERACTIVE", "false")

	// Vault AppRole env, set inline: going through dag.Vault() made the engine
	// load (git fetch + go build) the vault module on every run just for three
	// env vars -- same fix as ansible in #432.
	if vaultAppRoleID != nil {
		ctr = ctr.WithSecretVariable("VAULT_ROLE_ID", vaultAppRoleID)
	}
	if vaultSecretID != nil { // pragma: allowlist secret
		ctr = ctr.WithSecretVariable("VAULT_SECRET_ID", vaultSecretID)
	}
	if vaultUrl != nil {
		ctr = ctr.WithSecretVariable("VAULT_ADDR", vaultUrl)
	}

	if kubeConfig != nil {
		ctr = ctr.WithMountedSecret(kubeConfigPath, kubeConfig)
	}

	ctr = uncached(ctr)

	args := append([]string{"helmfile", "-f", helmfileRef, operation}, stateValuesArgs(stateValues)...)

	if secretPathKubeconfig != "" && kubeConfig == nil {
		// Fetch the kubeconfig from Vault into a tmpfs, so that it does not end
		// up in a layer of the Dagger cache.
		ctr = m.withVals(ctr).
			WithMountedTemp("/root/.kube").
			WithEnvVariable("KUBECONFIG_REF", "ref+vault://"+secretPathKubeconfig)
		args = append([]string{"bash", "-c", `set -euo pipefail
umask 077
vals get "${KUBECONFIG_REF}" | base64 -d > "${KUBECONFIG}"
exec "$@"`, "bash"}, args...)
	}

	_, err := ctr.WithExec(args).Sync(ctx)

	return err
}

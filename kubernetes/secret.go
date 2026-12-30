package main

import (
	"context"
	"dagger/kubernetes/internal/dagger"
)

// CreateKubeconfigSecret creates or updates a secret that holds a kubeconfig
// under the key "config".
//
// +cache="never"
func (m *Kubernetes) CreateKubeconfigSecret(
	ctx context.Context,
	// Kubernetes namespace where secret will be created
	// +optional
	// +default="crossplane-system"
	namespace string,
	// Name of the secret to create
	// +optional
	// +default="kubeconfig"
	secretName string,
	// Kubeconfig secret to create secret from
	ToBeCreatedKubeconfigSecret *dagger.Secret,
	// Kubeconfig for the cluster (required)
	// +optional
	kubeConfigCluster *dagger.Secret,
) (string, error) {

	ctr, err := m.container(kubeConfigCluster)
	if err != nil {
		return "", err
	}

	return ctr.
		WithMountedSecret("/kubeconfig.yaml", ToBeCreatedKubeconfigSecret).
		WithEnvVariable("NAMESPACE", namespace).
		WithEnvVariable("SECRET_NAME", secretName).
		WithExec([]string{"bash", "-c", `set -euo pipefail
kubectl -n "${NAMESPACE}" create secret generic "${SECRET_NAME}" \
  --from-file=config=/kubeconfig.yaml --dry-run=client -o yaml |
  kubectl apply -f -`}).
		Stdout(ctx)
}

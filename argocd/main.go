// Argocd registers clusters in Argo CD and verifies catalogs of Argo CD
// applications.
package main

import (
	"context"
	"dagger/argocd/internal/dagger"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Argocd struct{}

// addClusterScript gets the TLS flag of the login as $1, the flags of the
// registration as $2 and the flags for the labels after that.
//
// It must not answer questions of argocd login: they are about servers with an
// invalid certificate or without TLS, which would get the password.
const addClusterScript = `set -eu
tls=$1 upsert=$2
shift 2
cp /run/secrets/kubeconfig "$KUBECONFIG"
chmod 600 "$KUBECONFIG"

if [ -n "$SOURCE_CONTEXT" ] && [ "$SOURCE_CONTEXT" != "$CLUSTER_NAME" ] &&
  kubectl config get-contexts -o name | grep -qxF -- "$SOURCE_CONTEXT"; then
  kubectl config rename-context "$SOURCE_CONTEXT" "$CLUSTER_NAME"
fi

argocd login "$ARGOCD_SERVER" --username "$ARGOCD_USERNAME" --password "$ARGOCD_PASSWORD" --grpc-web $tls </dev/null
argocd cluster add "$CLUSTER_NAME" --yes $upsert
if [ $# -gt 0 ]; then
  argocd cluster set "$CLUSTER_NAME" "$@"
fi
`

// AddCluster registers a cluster in Argo CD and sets its labels. It creates a
// service account for Argo CD in the cluster.
// +cache="never"
func (m *Argocd) AddCluster(
	ctx context.Context,
	// Kubeconfig of the cluster
	kubeConfig *dagger.Secret,
	// Address of the Argo CD server without scheme, e.g. argocd.example.com:443
	argocdServer string,
	// User of Argo CD
	username string,
	// Password of the user
	password *dagger.Secret,
	// Name of the cluster in Argo CD, and of the context in the kubeconfig
	clusterName string,
	// Connect without TLS
	// +optional
	// +default=true
	plaintext bool,
	// Do not verify the certificate of the server. Has no effect with plaintext
	// +optional
	// +default=true
	insecure bool,
	// Context to rename to the name of the cluster, if it exists. Empty: keep the names
	// +optional
	// +default="default"
	sourceContext string,
	// Labels as key=value, e.g. env=dev
	// +optional
	labels []string,
	// Update a cluster that is already registered with different settings
	// +optional
	// +default=false
	upsert bool,
	// Version of the argocd CLI
	// +optional
	// renovate: datasource=github-releases depName=argoproj/argo-cd
	// +default="v3.6.7"
	argocdVersion string,
	// URL of the argocd CLI, e.g. of a mirror. Replaces the version
	// +optional
	argocdDownloadURL string,
) (string, error) {
	if clusterName == "" {
		return "", errors.New("the name of the cluster must not be empty")
	}
	if argocdServer == "" {
		return "", errors.New("the address of the Argo CD server must not be empty")
	}

	var tlsFlag, upsertFlag string
	switch {
	case plaintext:
		tlsFlag = "--plaintext"
	case insecure:
		tlsFlag = "--insecure"
	}
	if upsert {
		upsertFlag = "--upsert"
	}

	args := []string{"sh", "-c", addClusterScript, "add-cluster", tlsFlag, upsertFlag}
	for _, label := range labels {
		if key, _, ok := strings.Cut(label, "="); !ok || key == "" {
			return "", fmt.Errorf("invalid label %q: use key=value", label)
		}
		args = append(args, "--label", label)
	}

	// The copy of the kubeconfig and the session of argocd stay on the
	// temporary mount, so they do not end up in the cache.
	return m.BaseContainer(argocdVersion, argocdDownloadURL).
		WithMountedSecret("/run/secrets/kubeconfig", kubeConfig).
		WithMountedTemp("/run/argocd").
		WithEnvVariable("KUBECONFIG", "/run/argocd/kubeconfig").
		WithEnvVariable("ARGOCD_CONFIG_DIR", "/run/argocd").
		WithSecretVariable("ARGOCD_PASSWORD", password).
		WithEnvVariable("ARGOCD_USERNAME", username).
		WithEnvVariable("ARGOCD_SERVER", argocdServer).
		WithEnvVariable("CLUSTER_NAME", clusterName).
		WithEnvVariable("SOURCE_CONTEXT", sourceContext).
		WithEnvVariable("CACHE_BUSTER", time.Now().Format(time.RFC3339Nano)).
		WithExec(args).
		Stdout(ctx)
}

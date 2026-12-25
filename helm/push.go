package main

import (
	"context"
	"crypto/rand"
	"dagger/helm/internal/dagger"
	reg "dagger/helm/registry"
	"fmt"
)

// Push packages a chart and pushes it to an OCI registry.
//
// +cache="never"
func (m *Helm) Push(
	ctx context.Context,
	src *dagger.Directory,
	registry string,
	repository string,
	username string,
	password *dagger.Secret,
	// Docker config.json for dependencies in private registries
	// +optional
	registrySecret *dagger.Secret,
	// Use HTTP instead of HTTPS for the registry
	// +optional
	plainHttp bool,
) (string, error) {
	passwordPlaintext, err := password.Plaintext(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to read password secret: %w", err)
	}

	configJSON, err := reg.CreateDockerConfigJSON(username, passwordPlaintext, registry)
	if err != nil {
		return "", fmt.Errorf("failed to create Docker config.json: %w", err)
	}

	chart, err := m.Package(ctx, src, registrySecret)
	if err != nil {
		return "", err
	}

	args := []string{"helm", "push", "/tmp/chart.tgz", "oci://" + registry + "/" + repository}
	if plainHttp {
		args = append(args, "--plain-http")
	}

	// helm prints the pushed reference and digest to stderr.
	ctr := uncached(m.container(nil, dockerConfigSecret(configJSON)).WithFile("/tmp/chart.tgz", chart)).
		WithExec(args)
	result, err := ctr.CombinedOutput(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to push chart: %w", err)
	}

	return result, nil
}

// dockerConfigSecret wraps a docker config.json as a Secret, so it is mounted
// instead of passed as an op argument, which --progress plain prints (#318).
// The name is random per call: secret names can appear in traces, and a name
// derived from the content (an unsalted hash of the base64 credential) lets a
// guessed password be confirmed offline.
func dockerConfigSecret(configJSON string) *dagger.Secret {
	return dag.SetSecret("docker-config-"+rand.Text(), configJSON)
}

package main

import (
	"context"
	"crypto/rand"
	"dagger/crossplane/internal/dagger"
	reg "dagger/crossplane/registry"
	"errors"
	"fmt"
	"strings"
	"time"
)

// pushTimeout limits a push in seconds. crossplane has no limit of its own and
// waits forever for a registry that does not answer.
const pushTimeout = "180"

// Push builds a package and pushes it. It returns the reference with its
// digest.
// +cache="never"
func (m *Crossplane) Push(
	ctx context.Context,
	// Directory with the crossplane.yaml
	src *dagger.Directory,
	// Registry to log in to, e.g. ghcr.io
	registry string,
	// User for the registry
	username string,
	// Password for the registry
	password *dagger.Secret,
	// Reference of the package, e.g. ghcr.io/stuttgart-things/app:v1.0.0
	destination string,
) (string, error) {
	plaintext, err := password.Plaintext(ctx)
	if err != nil {
		return "", err
	}
	switch registry {
	case "docker.io", "index.docker.io", "registry-1.docker.io":
		registry = "https://index.docker.io/v1/"
	}
	config, err := reg.CreateDockerConfigJSON(username, plaintext, registry)
	if err != nil {
		return "", err
	}
	// The name is random: names of secrets can appear in traces (#318).
	secret := dag.SetSecret("docker-config-"+rand.Text(), config)
	return push(ctx, m.XplaneContainer.WithMountedSecret("/root/.docker/config.json", secret), src, destination)
}

// PushPreview builds a package and pushes it without a login to a registry that
// keeps it only for a while. It returns the manifest that installs it.
// +cache="never"
func (m *Crossplane) PushPreview(
	ctx context.Context,
	// Directory with the crossplane.yaml
	src *dagger.Directory,
	// Registry that allows pushes without a login
	// +optional
	// +default="ttl.sh"
	registry string,
	// Path in the registry, e.g. stuttgart-things/crossplane-configurations-pr42-abc1234
	prefix string,
	// Tag. For ttl.sh, it is how long the package is kept, at most 24h
	// +optional
	// +default="24h"
	ttl string,
) (string, error) {
	if prefix == "" {
		return "", errors.New("prefix is required")
	}
	name, err := m.XplaneContainer.
		WithDirectory("/src", src).
		WithWorkdir("/src").
		WithExec([]string{"yq", "-r", `.metadata.name // ""`, "crossplane.yaml"}).
		Stdout(ctx)
	if err != nil {
		return "", fmt.Errorf("reading the name from crossplane.yaml: %w", err)
	}
	if name = strings.TrimSpace(name); name == "" {
		return "", errors.New("crossplane.yaml has no metadata.name")
	}

	destination := fmt.Sprintf("%s/%s/%s:%s", registry, prefix, name, ttl)
	if _, err := push(ctx, m.XplaneContainer, src, destination); err != nil {
		return "", err
	}
	// The suffix keeps it apart from the released package in a cluster.
	return fmt.Sprintf(`apiVersion: pkg.crossplane.io/v1
kind: Configuration
metadata:
  name: %s-preview
spec:
  package: %s
`, name, destination), nil
}

// push builds the package outside of the directory, which could already have
// another one.
func push(ctx context.Context, ctr *dagger.Container, src *dagger.Directory, destination string) (string, error) {
	ctr = ctr.
		WithDirectory("/src", src).
		WithWorkdir("/src").
		WithExec([]string{"crossplane", "xpkg", "build", "-o", "/tmp/package.xpkg"}).
		// A cached push pushes nothing.
		WithEnvVariable("CACHE_BUSTER", time.Now().Format(time.RFC3339Nano)).
		WithExec([]string{"timeout", pushTimeout, "crossplane", "xpkg", "push", "-f", "/tmp/package.xpkg", destination},
			dagger.ContainerWithExecOpts{Expect: dagger.ReturnTypeAny})
	code, err := ctr.ExitCode(ctx)
	if err != nil {
		return "", fmt.Errorf("the package could not be built: %w", err)
	}
	if code != 0 {
		out, err := ctr.CombinedOutput(ctx)
		if err != nil {
			return "", err
		}
		if code == 124 {
			out = "no answer within " + pushTimeout + " seconds\n" + out
		}
		return "", fmt.Errorf("push of %s failed: %s", destination, strings.TrimSpace(out))
	}

	digest, err := ctr.WithExec([]string{"crane", "digest", destination}).Stdout(ctx)
	if err != nil {
		return "", fmt.Errorf("%s was pushed, but its digest could not be read: %w", destination, err)
	}
	return destination + "@" + strings.TrimSpace(digest), nil
}

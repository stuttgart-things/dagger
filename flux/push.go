package main

import (
	"context"
	"crypto/rand"
	"dagger/flux/internal/dagger"
	reg "dagger/flux/registry"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// PushArtifact builds and pushes an OCI artifact from a directory to a
// container registry. It returns the pushed reference with tag and digest,
// e.g. ghcr.io/org/repo:v1@sha256:...
// +cache="never"
func (m *Flux) PushArtifact(
	ctx context.Context,
	// Source directory containing the artifact files
	src *dagger.Directory,
	// OCI artifact address (e.g., oci://ghcr.io/org/repo:tag)
	artifact string,
	// Registry URL for authentication (e.g., ghcr.io)
	registry string,
	// Registry username
	username string,
	// Registry password
	password *dagger.Secret, // pragma: allowlist secret
	// Source URL metadata (e.g., git remote URL)
	// +optional
	// +default="local"
	source string,
	// Revision metadata (e.g., branch@sha1:commit)
	// +optional
	// +default="latest"
	revision string,
) (string, error) {
	ctr, err := m.withRegistryAuth(ctx, registry, username, password)
	if err != nil {
		return "", err
	}

	return push(ctx, ctr, src, artifact, source, revision)
}

// PushArtifacts builds and pushes one OCI artifact per subdirectory of src.
// The name of the subdirectory is appended to the base address; files next to
// the subdirectories are ignored. It returns one pushed reference per line.
// +cache="never"
func (m *Flux) PushArtifacts(
	ctx context.Context,
	// Source directory containing subdirectories, each becoming an OCI artifact
	src *dagger.Directory,
	// Base OCI artifact address without tag (e.g., oci://ghcr.io/org/repo)
	artifact string,
	// Tag to use for all artifacts
	tag string,
	// Registry URL for authentication (e.g., ghcr.io)
	registry string,
	// Registry username
	username string,
	// Registry password
	password *dagger.Secret, // pragma: allowlist secret
	// Source URL metadata (e.g., git remote URL)
	// +optional
	// +default="local"
	source string,
	// Revision metadata (e.g., branch@sha1:commit)
	// +optional
	// +default="latest"
	revision string,
) (string, error) {
	entries, err := src.Entries(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to list source directories: %w", err)
	}

	// Dagger marks directories with a trailing slash.
	var names []string
	for _, entry := range entries {
		if name, isDir := strings.CutSuffix(entry, "/"); isDir {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return "", fmt.Errorf("no subdirectories found in the source directory")
	}

	ctr, err := m.withRegistryAuth(ctx, registry, username, password)
	if err != nil {
		return "", err
	}

	var pushed []string
	for _, name := range names {
		address := fmt.Sprintf("%s/%s:%s", strings.TrimSuffix(artifact, "/"), name, tag)
		ref, err := push(ctx, ctr, src.Directory(name), address, source, revision)
		if err != nil {
			return "", fmt.Errorf("%w (already pushed: %d of %d %v)", err, len(pushed), len(names), pushed)
		}
		pushed = append(pushed, ref)
	}

	return strings.Join(pushed, "\n"), nil
}

// withRegistryAuth returns the Flux container with a docker config.json for
// the registry.
func (m *Flux) withRegistryAuth(
	ctx context.Context,
	registry string,
	username string,
	password *dagger.Secret, // pragma: allowlist secret
) (*dagger.Container, error) {
	passwordPlaintext, err := password.Plaintext(ctx) // pragma: allowlist secret
	if err != nil {
		return nil, fmt.Errorf("failed to read password secret: %w", err)
	}

	configJSON, err := reg.CreateDockerConfigJSON(username, passwordPlaintext, registry)
	if err != nil {
		return nil, fmt.Errorf("failed to create Docker config.json: %w", err)
	}

	return m.container().
		WithEnvVariable("DOCKER_CONFIG", "/docker").
		WithMountedSecret("/docker/config.json", dockerConfigSecret(configJSON)), nil
}

// push pushes one directory and returns its reference with tag and digest.
func push(
	ctx context.Context,
	ctr *dagger.Container,
	src *dagger.Directory,
	artifact string,
	source string,
	revision string,
) (string, error) {
	out, err := ctr.
		WithDirectory("/workspace", src).
		// A cached push pushes nothing, so the step has to run every time.
		WithEnvVariable("CACHE_BUSTER", time.Now().UTC().Format(time.RFC3339Nano)).
		WithExec([]string{
			"flux", "push", "artifact", artifact,
			"--path=/workspace",
			"--source=" + source,
			"--revision=" + revision,
			"--output=json",
		}).
		Stdout(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to push artifact %s: %w", artifact, err)
	}

	var result struct {
		Repository string `json:"repository"`
		Tag        string `json:"tag"`
		Digest     string `json:"digest"`
	}
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		return "", fmt.Errorf("pushed %s, but could not parse the output of flux: %w", artifact, err)
	}

	return fmt.Sprintf("%s:%s@%s", result.Repository, result.Tag, result.Digest), nil
}

// dockerConfigSecret wraps a docker config.json as a Secret, so it is mounted
// instead of passed as an op argument, which --progress plain prints (#318).
// The name is random per call: secret names can appear in traces, and a name
// derived from the content (an unsalted hash of the base64 credential) lets a
// guessed password be confirmed offline.
func dockerConfigSecret(configJSON string) *dagger.Secret {
	return dag.SetSecret("docker-config-"+rand.Text(), configJSON)
}

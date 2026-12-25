package main

import (
	"context"
	"dagger/docker/internal/dagger"
	"errors"
	"fmt"
	"strings"
)

// Push pushes the image and returns its reference with tag and digest.
// +cache="never"
func (m *ImageBuild) Push(
	ctx context.Context,
	// Repository, e.g. stuttgart-things/test
	repositoryName string,
	// Tag. The "+" of a semantic version is not allowed in tags and becomes "-"
	tag string,
	// User for the registry
	// +optional
	registryUsername *dagger.Secret,
	// Password for the registry
	// +optional
	registryPassword *dagger.Secret,
	// Registry, e.g. ghcr.io
	registryUrl string,
) (string, error) {
	ctr := m.Container

	// With only one of them the push would silently be anonymous.
	if (registryUsername == nil) != (registryPassword == nil) {
		return "", errors.New("registry-username and registry-password have to be set together")
	}
	if registryUsername != nil {
		username, err := registryUsername.Plaintext(ctx)
		if err != nil {
			return "", fmt.Errorf("read registry username: %w", err)
		}
		ctr = ctr.WithRegistryAuth(registryUrl, username, registryPassword)
	}

	return ctr.Publish(ctx, fmt.Sprintf("%s/%s:%s",
		registryUrl, repositoryName, strings.ReplaceAll(tag, "+", "-")))
}

// BuildAndPush builds an image from a Dockerfile, pushes it and returns a
// message with its reference.
// +cache="never"
func (m *Docker) BuildAndPush(
	ctx context.Context,
	// Build context
	source *dagger.Directory,
	// Repository, e.g. stuttgart-things/test
	repositoryName string,
	// Tag. The "+" of a semantic version is not allowed in tags and becomes "-"
	tag string,
	// User for the registry
	// +optional
	registryUsername *dagger.Secret,
	// Password for the registry
	// +optional
	registryPassword *dagger.Secret,
	// Registry, e.g. ghcr.io
	registryUrl string,
	// Path of the Dockerfile in the source
	// +optional
	// +default="Dockerfile"
	dockerfile string,
	// Directories whose content is added to the root of the build context
	// +optional
	withDirectories []*dagger.Directory,
	// Build arguments as NAME=VALUE. Not for secrets: they stay in the image history
	// +optional
	buildArgs []string,
) (string, error) {
	image, err := m.Build(source, dockerfile, withDirectories, buildArgs)
	if err != nil {
		return "", err
	}

	ref, err := image.Push(ctx, repositoryName, tag, registryUsername, registryPassword, registryUrl)
	if err != nil {
		return "", fmt.Errorf("push failed: %w", err)
	}

	return "Successfully built and pushed " + ref, nil
}

package main

import (
	"context"
	"dagger/go/internal/dagger"
	"fmt"
	"strings"
)

// KoBuild builds an image with ko, pushes it and returns its reference with
// the digest.
// +cache="never"
func (m *Go) KoBuild(
	ctx context.Context,
	// Directory with the go.mod
	src *dagger.Directory,
	// Environment variable for the token. ko reads GITHUB_TOKEN for ghcr.io
	// +optional
	// +default="GITHUB_TOKEN"
	tokenName string,
	// Token for the registry
	// +optional
	token *dagger.Secret,
	// Repository to push to, e.g. ghcr.io/stuttgart-things/app. ko appends the package name
	// +optional
	// +default="ko.local"
	repo string,
	// Package to build
	// +optional
	// +default="."
	buildArg string,
	// Tag of the ko image
	// renovate: datasource=docker depName=ghcr.io/ko-build/ko
	// +optional
	// +default="v0.19.2"
	koVersion string,
	// "true" to push, "false" to only build
	// +optional
	// +default="true"
	push string,
) (string, error) {
	ctr := m.GetKoContainer(koVersion).
		WithDirectory("/src", src).
		WithWorkdir("/src").
		WithEnvVariable("GIT_COMMIT", "dev")

	args := []string{"ko", "build", "--push=" + push}
	switch push {
	case "true":
		ctr = uncached(ctr.WithEnvVariable("KO_DOCKER_REPO", repo))
		if token != nil {
			ctr = ctr.WithSecretVariable(tokenName, token)
		}
	case "false":
		args = append(args, "--oci-layout-path=/oci-layout")
	default:
		return "", fmt.Errorf(`push must be "true" or "false", not %q`, push)
	}

	output, err := ctr.WithExec(append(args, buildArg)).Stdout(ctx)
	if err != nil {
		return "", fmt.Errorf("error running ko build: %w", err)
	}
	return strings.TrimSpace(output), nil
}

package main

import (
	"context"
	"dagger/crane/internal/dagger"
	"strings"
)

// Copy copies an image to another registry or tag and returns the target with
// its digest.
//
// By default it only copies the image for linux/amd64, also from an image for
// several platforms. Use the platform all for the whole image.
// +cache="never"
func (m *Crane) Copy(
	ctx context.Context,
	// Image to copy, e.g. nginx:1.29
	source string,
	// Reference of the copy, e.g. ghcr.io/stuttgart-things/nginx:1.29
	target string,
	// Registry of the source. Default: that of the reference
	// +optional
	sourceRegistry string,
	// User for the registry of the source
	// +optional
	sourceUsername string,
	// Password for the registry of the source
	// +optional
	sourcePassword *dagger.Secret,
	// Registry of the target. Default: that of the reference
	// +optional
	targetRegistry string,
	// User for the registry of the target
	// +optional
	targetUsername string,
	// Password for the registry of the target
	// +optional
	targetPassword *dagger.Secret,
	// Allow registries without TLS or with an invalid certificate
	// +optional
	// +default=false
	insecure bool,
	// Platform to copy, or all
	// +optional
	// +default="linux/amd64"
	platform string,
	// Docker config.json with logins. The other logins are added to it
	// +optional
	dockerConfigSecret *dagger.Secret,
) (string, error) {
	sourceLogin, err := newLogin(sourceRegistry, source, sourceUsername, sourcePassword)
	if err != nil {
		return "", err
	}
	targetLogin, err := newLogin(targetRegistry, target, targetUsername, targetPassword)
	if err != nil {
		return "", err
	}
	ctr, err := m.container(ctx, dockerConfigSecret, sourceLogin, targetLogin)
	if err != nil {
		return "", err
	}

	if _, err := crane(ctx, ctr, insecure, "copy", "--platform", platform, source, target); err != nil {
		return "", err
	}
	if strings.Contains(target, "@") {
		return target, nil
	}
	digest, err := crane(ctx, ctr, insecure, "digest", target)
	if err != nil {
		return "", err
	}
	return target + "@" + digest, nil
}

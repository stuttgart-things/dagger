package main

import (
	"context"
	"dagger/trivy/internal/dagger"
	"fmt"
	"regexp"
)

// digestRef matches a reference pinned to a digest, with or without a tag in
// front of it.
var digestRef = regexp.MustCompile(`@sha256:[0-9a-f]{64}$`)

// sbomFiles maps each supported format to the name of the file it is written
// to, so an exported document says what it is.
var sbomFiles = map[string]string{
	"cyclonedx": "sbom.cdx.json",
	"spdx-json": "sbom.spdx.json",
}

// Sbom writes a bill of materials for one platform of an image in a registry.
//
// The image needs a digest, because a tag can point at another image tomorrow.
// The digest function of the crane module resolves one. For the other platforms
// of an image, call it again.
// +cache="session"
func (m *Trivy) Sbom(
	ctx context.Context,
	// Image with its digest, e.g. ghcr.io/stuttgart-things/app@sha256:...
	imageRef string,
	// User for the registry
	// +optional
	registryUser *dagger.Secret,
	// Password for the registry
	// +optional
	registryPassword *dagger.Secret,
	// Platform of the image
	// +optional
	// +default="linux/amd64"
	platform string,
	// cyclonedx or spdx-json
	// +optional
	// +default="cyclonedx"
	format string,
	// Version of trivy
	// +optional
	// renovate: datasource=docker depName=ghcr.io/aquasecurity/trivy
	// +default="0.77.0"
	trivyVersion string,
) (*dagger.File, error) {
	if !digestRef.MatchString(imageRef) {
		return nil, fmt.Errorf(
			"%s is not pinned to a digest: an SBOM has to describe one image, "+
				"so pass repo@sha256:... (resolve a tag with the crane module's Digest)",
			imageRef)
	}

	if platform == "" {
		return nil, fmt.Errorf(
			"platform must not be empty: an SBOM describes one platform of %s, not its index",
			imageRef)
	}

	fileName, ok := sbomFiles[format]
	if !ok {
		return nil, fmt.Errorf("unsupported SBOM format %q: use cyclonedx or spdx-json", format)
	}

	ctr, err := container(ctx, trivyVersion, registryUser, registryPassword)
	if err != nil {
		return nil, err
	}
	return trivy(ctx, ctr, "/tmp/"+fileName,
		"image", "--image-src", "remote", "--platform", platform, "--format", format, "--", imageRef)
}

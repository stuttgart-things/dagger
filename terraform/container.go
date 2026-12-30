package main

import (
	"time"

	"dagger/terraform/internal/dagger"
)

// defaultTerraformVersion is kept in step with the +default of New's
// terraformVersion (main.go); Renovate bumps both.
//
// renovate: datasource=github-releases depName=hashicorp/terraform extractVersion=^v(?<version>.*)$
const defaultTerraformVersion = "1.17.3"

// renovate: datasource=docker depName=alpine
const alpineVersion = "3.25.1"

// container returns a container with Terraform, and with the tools that the
// module and local-exec provisioners use.
func (m *Terraform) container() *dagger.Container {
	baseImage := m.BaseImage
	if baseImage == "" {
		baseImage = "alpine:" + alpineVersion
	}
	terraformVersion := m.TerraformVersion
	if terraformVersion == "" {
		terraformVersion = defaultTerraformVersion
	}

	platform := dagger.Platform("linux/amd64")
	terraform := dag.Container(dagger.ContainerOpts{Platform: platform}).
		From("hashicorp/terraform:" + terraformVersion).
		File("/bin/terraform")

	return dag.Container(dagger.ContainerOpts{Platform: platform}).
		From(baseImage).
		WithExec([]string{"apk", "add", "--no-cache", "ca-certificates-bundle", "curl", "git", "jq", "unzip"}).
		WithFile("/usr/bin/terraform", terraform).
		WithEntrypoint([]string{"terraform"})
}

// uncached makes every following exec run again. A cache setting of the
// function is not enough: an identical exec would still come from the layer
// cache.
func uncached(ctr *dagger.Container) *dagger.Container {
	return ctr.WithEnvVariable("CACHE_BUSTER", time.Now().UTC().Format(time.RFC3339Nano))
}

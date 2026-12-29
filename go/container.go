package main

import (
	"dagger/go/internal/dagger"
	"time"
)

// GetGoLangContainer returns the golang image with caches for modules and
// builds.
func (m *Go) GetGoLangContainer(
	// Version of Go, by default the one pinned in the module
	// +optional
	goVersion string,
	// Variant of the image: alpine, trixie, ... or empty for the default one
	// +optional
	// +default="alpine"
	variant string,
) *dagger.Container {
	image := "golang:" + or(goVersion, defaultGoVersion)
	if variant != "" {
		image += "-" + variant
	}
	return withGoCache(dag.Container().From(image))
}

// GetKoContainer returns the ko image with caches for modules and builds.
func (m *Go) GetKoContainer(
	// Tag of the image
	// renovate: datasource=docker depName=ghcr.io/ko-build/ko
	// +optional
	// +default="v0.19.2"
	koVersion string,
) *dagger.Container {
	return withGoCache(dag.Container().From("ghcr.io/ko-build/ko:" + koVersion))
}

// GetReleaserContainer returns the goreleaser image with caches for modules
// and builds.
func (m *Go) GetReleaserContainer(
	// Tag of the image
	// renovate: datasource=docker depName=goreleaser/goreleaser
	// +optional
	// +default="v2.20.7"
	releaserVersion string,
) *dagger.Container {
	return withGoCache(dag.Container().From("goreleaser/goreleaser:" + releaserVersion))
}

// withGoCache mounts the caches of Go. They are safe to share between
// versions: Go keys its build cache by version and verifies modules.
func withGoCache(ctr *dagger.Container) *dagger.Container {
	return ctr.
		WithEnvVariable("GOMODCACHE", "/go/pkg/mod").
		WithEnvVariable("GOCACHE", "/root/.cache/go-build").
		WithMountedCache("/go/pkg/mod", dag.CacheVolume("go-mod-cache")).
		WithMountedCache("/root/.cache/go-build", dag.CacheVolume("go-build-cache"))
}

// uncached makes every following exec run again. Never caching the function is
// not enough: an identical exec would still come from the layer cache.
func uncached(ctr *dagger.Container) *dagger.Container {
	return ctr.WithEnvVariable("CACHE_BUSTER", time.Now().UTC().Format(time.RFC3339Nano))
}

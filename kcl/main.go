// Kcl renders and validates KCL configurations, converts CRDs to KCL schemas
// and pushes modules and kustomize bases to OCI registries.
package main

import (
	"context"
	"dagger/kcl/internal/dagger"
	"time"
)

type Kcl struct {
	// +private
	KclVersionTag string
	// +private
	DependencyRepo string
}

func New(
	// Version of KCL, a tag of kcllang/kcl. v0.13 renames the schemas of
	// convert-crd, and since v0.13.1 a module can no longer use private values
	// (_name) of another one
	// +optional
	// renovate: datasource=docker depName=kcllang/kcl
	// +default="v0.12.10"
	kclVersion string,
	// Repository on ghcr.io for the packages of kcl-lang, e.g. k8s. The default
	// is a mirror, because ghcr.io throttles the original one at times
	// +optional
	// +default="stuttgart-things/kcl-mirror"
	dependencyRepo string,
) *Kcl {
	return &Kcl{KclVersionTag: kclVersion, DependencyRepo: dependencyRepo}
}

// renovate: datasource=docker depName=mikefarah/yq
const yqVersion = "4.55.1"

// container returns a container with kcl, git and yq.
//
// KPM_REPO replaces "kcl-lang" for every dependency kcl resolves from the
// default registry: short-form entries in kcl.mod (k8s = "1.36"), kcl.mod.lock
// entries that name repo = "kcl-lang/k8s", and -- the reason this is global
// rather than a kcl.mod rewrite -- the short-form dependencies inside packages
// we pull. A package or tag missing from the mirror therefore fails the
// render: add it to mirror/kcl-lang.yaml in stuttgart-things/kcl (see
// stuttgart-things/kcl#323).
func (m *Kcl) container() *dagger.Container {
	return dag.Container().
		From("kcllang/kcl:"+m.KclVersionTag).
		WithFile("/usr/local/bin/yq", dag.Container().From("mikefarah/yq:"+yqVersion).File("/usr/bin/yq")).
		WithEnvVariable("KPM_REPO", m.DependencyRepo)
}

// KclVersion returns the version of KCL.
func (m *Kcl) KclVersion(ctx context.Context) (string, error) {
	return m.container().
		WithExec([]string{"kcl", "version"}).
		Stdout(ctx)
}

// uncached makes every following step run again on each call.
func uncached(ctr *dagger.Container) *dagger.Container {
	return ctr.WithEnvVariable("CACHE_BUSTER", time.Now().Format(time.RFC3339Nano))
}

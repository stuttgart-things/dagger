package main

import (
	"dagger/crossplane/internal/dagger"
)

const (
	// Not alpine, because kcl2xrd needs glibc.
	// renovate: datasource=docker depName=debian
	debianVersion = "13.8-slim"
	// renovate: datasource=docker depName=mikefarah/yq
	yqVersion = "4.53.3"
	// renovate: datasource=docker depName=gcr.io/go-containerregistry/crane
	craneVersion = "v0.22.1"
	// The converter for schemas comes from the same release.
	// renovate: datasource=docker depName=ghcr.io/yannh/kubeconform
	kubeconformVersion = "v0.8.0"
	// renovate: datasource=github-releases depName=ggkhrmv/kcl2xrd
	kcl2xrdVersion = "v0.8.0"
)

// installScript downloads the tools that are not in an image, and runs each of
// them once. curl fails for HTTP errors, and running them finds a download that
// is something else, e.g. an error page. The checksum of the CLI is
// not used: that of v2.4.1, which --cli-version can select, does not match its
// file, not even in the official archive (#295).
const installScript = `set -eu
get() { curl -fsSL --retry 5 --retry-delay 2 --retry-all-errors "$1" -o "$2"; chmod 755 "$2"; }

get "https://cli.crossplane.io/stable/$CLI_VERSION/bin/linux_amd64/crossplane" /usr/bin/crossplane
crossplane version --client
get "https://github.com/ggkhrmv/kcl2xrd/releases/download/$KCL2XRD_VERSION/kcl2xrd-linux-amd64" /usr/bin/kcl2xrd
kcl2xrd --help >/dev/null
get "https://raw.githubusercontent.com/yannh/kubeconform/$KUBECONFORM_VERSION/scripts/openapi2jsonschema.py" /usr/bin/openapi2jsonschema
python3 -m py_compile /usr/bin/openapi2jsonschema
`

// GetXplaneContainer returns the default container with crossplane,
// crossplane-core, crane, kcl2xrd, kubeconform, openapi2jsonschema and yq.
//
// The CLI and the core are separate programs since v2.3.0. The CLI needs the
// core for render, and would start it as a container with the tag stable. That
// does not work in Dagger (#300), and the tag moves (#295, #331).
func (m *Crossplane) GetXplaneContainer() *dagger.Container {
	platform := dagger.ContainerOpts{Platform: "linux/amd64"}
	file := func(image, path string) *dagger.File {
		return dag.Container(platform).From(image).File(path)
	}
	return dag.Container(platform).
		From("debian:"+debianVersion).
		WithExec([]string{"sh", "-c", "apt-get update -q && " +
			"apt-get install -qy --no-install-recommends ca-certificates curl python3 python3-yaml && " +
			"rm -rf /var/lib/apt/lists/*"}).
		WithFile("/usr/bin/yq", file("mikefarah/yq:"+yqVersion, "/usr/bin/yq")).
		WithFile("/usr/bin/crane", file("gcr.io/go-containerregistry/crane:"+craneVersion, "/ko-app/crane")).
		WithFile("/usr/bin/kubeconform", file("ghcr.io/yannh/kubeconform:"+kubeconformVersion, "/kubeconform")).
		WithFile("/usr/bin/crossplane-core", file("xpkg.crossplane.io/crossplane/crossplane:"+m.CoreVersion, "/bin/crossplane")).
		// Fails for a core before v2.3.0, which cannot do this.
		WithExec([]string{"crossplane-core", "internal", "render", "--help"}).
		WithEnvVariable("CLI_VERSION", m.CliVersion).
		WithEnvVariable("KCL2XRD_VERSION", kcl2xrdVersion).
		WithEnvVariable("KUBECONFORM_VERSION", kubeconformVersion).
		WithExec([]string{"sh", "-c", installScript})
}

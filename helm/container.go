package main

import (
	"dagger/helm/internal/dagger"
	"fmt"
	"time"
)

// renovate: datasource=github-releases depName=FairwindsOps/polaris
const polarisVersion = "10.2.9"

// renovate: datasource=github-releases depName=yannh/kubeconform
const kubeconformVersion = "0.8.0"

// renovate: datasource=github-releases depName=open-policy-agent/conftest
const conftestVersion = "0.71.1"

// renovate: datasource=github-releases depName=helmfile/vals
const valsVersion = "0.54.0"

const (
	// workDir must not be /helm: that is the home directory of the image and
	// holds the helm plugins.
	workDir          = "/src"
	valuesPath       = "/tmp/values.yaml"
	kubeConfigPath   = "/root/.kube/config"
	dockerConfigPath = "/root/.docker/config.json"
)

// container returns the helmfile image with src, if given, as working directory.
// registrySecret is an optional docker config.json.
func (m *Helm) container(src *dagger.Directory, registrySecret *dagger.Secret) *dagger.Container {
	ctr := dag.Container(dagger.ContainerOpts{Platform: "linux/amd64"}).
		From("ghcr.io/helmfile/helmfile:v"+m.HelmfileVersion).
		WithEnvVariable("KUBECONFIG", kubeConfigPath).
		WithEnvVariable("DOCKER_CONFIG", "/root/.docker").
		WithWorkdir(workDir)

	if src != nil {
		ctr = ctr.WithDirectory(workDir, src)
	}
	if registrySecret != nil { // pragma: allowlist secret
		ctr = ctr.WithMountedSecret(dockerConfigPath, registrySecret)
	}

	return ctr
}

// uncached makes every following step of ctr run again. Use it in front of
// steps that read or change a cluster or registry: +cache="never" only covers
// the function, not the layers of its containers.
func uncached(ctr *dagger.Container) *dagger.Container {
	return ctr.WithEnvVariable("CACHE_BUSTER", time.Now().Format(time.RFC3339Nano))
}

// releaseBinary downloads a release archive from GitHub and returns name out of it.
func (m *Helm) releaseBinary(name, url string) *dagger.File {
	return m.container(nil, nil).
		WithMountedFile("/tmp/release.tar.gz", dag.HTTP(url)).
		WithExec([]string{"tar", "-xzf", "/tmp/release.tar.gz", "-C", "/usr/local/bin", name}).
		File("/usr/local/bin/" + name)
}

func (m *Helm) withPolaris(ctr *dagger.Container) *dagger.Container {
	return ctr.WithFile("/usr/local/bin/polaris", m.releaseBinary("polaris", fmt.Sprintf(
		"https://github.com/FairwindsOps/polaris/releases/download/v%s/polaris_%s_linux_amd64.tar.gz",
		polarisVersion, polarisVersion)))
}

func (m *Helm) withKubeconform(ctr *dagger.Container) *dagger.Container {
	return ctr.WithFile("/usr/local/bin/kubeconform", m.releaseBinary("kubeconform", fmt.Sprintf(
		"https://github.com/yannh/kubeconform/releases/download/v%s/kubeconform-linux-amd64.tar.gz", kubeconformVersion)))
}

func (m *Helm) withConftest(ctr *dagger.Container) *dagger.Container {
	return ctr.WithFile("/usr/local/bin/conftest", m.releaseBinary("conftest", fmt.Sprintf(
		"https://github.com/open-policy-agent/conftest/releases/download/v%s/conftest_%s_Linux_x86_64.tar.gz",
		conftestVersion, conftestVersion)))
}

func (m *Helm) withVals(ctr *dagger.Container) *dagger.Container {
	return ctr.WithFile("/usr/local/bin/vals", m.releaseBinary("vals", fmt.Sprintf(
		"https://github.com/helmfile/vals/releases/download/v%s/vals_%s_linux_amd64.tar.gz", valsVersion, valsVersion)))
}

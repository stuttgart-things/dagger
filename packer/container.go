package main

import (
	"dagger/packer/internal/dagger"
	"strings"
)

const (
	// renovate: datasource=docker depName=debian
	debianVersion = "13.8-slim"
	// renovate: datasource=docker depName=mikefarah/yq
	yqVersion = "4.55.1"
	// renovate: datasource=docker depName=ghcr.io/getsops/sops
	sopsVersion = "v3.13.3"
	// renovate: datasource=docker depName=vmware/govc
	govcVersion = "v0.56.2"
	// renovate: datasource=pypi depName=ansible
	ansibleVersion = "15.1.0"
	// Vault lookups of Ansible need hvac.
	// renovate: datasource=pypi depName=hvac
	hvacVersion = "2.4.0"
	// The filter password_hash of Ansible needs passlib.
	// renovate: datasource=pypi depName=passlib
	passlibVersion = "1.9.6"
)

// container returns a container with packer and what builds need: Ansible with
// sshpass for provisioners, git for its roles, genisoimage for cd_files, and yq
// and sops for the variables.
func (m *Packer) container(packerVersion, arch string) *dagger.Container {
	platform := dagger.ContainerOpts{Platform: dagger.Platform(strings.ReplaceAll(arch, "_", "/"))}
	file := func(image, path string) *dagger.File {
		return dag.Container(platform).From(image).File(path)
	}
	return dag.Container(platform).
		From("debian:"+debianVersion).
		WithExec([]string{"sh", "-c", "apt-get update -q && " +
			"apt-get install -qy --no-install-recommends ca-certificates genisoimage git openssh-client " +
			"python3-venv sshpass unzip && rm -rf /var/lib/apt/lists/*"}).
		WithExec([]string{"python3", "-m", "venv", "/opt/ansible"}).
		WithEnvVariable("PATH", "/opt/ansible/bin:$PATH", dagger.ContainerWithEnvVariableOpts{Expand: true}).
		WithExec([]string{"pip", "install", "-q", "--no-cache-dir", "--disable-pip-version-check",
			"ansible==" + ansibleVersion, "hvac==" + hvacVersion, "passlib==" + passlibVersion}).
		WithFile("/usr/bin/yq", file("mikefarah/yq:"+yqVersion, "/usr/bin/yq")).
		WithFile("/usr/bin/sops", file("ghcr.io/getsops/sops:"+sopsVersion, "/usr/local/bin/sops")).
		WithFile("/usr/bin/packer", file("hashicorp/packer:"+packerVersion, "/bin/packer"))
}

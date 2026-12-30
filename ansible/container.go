package main

import (
	"dagger/ansible/internal/dagger"
	"time"
)

// defaultAnsibleVersion is the single pin for the Ansible release installed into
// the module container. Every function picks it up.
//
// renovate: datasource=pypi depName=ansible
const defaultAnsibleVersion = "15.1.0"

// renovate: datasource=docker depName=python
const pythonVersion = "3.14.11-slim-trixie"

// Libraries that lookups, filters and modules import on the controller.
const (
	// renovate: datasource=pypi depName=hvac
	hvacVersion = "2.4.0"
	// renovate: datasource=pypi depName=passlib
	passlibVersion = "1.10.0"
	// renovate: datasource=pypi depName=jmespath
	jmespathVersion = "1.1.0"
	// The kubernetes.core collection ships with ansible, but every module of it
	// fails without this library. Needed by playbooks like
	// sthings.container.kind_secrets.
	//
	// renovate: datasource=pypi depName=kubernetes
	kubernetesVersion = "37.0.3"
)

// renovate: datasource=github-releases depName=cli/cli extractVersion=^v(?<version>.*)$
const ghVersion = "2.108.0"

const ansibleConfig = `[defaults]
allow_world_readable_tmpfiles = true
host_key_checking = false
pipelining = true
timeout = 30
gathering = smart
fact_caching = memory

[ssh_connection]
pipelining = true
ssh_args = -o ControlMaster=auto -o ControlPersist=60s -o UserKnownHostsFile=/dev/null -o StrictHostKeyChecking=no

[privilege_escalation]
become = true
become_method = sudo
become_user = root
become_ask_pass = false
`

// container returns a container with Ansible and the tools playbooks usually
// need on the controller. An empty version means defaultAnsibleVersion.
func (m *Ansible) container(version string) *dagger.Container {
	if version == "" {
		version = defaultAnsibleVersion
	}

	return dag.Container().
		From("python:"+pythonVersion).
		WithExec([]string{"sh", "-c", "apt-get update && apt-get install -y --no-install-recommends \"$@\" && rm -rf /var/lib/apt/lists/*", "sh",
			"acl", "bzip2", "ca-certificates", "curl", "genisoimage", "git",
			"iproute2", "iputils-ping", "openssh-client", "procps", "sshpass",
			"sudo", "unzip", "wget", "xz-utils",
		}).
		WithExec([]string{
			"pip", "install", "--no-cache-dir", "--root-user-action=ignore",
			"ansible==" + version,
			"hvac==" + hvacVersion,
			"passlib==" + passlibVersion,
			"jmespath==" + jmespathVersion,
			"kubernetes==" + kubernetesVersion,
		}).
		WithNewFile("/etc/ansible/ansible.cfg", ansibleConfig).
		// Avoids chown errors on temporary files.
		WithEnvVariable("ANSIBLE_ALLOW_WORLD_READABLE_TMPFILES", "true")
}

// uncached makes every following exec run again. Never caching the function is
// not enough: an identical exec would still come from the layer cache.
func uncached(ctr *dagger.Container) *dagger.Container {
	return ctr.WithEnvVariable("CACHE_BUSTER", time.Now().UTC().Format(time.RFC3339Nano))
}

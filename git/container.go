package main

import (
	"time"

	"dagger/git/internal/dagger"
)

// gitImageVersion is the tag of the alpine/git image. It has to be explicit:
// Dagger 1.0 does not resolve an image without a tag to "latest".
//
// renovate: datasource=docker depName=alpine/git
const gitImageVersion = "2.56.1"

// renovate: datasource=github-releases depName=cli/cli extractVersion=^v(?<version>.*)$
const ghVersion = "2.108.0"

const workDir = "/src"

// container returns a container with git and gh, logged in with token. Git uses
// gh for authentication, so the token never ends up in a repository's config.
func (m *Git) container(token *dagger.Secret) *dagger.Container {
	name := "gh_" + ghVersion + "_linux_amd64"
	release := dag.HTTP("https://github.com/cli/cli/releases/download/v" + ghVersion + "/" + name + ".tar.gz")

	return dag.Container(dagger.ContainerOpts{Platform: "linux/amd64"}).
		From("alpine/git:"+gitImageVersion).
		WithMountedFile("/tmp/gh.tar.gz", release).
		WithExec([]string{"tar", "-xzf", "/tmp/gh.tar.gz", "-C", "/usr/local/bin", "--strip-components=2", name + "/bin/gh"}).
		WithoutMount("/tmp/gh.tar.gz").
		WithExec([]string{"git", "config", "--global", "credential.https://github.com.helper", "!gh auth git-credential"}).
		WithSecretVariable("GH_TOKEN", token).
		// Everything after this line runs on every call.
		WithEnvVariable("CACHE_BUSTER", time.Now().UTC().Format(time.RFC3339Nano))
}

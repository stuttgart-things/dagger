package main

import (
	"dagger/release/internal/dagger"
	"time"
)

// renovate: datasource=docker depName=node
const nodeVersion = "26.15.1-alpine3.25"

// renovate: datasource=npm depName=@semantic-release/changelog
const changelogVersion = "8.0.0"

// renovate: datasource=npm depName=@semantic-release/git
const gitVersion = "12.0.0"

// renovate: datasource=npm depName=@semantic-release/exec
const execVersion = "8.0.1"

// renovate: datasource=npm depName=conventional-changelog-conventionalcommits
const conventionalCommitsVersion = "10.4.3"

// container returns semantic-release with the plugins that do not ship with it
// and the tools that commands of the exec plugin usually need.
func (m *Release) container() *dagger.Container {
	return dag.Container().
		From("node:" + nodeVersion).
		WithExec([]string{
			"apk", "add", "--no-cache",
			"bash", "curl", "git", "jq", "make", "openssh-client", "yq-go",
		}).
		WithExec([]string{
			"npm", "install", "--global", "--no-audit", "--no-fund",
			"semantic-release@" + m.SemanticReleaseVersion,
			"@semantic-release/changelog@" + changelogVersion,
			"@semantic-release/git@" + gitVersion,
			"@semantic-release/exec@" + execVersion,
			"conventional-changelog-conventionalcommits@" + conventionalCommitsVersion,
		})
}

// uncached makes every following exec run again. Never caching the function is
// not enough: an identical exec would still come from the layer cache.
func uncached(ctr *dagger.Container) *dagger.Container {
	return ctr.WithEnvVariable("CACHE_BUSTER", time.Now().UTC().Format(time.RFC3339Nano))
}

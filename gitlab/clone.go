package main

import (
	"strings"
	"time"

	"dagger/gitlab/internal/dagger"
)

// gitImageVersion is the alpine/git tag used to clone. It must stay explicit:
// for an image without a tag Dagger 1.0 looks up the latest release instead of
// using "latest", and fails here because "2.56.1" and "v2.56.1" are equivalent.
//
// renovate: datasource=docker depName=alpine/git
const gitImageVersion = "2.56.1"

// CloneWithToken clones a git repo using a container and returns the Directory
// +cache="never"
func (g *Gitlab) CloneWithToken(
	// HTTPS URL of the repository
	repoURL string,
	// GitLab token (scope read_repository)
	token *dagger.Secret,
	// Branch or tag to check out
	branch string,
) *dagger.Directory {
	// The token stays a Secret: it is only expanded inside the shell, so it is
	// neither an op argument (printed by --progress plain) nor left in the
	// cloned repo's .git/config (#318).
	repoPath := strings.TrimPrefix(repoURL, "https://")

	container := dag.Container().From("alpine/git:"+gitImageVersion).
		WithSecretVariable("GITLAB_TOKEN", token).
		WithEnvVariable("REPO_PATH", repoPath).
		WithEnvVariable("BRANCH", branch).
		// The branch can move between runs, so never reuse a cached clone.
		WithEnvVariable("CACHE_BUSTER", time.Now().UTC().Format(time.RFC3339Nano)).
		WithExec([]string{"sh", "-c",
			`git clone --branch "$BRANCH" "https://oauth2:${GITLAB_TOKEN}@${REPO_PATH}" /repo && ` +
				`git -C /repo remote set-url origin "https://${REPO_PATH}"`,
		})

	// Return the directory where the repo is cloned
	return container.Directory("/repo")
}

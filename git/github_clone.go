package main

import (
	"dagger/git/internal/dagger"
)

// CloneGithub clones a GitHub repository and checks out the specified branch
// or tag. Returns the repository with its full history.
// +cache="never"
func (m *Git) CloneGithub(
	// Repository in format "owner/repo"
	repository string,
	// Branch or tag to check out
	// +optional
	// +default="main"
	ref string,
	// GitHub token for authentication
	token *dagger.Secret) *dagger.Directory {

	if ref == "" {
		ref = "main"
	}

	return m.container(token).
		WithExec([]string{"gh", "repo", "clone", repository, workDir, "--", "--branch", ref}).
		Directory(workDir)
}

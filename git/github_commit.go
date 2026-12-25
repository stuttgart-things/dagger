package main

import (
	"context"
	"dagger/git/internal/dagger"
	"fmt"
	"strings"
)

// AddFileToGithubBranch adds a single file to a specific path in a remote branch.
// This is useful when you need to add or update individual files at precise locations
// within the repository structure.
// Returns the commit SHA of the created commit.
// +cache="never"
func (m *Git) AddFileToGithubBranch(
	ctx context.Context,
	// Repository in format "owner/repo"
	repository string,
	// Branch name to add files to
	branch string,
	// Commit message
	commitMessage string,
	// GitHub token for authentication
	token *dagger.Secret,
	// Source file to copy
	sourceFile *dagger.File,
	// Destination path within the repository (e.g., "docs/README.md" or "config.yaml")
	destinationPath string,
	// Git author name
	// +optional
	// +default="Dagger Bot"
	authorName string,
	// Git author email
	// +optional
	// +default="bot@dagger.io"
	authorEmail string) (string, error) {

	ctr := m.checkout(repository, branch, token)
	ctr = ctr.WithFile(workDir+"/"+destinationPath, sourceFile)

	return commitAndPush(ctx, ctr, branch, commitMessage, authorName, authorEmail)
}

// AddFolderToGithubBranch adds a folder to a specific path in a remote branch.
// This allows you to place a directory and its contents at a specific location within
// the repository structure. Returns the commit SHA of the created commit.
// +cache="never"
func (m *Git) AddFolderToGithubBranch(
	ctx context.Context,
	// Repository in format "owner/repo"
	repository string,
	// Branch name to add files to
	branch string,
	// Commit message
	commitMessage string,
	// GitHub token for authentication
	token *dagger.Secret,
	// Source directory containing files to copy
	sourceDir *dagger.Directory,
	// Destination path within the repository (e.g., "docs/" or "src/config/")
	destinationPath string,
	// Git author name
	// +optional
	// +default="Dagger Bot"
	authorName string,
	// Git author email
	// +optional
	// +default="bot@dagger.io"
	authorEmail string) (string, error) {

	ctr := m.checkout(repository, branch, token)
	ctr = ctr.WithDirectory(workDir+"/"+destinationPath, sourceDir, dagger.ContainerWithDirectoryOpts{
		Exclude: []string{".git"},
	})

	return commitAndPush(ctx, ctr, branch, commitMessage, authorName, authorEmail)
}

// AddFilesToGithubBranch adds multiple files or directories to specific paths in a remote branch.
// This allows you to place files at different locations within the repository structure.
// Each file or directory is copied to its specified destination path before committing and pushing.
// Returns the commit SHA of the created commit.
// +cache="never"
func (m *Git) AddFilesToGithubBranch(
	ctx context.Context,
	// Repository in format "owner/repo"
	repository string,
	// Branch name to add files to
	branch string,
	// Commit message
	commitMessage string,
	// GitHub token for authentication
	token *dagger.Secret,
	// Source directory containing file to copy
	sourceDir *dagger.Directory,
	// Destination path within the repository (e.g., "docs/README.md" or "src/config/")
	destinationPath string,
	// Git author name
	// +optional
	// +default="Dagger Bot"
	authorName string,
	// Git author email
	// +optional
	// +default="bot@dagger.io"
	authorEmail string) (string, error) {

	ctr := m.checkout(repository, branch, token)
	ctr = ctr.WithDirectory(workDir+"/"+destinationPath, sourceDir, dagger.ContainerWithDirectoryOpts{
		Exclude: []string{".git"},
	})

	return commitAndPush(ctx, ctr, branch, commitMessage, authorName, authorEmail)
}

// checkout returns a container with the tip of a branch in workDir.
func (m *Git) checkout(repository, branch string, token *dagger.Secret) *dagger.Container {
	return m.container(token).
		WithExec([]string{"gh", "repo", "clone", repository, workDir, "--", "--branch", branch, "--depth", "1"}).
		WithWorkdir(workDir)
}

// commitAndPush commits all changes in workDir and pushes them to branch.
// Returns the commit SHA.
func commitAndPush(
	ctx context.Context,
	ctr *dagger.Container,
	branch string,
	commitMessage string,
	authorName string,
	authorEmail string,
) (string, error) {
	ctr = ctr.
		WithExec([]string{"git", "config", "user.name", authorName}).
		WithExec([]string{"git", "config", "user.email", authorEmail}).
		WithExec([]string{"git", "add", "."})

	status, err := ctr.WithExec([]string{"git", "status", "--porcelain"}).Stdout(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to check out or stage changes on branch %s: %w", branch, err)
	}

	if strings.TrimSpace(status) == "" {
		// Callers check for this text (vm in blueprints), so keep it.
		return "", fmt.Errorf("no changes to commit")
	}

	commitSha, err := ctr.
		WithExec([]string{"git", "commit", "-m", commitMessage}).
		WithExec([]string{"git", "push", "origin", "HEAD:refs/heads/" + branch}).
		WithExec([]string{"git", "rev-parse", "HEAD"}).
		Stdout(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to commit and push to branch %s: %w", branch, err)
	}

	return strings.TrimSpace(commitSha), nil
}

package main

import (
	"context"
	"dagger/git/internal/dagger"
	"fmt"
)

// createBranchScript creates or resets a branch. The matching-refs endpoint
// answers with an empty list for a missing branch, so any error is a real one.
const createBranchScript = `set -eu
sha=$(gh api "repos/${REPOSITORY}/git/ref/heads/${BASE_BRANCH}" --jq .object.sha)
exists=$(gh api "repos/${REPOSITORY}/git/matching-refs/heads/${NEW_BRANCH}" \
  --jq "map(select(.ref == \"refs/heads/${NEW_BRANCH}\")) | length")
if [ "${exists}" = 0 ]; then
  gh api "repos/${REPOSITORY}/git/refs" -f "ref=refs/heads/${NEW_BRANCH}" -f "sha=${sha}" --silent
  exit 0
fi
case "${IF_EXISTS}" in
  reset) gh api -X PATCH "repos/${REPOSITORY}/git/refs/heads/${NEW_BRANCH}" -f "sha=${sha}" -F force=true --silent ;;
  keep) ;;
  fail) echo "branch ${NEW_BRANCH} already exists" >&2; exit 1 ;;
esac
`

// CreateGithubBranch creates a new branch in a GitHub repository based on an existing ref.
// By default an existing branch is reset to the base branch, which drops the
// commits on it; see ifExists. Returns the name of the branch.
// +cache="never"
func (m *Git) CreateGithubBranch(
	ctx context.Context,
	// Repository in format "owner/repo"
	repository string,
	// Name of the new branch to create
	newBranch string,
	// GitHub token for authentication
	token *dagger.Secret,
	// Base branch to create from (e.g., "main", "develop")
	// +optional
	// +default="main"
	baseBranch string,
	// What to do with an existing branch: "reset" it to the base branch
	// (drops its commits), "keep" it as it is, or "fail"
	// +optional
	// +default="reset"
	ifExists string) (string, error) {

	switch ifExists {
	case "reset", "keep", "fail":
	default:
		return "", fmt.Errorf("invalid if-exists %q: use reset, keep or fail", ifExists)
	}

	_, err := m.container(token).
		WithEnvVariable("REPOSITORY", repository).
		WithEnvVariable("BASE_BRANCH", baseBranch).
		WithEnvVariable("NEW_BRANCH", newBranch).
		WithEnvVariable("IF_EXISTS", ifExists).
		WithExec([]string{"sh", "-c", createBranchScript}).
		Sync(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to create branch %s from %s: %w", newBranch, baseBranch, err)
	}

	return newBranch, nil
}

// DeleteGithubBranch deletes a branch from a GitHub repository.
// Returns a success message with the deleted branch name.
// +cache="never"
func (m *Git) DeleteGithubBranch(
	ctx context.Context,
	// Repository in format "owner/repo"
	repository string,
	// Name of the branch to delete
	branch string,
	// GitHub token for authentication
	token *dagger.Secret) (string, error) {

	_, err := m.container(token).
		WithExec([]string{"gh", "api", "-X", "DELETE", "repos/" + repository + "/git/refs/heads/" + branch}).
		Sync(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to delete branch %s: %w", branch, err)
	}

	return fmt.Sprintf("Successfully deleted branch: %s", branch), nil
}

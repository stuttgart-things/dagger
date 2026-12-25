package main

import (
	"context"
	"dagger/git/internal/dagger"
	"fmt"
	"strings"
)

// CreateGithubIssue creates a new GitHub issue in the specified repository.
// Returns the URL of the created issue.
// +cache="never"
func (m *Git) CreateGithubIssue(
	ctx context.Context,
	// Repository in format "owner/repo"
	repository string,
	// Not used anymore, kept for existing callers
	// +optional
	// +default="main"
	ref string,
	// Issue title
	title string,
	// Issue body
	body string,
	// Label, or several separated by commas
	// +optional
	label string,
	// GitHub logins to assign
	// +optional
	assignees []string,
	// GitHub token for authentication
	token *dagger.Secret) (string, error) {

	// Build the gh issue create command
	args := []string{"gh", "issue", "create", "--repo", repository, "--title", title, "--body", body}

	// Add label if provided
	if label != "" {
		args = append(args, "--label", label)
	}

	// Add assignees if provided
	for _, assignee := range assignees {
		args = append(args, "--assignee", assignee)
	}

	// Execute the command and capture output
	output, err := m.container(token).
		WithExec(args).
		Stdout(ctx)

	if err != nil {
		return "", fmt.Errorf("failed to create issue: %w", err)
	}

	// The output from gh issue create is the URL
	return strings.TrimSpace(output), nil
}

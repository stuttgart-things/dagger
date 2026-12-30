package main

import (
	"context"
	"dagger/gitlab/internal/dagger"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type Change struct {
	NewPath     string `json:"new_path"`
	OldPath     string `json:"old_path"`
	DeletedFile bool   `json:"deleted_file"`
}

type MergeRequest struct {
	ID           int    `json:"id"`
	IID          int    `json:"iid"`
	Title        string `json:"title"`
	State        string `json:"state"`
	SourceBranch string `json:"source_branch"`
	TargetBranch string `json:"target_branch"`
}

// GetMergeRequestID finds the MR ID (IID) by its exact title. If several
// merge requests share the title, the newest one wins.
// +cache="never"
func (g *Gitlab) GetMergeRequestID(
	ctx context.Context,
	// GitLab token (scope read_api)
	token *dagger.Secret,
	// GitLab host, e.g. gitlab.com
	server string,
	// Project ID or path
	projectID string,
	// Title of the merge request
	mergeRequestTitle string,
) (string, error) {
	c, err := newClient(ctx, server, token)
	if err != nil {
		return "", err
	}

	items, err := c.list(ctx, "projects/"+escapePath(projectID)+"/merge_requests",
		url.Values{"search": {mergeRequestTitle}, "in": {"title"}})
	if err != nil {
		return "", fmt.Errorf("failed to list merge requests: %w", err)
	}

	for _, item := range items {
		var mr MergeRequest
		if err := json.Unmarshal(item, &mr); err != nil {
			return "", fmt.Errorf("failed to parse merge requests JSON: %w", err)
		}
		if mr.Title == mergeRequestTitle {
			return strconv.Itoa(mr.IID), nil
		}
	}

	return "", fmt.Errorf("merge request %q not found", mergeRequestTitle)
}

// ListMergeRequestChanges lists changed files between MR source and target
// branch. Deleted files are listed with their old path.
// +cache="never"
func (g *Gitlab) ListMergeRequestChanges(
	ctx context.Context,
	// GitLab host, e.g. gitlab.com
	server string,
	// GitLab token (scope read_api)
	token *dagger.Secret,
	// Project ID or path
	projectID string,
	// Number of the merge request in the project (IID)
	mergeRequestID string,
) ([]string, error) {
	c, err := newClient(ctx, server, token)
	if err != nil {
		return nil, err
	}

	changes, err := c.mergeRequestChanges(ctx, projectID, mergeRequestID)
	if err != nil {
		return nil, err
	}

	files := make([]string, 0, len(changes))
	for _, change := range changes {
		files = append(files, change.NewPath)
	}

	return files, nil
}

func (c *client) mergeRequestChanges(ctx context.Context, projectID, mergeRequestID string) ([]Change, error) {
	items, err := c.list(ctx, "projects/"+escapePath(projectID)+"/merge_requests/"+url.PathEscape(mergeRequestID)+"/diffs", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list changed files: %w", err)
	}

	changes := make([]Change, len(items))
	for i, item := range items {
		if err := json.Unmarshal(item, &changes[i]); err != nil {
			return nil, fmt.Errorf("failed to parse changes JSON: %w", err)
		}
	}

	return changes, nil
}

// ListMergeRequests lists all MRs of a project as a JSON array, newest first
// +cache="never"
func (g *Gitlab) ListMergeRequests(
	ctx context.Context,
	// GitLab host, e.g. gitlab.com
	server string,
	// GitLab token (scope read_api)
	token *dagger.Secret,
	// Project ID or path
	projectID string,
	// Only merge requests in this state: opened, closed, locked, merged or all
	// +optional
	// +default="all"
	state string,
) (string, error) {
	c, err := newClient(ctx, server, token)
	if err != nil {
		return "", err
	}

	return c.listJSON(ctx, "projects/"+escapePath(projectID)+"/merge_requests", url.Values{"state": {state}})
}

// PrintMergeRequestFileChanges returns the content of all files an MR changes,
// as they are on the given branch
// +cache="never"
func (g *Gitlab) PrintMergeRequestFileChanges(
	ctx context.Context,
	// HTTPS URL of the repository
	repoURL string,
	// GitLab host, e.g. gitlab.com
	server string,
	// GitLab token (scopes read_api and read_repository)
	token *dagger.Secret,
	// Project ID or path
	projectID string,
	// Number of the merge request in the project (IID)
	mergeRequestID string,
	// Branch to read the files from, usually the source branch
	branch string,
) (string, error) {
	c, err := newClient(ctx, server, token)
	if err != nil {
		return "", err
	}

	changes, err := c.mergeRequestChanges(ctx, projectID, mergeRequestID)
	if err != nil {
		return "", err
	}

	repoDir := g.CloneWithToken(repoURL, token, branch)

	var out strings.Builder
	for _, change := range changes {
		if change.DeletedFile {
			fmt.Fprintf(&out, "=== File: %s (deleted) ===\n\n", change.OldPath)
			continue
		}

		content, err := repoDir.File(change.NewPath).Contents(ctx)
		if err != nil {
			return "", fmt.Errorf("failed to read file %s on branch %s: %w", change.NewPath, branch, err)
		}
		fmt.Fprintf(&out, "=== File: %s ===\n%s\n\n", change.NewPath, content)
	}

	return out.String(), nil
}

// UpdateMergeRequestState updates the state of a Merge Request (e.g., merge, close)
// +cache="never"
func (g *Gitlab) UpdateMergeRequestState(
	ctx context.Context,
	// GitLab host, e.g. gitlab.com
	server string,
	// GitLab token (scope api)
	token *dagger.Secret,
	// Project ID or path
	projectID string,
	// Number of the merge request in the project (IID)
	mergeRequestID string,
	// "merge" or "close"
	action string,
) error {
	c, err := newClient(ctx, server, token)
	if err != nil {
		return err
	}

	return c.updateMergeRequestState(ctx, projectID, mergeRequestID, action)
}

func (c *client) updateMergeRequestState(ctx context.Context, projectID, mergeRequestID, action string) error {
	path := "projects/" + escapePath(projectID) + "/merge_requests/" + url.PathEscape(mergeRequestID)

	var payload any
	switch action {
	case "merge":
		path += "/merge"
	case "close":
		payload = map[string]string{"state_event": "close"}
	default:
		return fmt.Errorf("unsupported action %q: use merge or close", action)
	}

	if _, _, err := c.do(ctx, http.MethodPut, path, payload); err != nil {
		return fmt.Errorf("failed to %s merge request: %w", action, err)
	}

	return nil
}

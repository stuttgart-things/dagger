package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"dagger/gitlab/internal/dagger"
)

// ListGitlabPipelines lists the latest CI/CD pipelines of a GitLab project as
// a JSON array, newest first.
// +cache="never"
func (g *Gitlab) ListGitlabPipelines(
	ctx context.Context,
	// GitLab project path in format "group/project" or "group/subgroup/project"
	repository string,
	// GitLab token for authentication
	token *dagger.Secret,
	// GitLab host (e.g., "gitlab.com" or custom instance)
	// +optional
	// +default="gitlab.com"
	gitlabHost string,
	// Filter by branch or ref
	// +optional
	ref string,
	// Filter by pipeline status (running, pending, success, failed, canceled, skipped, created, manual)
	// +optional
	status string,
	// Number of pipelines to return, at most 100
	// +optional
	// +default=30
	limit int,
) (string, error) {
	c, err := newClient(ctx, gitlabHost, token)
	if err != nil {
		return "", err
	}

	query := url.Values{"per_page": {fmt.Sprint(limit)}}
	if ref != "" {
		query.Set("ref", ref)
	}
	if status != "" {
		query.Set("status", status)
	}

	data, _, err := c.do(ctx, http.MethodGet, "projects/"+escapePath(repository)+"/pipelines?"+query.Encode(), nil)
	if err != nil {
		return "", fmt.Errorf("failed to list pipelines: %w", err)
	}

	return string(data), nil
}

// WaitForGitlabPipeline waits for a GitLab pipeline to finish (success,
// failed, canceled or skipped) or to stop at a manual job. Returns the full
// pipeline JSON; a failed pipeline is not an error of this function.
// +cache="never"
func (g *Gitlab) WaitForGitlabPipeline(
	ctx context.Context,
	// GitLab project path in format "group/project" or "group/subgroup/project"
	repository string,
	// Pipeline ID to wait for
	pipelineID string,
	// GitLab token for authentication
	token *dagger.Secret,
	// GitLab host (e.g., "gitlab.com" or custom instance)
	// +optional
	// +default="gitlab.com"
	gitlabHost string,
	// Polling interval in seconds
	// +optional
	// +default=10
	interval int,
	// Timeout in seconds
	// +optional
	// +default=600
	timeout int,
) (string, error) {
	c, err := newClient(ctx, gitlabHost, token)
	if err != nil {
		return "", err
	}

	return c.waitForPipeline(ctx, repository, pipelineID,
		time.Duration(interval)*time.Second, time.Duration(timeout)*time.Second)
}

func (c *client) waitForPipeline(
	ctx context.Context,
	repository string,
	pipelineID string,
	interval time.Duration,
	timeout time.Duration,
) (string, error) {
	path := "projects/" + escapePath(repository) + "/pipelines/" + url.PathEscape(pipelineID)

	for deadline := time.Now().Add(timeout); ; {
		data, _, err := c.do(ctx, http.MethodGet, path, nil)
		if err != nil {
			return "", fmt.Errorf("failed to get pipeline status: %w", err)
		}

		var pipeline struct {
			Status string `json:"status"`
		}
		if err := json.Unmarshal(data, &pipeline); err != nil {
			return "", fmt.Errorf("failed to parse pipeline: %w", err)
		}

		switch pipeline.Status {
		case "success", "failed", "canceled", "skipped", "manual":
			return string(data), nil
		}
		if time.Now().Add(interval).After(deadline) {
			return "", fmt.Errorf("timeout: pipeline still in status %q after %s", pipeline.Status, timeout)
		}

		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(interval):
		}
	}
}

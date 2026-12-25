package main

import (
	"context"
	"dagger/gitlab/internal/dagger"
	"encoding/json"
	"fmt"
	"strconv"
)

type Project struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	PathWithNamespace string `json:"path_with_namespace"`
}

// GetProjectID looks up a project ID by its name and group path
// +cache="never"
func (g *Gitlab) GetProjectID(
	ctx context.Context,
	// GitLab host, e.g. gitlab.com
	server string,
	// GitLab token (scope read_api)
	token *dagger.Secret,
	// Display name of the project, e.g. "resource-engines"
	projectName string,
	// Group of the project, e.g. "Lab/stuttgart-things/idp"
	groupPath string,
) (string, error) {
	projectsJSON, err := g.ListProjects(ctx, server, token, groupPath)
	if err != nil {
		return "", fmt.Errorf("failed to list projects: %w", err)
	}

	var projects []Project
	if err := json.Unmarshal([]byte(projectsJSON), &projects); err != nil {
		return "", fmt.Errorf("failed to parse projects JSON: %w", err)
	}

	var matches []Project
	for _, project := range projects {
		if project.Name == projectName {
			matches = append(matches, project)
		}
	}

	if len(matches) == 0 {
		return "", fmt.Errorf("project %q not found in group %q", projectName, groupPath)
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("multiple projects named %q found in group %q", projectName, groupPath)
	}

	return strconv.Itoa(matches[0].ID), nil
}

// ListProjects lists all projects in a given group as a JSON array
// +cache="never"
func (g *Gitlab) ListProjects(
	ctx context.Context,
	// GitLab host, e.g. gitlab.com
	server string,
	// GitLab token (scope read_api)
	token *dagger.Secret,
	// Group, e.g. "Lab/stuttgart-things/idp", escaped or not
	groupPath string,
) (string, error) {
	c, err := newClient(ctx, server, token)
	if err != nil {
		return "", err
	}

	return c.listJSON(ctx, "groups/"+escapePath(groupPath)+"/projects", nil)
}

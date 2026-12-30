package main

import (
	"context"
	"dagger/dependencies/internal/dagger"
	"fmt"
	"slices"
	"strings"
)

// UpdateAnsibleRequirements reports outdated collections in a requirements
// file. It does not change the file.
// +cache="never"
func (m *Dependencies) UpdateAnsibleRequirements(
	ctx context.Context,
	// Requirements file to check
	requirementsFile *dagger.File,
	// GitHub token, for private repositories and a higher rate limit
	// +optional
	githubToken *dagger.Secret,
) (string, error) {
	_, collections, err := m.check(ctx, requirementsFile, githubToken, nil)
	if err != nil {
		return "", err
	}

	var report strings.Builder
	for _, c := range collections {
		fmt.Fprintln(&report, c)
	}
	return report.String(), nil
}

// UpdateAnsibleRequirementsAndApply updates the given collections and returns
// the changed requirements file.
// +cache="session"
func (m *Dependencies) UpdateAnsibleRequirementsAndApply(
	ctx context.Context,
	// Requirements file to update
	requirementsFile *dagger.File,
	// Collections to update, separated by commas, or "all". Collections from
	// GitHub releases go by the file name without version, e.g. sthings-baseos
	collectionsToUpdate string,
	// GitHub token, for private repositories and a higher rate limit
	// +optional
	githubToken *dagger.Secret,
) (*dagger.File, error) {
	var only []string
	if !strings.EqualFold(strings.TrimSpace(collectionsToUpdate), "all") {
		only = strings.FieldsFunc(collectionsToUpdate, func(r rune) bool { return r == ',' || r == ' ' })
		if len(only) == 0 {
			return nil, fmt.Errorf(`collections-to-update is empty, use "all" for all collections`)
		}
	}

	content, collections, err := m.check(ctx, requirementsFile, githubToken, only)
	if err != nil {
		return nil, err
	}

	return dag.Directory().
		WithNewFile("requirements.yaml", apply(content, collections)).
		File("requirements.yaml"), nil
}

// ApplyAnsibleUpdates updates all collections and returns the changed
// requirements file.
// +cache="session"
func (m *Dependencies) ApplyAnsibleUpdates(
	ctx context.Context,
	// Requirements file to update
	requirementsFile *dagger.File,
	// GitHub token, for private repositories and a higher rate limit
	// +optional
	githubToken *dagger.Secret,
) (*dagger.File, error) {
	return m.UpdateAnsibleRequirementsAndApply(ctx, requirementsFile, "all", githubToken)
}

// check reads the requirements file and looks up the latest version of its
// collections, or only of the given ones.
func (m *Dependencies) check(
	ctx context.Context,
	requirementsFile *dagger.File,
	githubToken *dagger.Secret,
	only []string,
) (string, []*collection, error) {
	content, err := requirementsFile.Contents(ctx)
	if err != nil {
		return "", nil, err
	}
	collections, err := parseRequirements(content)
	if err != nil {
		return "", nil, err
	}

	if only != nil {
		for _, name := range only {
			if !slices.ContainsFunc(collections, func(c *collection) bool { return c.name == name }) {
				return "", nil, fmt.Errorf("collection %s is not in the requirements file", name)
			}
		}
		collections = slices.DeleteFunc(collections, func(c *collection) bool { return !slices.Contains(only, c.name) })
	}

	r := &registry{galaxy: strings.TrimSuffix(m.GalaxyURL, "/"), github: "https://api.github.com"}
	if githubToken != nil {
		if r.token, err = githubToken.Plaintext(ctx); err != nil {
			return "", nil, err
		}
	}

	return content, collections, r.lookUp(ctx, collections)
}

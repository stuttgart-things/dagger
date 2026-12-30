package main

import (
	"context"
	"dagger/ansible/internal/dagger"
	"fmt"
	"strings"
)

// ModifyRoleIncludes renames roles with dashes to underscores, as names in a
// collection must not contain dashes, and adapts the YAML files (.yaml) of the
// roles.
func (m *Ansible) ModifyRoleIncludes(
	ctx context.Context,
	// The directory of the collection
	src *dagger.Directory,
	// The Ansible version, defaults to defaultAnsibleVersion
	// +optional
	ansibleVersion string,
) (*dagger.Directory, error) {
	exists, err := src.Exists(ctx, "roles")
	if err != nil {
		return nil, fmt.Errorf("failed to look for roles: %w", err)
	}
	if !exists {
		return src, nil
	}

	roles, err := src.Directory("roles").Entries(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list the roles: %w", err)
	}

	ansible := m.container(ansibleVersion).
		WithDirectory(collectionWorkDir, src).
		WithWorkdir(collectionWorkDir + "/roles")

	for _, role := range roles {
		role = strings.TrimSuffix(role, "/")
		if !strings.Contains(role, "-") {
			continue
		}

		ansible = ansible.WithExec([]string{"sh", "-c",
			`mv "$1" "$2" && find . -name "*.yaml" -type f -exec sed -i "s/$1/$2/g" {} +`,
			"sh", role, strings.ReplaceAll(role, "-", "_"),
		})
	}

	return ansible.Directory(collectionWorkDir), nil
}

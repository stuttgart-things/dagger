package main

import (
	"context"
	"dagger/ansible/internal/dagger"
	"fmt"
)

// RunCollectionBuildPipeline creates a collection from the YAML files in src
// and builds it. Returns the collection with the archive (.tar.gz) in it.
// +cache="session"
func (m *Ansible) RunCollectionBuildPipeline(
	ctx context.Context,
	src *dagger.Directory,
	// The Ansible version, defaults to defaultAnsibleVersion
	// +optional
	ansibleVersion string,
	// Collection version. Falls back to one from the current time,
	// YY.MMDD.<minute of the day>
	// +optional
	version string,
) (*dagger.Directory, error) {
	collection, err := m.initCollection(ctx, src, version, ansibleVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize collection: %w", err)
	}

	modified, err := m.ModifyRoleIncludes(ctx, collection.Directory.Directory(collection.Namespace+"/"+collection.Name), ansibleVersion)
	if err != nil {
		return nil, err
	}

	built, err := m.build(modified, ansibleVersion).Sync(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to build collection: %w", err)
	}

	return built, nil
}

package main

import (
	"context"
	"dagger/ansible/collections"
	"dagger/ansible/internal/dagger"
	"fmt"
	"path"
)

type CollectionResult struct {
	Directory *dagger.Directory
	Namespace string
	Name      string
}

// Build builds the collection in src to an archive (.tar.gz). Returns src with
// the archive in it.
func (m *Ansible) Build(src *dagger.Directory) *dagger.Directory {
	return m.build(src, "")
}

func (m *Ansible) build(src *dagger.Directory, ansibleVersion string) *dagger.Directory {
	return m.container(ansibleVersion).
		WithDirectory(collectionWorkDir, src).
		WithWorkdir(collectionWorkDir).
		WithExec([]string{"ansible-galaxy", "collection", "build"}).
		Directory(collectionWorkDir)
}

// InitCollection creates the structure of an Ansible collection from the YAML
// files in src.
// +cache="session"
func (m *Ansible) InitCollection(
	ctx context.Context,
	src *dagger.Directory,
	// Collection version. src is a plain directory with no git history, so the
	// caller has to supply it. Falls back to one from the current time,
	// YY.MMDD.<minute of the day>
	// +optional
	version string,
) (*CollectionResult, error) {
	return m.initCollection(ctx, src, version, "")
}

func (m *Ansible) initCollection(ctx context.Context, src *dagger.Directory, version, ansibleVersion string) (*CollectionResult, error) {
	entries, err := src.Entries(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list the collection files: %w", err)
	}

	content := collections.NewContent()
	for _, entry := range entries {
		if ext := path.Ext(entry); ext != ".yaml" && ext != ".yml" {
			continue
		}
		file, err := src.File(entry).Contents(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", entry, err)
		}
		if err := content.Add([]byte(file)); err != nil {
			return nil, fmt.Errorf("failed to parse %s: %w", entry, err)
		}
	}

	namespace, name := content.Meta["namespace"], content.Meta["name"]
	if name == "" {
		return nil, fmt.Errorf("no YAML file in src sets both name and namespace of the collection")
	}

	if version == "" {
		version = collections.GenerateSemanticVersion()
		fmt.Println("NO VERSION SUPPLIED, GENERATED:", version)
	}

	collectionDir := path.Join(collectionWorkDir, namespace, name)

	files := dag.Directory().
		WithNewFile("galaxy.yml", collections.RenderTemplate(collections.GalaxyConfig, collections.BuildGalaxyMeta(content.Meta, version)))
	for _, kind := range []struct {
		dir, extension string
		files          map[string]string
	}{
		{"playbooks", ".yaml", content.Playbooks},
		{"playbooks/vars", ".yaml", content.Vars},
		{"playbooks/templates", ".yaml", content.Templates},
		{"plugins/module_utils", ".py", content.Modules},
	} {
		for key, value := range kind.files {
			files = files.WithNewFile(path.Join(kind.dir, key+kind.extension), value)
		}
	}

	ansible := m.container(ansibleVersion).
		WithDirectory(collectionWorkDir, src).
		WithWorkdir(collectionWorkDir).
		WithExec([]string{"ansible-galaxy", "collection", "init", namespace + "." + name})

	// The roles are installed before the files are added, so a changed playbook
	// does not download them again.
	if content.Requirements != "" {
		requirements := collectionDir + "/meta/collection-requirements.yaml"
		ansible = withGalaxy(ansible.WithNewFile(requirements, content.Requirements),
			"install", "-r", requirements, "-p", collectionDir+"/roles")
	}

	return &CollectionResult{
		Directory: ansible.WithDirectory(collectionDir, files).Directory(collectionWorkDir),
		Namespace: namespace,
		Name:      name,
	}, nil
}

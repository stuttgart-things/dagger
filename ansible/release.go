package main

import (
	"context"
	"dagger/ansible/internal/dagger"
	"fmt"
)

// GithubRelease creates a GitHub release for the given tag and uploads the
// files as assets.
// +cache="never"
func (m *Ansible) GithubRelease(
	ctx context.Context,
	tag string,
	title string,
	group string,
	repo string,
	files []*dagger.File,
	notes string,
	token *dagger.Secret,
) error {
	name := "gh_" + ghVersion + "_linux_amd64"
	archive := dag.HTTP("https://github.com/cli/cli/releases/download/v" + ghVersion + "/" + name + ".tar.gz")

	container := dag.Container(dagger.ContainerOpts{Platform: "linux/amd64"}).
		From("python:"+pythonVersion).
		WithMountedFile("/tmp/gh.tar.gz", archive).
		WithExec([]string{"tar", "-xzf", "/tmp/gh.tar.gz", "-C", "/usr/local/bin", "--strip-components=2", name + "/bin/gh"}).
		WithoutMount("/tmp/gh.tar.gz").
		WithEnvVariable("GH_PROMPT_DISABLED", "true").
		WithEnvVariable("GH_NO_UPDATE_NOTIFIER", "true").
		WithSecretVariable("GITHUB_TOKEN", token).
		WithWorkdir("/work")

	args := []string{"gh", "release", "create", tag, "--repo", group + "/" + repo, "--title", title, "--notes", notes}

	for i, f := range files {
		name, err := f.Name(ctx)
		if err != nil {
			return fmt.Errorf("failed to get file name for asset %d: %w", i, err)
		}
		assetPath := "/work/" + name
		container = container.WithMountedFile(assetPath, f)
		args = append(args, assetPath)
	}

	if _, err := uncached(container).WithExec(args).Sync(ctx); err != nil {
		return fmt.Errorf("failed to create GitHub release: %w", err)
	}

	return nil
}

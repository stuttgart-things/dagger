package main

import (
	"dagger/docker/internal/dagger"
	"fmt"
	"strings"
)

// ImageBuild is a built image that can be inspected or pushed.
type ImageBuild struct {
	// +private
	Container *dagger.Container
}

// GetContainer returns the image as a container.
func (m *ImageBuild) GetContainer() *dagger.Container {
	return m.Container
}

// Build builds an image from a Dockerfile.
func (m *Docker) Build(
	// Build context
	src *dagger.Directory,
	// Path of the Dockerfile in the source
	// +optional
	// +default="Dockerfile"
	dockerfile string,
	// Directories whose content is added to the root of the build context
	// +optional
	withDirectories []*dagger.Directory,
	// Build arguments as NAME=VALUE. Not for secrets: they stay in the image history
	// +optional
	buildArgs []string,
) (*ImageBuild, error) {
	args, err := parseBuildArgs(buildArgs)
	if err != nil {
		return nil, err
	}

	for _, directory := range withDirectories {
		src = src.WithDirectory(".", directory)
	}

	return &ImageBuild{
		Container: src.DockerBuild(dagger.DirectoryDockerBuildOpts{
			Dockerfile: dockerfile,
			BuildArgs:  args,
		}),
	}, nil
}

// parseBuildArgs splits NAME=VALUE at the first "=".
func parseBuildArgs(buildArgs []string) ([]dagger.BuildArg, error) {
	args := make([]dagger.BuildArg, 0, len(buildArgs))
	for _, arg := range buildArgs {
		name, value, found := strings.Cut(arg, "=")
		if !found || name == "" {
			return nil, fmt.Errorf("build argument %q is not NAME=VALUE", arg)
		}
		args = append(args, dagger.BuildArg{Name: name, Value: value})
	}
	return args, nil
}

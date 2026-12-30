package main

import (
	"context"
	"dagger/kcl/internal/dagger"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// renovate: datasource=docker depName=ghcr.io/oras-project/oras
const orasVersion = "v1.5.0"

// RenderKustomizeBase renders a configuration as a kustomize base: one file
// per resource and a kustomization.yaml.
func (m *Kcl) RenderKustomizeBase(
	ctx context.Context,
	// Directory with the configuration
	// +optional
	source *dagger.Directory,
	// Module in a registry instead of a directory
	// +optional
	ociSource string,
	// Parameters as key=value, separated by commas
	// +optional
	parameters string,
	// YAML or JSON file with parameters
	// +optional
	parametersFile *dagger.File,
	// File to render, for a directory
	// +optional
	// +default="main.k"
	entrypoint string,
	// Directory of the configuration inside the source
	// +optional
	subpath string,
) (*dagger.Directory, error) {
	return m.kustomizeBase(ctx, renderInput{source, ociSource, parameters, parametersFile, entrypoint, subpath, nil})
}

func (m *Kcl) kustomizeBase(ctx context.Context, in renderInput) (*dagger.Directory, error) {
	rendered, err := m.run(ctx, in, true, "yaml")
	if err != nil {
		return nil, err
	}
	manifests, err := rendered.Contents(ctx)
	if err != nil {
		return nil, err
	}
	files, err := kustomizeFiles(manifests)
	if err != nil {
		return nil, err
	}

	base := dag.Directory()
	for name, content := range files {
		base = base.WithNewFile(name, content)
	}
	return base, nil
}

var unsafeChars = regexp.MustCompile(`[^a-z0-9]+`)

// kustomizeFiles returns the files of a kustomize base for a stream of
// resources. Documents without a kind are values of the configuration, not
// resources.
func kustomizeFiles(manifests string) (map[string]string, error) {
	files := map[string]string{}
	docs, err := decodeAll(manifests)
	if err != nil {
		return nil, fmt.Errorf("the output is not valid YAML: %w", err)
	}
	for i, doc := range docs {
		var resource struct {
			Kind     string `yaml:"kind"`
			Metadata struct {
				Name string `yaml:"name"`
			} `yaml:"metadata"`
		}
		if doc.Decode(&resource) != nil || resource.Kind == "" {
			continue
		}
		if resource.Metadata.Name == "" {
			return nil, fmt.Errorf("document %d (%s) has no metadata.name", i+1, resource.Kind)
		}

		name := strings.ToLower(resource.Kind) + "-" +
			strings.Trim(unsafeChars.ReplaceAllString(strings.ToLower(resource.Metadata.Name), "-"), "-")
		if _, exists := files[name+".yaml"]; exists {
			name = fmt.Sprintf("%s-%d", name, i)
		}
		if files[name+".yaml"], err = encode(doc); err != nil {
			return nil, err
		}
	}
	if len(files) == 0 {
		return nil, errors.New("the configuration contains no Kubernetes resources")
	}

	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, "  - "+name)
	}
	slices.Sort(names)
	files["kustomization.yaml"] = "apiVersion: kustomize.config.k8s.io/v1beta1\nkind: Kustomization\nresources:\n" +
		strings.Join(names, "\n") + "\n"
	return files, nil
}

// RenderInstallYAML renders a configuration as a kustomize base and builds it.
// The result is one file for kubectl apply -f.
func (m *Kcl) RenderInstallYAML(
	ctx context.Context,
	// Directory with the configuration
	// +optional
	source *dagger.Directory,
	// Module in a registry instead of a directory
	// +optional
	ociSource string,
	// Parameters as key=value, separated by commas
	// +optional
	parameters string,
	// YAML or JSON file with parameters
	// +optional
	parametersFile *dagger.File,
	// File to render, for a directory
	// +optional
	// +default="main.k"
	entrypoint string,
	// Directory of the configuration inside the source
	// +optional
	subpath string,
	// Version of kustomize
	// +optional
	// renovate: datasource=docker depName=registry.k8s.io/kustomize/kustomize
	// +default="v5.8.3"
	kustomizeVersion string,
) (*dagger.File, error) {
	base, err := m.RenderKustomizeBase(ctx, source, ociSource, parameters, parametersFile, entrypoint, subpath)
	if err != nil {
		return nil, err
	}
	return dag.Container().
		From("registry.k8s.io/kustomize/kustomize:"+kustomizeVersion).
		WithMountedDirectory("/base", base).
		WithExec([]string{"/app/kustomize", "build", "/base", "--output", "/install.yaml"}).
		File("/install.yaml"), nil
}

// PushKustomizeBase renders a configuration as a kustomize base and pushes it
// as an OCI artifact. The render uses the login too. Returns the reference.
// +cache="never"
func (m *Kcl) PushKustomizeBase(
	ctx context.Context,
	// Directory with the configuration
	// +optional
	source *dagger.Directory,
	// Module in a registry instead of a directory
	// +optional
	ociSource string,
	// Parameters as key=value, separated by commas
	// +optional
	parameters string,
	// YAML or JSON file with parameters
	// +optional
	parametersFile *dagger.File,
	// File to render, for a directory
	// +optional
	// +default="main.k"
	entrypoint string,
	// Directory of the configuration inside the source
	// +optional
	subpath string,
	// Address of the artifact, e.g. ghcr.io/stuttgart-things/my-app-kustomize
	address string,
	// Tag of the artifact
	tag string,
	// Name of the environment variable for the user
	// +optional
	// +default="GITHUB_USER"
	userName string,
	// User of the registry
	// +optional
	user *dagger.Secret,
	// Name of the environment variable for the password
	// +optional
	// +default="GITHUB_TOKEN"
	passwordName string,
	// Password of the registry
	// +optional
	password *dagger.Secret,
	// Push without TLS, e.g. to a local registry
	// +optional
	// +default=false
	plainHttp bool,
) (string, error) {
	auth, err := newRegistryAuth(address, userName, user, passwordName, password)
	if err != nil {
		return "", err
	}
	ref := strings.TrimPrefix(address, "oci://") + ":" + tag
	// There are no dependencies in a registry without TLS.
	renderAuth, login, push := auth, "oras login", []string{"oras", "push", ref, "."}
	if plainHttp {
		renderAuth, login, push = nil, login+" --plain-http", append(push, "--plain-http")
	}
	base, err := m.kustomizeBase(ctx, renderInput{source, ociSource, parameters, parametersFile, entrypoint, subpath, renderAuth})
	if err != nil {
		return "", err
	}

	ctr := uncached(dag.Container().From("ghcr.io/oras-project/oras:"+orasVersion)).
		WithMountedDirectory("/base", base).
		WithWorkdir("/base")
	if _, err := auth.login(ctr, login).WithExec(push).Sync(ctx); err != nil {
		return "", err
	}
	return ref, nil
}

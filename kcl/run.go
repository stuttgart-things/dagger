package main

import (
	"context"
	"dagger/kcl/internal/dagger"
	"errors"
	"fmt"
	"path"
	"strings"
)

// Run renders a KCL configuration from a directory or an OCI registry.
//
// Parameters are the options of the configuration. Those in --parameters take
// precedence over the file, and the file over the defaults in the code.
func (m *Kcl) Run(
	ctx context.Context,
	// Directory with the configuration
	// +optional
	source *dagger.Directory,
	// Module in a registry instead of a directory, e.g.
	// ghcr.io/stuttgart-things/kcl-flux-instance:0.3.4. Without a version it is
	// the latest one
	// +optional
	ociSource string,
	// Parameters as key=value, separated by commas. Lists and objects are JSON,
	// e.g. name=demo,modes=["a","b"]
	// +optional
	parameters string,
	// YAML or JSON file with parameters
	// +optional
	parametersFile *dagger.File,
	// Turn a list of resources, like items or manifests, into one YAML document
	// per resource. Everything else stays as it is
	// +optional
	// +default=true
	formatOutput bool,
	// yaml or json. JSON is never formatted
	// +optional
	// +default="yaml"
	outputFormat string,
	// File to render, for a directory
	// +optional
	// +default="main.k"
	entrypoint string,
	// Directory of the configuration inside the source. For configurations that
	// use others next to them: pass the common directory as source
	// +optional
	subpath string,
) (*dagger.File, error) {
	return m.run(ctx, renderInput{source, ociSource, parameters, parametersFile, entrypoint, subpath, nil}, formatOutput, outputFormat)
}

type renderInput struct {
	source         *dagger.Directory
	ociSource      string
	parameters     string
	parametersFile *dagger.File
	entrypoint     string
	subpath        string
	auth           *registryAuth // for the dependencies
}

func (m *Kcl) run(ctx context.Context, in renderInput, formatOutput bool, outputFormat string) (*dagger.File, error) {
	if outputFormat != "yaml" && outputFormat != "json" {
		return nil, fmt.Errorf("invalid output format %q: use yaml or json", outputFormat)
	}

	ctr := in.auth.login(m.container(), "kcl registry login")
	args := []string{"kcl", "run", "--quiet"}
	switch {
	case in.ociSource != "":
		ctr = ctr.WithWorkdir("/work")
		args = append(args, normalizeOciSource(in.ociSource))
	case in.source != nil:
		ctr = withSource(ctr, in.source, in.subpath)
		args = append(args, in.entrypoint)
	default:
		return nil, errors.New("a source or an OCI source is required")
	}

	// The settings file keeps values with several lines, which -D does not
	// (#271). kcl applies -D after it.
	if in.parametersFile != nil {
		ctr = ctr.
			WithMountedFile("/params.yaml", in.parametersFile).
			WithExec([]string{"sh", "-c", `yq '{"kcl_options": (. // {} | to_entries)}' /params.yaml >/settings.yaml`})
		args = append(args, "-Y", "/settings.yaml")
	}
	for _, parameter := range splitParameters(in.parameters) {
		args = append(args, "-D", parameter)
	}

	ctr, err := syncRender(ctx, ctr.WithExec(withRegistryRetry(append(args, "-o", "/output.yaml"))))
	if err != nil {
		return nil, err
	}

	output := ctr.File("/output.yaml")
	if outputFormat == "json" {
		return ctr.WithExec([]string{"sh", "-c", "yq -o=json /output.yaml >/output.json"}).File("/output.json"), nil
	}
	if !formatOutput {
		return output, nil
	}
	rendered, err := output.Contents(ctx)
	if err != nil {
		return nil, err
	}
	formatted, split, err := splitResources(rendered)
	if err != nil {
		return nil, fmt.Errorf("the output is not valid YAML: %w", err)
	}
	if !split {
		return output, nil
	}
	return dag.Directory().WithNewFile("output.yaml", formatted).File("output.yaml"), nil
}

func withSource(ctr *dagger.Container, source *dagger.Directory, subpath string) *dagger.Container {
	return ctr.
		WithMountedDirectory("/src", source).
		WithWorkdir(path.Join("/src", subpath))
}

// ValidateKcl checks that a configuration can be rendered without parameters.
func (m *Kcl) ValidateKcl(
	ctx context.Context,
	// Directory with the configuration
	source *dagger.Directory,
	// File to render
	// +optional
	// +default="main.k"
	entrypoint string,
	// Directory of the configuration inside the source
	// +optional
	subpath string,
) (string, error) {
	_, err := syncRender(ctx, withSource(m.container(), source, subpath).
		WithExec(withRegistryRetry([]string{"kcl", "run", "--quiet", entrypoint, "-o", "/output.yaml"})))
	if err != nil {
		return "", err
	}
	return path.Join(subpath, entrypoint) + " is valid\n", nil
}

// splitParameters splits key=value pairs at the commas outside of lists and
// objects.
func splitParameters(params string) []string {
	var result []string
	depth, start := 0, 0
	add := func(end int) {
		if param := strings.TrimSpace(params[start:end]); param != "" {
			result = append(result, param)
		}
		start = end + 1
	}
	for i, char := range params {
		switch char {
		case '[', '{':
			depth++
		case ']', '}':
			depth--
		case ',':
			if depth == 0 {
				add(i)
			}
		}
	}
	if start < len(params) {
		add(len(params))
	}
	return result
}

// normalizeOciSource returns src as an oci:// reference, rewriting an inline
// `:tag` into the `?tag=` query form that kcl actually honours.
//
// kcl reads the version only from a `tag` query parameter. An inline `:0.2.0`
// stays part of the repository path, and the reference silently resolves to
// the newest published tag. See stuttgart-things/kcl#231 and #237.
//
// Deliberately left alone:
//   - a source that already carries a query, or a digest reference (@sha256:...)
//   - a reference with no repository path at all, which cannot be a module
//   - the colon in a registry port, which is why only the final path segment
//     is examined: localhost:5000/foo/bar keeps its port
func normalizeOciSource(src string) string {
	const scheme = "oci://"

	ref := strings.TrimPrefix(src, scheme)
	if strings.ContainsAny(ref, "?@") {
		return scheme + ref
	}

	slash := strings.LastIndex(ref, "/")
	if slash < 0 {
		return scheme + ref
	}

	name := ref[slash+1:]
	colon := strings.LastIndex(name, ":")
	if colon <= 0 || colon == len(name)-1 {
		return scheme + ref
	}

	return scheme + ref[:slash+1] + name[:colon] + "?tag=" + name[colon+1:]
}

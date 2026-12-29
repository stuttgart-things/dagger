package main

import (
	"dagger/crossplane/internal/dagger"
	"slices"
	"strings"
)

// GenerateDefinition creates a definition (XRD) from a KCL schema with kcl2xrd.
func (m *Crossplane) GenerateDefinition(
	// File with the schema
	kclSchema *dagger.File,
	// Flags for kcl2xrd, separated by commas, e.g. "-v v1beta1,--with-claims".
	// Input and output are set by the function
	// +optional
	cliFlags string,
) *dagger.File {
	command := []string{"kcl2xrd", "-i", "/work/schema.k", "-o", "/work/output.yaml"}
	return m.XplaneContainer.
		WithFile("/work/schema.k", kclSchema).
		WithExec(append(command, kcl2xrdFlags(cliFlags)...)).
		File("/work/output.yaml")
}

// kcl2xrdFlags splits flags and leaves out the files for input and output.
func kcl2xrdFlags(cliFlags string) []string {
	files := []string{"-i", "--input", "-o", "--output"}
	flags := []string{}
	fields := strings.FieldsFunc(cliFlags, func(r rune) bool { return r == ',' || r == ' ' })
	for i := 0; i < len(fields); i++ {
		name, _, hasValue := strings.Cut(fields[i], "=")
		if !slices.Contains(files, name) {
			flags = append(flags, fields[i])
		} else if !hasValue {
			i++
		}
	}
	return flags
}

// ModifyDefinition changes a definition (XRD), by default to one for
// Crossplane v2. Empty values are left as they are.
func (m *Crossplane) ModifyDefinition(
	// File with the definition
	xrd *dagger.File,
	// API version
	// +optional
	// +default="apiextensions.crossplane.io/v2"
	apiVersion string,
	// Scope: Namespaced, Cluster or LegacyCluster
	// +optional
	// +default="Namespaced"
	scope string,
	// Default for deleting composites: Foreground or Background
	// +optional
	// +default="Foreground"
	deletePolicy string,
	// Singular name of the resource
	// +optional
	singularName string,
) *dagger.File {
	const path = "/work/xrd-modified.yaml"
	ctr := m.XplaneContainer.WithFile(path, xrd)
	for _, change := range [][2]string{
		{".apiVersion", apiVersion},
		{".spec.defaultCompositeDeletePolicy", deletePolicy},
		{".spec.scope", scope},
		{".spec.names.singular", singularName},
	} {
		if change[1] != "" {
			ctr = ctr.
				WithEnvVariable("VALUE", change[1]).
				WithExec([]string{"yq", "-i", change[0] + " = strenv(VALUE)", path})
		}
	}
	return ctr.File(path)
}

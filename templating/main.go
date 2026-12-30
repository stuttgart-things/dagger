// Templating renders Go templates.
package main

import (
	"context"
	"dagger/templating/internal/dagger"
	"fmt"
	"maps"
	"strings"
)

type Templating struct{}

// Render renders templates with variables from a file and from the command
// line. It returns a directory with the results.
//
// Never cached, because templates from a URL can change.
//
// +cache="session"
func (m *Templating) Render(
	ctx context.Context,
	// Directory with the local files
	src *dagger.Directory,
	// Templates, separated by commas. Each is a path in src or a URL with https://
	templates string,
	// Variables as key=value, separated by commas, or as a JSON object. They
	// override those of the file
	// +optional
	variables string,
	// YAML or JSON file with variables, a path in src or a URL with https://
	// +optional
	variablesFile string,
	// Fail if a variable is missing, instead of rendering "<no value>"
	// +optional
	strictMode bool,
) (*dagger.Directory, error) {
	vars := map[string]any{}
	if variablesFile != "" {
		content, err := read(ctx, src, variablesFile)
		if err != nil {
			return nil, err
		}
		if vars, err = parseData(content); err != nil {
			return nil, fmt.Errorf("%s: %w", variablesFile, err)
		}
	}
	overrides, err := parseVariables(variables)
	if err != nil {
		return nil, err
	}
	maps.Copy(vars, overrides)
	return renderFiles(ctx, src, templates, vars, strictMode)
}

// RenderFromFile renders templates with the data of a file. It returns a
// directory with the results.
//
// Never cached, because templates and data from a URL can change.
//
// +cache="session"
func (m *Templating) RenderFromFile(
	ctx context.Context,
	// Directory with the local files. Not needed if all files are URLs
	// +optional
	src *dagger.Directory,
	// Templates, separated by commas. Each is a path in src or a URL with https://
	templates string,
	// YAML or JSON file with the data, a path in src or a URL with https://
	dataFile string,
	// Fail if a variable is missing, instead of rendering "<no value>"
	// +optional
	strictMode bool,
) (*dagger.Directory, error) {
	name := strings.TrimSuffix(strings.ToLower(fileName(dataFile)), ".tmpl")
	if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".yml") && !strings.HasSuffix(name, ".json") {
		return nil, fmt.Errorf("unsupported data file %s, use .yaml, .yml or .json", dataFile)
	}
	content, err := read(ctx, src, dataFile)
	if err != nil {
		return nil, err
	}
	data, err := parseData(content)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", dataFile, err)
	}
	return renderFiles(ctx, src, templates, data, strictMode)
}

// RenderInline renders a template given as text and returns the result.
//
// Never cached, because functions like now return something else every time.
//
// +cache="never"
func (m *Templating) RenderInline(
	// The template
	templateData string,
	// Variables as a JSON or YAML object
	// +optional
	variables string,
	// Fail if a variable is missing, instead of rendering "<no value>"
	// +optional
	strictMode bool,
) (string, error) {
	data, err := parseData(variables)
	if err != nil {
		return "", fmt.Errorf("variables: %w", err)
	}
	return render("template", templateData, data, strictMode)
}

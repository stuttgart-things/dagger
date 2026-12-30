package main

import (
	"context"
	"dagger/linting/internal/dagger"
	"encoding/json"
	"fmt"
	"strings"
)

// ValidateJsonSchema checks that JSON files can be parsed. It names all broken
// files. It does not check them against a schema.
//
// Exported as ValidateJsonSchema (not ValidateJSONSchema) so Dagger's name
// normalizer produces validate-json-schema rather than validate-jsonschema.
func (m *Linting) ValidateJsonSchema(
	ctx context.Context,
	// Directory to search
	src *dagger.Directory,
	// Pattern for the file name. All subdirectories are searched
	// +optional
	// +default="**/*.schema.json"
	glob string,
) (string, error) {
	glob = "**/" + strings.TrimPrefix(glob, "**/")
	paths, err := src.Glob(ctx, glob)
	if err != nil {
		return "", err
	}

	var checked, broken []string
	for _, path := range paths {
		if strings.HasSuffix(path, "/") {
			continue
		}
		content, err := src.File(path).Contents(ctx)
		if err != nil {
			return "", err
		}
		checked = append(checked, "  "+path)
		var value any
		if err := json.Unmarshal([]byte(content), &value); err != nil {
			broken = append(broken, fmt.Sprintf("  %s: %s", path, err))
		}
	}

	if len(broken) > 0 {
		return "", fmt.Errorf("%d of %d files are not valid JSON:\n%s",
			len(broken), len(checked), strings.Join(broken, "\n"))
	}
	if len(checked) == 0 {
		return fmt.Sprintf("no files match %s\n", glob), nil
	}
	return fmt.Sprintf("%s\nall %d files are valid JSON\n", strings.Join(checked, "\n"), len(checked)), nil
}

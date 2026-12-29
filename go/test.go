package main

import (
	"context"
	"dagger/go/internal/dagger"
	"fmt"
)

// Test runs the tests and returns the output with the coverage.
func (m *Go) Test(
	ctx context.Context,
	// Directory with the go.mod
	src *dagger.Directory,
	// Version of Go, by default the one pinned in the module
	// +optional
	goVersion string,
	// Packages to test
	// +optional
	// +default="./..."
	testArg string,
) (string, error) {
	// Not alpine: tests may need cgo.
	output, err := m.GetGoLangContainer(goVersion, "").
		WithDirectory("/src", src).
		WithWorkdir("/src").
		WithExec([]string{"go", "test", "-v", "-cover", testArg}).
		Stdout(ctx)
	if err != nil {
		return "", fmt.Errorf("error running tests: %w", err)
	}
	return output, nil
}

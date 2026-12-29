package main

import (
	"dagger/crossplane/internal/dagger"
)

// Package builds a package and returns the directory with its .xpkg file.
func (m *Crossplane) Package(
	// Directory with the crossplane.yaml
	src *dagger.Directory,
) *dagger.Directory {
	return m.XplaneContainer.
		WithDirectory("/src", src).
		WithWorkdir("/src").
		WithExec([]string{"crossplane", "xpkg", "build"}).
		Directory("/src")
}

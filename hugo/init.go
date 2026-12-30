package main

import (
	"dagger/hugo/internal/dagger"
)

// InitSite creates a site with config, content and the vendored theme
func (m *Hugo) InitSite(
	// Name of the site and of its Hugo module
	name string,
	// Hugo configuration (hugo.toml)
	config *dagger.File,
	// Content directory
	content *dagger.Directory,
	// The Theme to use, as a Hugo module path with an optional @version
	// +optional
	// +default="github.com/joshed-io/reveal-hugo"
	theme string,
) *dagger.Directory {
	ctr := m.container().
		WithWorkdir("/sites").
		WithExec([]string{"hugo", "new", "site", name}).
		WithWorkdir("/sites/"+name).
		WithFile("hugo.toml", config).
		WithExec([]string{"hugo", "mod", "init", name})

	return withVendoredTheme(ctr, theme).
		Directory(".").
		WithDirectory("content", content)
}

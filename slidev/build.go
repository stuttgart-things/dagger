package main

import (
	"dagger/slidev/internal/dagger"
)

// Build runs `slidev build` and returns the generated dist/ directory ready
// to be served by any static host (nginx, MinIO, S3, GitHub Pages, ...).
func (m *Slidev) Build(
	slides *dagger.File,
	// +optional
	style *dagger.File,
	// +optional
	// +default="@slidev/theme-default"
	theme string,
	// +optional
	addons []string,
	// +optional
	extras *dagger.Directory,
	// +optional
	// +default="/"
	base string,
) *dagger.Directory {
	return m.installDeck(m.container(), slides, style, theme, addons, extras, nil).
		WithExec(append([]string{
			"pnpm", "exec", "slidev", "build", "slides.md",
			"--base", base,
		}, themeArgs(theme)...)).
		Directory("/deck/dist")
}

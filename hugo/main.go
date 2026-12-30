// Hugo builds, serves and exports Hugo sites, by default reveal.js
// presentations with the reveal-hugo theme.
//
// Hugo and the default theme are pinned, because Hugo removes deprecated
// functions in minor releases and the theme does not always keep up. What the
// theme still gets wrong for the pinned Hugo is patched after vendoring, see
// theme.go.
package main

import (
	"dagger/hugo/internal/dagger"
)

// defaultHugoVersion is used when hugoVersion is empty. Keep it in step with
// the +default of New, which has to be a literal.
//
// renovate: datasource=github-releases depName=gohugoio/hugo extractVersion=^v(?<version>.*)$
const defaultHugoVersion = "0.173.1"

type Hugo struct {
	// +private
	HugoVersion string
}

func New(
	// Hugo version, a tag of ghcr.io/gohugoio/hugo without the leading v.
	// 0.156.0 is the oldest one the patched default theme supports
	// +optional
	// renovate: datasource=github-releases depName=gohugoio/hugo extractVersion=^v(?<version>.*)$
	// +default="0.173.1"
	hugoVersion string,
) *Hugo {
	if hugoVersion == "" {
		hugoVersion = defaultHugoVersion
	}
	return &Hugo{HugoVersion: hugoVersion}
}

// container returns the official Hugo image, which brings hugo, go and git.
// It runs as root because mounted site directories belong to root.
func (m *Hugo) container() *dagger.Container {
	return dag.Container().
		From("ghcr.io/gohugoio/hugo:v" + m.HugoVersion).
		WithUser("root")
}

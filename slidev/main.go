// Slidev module: scaffold, serve, build and export Slidev decks from a single
// slides.md (+ optional style.css) without keeping generated artifacts in git.
package main

import "dagger/slidev/internal/dagger"

// defaultSlidevVersion is used when slidevVersion is empty. Keep it in step
// with the +default of New, which has to be a literal.
//
// renovate: datasource=npm depName=@slidev/cli
const defaultSlidevVersion = "53.5.2"

// nodeVersion is the tag of the node image, without the -alpine suffix.
//
// renovate: datasource=node-version depName=node
const nodeVersion = "26.15.1"

// renovate: datasource=npm depName=pnpm
const pnpmVersion = "12.30.1"

// renovate: datasource=npm depName=vue
const vueVersion = "3.5.48"

// defaultTheme repeats the +default of the theme parameters.
const defaultTheme = "@slidev/theme-default"

// defaultThemeVersion pins defaultTheme.
//
// renovate: datasource=npm depName=@slidev/theme-default
const defaultThemeVersion = "0.25.0"

// playwrightVersion is both the npm package and the image Export runs in. The
// image ships the browsers of exactly this version, so they must not differ.
//
// renovate: datasource=npm depName=playwright-chromium
const playwrightVersion = "1.66.1"

type Slidev struct {
	// +private
	SlidevVersion string
}

func New(
	// Version of @slidev/cli and @slidev/addon-comark, 53.5.0 or later
	// +optional
	// renovate: datasource=npm depName=@slidev/cli
	// +default="53.5.2"
	slidevVersion string,
) *Slidev {
	if slidevVersion == "" {
		slidevVersion = defaultSlidevVersion
	}
	return &Slidev{SlidevVersion: slidevVersion}
}

// container returns the Node.js container for everything but Export.
func (m *Slidev) container() *dagger.Container {
	return withPnpm(dag.Container().
		From("node:" + nodeVersion + "-alpine").
		WithExec([]string{"apk", "add", "--no-cache", "git"}))
}

// exportContainer returns the Playwright image. Export needs Chromium, which
// Playwright does not support on Alpine; the image brings it with its system
// libraries and fonts.
func (m *Slidev) exportContainer() *dagger.Container {
	return withPnpm(dag.Container().
		From("mcr.microsoft.com/playwright:v" + playwrightVersion + "-noble"))
}

func withPnpm(ctr *dagger.Container) *dagger.Container {
	return ctr.
		WithExec([]string{"npm", "install", "-g", "pnpm@" + pnpmVersion}).
		WithEnvVariable("npm_config_node_linker", "hoisted")
}

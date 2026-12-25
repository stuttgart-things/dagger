package main

import (
	"strings"

	"dagger/hugo/internal/dagger"
)

const (
	// defaultTheme repeats the +default of the theme parameters.
	defaultTheme = "github.com/joshed-io/reveal-hugo"
	// defaultThemeVersion pins defaultTheme. The theme has no usable releases,
	// so this is the pseudo-version of a commit on its default branch.
	defaultThemeVersion = "v0.0.0-20260519124615-94e8660849de"
)

// vendorThemeScript vendors the theme unless the site already brings it, and
// replaces what reveal-hugo uses but current Hugo has removed:
//   - .Site.AllPages (removed after 0.156): .Site.Pages covers the site itself
//   - .Site.Author (removed in 0.157): only older theme versions use it
//   - .Site.Data (deprecated in 0.156): hugo.Data
//
// All replacements are idempotent.
const vendorThemeScript = `set -eu
if [ ! -d "_vendor/${THEME_PATH}" ]; then
  hugo mod get "${THEME_REF}"
  hugo mod vendor
fi
if [ -d "_vendor/${THEME_PATH}/layouts" ]; then
  find "_vendor/${THEME_PATH}/layouts" -name '*.html' -exec sed -i \
    -e 's/\.Site\.AllPages/.Site.Pages/g' \
    -e 's/\.Site\.Author\.name/site.Title/g' \
    -e 's/\.Page\.Site\.Data/hugo.Data/g' {} +
fi
`

// splitTheme returns the module path of a theme and the reference to fetch.
// A theme may carry a version (path@version); the default theme is pinned.
func splitTheme(theme string) (path, ref string) {
	if theme == "" {
		theme = defaultTheme
	}
	path, _, versioned := strings.Cut(theme, "@")
	if !versioned && path == defaultTheme {
		return path, path + "@" + defaultThemeVersion
	}
	return path, theme
}

// withVendoredTheme vendors and patches the theme in the working directory.
func withVendoredTheme(ctr *dagger.Container, theme string) *dagger.Container {
	path, ref := splitTheme(theme)
	return ctr.
		WithEnvVariable("THEME_PATH", path).
		WithEnvVariable("THEME_REF", ref).
		WithExec([]string{"sh", "-c", vendorThemeScript})
}

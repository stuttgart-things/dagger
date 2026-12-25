package main

import (
	"dagger/slidev/internal/dagger"
	"strings"
)

// InitDeck scaffolds a Slidev project from a single slides.md (+ optional
// style.css), installs @slidev/cli plus the chosen theme and any addons,
// and returns the populated /deck directory.
//
// `extras` is an optional directory overlaid on /deck/ between dependency
// install and the final slides.md/style.css writes. Use it to ship
// additional files the deck needs at runtime — e.g. partials referenced via
// `src: ./slides/...` includes, components/, public/ assets, or setup/.
// The explicit `slides` and `style` files always win over what the overlay
// brings.
func (m *Slidev) InitDeck(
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
) *dagger.Directory {
	return m.installDeck(m.container(), slides, style, theme, addons, extras, nil).
		Directory("/deck")
}

// installDeck is the shared scaffolding pipeline used by InitDeck, Build,
// Serve and Export. It is lowercase so the Dagger SDK does not expose it as
// a module function — callers pass in the base container (which can be
// further configured, e.g. with Chromium for Export) and any extra dev
// dependencies to install alongside @slidev/cli.
func (m *Slidev) installDeck(
	ctr *dagger.Container,
	slides *dagger.File,
	style *dagger.File,
	theme string,
	addons []string,
	extras *dagger.Directory,
	extraDev []string,
) *dagger.Container {
	if theme == "" || theme == defaultTheme {
		theme = defaultTheme + "@" + defaultThemeVersion
	}

	pkgs := append([]string{
		"pnpm", "add",
		"@slidev/cli@" + m.SlidevVersion,
		// Slidev 53 moved MDC syntax (`mdc: true`) to this addon and refuses to
		// build such decks without it.
		"@slidev/addon-comark@" + m.SlidevVersion,
		"vue@" + vueVersion,
		theme,
	}, addons...)

	c := ctr.WithWorkdir("/deck").
		WithExec([]string{"pnpm", "init"}).
		WithExec(pkgs)

	if len(extraDev) > 0 {
		devPkgs := append([]string{"pnpm", "add", "-D", "--ignore-scripts"}, extraDev...)
		c = c.WithExec(devPkgs)
	}

	if extras != nil {
		c = c.WithDirectory(".", extras)
	}

	c = c.WithFile("slides.md", slides)

	if style != nil {
		c = c.WithFile("style.css", style)
	}

	return c
}

// themeArgs makes slidev use the theme that was installed. Without it a deck
// that does not name the theme itself falls back to the default theme, which
// is then missing. The default needs no argument, so a deck can still pick
// another theme that comes in through addons.
func themeArgs(theme string) []string {
	if theme == "" || theme == defaultTheme {
		return nil
	}
	// Drop a version, but keep the @ of the npm scope.
	if at := strings.LastIndex(theme, "@"); at > 0 {
		theme = theme[:at]
	}
	return []string{"--theme", theme}
}

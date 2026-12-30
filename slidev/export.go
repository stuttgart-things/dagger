package main

import (
	"dagger/slidev/internal/dagger"
	"fmt"
)

// Export runs `slidev export` to produce a printable artifact from the deck:
// a single PDF (default), a PPTX file, or a directory of PNGs (one per slide).
//
// Export runs in the Playwright image, which brings headless Chromium.
//
// Returns the directory holding the export output: a single `slides-export.<format>`
// file for pdf/pptx, or one `<n>.png` per slide for png.
func (m *Slidev) Export(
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
	// +default="pdf"
	// pdf, pptx or png
	format string,
	// +optional
	withClicks bool,
	// +optional
	dark bool,
) (*dagger.Directory, error) {
	switch format {
	case "pdf", "pptx", "png":
	default:
		return nil, fmt.Errorf("invalid format %q: use pdf, pptx or png", format)
	}

	output := "/deck/out/slides-export." + format
	if format == "png" {
		output = "/deck/out"
	}

	args := []string{
		"pnpm", "exec", "slidev", "export", "slides.md",
		"--format", format,
		"--output", output,
	}
	args = append(args, themeArgs(theme)...)
	if withClicks {
		args = append(args, "--with-clicks")
	}
	if dark {
		args = append(args, "--dark")
	}

	return m.installDeck(m.exportContainer(), slides, style, theme, addons, extras,
		[]string{"playwright-chromium@" + playwrightVersion}).
		WithExec([]string{"mkdir", "-p", "/deck/out"}).
		WithExec(args).
		Directory("/deck/out"), nil
}

package main

import (
	"dagger/slidev/internal/dagger"
	"fmt"
	"strconv"
)

// Serve runs `slidev` as a long-lived service bound to 0.0.0.0 on the given
// port. Inputs mirror InitDeck so the caller only ships markdown + css.
func (m *Slidev) Serve(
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
	// +default="3030"
	port string,
) (*dagger.Service, error) {
	portNum, err := strconv.Atoi(port)
	if err != nil {
		return nil, fmt.Errorf("invalid port %q: %w", port, err)
	}

	return m.installDeck(m.container(), slides, style, theme, addons, extras, nil).
		WithExposedPort(portNum).
		AsService(dagger.ContainerAsServiceOpts{
			Args: append([]string{
				"pnpm", "exec", "slidev", "slides.md",
				"--port", port,
				"--remote",
			}, themeArgs(theme)...),
		}), nil
}

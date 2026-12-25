package main

import (
	"dagger/hugo/internal/dagger"
	"fmt"
	"strconv"
)

// Serve runs the Hugo development server for a site
func (m *Hugo) Serve(
	// Hugo configuration (hugo.toml)
	config *dagger.File,
	// Content directory
	content *dagger.Directory,
	// The project name
	// +optional
	// +default="hugo"
	name string,
	// The base url to use
	// +optional
	// +default="0.0.0.0"
	baseURL string,
	// The Port to use
	// +optional
	// +default="1313"
	port string,
	// The Theme to use, as a Hugo module path with an optional @version
	// +optional
	// +default="github.com/joshed-io/reveal-hugo"
	theme string,
) (*dagger.Service, error) {
	portNumber, err := strconv.Atoi(port)
	if err != nil {
		return nil, fmt.Errorf("invalid port %q: %w", port, err)
	}

	return m.container().
		WithDirectory("/src", m.InitSite(name, config, content, theme)).
		WithWorkdir("/src").
		WithExposedPort(portNumber).
		AsService(dagger.ContainerAsServiceOpts{
			Args: []string{
				"hugo", "server",
				"--bind", baseURL,
				"--baseURL", baseURL,
				"--port", port,
			},
		}), nil
}

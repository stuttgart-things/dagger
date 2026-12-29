// Dependencies finds outdated dependencies: Ansible collections in a
// requirements file, which it can also update, and everything Renovate knows,
// as a dry run.
//
// All functions compare with what is published right now, so nothing is cached.
package main

type Dependencies struct {
	// +private
	RenovateVersion string
	// +private
	GalaxyURL string
}

func New(
	// Version of Renovate
	// renovate: datasource=docker depName=renovate/renovate
	// +optional
	// +default="45.57.0"
	renovateVersion string,
	// Ansible Galaxy server
	// +optional
	// +default="https://galaxy.ansible.com"
	galaxyUrl string,
) *Dependencies {
	return &Dependencies{RenovateVersion: renovateVersion, GalaxyURL: galaxyUrl}
}

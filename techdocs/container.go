package main

import "dagger/techdocs/internal/dagger"

const (
	// renovate: datasource=pypi depName=mkdocs-techdocs-core
	techdocsCoreVersion = "2.0.0"
	// renovate: datasource=npm depName=@techdocs/cli
	techdocsCliVersion = "1.15.1"
	// renovate: datasource=docker depName=python
	pythonVersion = "3.15.3-slim-trixie"
	// renovate: datasource=docker depName=node
	nodeVersion = "24.24.0-trixie-slim"
)

// container returns Python with mkdocs, and Node.js with techdocs-cli.
func (m *Techdocs) container() *dagger.Container {
	const (
		node    = "/usr/local/bin/node"
		modules = "/usr/local/lib/node_modules"
	)
	nodeImage := dag.Container().From("node:" + nodeVersion)

	return dag.Container().
		From("python:"+pythonVersion).
		WithExec([]string{"pip", "install", "--no-cache-dir", "--root-user-action=ignore",
			"mkdocs-techdocs-core==" + techdocsCoreVersion}).
		WithFile(node, nodeImage.File(node)).
		WithDirectory(modules, nodeImage.Directory(modules)).
		WithExec([]string{"node", modules + "/npm/bin/npm-cli.js", "install", "--global", "--no-fund", "--no-audit",
			"@techdocs/cli@" + techdocsCliVersion})
}

// Release runs semantic-release for a Git repository and deletes release tags.
//
// Both functions depend on the state of the remote repository and change it,
// so nothing is cached: a cached call would report a release that was never
// made.
package main

type Release struct {
	// Version of semantic-release
	SemanticReleaseVersion string
}

func New(
	// Version of semantic-release. The plugins and Node.js are pinned to match
	// renovate: datasource=npm depName=semantic-release
	// +optional
	// +default="26.0.3"
	semanticReleaseVersion string,
) *Release {
	return &Release{SemanticReleaseVersion: semanticReleaseVersion}
}

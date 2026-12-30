package main

import (
	"context"
	"dagger/release/internal/dagger"
)

// requireRemoteRef fails if origin does not have the ref $1. Some servers
// accept the deletion of an unknown ref, so a typo would look like a success.
const requireRemoteRef = `
git ls-remote --exit-code origin "$1" && exit 0
rc=$?
test $rc -ne 2 || echo "$1 does not exist on origin" >&2
exit $rc
`

// DeleteTag deletes a tag from the remote "origin" and returns the repository
// without it. GitHub turns a release of that tag into a draft.
// +cache="session"
func (m *Release) DeleteTag(
	ctx context.Context,
	// Tag to delete, e.g. v1.0.0
	releaseTag string,
	// Repository with the remote "origin", including .git
	src *dagger.Directory,
	// Git config that grants write access to the remote
	gitConfig *dagger.Secret,
) (*dagger.Directory, error) {
	ref := "refs/tags/" + releaseTag

	ctr, err := uncached(m.container().
		WithMountedSecret("/root/.gitconfig", gitConfig).
		WithMountedDirectory("/repo", src).
		WithWorkdir("/repo")).
		WithExec([]string{"sh", "-c", requireRemoteRef, "sh", ref}).
		WithExec([]string{"git", "push", "origin", "--delete", ref}).
		WithExec([]string{"git", "update-ref", "-d", ref}).
		Sync(ctx)
	if err != nil {
		return nil, err
	}

	return ctr.Directory("/repo"), nil
}

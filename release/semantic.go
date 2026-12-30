package main

import (
	"context"
	"dagger/release/internal/dagger"
)

// githubCredentials makes git send the token to github.com, also for SSH
// remotes. A credential helper reads it from the environment on every use, so
// it ends up neither in a remote URL nor in .git/config.
const githubCredentials = `
git config --global credential.https://github.com.helper \
  '!f() { test "$1" = get || exit 0; echo username=x-access-token; echo "password=$(printenv "$RELEASE_TOKEN_NAME")"; }; f'
git config --global --add url.https://github.com/.insteadOf git@github.com:
git config --global --add url.https://github.com/.insteadOf ssh://git@github.com/
`

// Semantic runs semantic-release: first as a dry run, then for real, unless
// only the dry run is wanted. Returns the output of both runs.
// +cache="never"
func (m *Release) Semantic(
	ctx context.Context,
	// Repository to release, including .git with all tags
	src *dagger.Directory,
	// Environment variable that semantic-release reads the token from
	// +optional
	// +default="GITHUB_TOKEN"
	tokenName string,
	// Only do the dry run
	// +optional
	// +default=false
	dryRunOnly bool,
	// Token for pushing and for creating the release
	// +optional
	token *dagger.Secret,
) (string, error) {
	ctr := m.container().
		WithMountedDirectory("/src", src).
		WithWorkdir("/src")

	if token != nil {
		ctr = ctr.
			WithSecretVariable(tokenName, token).
			WithEnvVariable("RELEASE_TOKEN_NAME", tokenName).
			WithExec([]string{"sh", "-ec", githubCredentials})
	}

	ctr = uncached(ctr)

	dryRun, err := ctr.
		WithExec([]string{"semantic-release", "--dry-run"}).
		Stdout(ctx)
	if err != nil {
		return "", err
	}

	if dryRunOnly {
		return dryRun + "\n\nONLY DRYRUN WAS EXECUTED", nil
	}

	releaseRun, err := ctr.
		WithExec([]string{"semantic-release", "--debug", "--no-ci"}).
		Stdout(ctx)
	if err != nil {
		return "", err
	}

	return dryRun + "\n\n" + releaseRun, nil
}

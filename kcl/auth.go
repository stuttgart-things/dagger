package main

import (
	"context"
	"dagger/kcl/internal/dagger"
	"errors"
	"fmt"
	"strings"
)

// registryAuth carries the credentials of a push, so the render in front of it
// can use them too: kcl pulls its dependencies while it renders, and ghcr.io
// throttles anonymous pulls (stuttgart-things/dagger#391).
type registryAuth struct {
	registry     string
	userName     string
	user         *dagger.Secret
	passwordName string
	password     *dagger.Secret
	plainHttp    bool
}

// newRegistryAuth returns nil without credentials, which is an anonymous push.
func newRegistryAuth(address, userName string, user *dagger.Secret, passwordName string, password *dagger.Secret, plainHttp bool) (*registryAuth, error) {
	if (user == nil) != (password == nil) {
		return nil, errors.New("a login needs both a user and a password")
	}
	if user == nil {
		return nil, nil
	}
	return &registryAuth{registryHost(address), userName, user, passwordName, password, plainHttp}, nil
}

// renovate: datasource=docker depName=ghcr.io/oras-project/oras
const orasVersion = "v1.5.0"

// oras returns a container with oras.
func oras() *dagger.Container {
	return dag.Container().From("ghcr.io/oras-project/oras:" + orasVersion)
}

// login logs in with oras, for kcl too: kcl reads the same file, but since
// v0.12.8 its own login refuses to store credentials for a registry with TLS.
func (a *registryAuth) login(ctr *dagger.Container) *dagger.Container {
	if a == nil {
		return ctr
	}
	command := "oras login"
	if a.plainHttp {
		command += " --plain-http"
	}
	return ctr.
		WithFile("/usr/local/bin/oras", oras().File("/bin/oras")).
		WithSecretVariable(a.userName, a.user).
		WithSecretVariable(a.passwordName, a.password).
		WithExec([]string{"sh", "-c", fmt.Sprintf(`%s "$1" -u "$%s" -p "$%s"`, command, a.userName, a.passwordName), "login", a.registry})
}

// registryHost returns the host of an OCI address, e.g. ghcr.io for
// oci://ghcr.io/org/repo.
func registryHost(address string) string {
	host, _, _ := strings.Cut(strings.TrimPrefix(address, "oci://"), "/")
	return host
}

// renderRetryDelaySeconds is the backoff unit between render attempts; tests
// set it to zero.
var renderRetryDelaySeconds = 5

// renderAttempts is how often a rate-limited render is tried in total. Eight
// with the linear backoff wait up to ~2 min: the 429s of 2026-09-29 were
// intermittent per request, with or without a login, so persistence is what
// gets through.
const renderAttempts = 8

// withRegistryRetry returns the arguments to run args again after a registry
// rate limit (HTTP 429 / toomanyrequests), with a linear backoff. Any other
// failure fails at once, and stderr is always passed through.
func withRegistryRetry(args []string) []string {
	script := fmt.Sprintf(`attempt=1
while :; do
  if "$@" 2>/tmp/kcl-run.err; then cat /tmp/kcl-run.err >&2; exit 0; fi
  cat /tmp/kcl-run.err >&2
  if [ "$attempt" -ge %[1]d ] || ! grep -qE '429|toomanyrequests' /tmp/kcl-run.err; then exit 1; fi
  echo "registry rate limit, retrying in $((attempt * %[2]d))s (attempt $attempt of %[1]d)" >&2
  sleep $((attempt * %[2]d))
  attempt=$((attempt + 1))
done`, renderAttempts, renderRetryDelaySeconds)
	return append([]string{"sh", "-c", script, "retry"}, args...)
}

// syncRender runs kcl now, so a failure is reported by the render, with the
// message of kcl, and not by whatever uses its output later.
func syncRender(ctx context.Context, ctr *dagger.Container) (*dagger.Container, error) {
	ctr, err := ctr.Sync(ctx)
	if err == nil {
		return ctr, nil
	}
	var failed *dagger.ExecError
	if errors.As(err, &failed) {
		if message := strings.TrimSpace(failed.Stderr); message != "" {
			return nil, fmt.Errorf("kcl run failed: %s", message)
		}
	}
	return nil, fmt.Errorf("kcl run failed: %w", err)
}

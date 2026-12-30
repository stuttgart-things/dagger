// Trivy scans images and directories for vulnerabilities and secrets, and
// writes bills of materials.
package main

import (
	"context"
	"dagger/trivy/internal/dagger"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Trivy struct{}

// container returns a container with trivy. It is logged in to the registry of
// the image, if there are credentials.
func container(ctx context.Context, version string, user, password *dagger.Secret) (*dagger.Container, error) {
	if (user == nil) != (password == nil) {
		return nil, errors.New("the login for a registry needs both a user and a password")
	}

	image := "ghcr.io/aquasecurity/trivy:" + strings.TrimPrefix(version, "v")
	ctr, err := retry(ctx, "pull of "+image, func() (*dagger.Container, error) {
		return dag.Container().From(image).Sync(ctx)
	})
	if err != nil {
		return nil, err
	}
	if user != nil {
		ctr = ctr.
			WithSecretVariable("TRIVY_USERNAME", user).
			WithSecretVariable("TRIVY_PASSWORD", password)
	}
	return ctr, nil
}

// trivy runs trivy and returns the file it writes. It never comes from the
// cache: tags move, and there are new vulnerabilities every day.
func trivy(ctx context.Context, ctr *dagger.Container, output string, args ...string) (*dagger.File, error) {
	// The volume keeps the database of vulnerabilities, trivy updates it.
	// Locked, because trivy fails if another scan uses it at the same time.
	ctr = ctr.WithMountedCache("/root/.cache/trivy", dag.CacheVolume("trivy"), dagger.ContainerWithMountedCacheOpts{
		Sharing: dagger.CacheSharingModeLocked,
	})
	command := append([]string{"trivy", args[0], "--quiet", "--output", output}, args[1:]...)

	return retry(ctx, "trivy "+args[0], func() (*dagger.File, error) {
		file, err := ctr.
			WithEnvVariable("CACHE_BUSTER", time.Now().Format(time.RFC3339Nano)).
			WithExec(command).
			File(output).
			Sync(ctx)
		var failed *dagger.ExecError
		if errors.As(err, &failed) {
			return nil, fmt.Errorf("trivy %s failed: %s", args[0], strings.TrimSpace(failed.Stderr))
		}
		return file, err
	})
}

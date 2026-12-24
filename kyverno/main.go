package main

import (
	"context"
	"dagger/kyverno/internal/dagger"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Kyverno struct{}

// defaultKyvernoVersion is the CLI release used when kyvernoVersion is empty.
// Keep it in step with the +default annotations below, which have to be
// literals.
const defaultKyvernoVersion = "1.20.0"

// Validate runs `kyverno apply` over a directory of policies and a directory of
// resources and returns the result table.
//
// A resource that violates a policy is an error, and the error carries the
// table, so the caller sees which policy refused what.
func (m *Kyverno) Validate(
	ctx context.Context,
	// Directory holding the policies
	policy *dagger.Directory,
	// Directory holding the resources to check
	resource *dagger.Directory,
	// File holding PolicyExceptions to take into account; several can share it
	// as separate YAML documents
	// +optional
	exceptions *dagger.File,
	// Kyverno CLI release; match it to the Kyverno running on the cluster
	// +optional
	// +default="1.20.0"
	kyvernoVersion string,
) (string, error) {
	ctr := m.container(kyvernoVersion).
		WithMountedDirectory("/policy", policy).
		WithMountedDirectory("/resource", resource)

	cmd := []string{"apply", "/policy", "--resource", "/resource", "--table", "--remove-color"}
	if exceptions != nil {
		ctr = ctr.WithMountedFile("/exceptions.yaml", exceptions)
		cmd = append(cmd, "--exceptions", "/exceptions.yaml")
	}

	return run(ctx, ctr, "apply", cmd)
}

// Test runs `kyverno test` over a directory holding kyverno-test.yaml files and
// the policies and resources they name, and returns the result table.
//
// Validate answers "do these resources pass these policies?". Test answers the
// question every policy change raises: does the policy still refuse what it
// must refuse, and still admit what it must admit? A policy that admits
// everything passes Validate against good resources forever; it fails a test
// that expects a refusal.
//
// Any result that does not match its expectation is an error, and so is a path
// without a single kyverno-test.yaml (--require-tests): a run over the wrong
// directory must not pass by testing nothing. The error carries the table.
//
// Policies that verify image signatures reach the registry and Rekor during
// the test, so their results depend on what is published at the time: a
// signed fixture image has to stay in its registry. For the same reason the
// test is never answered from cache.
// +cache="never"
func (m *Kyverno) Test(
	ctx context.Context,
	// Directory holding kyverno-test.yaml files and the files they name
	src *dagger.Directory,
	// Path inside src to search for kyverno-test.yaml files
	// +optional
	// +default="."
	path string,
	// Kyverno CLI release; match it to the Kyverno running on the cluster
	// +optional
	// +default="1.20.0"
	kyvernoVersion string,
	// Fail on deprecation warnings, such as the one every kyverno.io/v1
	// ClusterPolicy draws from CLI 1.19. Needs a CLI of 1.19 or later; 1.20
	// refuses those policies outright.
	// +optional
	// +default=false
	warningsAsErrors bool,
) (string, error) {
	cmd := []string{"test", path, "--require-tests", "--remove-color"}
	if warningsAsErrors {
		cmd = append(cmd, "--warnings-as-errors")
	}

	ctr := m.container(kyvernoVersion).
		WithMountedDirectory("/src", src).
		WithWorkdir("/src").
		// CACHE_BUSTER forces a fresh run: a verdict on an image signature
		// is only as current as the registry state it was checked against.
		WithEnvVariable("CACHE_BUSTER", strconv.FormatInt(time.Now().UnixNano(), 10))

	return run(ctx, ctr, "test", cmd)
}

// Version returns the output of `kyverno version`.
func (m *Kyverno) Version(
	ctx context.Context,
	// Kyverno CLI release
	// +optional
	// +default="1.20.0"
	kyvernoVersion string,
) (string, error) {
	return run(ctx, m.container(kyvernoVersion), "version", []string{"version"})
}

// run executes a Kyverno CLI command. On failure the error carries both
// streams, because the CLI prints its result table to stdout.
func run(ctx context.Context, ctr *dagger.Container, name string, cmd []string) (string, error) {
	out, err := ctr.
		WithExec(cmd, dagger.ContainerWithExecOpts{UseEntrypoint: true}).
		Stdout(ctx)
	if err != nil {
		var execErr *dagger.ExecError
		if errors.As(err, &execErr) {
			return "", fmt.Errorf("kyverno %s failed: %s\n%s",
				name, strings.TrimSpace(execErr.Stderr), execErr.Stdout)
		}
		return "", fmt.Errorf("kyverno %s failed: %w", name, err)
	}

	return out, nil
}

// container returns Kyverno's own release image, which holds nothing but the
// CLI and the CA certificates. Every release has one, so any version can be
// pinned.
func (m *Kyverno) container(kyvernoVersion string) *dagger.Container {
	return dag.Container().From(kyvernoImage(kyvernoVersion))
}

// kyvernoImage returns the image of a Kyverno CLI release. Its tags are
// v-prefixed; a bare "1.19.1" is accepted as well.
func kyvernoImage(version string) string {
	if version == "" {
		version = defaultKyvernoVersion
	}
	if version[0] >= '0' && version[0] <= '9' {
		version = "v" + version
	}
	return "ghcr.io/kyverno/kyverno-cli:" + version
}

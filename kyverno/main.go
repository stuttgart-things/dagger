package main

import (
	"context"
	"dagger/kyverno/internal/dagger"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"
)

type Kyverno struct{}

// defaultKyvernoVersion is the CLI release used when kyvernoVersion is empty.
// Keep it in step with the +default annotations below, which have to be
// literals.
// renovate: datasource=docker depName=ghcr.io/kyverno/kyverno-cli
const defaultKyvernoVersion = "v1.20.0"

// Validate runs `kyverno apply` over a directory of policies and a directory of
// resources and returns the result table.
//
// A resource that violates a policy is an error, and the error carries the
// table, so the caller sees which policy refused what. It is also an error when
// there is no policy or no resource: a check of nothing must not pass.
//
// Kyverno itself reads only the top level of a directory of resources and
// silently skips the rest, so every file is passed to it by name.
//
// The result never comes from the cache, because a policy can ask a registry.
// +cache="never"
func (m *Kyverno) Validate(
	ctx context.Context,
	// Directory holding the policies
	policy *dagger.Directory,
	// Directory holding the resources to check, in .yaml, .yml and .json files
	// at any depth. Skipped are kustomization files and hidden directories
	resource *dagger.Directory,
	// File holding PolicyExceptions to take into account; several can share it
	// as separate YAML documents
	// +optional
	exceptions *dagger.File,
	// Kyverno CLI release; match it to the Kyverno running on the cluster
	// +optional
	// renovate: datasource=docker depName=ghcr.io/kyverno/kyverno-cli
	// +default="v1.20.0"
	kyvernoVersion string,
) (string, error) {
	files, err := resource.Glob(ctx, "**")
	if err != nil {
		return "", err
	}
	manifests := manifestFiles(files)
	if len(manifests) == 0 {
		return "", errors.New("the directory of resources has no .yaml, .yml or .json file, so nothing would be checked")
	}

	ctr, err := m.container(ctx, kyvernoVersion)
	if err != nil {
		return "", err
	}
	ctr = ctr.
		WithMountedDirectory("/policy", policy).
		WithMountedDirectory("/resource", resource)

	cmd := []string{"apply", "/policy", "--table", "--remove-color"}
	for _, manifest := range manifests {
		// The flag takes a list in CSV, so a comma in a name needs quotes.
		cmd = append(cmd, "--resource", `"/resource/`+strings.ReplaceAll(manifest, `"`, `""`)+`"`)
	}
	if exceptions != nil {
		ctr = ctr.WithMountedFile("/exceptions.yaml", exceptions)
		cmd = append(cmd, "--exceptions", "/exceptions.yaml")
	}

	out, err := run(ctx, ctr, "apply", cmd)
	if err != nil {
		return "", err
	}
	return out, checkedSomething(out)
}

// manifestFiles returns the files that can hold resources. Kustomization files
// are no resources of a cluster, and have no name, on which Kyverno panics.
func manifestFiles(files []string) []string {
	var manifests []string
	for _, file := range files {
		base := strings.ToLower(path.Base(file))
		extension := path.Ext(base)
		if extension != ".yaml" && extension != ".yml" && extension != ".json" {
			continue
		}
		if strings.TrimSuffix(base, extension) == "kustomization" || strings.HasPrefix("/"+file, "/.") || strings.Contains(file, "/.") {
			continue
		}
		manifests = append(manifests, file)
	}
	return manifests
}

// applied matches what Kyverno says before it prints its table.
var applied = regexp.MustCompile(`Applying (\d+) policy rule\(s\) to (\d+) resource\(s\)`)

// checkedSomething returns an error if Kyverno had no policy or no resource. It
// reports success in both cases.
func checkedSomething(out string) error {
	counts := applied.FindStringSubmatch(out)
	switch {
	case counts == nil:
		return fmt.Errorf("kyverno does not say how many resources it has checked:\n%s", out)
	case counts[1] == "0":
		return errors.New("no policy found, so nothing was checked")
	case counts[2] == "0":
		return errors.New("no resource found, so nothing was checked")
	}
	return nil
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
	// renovate: datasource=docker depName=ghcr.io/kyverno/kyverno-cli
	// +default="v1.20.0"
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

	ctr, err := m.container(ctx, kyvernoVersion)
	if err != nil {
		return "", err
	}
	ctr = ctr.
		WithMountedDirectory("/src", src).
		WithWorkdir("/src")

	return run(ctx, ctr, "test", cmd)
}

// Version returns the output of `kyverno version`.
func (m *Kyverno) Version(
	ctx context.Context,
	// Kyverno CLI release
	// +optional
	// renovate: datasource=docker depName=ghcr.io/kyverno/kyverno-cli
	// +default="v1.20.0"
	kyvernoVersion string,
) (string, error) {
	ctr, err := m.container(ctx, kyvernoVersion)
	if err != nil {
		return "", err
	}
	return run(ctx, ctr, "version", []string{"version"})
}

// run executes a Kyverno CLI command, and again after a transient error, e.g.
// of a registry. A violated policy or a failed test is not one. On failure the
// error carries both streams, because the CLI prints its result table to stdout.
//
// CACHE_BUSTER forces a fresh run: a verdict on an image signature is only as
// current as the registry state it was checked against.
func run(ctx context.Context, ctr *dagger.Container, name string, cmd []string) (string, error) {
	return retry(ctx, "kyverno "+name, func() (string, error) {
		out, err := ctr.
			WithEnvVariable("CACHE_BUSTER", time.Now().Format(time.RFC3339Nano)).
			WithExec(cmd, dagger.ContainerWithExecOpts{UseEntrypoint: true}).
			Stdout(ctx)
		var execErr *dagger.ExecError
		if errors.As(err, &execErr) {
			return "", fmt.Errorf("kyverno %s failed: %s\n%s",
				name, strings.TrimSpace(execErr.Stderr), execErr.Stdout)
		}
		if err != nil {
			return "", fmt.Errorf("kyverno %s failed: %w", name, err)
		}
		return out, nil
	})
}

// container returns Kyverno's own release image, which holds nothing but the
// CLI and the CA certificates. Every release has one, so any version can be
// pinned. The pull is repeated after a transient error.
func (m *Kyverno) container(ctx context.Context, kyvernoVersion string) (*dagger.Container, error) {
	image := kyvernoImage(kyvernoVersion)
	return retry(ctx, "pull of "+image, func() (*dagger.Container, error) {
		return dag.Container().From(image).Sync(ctx)
	})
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

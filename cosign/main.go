// Cosign module for keyless signing, attestation and verification
//
// This module signs container images and OCI artefacts by digest with
// Sigstore's cosign, attaches predicates such as a CycloneDX SBOM as signed
// attestations, and verifies both against an OIDC issuer and an identity.
//
// Signing is keyless: cosign gets a short-lived certificate from Fulcio for the
// identity in an OIDC token, and the signature is recorded in Rekor. The token
// is requested by the calling repository's own workflow and handed in as a
// secret, so the identity in the certificate is that repository's workflow and
// not a shared template's.
//
// Verification needs no token and no local cosign install, so anyone can check
// an artefact by hand.

package main

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"dagger/cosign/internal/dagger"
)

// Cosign signs, attests and verifies OCI artefacts with a pinned cosign release
type Cosign struct{}

// defaultCosignVersion is the cosign release used when cosignVersion is empty.
// Keep it in step with the +default annotations, which have to be literals.
//
// It stays on 2.x on purpose, also in renovate.json. Kyverno does not find what
// cosign 3 writes by default in every registry:
// https://github.com/kyverno/kyverno/issues/16664
// renovate: datasource=docker depName=gcr.io/projectsigstore/cosign
const defaultCosignVersion = "v2.6.6"

// renovate: datasource=docker depName=debian
const debianVersion = "13.8-slim"

// identityMismatch is how cosign says that a signature or attestation exists
// but was made by an identity (or issuer) other than the one asked for.
const identityMismatch = "none of the expected identities matched"

// digestRef matches a reference pinned to a digest, with or without a tag in
// front of it. A tag does not end up in what is signed: cosign's payload names
// the repository and the digest only.
var digestRef = regexp.MustCompile(`@sha256:[0-9a-f]{64}$`)

// cosignImage returns the image of a cosign release. Its tags are v-prefixed;
// a bare "2.6.6" is accepted as well.
func cosignImage(version string) string {
	if version == "" {
		version = defaultCosignVersion
	}
	if version[0] >= '0' && version[0] <= '9' {
		version = "v" + version
	}
	return "gcr.io/projectsigstore/cosign:" + version
}

// registryAuth is what cosign needs to read or write the signature and
// attestation images stored next to an artefact.
type registryAuth struct {
	// registry to log in to; derived from the reference when empty
	registry string
	username string
	password *dagger.Secret
}

// container returns Debian with the cosign binary of the given release,
// set up to log in to ref's registry when auth carries credentials.
//
// The binary is copied out of cosign's release image, so the version does not
// depend on the day the container is built.
//
// The images are pulled here, and again after a transient error. A failed pull
// decides nothing yet, so this can never turn a refusal into a pass.
func (m *Cosign) container(ctx context.Context, cosignVersion string, auth registryAuth, ref string) (*dagger.Container, error) {
	image := cosignImage(cosignVersion)
	fmt.Println("Using", image)

	ctr, err := retryPull(ctx, "pull of "+image, func() (*dagger.Container, error) {
		// Debian has a shell, which the registry login runs in, but no CA
		// certificates.
		const certificates = "/etc/ssl/certs/ca-certificates.crt"
		release := dag.Container().From(image)
		return dag.Container().
			From("debian:"+debianVersion).
			WithFile(certificates, release.File(certificates)).
			WithFile("/usr/bin/cosign", release.File("/ko-app/cosign"), dagger.ContainerWithFileOpts{Permissions: 0o755}).
			Sync(ctx)
	})
	if err != nil {
		return nil, err
	}

	ctr = ctr.
		WithMountedTemp("/cosign-auth").
		WithEnvVariable("DOCKER_CONFIG", "/cosign-auth")

	if auth.username == "" || auth.password == nil { // pragma: allowlist secret
		return ctr, nil
	}

	registry := auth.registry
	if registry == "" {
		registry = registryOf(ref)
	}
	fmt.Printf("Authenticating with registry: %s as user: %s\n", registry, auth.username)

	return ctr.
		WithEnvVariable("REGISTRY", registry).
		WithEnvVariable("REGISTRY_USERNAME", auth.username).
		WithSecretVariable("REGISTRY_PASSWORD", auth.password), nil
}

// registryOf returns the registry host of a reference, and index.docker.io for
// one without a host, which is how docker and cosign read it.
func registryOf(ref string) string {
	first, _, found := strings.Cut(ref, "/")
	if found && (strings.ContainsAny(first, ".:") || first == "localhost") {
		return first
	}
	return "index.docker.io"
}

// requireDigest refuses a reference that is not pinned to a digest.
func requireDigest(ref string) error {
	if digestRef.MatchString(ref) {
		return nil
	}
	return fmt.Errorf(
		"%s is not pinned to a digest: a signature on a tag is a signature on a "+
			"name somebody can move, so pass repo@sha256:... "+
			"(resolve a tag with the crane module's Digest)",
		ref)
}

// identityFlags returns cosign's certificate flags for an issuer and exactly
// one of an identity or an identity regexp.
//
// There is no default for either. cosign refuses keyless verification without
// an identity because anybody can get a certificate from a public issuer; a
// module default would be an identity nobody chose.
func identityFlags(issuer, identity, identityRegexp string) ([]string, error) {
	if issuer == "" {
		return nil, errors.New("certificateOidcIssuer must not be empty")
	}

	flags := []string{"--certificate-oidc-issuer", issuer}

	switch {
	case identity != "" && identityRegexp != "":
		return nil, errors.New("pass certificateIdentity or certificateIdentityRegexp, not both")
	case identity != "":
		return append(flags, "--certificate-identity", identity), nil
	case identityRegexp != "":
		return append(flags, "--certificate-identity-regexp", identityRegexp), nil
	}

	return nil, fmt.Errorf(
		"pass certificateIdentity or certificateIdentityRegexp: without one, "+
			"any certificate %s ever issued would verify",
		issuer)
}

// run executes cosign with args in ctr and returns its stdout and stderr.
//
// Every run is fresh (CACHE_BUSTER). Signing writes to a registry and a
// transparency log, and a verification is only as current as the registry
// state it read, so an identical earlier run answers nothing.
func run(ctx context.Context, ctr *dagger.Container, args ...string) (string, string, error) {
	fmt.Println("Executing command: cosign", strings.Join(args, " "))

	res := ctr.
		WithEnvVariable("CACHE_BUSTER", strconv.FormatInt(time.Now().UnixNano(), 10)).
		WithExec(append([]string{"sh", "-c", cosignScript, "cosign"}, args...))

	stdout, err := res.Stdout(ctx)
	if err != nil {
		return "", "", err
	}
	stderr, err := res.Stderr(ctx)
	if err != nil {
		return "", "", err
	}

	return stdout, stderr, nil
}

// cosignError wraps a failed run in an error that says what cosign said.
func cosignError(what string, err error) error {
	var execErr *dagger.ExecError
	if errors.As(err, &execErr) {
		if m := gaveUp.FindStringSubmatch(execErr.Stderr); m != nil {
			what += fmt.Sprintf(" (transient error, gave up after %s attempts)", m[1])
		}
		return fmt.Errorf("%s: %s", what, cosignFailure(execErr.Stderr))
	}
	return fmt.Errorf("%s: %w", what, err)
}

// cosignFailure picks cosign's own error line out of its stderr, which also
// carries progress messages and repeats the error once more at the end. After
// retries stderr holds every attempt, so it is the last such line: the error
// that ended the run, not a transient one an earlier attempt failed with.
func cosignFailure(stderr string) string {
	failure := ""
	for _, line := range strings.Split(stderr, "\n") {
		if msg, ok := strings.CutPrefix(line, "Error: "); ok {
			failure = msg
		}
	}
	if failure != "" {
		return failure
	}
	return strings.TrimSpace(stderr)
}

// Version returns `cosign version` for the release the other functions use.
func (m *Cosign) Version(
	ctx context.Context,
	// cosign release
	// +optional
	// renovate: datasource=docker depName=gcr.io/projectsigstore/cosign
	// +default="v2.6.6"
	cosignVersion string,
) (string, error) {
	ctr, err := m.container(ctx, cosignVersion, registryAuth{}, "")
	if err != nil {
		return "", err
	}
	stdout, _, err := run(ctx, ctr, "version")
	if err != nil {
		return "", cosignError("cosign version failed", err)
	}
	return stdout, nil
}

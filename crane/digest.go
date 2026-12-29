package main

import (
	"context"
	"dagger/crane/internal/dagger"
	"fmt"
)

// Digest returns the digest a reference points at right now, e.g. sha256:....
//
// For an image for several platforms, it is the digest of the index, which is
// the one that is signed. With a platform, it is that of its image.
// +cache="never"
func (m *Crane) Digest(
	ctx context.Context,
	// Reference to resolve
	ref string,
	// Platform. Has no effect on an image for only one platform
	// +optional
	platform string,
	// Registry to log in to. Default: that of the reference
	// +optional
	registry string,
	// User for the registry
	// +optional
	username string,
	// Password for the registry
	// +optional
	password *dagger.Secret,
	// Allow registries without TLS or with an invalid certificate
	// +optional
	// +default=false
	insecure bool,
) (string, error) {
	digests, err := m.digests(ctx, platform, registry, username, password, insecure, ref)
	if err != nil {
		return "", err
	}
	return digests[0], nil
}

// SameDigest checks that two references point at the same image right now, e.g.
// latest and a release, and returns its digest. The login is used for both.
// +cache="never"
func (m *Crane) SameDigest(
	ctx context.Context,
	// First reference
	refA string,
	// Second reference
	refB string,
	// Platform. Has no effect on an image for only one platform
	// +optional
	platform string,
	// Registry to log in to. Default: those of the references
	// +optional
	registry string,
	// User for the registry
	// +optional
	username string,
	// Password for the registry
	// +optional
	password *dagger.Secret,
	// Allow registries without TLS or with an invalid certificate
	// +optional
	// +default=false
	insecure bool,
) (string, error) {
	digests, err := m.digests(ctx, platform, registry, username, password, insecure, refA, refB)
	if err != nil {
		return "", err
	}
	if digests[0] != digests[1] {
		return "", fmt.Errorf("%s and %s point at different digests:\n  %s  %s\n  %s  %s",
			refA, refB, digests[0], refA, digests[1], refB)
	}
	return digests[0], nil
}

func (m *Crane) digests(
	ctx context.Context,
	platform, registry, username string,
	password *dagger.Secret,
	insecure bool,
	refs ...string,
) ([]string, error) {
	logins := make([]*login, len(refs))
	for i, ref := range refs {
		var err error
		if logins[i], err = newLogin(registry, ref, username, password); err != nil {
			return nil, err
		}
	}
	ctr, err := m.container(ctx, nil, logins...)
	if err != nil {
		return nil, err
	}

	args := []string{"digest"}
	if platform != "" {
		args = append(args, "--platform", platform)
	}
	digests := make([]string, len(refs))
	for i, ref := range refs {
		if digests[i], err = crane(ctx, ctr, insecure, append(args, ref)...); err != nil {
			return nil, fmt.Errorf("cannot resolve %s: %w", ref, err)
		}
	}
	return digests, nil
}

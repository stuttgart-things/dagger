package main

import (
	"context"
	"dagger/sops/internal/dagger"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"filippo.io/age"
)

// GenerateAgeKey generates a new AGE key pair.
// Returns the key file containing both the public key (in a comment) and the private key.
//
// Never cached: with Dagger's function and exec cache, every call on the same
// engine used to return the same private key. In Go, call Sync on the result
// before reading it more than once, or every read returns another key.
// +cache="never"
func (m *Sops) GenerateAgeKey(
	// Generate a post-quantum key, as age-keygen does since age 1.4. Whatever
	// encrypts or decrypts with it, e.g. Flux, has to know age 1.3 or later
	// +optional
	postQuantum bool,
) (*dagger.File, error) {
	content, err := newKeyFile(postQuantum, time.Now())
	if err != nil {
		return nil, fmt.Errorf("failed to generate age key: %w", err)
	}

	// Not WithNewFile: the private key would be an argument of a call, and
	// those show up in traces.
	const keyFile = "age-key.txt"
	if err := os.WriteFile(keyFile, []byte(content), 0o600); err != nil {
		return nil, err
	}
	return dag.CurrentModule().WorkdirFile(keyFile), nil
}

// newKeyFile returns a key file as age-keygen writes it.
func newKeyFile(postQuantum bool, created time.Time) (string, error) {
	var public, private string
	if postQuantum {
		key, err := age.GenerateHybridIdentity()
		if err != nil {
			return "", err
		}
		public, private = key.Recipient().String(), key.String()
	} else {
		key, err := age.GenerateX25519Identity() //nolint:staticcheck // Deprecated for new keys, but files for existing keys need it.
		if err != nil {
			return "", err
		}
		public, private = key.Recipient().String(), key.String()
	}
	return fmt.Sprintf("# created: %s\n# public key: %s\n%s\n", created.UTC().Format(time.RFC3339), public, private), nil
}

// AgePublicKey derives the public key (age1...) from an AGE private key
// (`age-keygen -y`).
func (m *Sops) AgePublicKey(
	ctx context.Context,
	// AGE private key (AGE-SECRET-KEY-1...) or a key file with comments
	ageKey *dagger.Secret,
) (string, error) {
	content, err := ageKey.Plaintext(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to read the age key: %w", err)
	}
	return publicKeys(content)
}

// publicKeys returns the public key of every private key, one per line. Its
// errors never contain the input, which may be a key with a typo.
func publicKeys(content string) (string, error) {
	identities, err := age.ParseIdentities(strings.NewReader(content))
	if err != nil {
		return "", errors.New("failed to derive public key: the input is not a valid age private key")
	}
	var keys []string
	for _, identity := range identities {
		switch key := identity.(type) {
		case *age.X25519Identity:
			keys = append(keys, key.Recipient().String())
		case *age.HybridIdentity:
			keys = append(keys, key.Recipient().String())
		default:
			return "", fmt.Errorf("failed to derive public key: unsupported kind of key %T", identity)
		}
	}
	return strings.Join(keys, "\n"), nil
}

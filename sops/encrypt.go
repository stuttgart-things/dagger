package main

import (
	"context"
	"dagger/sops/internal/dagger"
	"fmt"
	"path"
	"strings"
)

// Encrypt encrypts a file with SOPS for the given AGE recipient(s), or for the
// recipients a --sops-config names. With --sops-config or --encrypted-regex
// only matching values are encrypted, so a Kubernetes Secret keeps
// apiVersion, kind and metadata readable.
func (m *Sops) Encrypt(
	ctx context.Context,
	// AGE public key(s), comma-separated. Optional with --sops-config: then
	// the recipients of the matching creation rule are used. When both are
	// given, these keys replace the config's recipients (sops treats keys
	// from the environment like --age).
	// +optional
	ageKey *dagger.Secret,
	plaintextFile *dagger.File,
	// +optional
	// +default="yaml"
	fileExtension string, // e.g., "yaml", "json", "env"
	// .sops.yaml whose creation_rules apply (recipients, encrypted_regex, ...)
	// +optional
	sopsConfig *dagger.File,
	// Encrypt only the values whose keys match, e.g. '^(data|stringData)$'
	// for a Kubernetes Secret that Flux applies. Overrides the config.
	// +optional
	encryptedRegex string,
	// Path of the file relative to the .sops.yaml, e.g.
	// clusters/dev/secret.enc.yaml. The creation rules are matched against it,
	// by default against encrypted.<fileExtension>. Its extension replaces
	// fileExtension.
	// +optional
	filePath string,
) (*dagger.File, error) {
	// Set default file extension to "yaml" if none provided
	if fileExtension == "" {
		fileExtension = "yaml"
	}
	fileExtension = strings.TrimPrefix(fileExtension, ".") // Sanitize extension

	if filePath != "" {
		if err := checkFilePath(filePath); err != nil {
			return nil, err
		}
		fileExtension = strings.TrimPrefix(path.Ext(filePath), ".")
	}

	plainFile := "/tmp/plaintext." + fileExtension
	encryptedFile := "encrypted." + fileExtension
	if filePath == "" {
		filePath = encryptedFile
	}

	// Mount the plaintext file
	ctr := m.container().WithMountedFile(plainFile, plaintextFile)

	cmd := withSopsConfig(&ctr, sopsConfig, "encrypt", "--output", encryptedFile, "--filename-override", filePath)
	if encryptedRegex != "" {
		cmd = append(cmd, "--encrypted-regex", encryptedRegex)
	}

	// Recipients: from --age-key, or else from the config's creation rule.
	switch {
	case ageKey != nil:
		ctr = ctr.WithSecretVariable("SOPS_AGE_RECIPIENTS", ageKey)
	case sopsConfig == nil:
		return nil, fmt.Errorf("ageKey or sopsConfig is required for encryption")
	}

	return ctr.WithExec(append(cmd, plainFile)).File(encryptedFile), nil
}

package main

import (
	"context"
	"dagger/sops/internal/dagger"
	"fmt"
)

// UpdateKeys re-encrypts a SOPS file's data key for the recipients the
// .sops.yaml now lists (`sops updatekeys -y`), e.g. after adding a recipient.
// Returns the updated encrypted file.
func (m *Sops) UpdateKeys(
	ctx context.Context,
	// SOPS-encrypted file to update
	encryptedFile *dagger.File,
	// .sops.yaml with the new recipients. Its creation rule must match the
	// file's name, or filePath.
	sopsConfig *dagger.File,
	// AGE private key that can decrypt the file
	ageKey *dagger.Secret,
	// Path of the file relative to the .sops.yaml, e.g.
	// clusters/dev/secret.enc.yaml, if a creation rule depends on it
	// +optional
	filePath string,
) (*dagger.File, error) {
	fileName, err := encryptedFile.Name(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get file name: %w", err)
	}
	if filePath != "" {
		if err := checkFilePath(filePath); err != nil {
			return nil, err
		}
		fileName = filePath
	}

	ctr := m.container().
		WithFile("/src/"+fileName, encryptedFile).
		WithSecretVariable("SOPS_AGE_KEY", ageKey)

	cmd := withSopsConfig(&ctr, sopsConfig, "updatekeys", "-y", fileName)

	return ctr.WithExec(cmd).File("/src/" + fileName), nil
}

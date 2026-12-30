package main

import (
	"context"
	"fmt"
)

// Version returns the output of terraform version.
func (m *Terraform) Version(ctx context.Context) (string, error) {
	out, err := m.container().WithExec([]string{"terraform", "version"}).Stdout(ctx)
	if err != nil {
		return "", fmt.Errorf("terraform version failed: %w", err)
	}

	return out, nil
}

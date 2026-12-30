package main

import (
	"dagger/kcl/internal/dagger"
	"errors"
)

// ConvertCrd converts a CRD to KCL schemas.
func (m *Kcl) ConvertCrd(
	// URL of the CRD
	// +optional
	crdSource string,
	// File with the CRD
	// +optional
	crdFile *dagger.File,
) (*dagger.Directory, error) {
	if crdFile == nil {
		if crdSource == "" {
			return nil, errors.New("a CRD is required, as a file or as a URL")
		}
		crdFile = dag.HTTP(crdSource)
	}
	return m.container().
		WithMountedFile("/crd.yaml", crdFile).
		WithWorkdir("/work").
		WithExec([]string{"kcl", "import", "-m", "crd", "/crd.yaml"}).
		Directory("models"), nil
}

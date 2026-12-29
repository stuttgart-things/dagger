package main

import (
	"context"
	"dagger/kcl/internal/dagger"
	"strings"
)

// PushModule pushes a KCL module to a registry. The version is that of its
// kcl.mod.
// +cache="never"
func (m *Kcl) PushModule(
	ctx context.Context,
	// Directory of the module
	src *dagger.Directory,
	// Address without the name of the module, e.g. oci://ghcr.io/stuttgart-things
	address string,
	// Name of the module in the registry
	moduleName string,
	// Name of the environment variable for the user
	// +optional
	// +default="GITHUB_USER"
	userName string,
	// User of the registry
	// +optional
	user *dagger.Secret,
	// Name of the environment variable for the password
	// +optional
	// +default="GITHUB_TOKEN"
	passwordName string,
	// Password of the registry
	// +optional
	password *dagger.Secret,
	// Push without TLS, e.g. to a local registry
	// +optional
	// +default=false
	plainHttp bool,
) (string, error) {
	auth, err := newRegistryAuth(address, userName, user, passwordName, password)
	if err != nil {
		return "", err
	}
	ref := "oci://" + strings.Trim(strings.TrimPrefix(address, "oci://"), "/") + "/" + moduleName

	ctr := uncached(withSource(m.container(), src, ""))
	if plainHttp {
		ctr = ctr.WithEnvVariable("OCI_REG_PLAIN_HTTP", "on")
	}
	return auth.login(ctr, "kcl registry login").
		WithExec([]string{"kcl", "mod", "push", ref}).
		Stdout(ctx)
}

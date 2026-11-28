package main

import (
	"fmt"

	"dagger/terraform/internal/dagger"
)

// caExtraDir holds the caller's CA certificates inside the container.
const caExtraDir = "/usr/local/share/ca-extra"

// withCACerts ADDS caCerts to the container's system trust bundle, for an
// HTTPS endpoint signed by a private CA (a provider talking to a lab ZITADEL
// or Vault). Added, not swapped in: SSL_CERT_FILE would replace the system
// roots, and `terraform init` could no longer reach the provider registry.
// Each file must be PEM; anything else fails the run instead of silently
// trusting nothing.
func withCACerts(ctr *dagger.Container, caCerts []*dagger.File) *dagger.Container {
	if len(caCerts) == 0 {
		return ctr
	}
	for i, f := range caCerts {
		ctr = ctr.WithMountedFile(fmt.Sprintf("%s/%02d.pem", caExtraDir, i), f)
	}
	return ctr.WithExec([]string{"sh", "-c", `set -eu
for f in ` + caExtraDir + `/*.pem; do
  if ! grep -q -- "-----BEGIN CERTIFICATE-----" "$f"; then
    echo "caCerts: $f is not a PEM certificate" >&2
    exit 1
  fi
  cat "$f" >> /etc/ssl/certs/ca-certificates.crt
  echo >> /etc/ssl/certs/ca-certificates.crt
done`})
}

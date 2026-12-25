package main

import (
	"dagger/oci/internal/dagger"
	"fmt"
)

// defaultZotVersion is the tag of the zot image.
//
// renovate: datasource=github-releases depName=project-zot/zot
const defaultZotVersion = "v2.1.24"

// renovate: datasource=docker depName=alpine/openssl
const opensslVersion = "3.5.10"

// tlsCerts generates a self-signed TLS certificate and returns the cert and
// key as a directory. It is valid for a year, because the result is cached.
func (m *Oci) tlsCerts() *dagger.Directory {
	return dag.Container().
		From("alpine/openssl:" + opensslVersion).
		WithExec([]string{"mkdir", "-p", "/tls"}).
		WithExec([]string{
			"openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes",
			"-keyout", "/tls/key.pem",
			"-out", "/tls/cert.pem",
			"-days", "365",
			"-subj", "/CN=registry",
			"-addext", "subjectAltName=DNS:registry,DNS:localhost",
		}).
		Directory("/tls")
}

// RegistryService starts a local OCI registry (zot) with TLS as a Dagger service container.
// A self-signed certificate is generated for the registry hostname.
// Useful for testing OCI artifact pushes without requiring external registry credentials.
func (m *Oci) RegistryService(
	// Zot registry image to use, by default the pinned version
	// +optional
	image string,
	// Port to expose the registry on
	// +optional
	// +default=5000
	port int,
) *dagger.Service {
	if image == "" {
		image = "ghcr.io/project-zot/zot-linux-amd64:" + defaultZotVersion
	}

	if port == 0 {
		port = 5000
	}

	zotConfig := fmt.Sprintf(`{
  "distSpecVersion": "1.1.0",
  "storage": { "rootDirectory": "/var/lib/registry" },
  "http": {
    "address": "0.0.0.0",
    "port": "%d",
    "tls": {
      "cert": "/etc/zot/tls/cert.pem",
      "key": "/etc/zot/tls/key.pem"
    }
  },
  "log": { "level": "warn" }
}`, port)

	tlsDir := m.tlsCerts()

	return dag.Container().
		From(image).
		WithNewFile("/etc/zot/tls-config.json", zotConfig).
		WithDirectory("/etc/zot/tls", tlsDir).
		WithExposedPort(port).
		WithDefaultArgs([]string{"/usr/local/bin/zot-linux-amd64", "serve", "/etc/zot/tls-config.json"}).
		AsService()
}

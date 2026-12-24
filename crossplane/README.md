# Crossplane Dagger Module

This module provides Dagger functions for Crossplane package management including initialization, building, and publishing to OCI registries.

## Features

- ✅ Crossplane package initialization and scaffolding
- ✅ Package building and validation
- ✅ Offline three-layer verification (XRD ↔ XR, provider CRD, embedded manifests)
- ✅ OCI registry publishing with authentication
- ✅ Anonymous ephemeral preview publishing (ttl.sh) for per-PR packages
- ✅ Custom package type creation
- ✅ Multi-registry support (GitHub, Harbor, etc.)
- ✅ Package dependency management

## Prerequisites

- Dagger CLI installed
- Docker runtime available
- Registry credentials for publishing

## Quick Start

### Initialize Package

```bash
# Initialize new Crossplane package
dagger call -m crossplane init-package \
  --name mypackage \
  --progress plain \
  export --path=/tmp/crossplane
```

### Build Package

```bash
# Build existing package
dagger call -m crossplane package \
  --src tests/registry \
  --progress plain \
  export --path=/tmp/crossplane/built
```

### Push to Registry

```bash
# Push package to GitHub Container Registry
dagger call -m crossplane push \
  --src tests/registry \
  --username stuttgart-things \
  --password env://GITHUB_TOKEN \
  --registry ghcr.io \
  --destination ghcr.io/stuttgart-things/xplane-registry \
  --progress plain
```

### Push a Preview Package

Build a single Configuration and push it **anonymously** to an ephemeral
registry ([ttl.sh](https://ttl.sh) by default) for try-it-on-a-cluster preview
iteration — e.g. a per-PR preview package in CI. No credentials are required;
the image is served publicly for the lifetime encoded in the tag (max `24h`).
The package name is read from `crossplane.yaml`, so you only pass a path prefix
and a TTL. Returns the ready-to-apply install manifest.

```bash
dagger call -m crossplane push-preview \
  --src tests/registry \
  --prefix stuttgart-things/crossplane-configurations-pr42-abc1234 \
  --ttl 1h
```

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Configuration
metadata:
  name: registry-preview
spec:
  package: ttl.sh/stuttgart-things/crossplane-configurations-pr42-abc1234/registry:1h
```

### Verify a Configuration

Offline check of a single Configuration directory before push/PR-merge. Runs
`crossplane xpkg build`, validates each `examples/xr*.yaml` against the
Configuration's own XRD, renders the composition, and runs `kubeconform`
against the rendered `Object` wrappers, the manifests embedded under
`spec.forProvider.manifest`, and the **rendered composite's status**. Exits
non-zero on any failure.

That last one closes a gap that cost a live cluster. Layer 1 checks what goes
*into* a Configuration; nothing checked what the Composition writes back *out*.
A status field the Composition sets but the XRD does not declare is not pruned
— the structural schema fails the whole status apply, and with it every
compose. `Ready` then stays `True` on the last good result while `Synced` goes
`False`, so `kubectl get` shows a healthy-looking XR that has silently stopped
reconciling ([crossplane-configurations#283](https://github.com/stuttgart-things/crossplane-configurations/issues/283)).

Only the status subtree is validated, wrapped in a synthetic kind. The whole XR
cannot be: Crossplane injects fields into both `spec` (`resourceRefs`,
`compositionRef`, …) and `status` (`conditions`, `connectionDetails`) when it
generates the CRD, and none of them appear in the XRD an author writes — a
strict check of the full object would fail every Configuration on fields nobody
wrote. Those two status fields are added to the schema for the same reason.

```bash
dagger call -m crossplane verify \
  --src ./k8s/cloud-config

# Pin provider-kubernetes CRD schemas to match dependsOn in crossplane.yaml
dagger call -m crossplane verify \
  --src ./k8s/cloud-config \
  --provider-kubernetes-version v1.2.0
```

Sample output:

```
Configuration: cloud-config
  ✓ xpkg build
  ✓ xr-min.yaml: XRD-valid, render-ok, object-valid, status-valid, embedded-valid
  ✓ xr.yaml:     XRD-valid, render-ok, object-valid, status-valid, embedded-valid
  ✗ xr-max.yaml: XRD-valid, render-ok, object-valid, status-valid, embedded-INVALID
      Secret/max-cloud-init.stringData.userdata: invalid YAML at line 42
```

A status the XRD does not declare reads like this — the field is named, so the
fix is the line to add to `apis/definition.yaml`:

```
  ✗ xr.yaml: XRD-valid, render-ok, status-INVALID
      RenderedStatus rendered-status is invalid: jsonschema:
      '/status/components/fluxApps' does not validate with
      .../renderedstatus_v1alpha1.json#/properties/status/properties/components/properties/fluxApps/additionalProperties:
      additionalProperties 'pendingSubstitutions' not allowed
```

A docker-in-docker service runs inside the call so `crossplane render` can
pull and execute composition functions without needing a Docker socket on the
host. No Kubernetes cluster is required.

### Test Module

```bash
# Run comprehensive tests
task test-crossplane
```

## API Reference

### Create Definition

```bash
# Initialize new defintion by kcl file
dagger call -m crossplane init-package \
  --name mypackage \
  --progress plain \
  export --path=/tmp/crossplane
```

### Modify Definition

```bash
# Modify xrd for api version2
dagger call -m crossplane modify-definition \
  --xrd /tmp/schema.yaml \
  --singular-name=cloudinit \
  --progress plain -vv \
  export --path=/tmp/xrd-v2.yaml
```

### Package Initialization

```bash
dagger call -m crossplane init-package \
  --name mypackage \
  export --path=/tmp/crossplane/
```

### Package Building

```bash
dagger call -m crossplane package \
  --src ./crossplane-package \
  export --path=/tmp/built-package/
```

### Registry Publishing

```bash
dagger call -m crossplane push \
  --src ./crossplane-package \
  --username myuser \
  --password env://REGISTRY_TOKEN \
  --registry ghcr.io \
  --destination ghcr.io/myorg/mypackage:v1.0.0 \
  --progress plain
```

## Package Structure

A typical Crossplane package structure:

```
crossplane-package/
├── crossplane.yaml     # Package metadata
├── compositions/       # Composition resources
│   └── *.yaml
├── functions/          # Composition functions
│   └── *.yaml
└── examples/          # Usage examples
    └── *.yaml
```

## Registry Support

- **GitHub Container Registry** (`ghcr.io`)
- **Harbor** (custom registry)
- **Docker Hub** (`docker.io`)
- **AWS ECR**
- **Google Container Registry** (`gcr.io`)

## Examples

See the [main README](../README.md#crossplane) for detailed usage examples.

## Testing

```bash
task test-crossplane
```

## Resources

- [Crossplane Documentation](https://docs.crossplane.io/)
- [Crossplane Package Format](https://docs.crossplane.io/latest/concepts/packages/)
- [Crossplane Marketplace](https://marketplace.upbound.io/)

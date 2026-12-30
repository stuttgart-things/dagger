# crossplane

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Builds, verifies and pushes [Crossplane](https://docs.crossplane.io) packages.

| Function | |
|---|---|
| `verify` | check a Configuration without a cluster |
| `package` | build a package |
| `push` | build a package and push it |
| `push-preview` | push a package without a login for a while, e.g. for a pull request |
| `generate-definition` | create a definition (XRD) from a KCL schema |
| `modify-definition` | change a definition, by default to one for Crossplane v2 |
| `get-xplane-container` | the container with all tools |

## verify

```bash
dagger call -m crossplane verify --src ./k8s/cloud-config
```

```
Configuration: cloud-config
  ✓ xpkg build
  ✓ xr-min.yaml: XRD-valid, render-ok, object-valid, status-valid, embedded-valid
  ✗ xr.yaml: XRD-valid, render-ok, object-valid, status-INVALID, embedded-valid
      ... at '/status': additional properties 'fluxApps' not allowed
```

The directory needs `crossplane.yaml`, `apis/definition.yaml`,
`apis/composition.yaml` and `examples/` with `functions.yaml` and at least one
`xr*.yaml`. After building the package, each example is rendered and checked:

| Check | |
|---|---|
| `XRD-valid` | the example matches the definition |
| `render-ok` | the composition renders |
| `object-valid` | the `Object`s match the CRD of provider-kubernetes |
| `status-valid` | the rendered status matches the definition. In a cluster, one unknown field stops the updates of the whole resource |
| `embedded-valid` | the manifests in the `Object`s match Kubernetes. Kinds without a known schema are skipped |

A check that has nothing to do is left out. Other files in `examples/`, e.g. an
`EnvironmentConfig`, are passed to the functions as extra resources.

`--provider-kubernetes-version` should be the version in `dependsOn` of
`crossplane.yaml`.

## push

```bash
dagger call -m crossplane push \
  --src ./k8s/cloud-config \
  --registry ghcr.io --username myuser --password env://GITHUB_TOKEN \
  --destination ghcr.io/myorg/cloud-config:v1.0.0
```

This returns the reference with its digest. `push-preview` needs no login, takes
the name from `crossplane.yaml` and returns the manifest that installs it:

```bash
dagger call -m crossplane push-preview \
  --src ./k8s/cloud-config --prefix myorg/pr42-abc1234 --ttl 1h | kubectl apply -f -
```

Pushes run every time, they are never served from the cache. A registry that
does not answer is an error after three minutes.

## Definitions

```bash
dagger call -m crossplane generate-definition \
  --kcl-schema schema.k --cli-flags="-v v1beta1,--with-claims" \
  export --path definition.yaml

dagger call -m crossplane modify-definition \
  --xrd definition.yaml --singular-name cloudinit \
  export --path definition-v2.yaml
```

`--cli-flags` are the flags of [kcl2xrd](https://github.com/ggkhrmv/kcl2xrd),
separated by commas.

## Versions

`--cli-version` and `--core-version` set the versions of the Crossplane CLI and
of the core, which renders the compositions. Both have to be v2.3.0 or later.

```bash
dagger call -m crossplane --cli-version v2.4.1 --core-version v2.4.0 verify --src ./k8s/cloud-config
```

## Test

```bash
./tests/smoke/crossplane.sh
```

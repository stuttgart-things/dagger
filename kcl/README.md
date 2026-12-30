# kcl

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Renders and validates [KCL](https://kcl-lang.io) configurations, converts CRDs
to KCL schemas and pushes modules and kustomize bases to OCI registries.

| Function | |
|---|---|
| `run` | render a configuration |
| `validate-kcl` | check that a configuration can be rendered without parameters |
| `render-kustomize-base` | render one file per resource and a `kustomization.yaml` |
| `render-install-yaml` | render one file for `kubectl apply -f` |
| `push-kustomize-base` | render a kustomize base and push it as an OCI artifact |
| `push-module` | push a KCL module |
| `convert-crd` | convert a CRD to KCL schemas |
| `render-clusterbook-cluster` | render the module `clusterbook-cluster-gen` |
| `kcl-version` | version of KCL |

## run

```bash
# a directory
dagger call -m kcl run --source tests/kcl/test-kustomize-project \
  --parameters 'name=demo,replicas=3' export --path /tmp/demo.yaml

# a module in a registry
dagger call -m kcl run --oci-source ghcr.io/stuttgart-things/kcl-flux-instance:0.3.4 \
  --parameters-file params.yaml --parameters 'name=demo' export --path /tmp/flux.yaml
```

| Parameter | Default | |
|---|---|---|
| `--parameters` | | `key=value`, separated by commas. Lists and objects are JSON: `modes=["a","b"]` |
| `--parameters-file` | | YAML or JSON. `--parameters` takes precedence |
| `--entrypoint` | `main.k` | file to render, for a directory |
| `--subpath` | | directory of the configuration inside the source |
| `--format-output` | `true` | see below |
| `--output-format` | `yaml` | or `json`, which is never formatted |

**Formatting.** A list of resources is turned into one YAML document per
resource. It can have any name, like `items` or `manifests`. If there are
`items`, only those are used. Everything else stays as KCL writes it, e.g. plain
values or the output of `manifests.yaml_stream`.

**Modules next to each other.** If `kcl.mod` has a dependency like
`{ path = "../shared" }`, pass the common directory:

```bash
dagger call -m kcl run --source . --subpath workflows/demo/deploy contents
```

## Kustomize

```bash
dagger call -m kcl render-kustomize-base --source ./kcl \
  --parameters-file profile.yaml export --path /tmp/base

dagger call -m kcl render-install-yaml --source ./kcl \
  --parameters-file profile.yaml export --path /tmp/install.yaml

dagger call -m kcl push-kustomize-base --source ./kcl \
  --address ghcr.io/stuttgart-things/my-app-kustomize --tag v1.0.0 \
  --user env://GITHUB_USER --password env://GITHUB_TOKEN
```

They take the same parameters as `run`. A configuration without resources, or a
resource without a name, is an error.

## Modules

```bash
dagger call -m kcl push-module --src ./my-module \
  --address oci://ghcr.io/stuttgart-things --module-name my-module \
  --user env://GITHUB_USER --password env://GITHUB_TOKEN
```

The version is that of `kcl.mod`. Pushes always run, they are never served from
the cache. `--plain-http` pushes to a registry without TLS.

## CRDs

```bash
dagger call -m kcl convert-crd --crd-source https://example.com/crd.yaml export --path models
dagger call -m kcl convert-crd --crd-file tests/kcl/test-crd.yaml export --path models
```

## Module arguments

| Argument | Default | |
|---|---|---|
| `--kcl-version` | `v0.12.10` | tag of `kcllang/kcl` |
| `--dependency-repo` | `stuttgart-things/kcl-mirror` | repository on ghcr.io for the packages of `kcl-lang` |

**KCL v0.13** is not the default yet. It renames the schemas of `convert-crd`,
and since v0.13.1 a module can no longer use private values (`_name`) of another
one.

**The mirror** exists because ghcr.io throttles `ghcr.io/kcl-lang` at times. A
package that is missing there fails the render: add it to
`mirror/kcl-lang.yaml` in `stuttgart-things/kcl`. Rate limits are retried for
about two minutes.

## Test

```bash
./tests/smoke/kcl.sh
```

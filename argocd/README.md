# argocd

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Registers clusters in Argo CD and verifies catalogs of Argo CD applications.

| Function | |
|---|---|
| `add-cluster` | register a cluster and set its labels |
| `verify-catalog` | verify all Helm charts of a catalog |
| `base-container` | container with argocd, kubectl, curl and git |

## add-cluster

```bash
dagger call -m argocd add-cluster \
  --kube-config file://$HOME/.kube/demo \
  --argocd-server argocd.example.com \
  --username admin \
  --password env://ARGOCD_PASSWORD \
  --cluster-name demo \
  --labels env=dev --labels auto-project=true \
  --plaintext=false --insecure=false
```

The context `default` of k3s and k3d is renamed to the name of the cluster
first. Use `--source-context` for another context, or an empty one to keep the
names. `argocd` creates a service account in the cluster.

| Argo CD server | Flags |
|---|---|
| with a valid certificate | `--plaintext=false --insecure=false` |
| with a self-signed certificate | `--plaintext=false` |
| without TLS | none, this is the default |

The login fails if the server does not match the flags, before the password is
sent.

`--upsert` updates a cluster that is already registered with different
settings. The call always runs, it is never served from the cache.

## verify-catalog

```bash
dagger call -m argocd verify-catalog --src ../argocd
```

A chart is any directory with a `Chart.yaml`. The call fails if

- a `*.schema.json` is not valid JSON,
- two charts have the same name,
- a chart fails `helm lint` or kubeconform. If it has a
  `ci/default-values.yaml`, that is used as values,
- a chart gives an Application the same name for two different values of
  `destination.server`. Two clusters would overwrite each other's Application
  ([argocd#41](https://github.com/stuttgart-things/argocd/issues/41)).

The error names all charts that failed, with the output of the tool.

`--schema-locations` replaces the schema locations of kubeconform:

```bash
dagger call -m argocd verify-catalog --src ../argocd \
  --schema-locations default \
  --schema-locations 'https://raw.githubusercontent.com/datreeio/CRDs-catalog/main/{{.Group}}/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json'
```

## base-container

```bash
dagger call -m argocd base-container terminal
dagger call -m argocd base-container --argocd-version v3.5.0 terminal
```

`--argocd-download-url` takes the CLI from a mirror, also for `add-cluster`.

## Test

```bash
./tests/smoke/argocd.sh
```

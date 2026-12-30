# Kyverno Dagger Module

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Runs the [Kyverno CLI](https://kyverno.io/docs/kyverno-cli/) against policies
and resources, without a cluster.

| Function | Answers | Fails when |
| --- | --- | --- |
| `validate` | Do these resources pass these policies? | a resource violates a policy, or there is no policy or no resource |
| `test` | Does the policy still refuse what it must refuse, and admit what it must admit? | a result does not match its expectation, or there is no test at all |
| `version` | Which CLI does the module run? | the release does not exist |

All functions return the CLI output. On failure the error carries the result
table.

## Validate resources

```bash
dagger call -m kyverno validate \
  --policy tests/kyverno/policies/ \
  --resource tests/kyverno/resource-good/
```

`--resource` is searched at any depth for `.yaml`, `.yml` and `.json` files.
Skipped are `kustomization.yaml` files and hidden directories. Every other file
has to hold Kubernetes resources: a `values.yaml`, for example, is an error.

With a file of PolicyExceptions (several can share it as separate YAML
documents):

```bash
dagger call -m kyverno validate \
  --policy tests/kyverno/policies/ \
  --resource tests/kyverno/resource-bad/ \
  --exceptions tests/kyverno/exceptions/allow-bad-pod.yaml
```

## Test policies

Runs `kyverno test` over every `kyverno-test.yaml` below `--path` (default `.`):

```bash
dagger call -m kyverno test --src tests/kyverno/test
```

`tests/kyverno/test/kyverno-test.yaml` is a minimal example covering both a
refusal and an admission.

Policies that verify image signatures reach the registry and Rekor during the
test, so a signed fixture image has to stay in its registry. `test` and
`validate` are never served from Dagger's cache for that reason. After a
transient error of the network, the pull of the CLI and the run are repeated up
to three times.

## CLI version

Every function takes `--kyverno-version` (default `v1.20.0`) and runs Kyverno's
own release image, `ghcr.io/kyverno/kyverno-cli:<version>`. The `v` is
optional. Match it to the Kyverno running on the cluster.

Kyverno 1.20 no longer runs the legacy `kyverno.io/v1` policies such as
`ClusterPolicy`. Until yours are
[migrated](https://kyverno.io/docs/guides/migration-to-cel/), pin 1.19:

```bash
dagger call -m kyverno test \
  --src ./policy-tests \
  --kyverno-version 1.19.2
```

With 1.19, `test --warnings-as-errors` fails on every policy that still needs
migrating.

## Example policy

```yaml
apiVersion: policies.kyverno.io/v1
kind: ValidatingPolicy
metadata:
  name: require-pod-label
spec:
  validationActions: [Deny]
  matchConstraints:
    resourceRules:
      - apiGroups: [""]
        apiVersions: [v1]
        operations: [CREATE, UPDATE]
        resources: [pods]
  validations:
    - expression: "object.metadata.?labels.?app.orValue('') != ''"
      message: "Pods must have the label 'app'."
```

More under `tests/kyverno/`.

## Development

```bash
dagger generate -y   # after changing a function signature, from the repo root
task test-kyverno    # smoke test, same script as in CI
```

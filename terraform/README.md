# Terraform Dagger Module

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

This module provides Dagger functions for Terraform infrastructure automation including plan, apply, destroy operations with Vault integration.

## Features

- ✅ Terraform plan (text + summary for review), apply, and destroy operations
- ✅ Private CAs added to the trust bundle (`--ca-certs`)
- ✅ Variable management with JSON and environment variables
- ✅ Vault integration for secure secret management
- ✅ State file handling and export capabilities
- ✅ Output extraction and processing
- ✅ Extra files (e.g. a CA bundle) next to the code via `--extra-files`
- ✅ Multi-environment support

## Prerequisites

- Dagger CLI 1.0 or later
- Docker runtime available
- Terraform configuration files

## Quick Start

### Apply Configuration

```bash
# Basic Terraform apply
dagger call -m terraform execute \
  --terraform-dir tests/terraform \
  --operation apply \
  -vv --progress plain \
  export --path=/tmp/terraform/
```

### With Variables

```bash
# Apply with variables
dagger call -m terraform execute \
  --terraform-dir tests/terraform \
  --variables "name=patrick,food=kaiserschmarrn" \
  --operation apply \
  -vv --progress plain \
  export --path=/tmp/terraform/
```

### Get Outputs

```bash
# Extract Terraform outputs
dagger call -m terraform output \
  --terraform-dir ~/projects/terraform/vms/dagger/ \
  -vv --progress plain
```

### Test Module

```bash
# Run comprehensive tests
task test-terraform
```

## API Reference

### Terraform version

The default is pinned in the module and bumped by Renovate. The binary comes
from the `hashicorp/terraform` image, on top of Alpine with `curl`, `git`, `jq`
and `unzip` for `local-exec`. Another version, or another base image that has
`apk`:

```bash
dagger call -m terraform version
dagger call -m terraform --terraform-version 1.15.9 version
dagger call -m terraform --base-image cgr.dev/chainguard/wolfi-base:latest version
```

Terraform refuses a state that a newer version has written. Whoever shares a
state with other tools or an older release of this module has to update them
too, or pin `--terraform-version`.

### Every call runs

`execute` and `output` are never answered from the cache, also when nothing in
the call has changed: the state and the real world may have. In Go code,
`execute` runs once, no matter how often its result is read.

A failed call returns no directory. When an apply without a remote backend
fails halfway, its local state is lost, so use a remote backend for anything
that matters.

### Names the engine cannot resolve (lab zones, split DNS)

The Dagger engine has its own resolver. A zone that the host resolves through
split DNS (e.g. systemd-resolved with `~lab.example` routed to an internal
server) does not resolve inside the container. Two ways around it:

```bash
# a whole zone: hand the container your own resolv.conf
printf 'nameserver 10.100.136.115\nnameserver 10.100.101.5\n' > /tmp/lab-resolv.conf
dagger call -m terraform execute ... --resolv-conf /tmp/lab-resolv.conf

# a single name: pin it to an address, TLS/SNI still see the real name
dagger call -m terraform execute ... \
  --bind-service tcp://10.100.136.223:443 --bind-service-alias minio.lab.example
```

The two are exclusive: the bind alias is answered by the engine's resolver,
which `--resolv-conf` replaces. `output` takes `--resolv-conf` too.

### Execute Operations

```bash
# Apply with secret variables
dagger call -m terraform execute \
  --terraform-dir tests/terraform \
  --variables "name=patrick" \
  --secret-json-variables file://tests/terraform/terraform.tfvars.json \
  --operation apply \
  export --path=/tmp/terraform/

# Destroy infrastructure
dagger call -m terraform execute \
  --terraform-dir tests/terraform \
  --operation destroy \
  --progress plain
```

### Vault Integration

```bash
# Apply with Vault secrets
dagger call -m terraform execute \
  --terraform-dir /path/to/terraform \
  --vault-secret-id env://VAULT_SECRET_ID \
  --vault-role-id env://VAULT_ROLE_ID \
  --variables "vault_addr=https://vault.example.com:8200" \
  --operation apply \
  export --path=/tmp/terraform/
```

### Apply Part Of A Shared State, Safely

For a configuration that manages more than the caller owns. For example, one
list of secrets for many clusters: an untargeted apply with only the caller's
entries would plan to delete everyone else's.

```bash
dagger call -m terraform execute \
  --terraform-dir /path/to/terraform \
  --operation apply \
  --targets 'vault_kv_secret_v2.this["kv-a/app"],vault_kv_secret_v2.this["kv-a/db"]' \
  --refuse-destroy \
  export --path=/tmp/terraform/
```

- `--targets`: comma-separated resource addresses, one `-target` each. Also honoured by `destroy`.
- `--refuse-destroy` (apply only): plans to a file and aborts with
  `REFUSING TO APPLY` if any resource change contains `delete` (a replace
  does too). Otherwise it applies **that** plan, not a fresh one. The plan
  files hold values and are removed before the directory is returned.

### Pin A Hostname (`--bind-service`)

`/etc/hosts` is read-only inside a Dagger exec. When the engine's resolver
cannot answer a name reliably (a lab zone without public NS records), let
the caller's host forward the port and bind it under the real name. TLS and
SNI still see that name:

```bash
dagger call -m terraform execute \
  --terraform-dir /path/to/terraform \
  --bind-service tcp://10.31.103.9:443 \
  --bind-service-alias openbao.example.lab \
  --vault-addr https://openbao.example.lab \
  --operation apply
```

The two flags go together. One name per call; the service forwards the one port it was given.

### Files Next To The Code (`--extra-files`)

Some providers want a file, not a string, e.g. a CA bundle
(`ca_cert_file = "${path.module}/ca.crt"`). Instead of keeping a copy in the
Terraform directory, hand it in; each file lands in the working directory
under its base name:

```bash
dagger call -m terraform execute \
  --terraform-dir /path/to/terraform \
  --extra-files /path/to/ca.crt \
  --operation apply \
  --refuse-destroy \
  export --path=/tmp/terraform/
```

- Comma-separated for several: `--extra-files a.crt,b.crt`.
- Works for every operation and for `output`.
- A name that already exists in `--terraform-dir`, two extra files with the
  same name, or `terraform.tfvars.json` together with
  `--secret-json-variables` is an error: nothing is shadowed silently.
- The files are not part of the returned directory, so an exported state
  folder can be fed back as `--terraform-dir` with the same `--extra-files`.

### Plan For Review (`--operation plan`)

Plans without applying, for a PR check or a review before an apply:

```bash
dagger call -m terraform execute \
  --terraform-dir /path/to/terraform \
  --operation plan \
  export --path=/tmp/terraform-plan/
```

The returned directory carries:

- `plan.txt`: what `terraform show` prints for the plan (sensitive values redacted).
- `plan-summary.json`: the counts `terraform plan` reports, plus every changed address:
  ```json
  {"add": 1, "change": 0, "destroy": 0,
   "resources": [{"address": "zitadel_application_oidc.app[\"x\"]", "actions": "create"}]}
  ```
  `add` counts creates (including the create half of a replace), `change`
  counts updates, `destroy` counts deletes (including the delete half of a
  replace). No-op and read-only changes are left out.

The binary plan and its JSON hold values, so neither is returned. An apply
plans again; use `--refuse-destroy` on it to make sure the apply deletes
nothing the review did not show.

### Private CAs (`--ca-certs`)

For a provider that talks to an endpoint signed by a private CA (a lab
ZITADEL, Vault, ...). The PEM files are **added** to the container's system
trust bundle:

```bash
dagger call -m terraform execute \
  --terraform-dir /path/to/terraform \
  --ca-certs /path/to/lab-root-ca.pem \
  --operation plan
```

- Added, not swapped in: `SSL_CERT_FILE` would replace the system roots, and
  `terraform init` could no longer reach the provider registry.
- Comma-separated for several: `--ca-certs a.pem,b.pem`.
- A file without `-----BEGIN CERTIFICATE-----` fails the run.
- `execute` only. `output` reads the state backend and talks to no provider.

### Output Extraction

```bash
dagger call -m terraform output \
  --terraform-dir /path/to/terraform \
  --progress plain
```

## Variable Priority

Variables are processed in the following priority order (highest to lowest):

1. `--variables` parameter (command line). A value cannot contain a comma and
   shows up in logs, so lists and secrets belong into the JSON file
2. `--secret-json-variables` parameter (JSON file)
3. Environment variables
4. Terraform default values

## Examples

See the [main README](../README.md#terraform) for detailed usage examples.

## Testing

```bash
task test-terraform
```

## Resources

- [Terraform Documentation](https://terraform.io/docs/)
- [HashiCorp Vault](https://vaultproject.io/)
- [Terraform Providers](https://registry.terraform.io/)

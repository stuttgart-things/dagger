# packer

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Builds templates of VMs with [Packer](https://developer.hashicorp.com/packer),
and manages them in vCenter and Proxmox.

| Function | |
|---|---|
| `bake` | build a template |
| `vcenteroperation` | move, rename or delete a VM or template in vCenter |
| `check-datastores`, `check-networks` | list what vCenter has |
| `proxmoxoperation` | move, rename or delete a VM or template in Proxmox |
| `get-proxmox-template-id-by-name` | find the VMID of a name |
| `list-proxmox-resources`, `check-proxmox-storage`, `check-proxmox-networks` | list what Proxmox has |

All of them run every time, nothing is served from the cache.

## Build

```bash
dagger call -m packer bake \
  --local-dir . \
  --build-path tests/packer/hello/hello.pkr.hcl
```

This returns the log of Packer. A failed build is an error with the end of the
log. The build only sees the directory of the `.pkr.hcl` file.

The container has Ansible, with `hvac` for lookups in Vault, `sshpass`, `git` and
`mkisofs`. `packer init` installs the plugins. `--init-only` stops after that.

### Variables

They come from three sources. Later ones override earlier ones:

| | |
|---|---|
| `--vars-file vars.yaml` | YAML file |
| `--sops-file secrets.yaml` | YAML file encrypted with SOPS, needs `--sops-age-key` |
| `--vars "name=tpl,owner=me"` | from the command line, without commas in the values |

The files are relative to the directory of the build.

```bash
dagger call -m packer bake \
  --local-dir . --build-path tests/packer/vars/template.pkr.hcl \
  --vars-file vars.yaml \
  --sops-file secrets.enc.yaml --sops-age-key env://SOPS_AGE_KEY \
  --vars "environment=prod"
```

### Vault

`--vault-addr`, `--vault-token`, `--vault-role-id` and `--vault-secret-id` set
the variables that Packer and Ansible use. The certificate of Vault is not
checked.

```bash
dagger call -m packer bake \
  --local-dir ./builds/ubuntu --build-path ubuntu.pkr.hcl \
  --vault-addr https://vault.example.com:8200 --vault-token env://VAULT_TOKEN
```

## vCenter

```bash
GOVC=(--vcenter env://VCENTER_URL --username env://VCENTER_USER --password env://VCENTER_PASSWORD)

dagger call -m packer vcenteroperation "${GOVC[@]}" \
  --operation rename --source /Datacenter/vm/build/new --target golden
dagger call -m packer vcenteroperation "${GOVC[@]}" \
  --operation move --source /Datacenter/vm/build/golden --target /Datacenter/vm/templates
dagger call -m packer vcenteroperation "${GOVC[@]}" \
  --operation delete --source /Datacenter/vm/templates/old

dagger call -m packer check-datastores "${GOVC[@]}" --datacenter Datacenter contents
dagger call -m packer check-networks "${GOVC[@]}" contents
```

Deleting something that does not exist is not an error. The certificate of
vCenter is not checked.

## Proxmox

These functions use the library of
[pvectl](https://github.com/stuttgart-things/pvectl) and need a token of the
API. The certificate is checked with `--proxmox-ca-cert` (the CA of the cluster,
`/etc/pve/pve-root-ca.pem`) or `--proxmox-fingerprint`.

```bash
PVE=(--proxmox-url env://PVE_URL --token-id env://PVE_TOKEN_ID --token-secret env://PVE_TOKEN
  --proxmox-ca-cert file://pve-root-ca.pem)

dagger call -m packer get-proxmox-template-id-by-name "${PVE[@]}" --name ubuntu26
dagger call -m packer proxmoxoperation "${PVE[@]}" --operation rename --node pve1 --vmid 100 --target golden
dagger call -m packer list-proxmox-resources "${PVE[@]}" --resource-type vm
```

The operations return the ID of the task.

## Test

```bash
./tests/smoke/packer.sh
```

This uses a simulator of vCenter and a fake of Proxmox.

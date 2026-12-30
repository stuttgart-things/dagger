# Ansible Dagger Module

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Runs Ansible playbooks, and builds and releases Ansible collections.

## Run playbooks

```bash
dagger call -m ansible execute \
  --src . \
  --playbooks tests/ansible/hello.yaml,tests/ansible/hello2.yaml \
  --progress plain
```

Against hosts, with collections and parameters:

```bash
export SSH_USER=sthings
export SSH_PASSWORD=<REPLACEME>

dagger call -m ansible execute \
  --src . \
  --requirements tests/ansible/requirements.yaml \
  --inventory /path/to/inventory \
  --playbooks sthings.baseos.setup \
  --ssh-user env://SSH_USER \
  --ssh-password env://SSH_PASSWORD \
  --parameters "send_to_homerun=false" \
  --progress plain
```

- **Playbooks run on every call**, also with the same input. A parameter that only changes between runs, such as `run_id=$(date +%s%N)`, is not needed anymore.
- The collections and roles from `--requirements` are installed once for the same file. Pin their versions, or you keep the ones from the first run. If Galaxy or GitHub cannot be reached, the installation is tried again after 5, 15 and 45 seconds.
- `--parameters` takes `key=value` pairs, a JSON object (`'{"bin": {"k9s": "0.50"}}'`, keeps the types) or `@file`.
- `--env-secrets` takes a secret with one `NAME=value` per line, e.g. `--env-secrets file://ansible.env`. The variables are for playbooks that read them with `lookup('env', ...)`.
- `--vault-app-role-id`, `--vault-secret-id` and `--vault-url` set `VAULT_ROLE_ID`, `VAULT_SECRET_ID` and `VAULT_ADDR`.
- `--src` is mounted at `/src`, which is also the working directory.

`execute-and-export` takes the same parameters and returns files from the container:

```bash
dagger call -m ansible execute-and-export \
  --src tests/ansible \
  --playbooks stamp.yaml \
  --export-paths /tmp/stamp \
  export --path /tmp/ansible-files
```

The files end up in one flat directory, so two paths with the same file name are refused.

## Build a collection

```bash
dagger call -m ansible run-collection-build-pipeline \
  --src tests/ansible/collection \
  --version 1.2.3 \
  export --path /tmp/ansible
```

The YAML files directly in `--src` describe the collection, see [tests/ansible/collection](../tests/ansible/collection):

| Key | Becomes |
|---|---|
| `name`, `namespace` | required, in one of the files |
| `description`, `authors`, `license`, `tags`, ... | `galaxy.yml` |
| `playbooks` (`name`, `play`) | `playbooks/<name>.yaml` |
| `vars` (`name`, `file`) | `playbooks/vars/<name>.yaml` |
| `templates` (`name`, `file`) | `playbooks/templates/<name>.yaml` |
| `modules` (`name`, `file`) | `plugins/module_utils/<name>.py` |
| `requirements` | roles that are installed into the collection |

Dashes in role names become underscores. Without `--version`, the version is `YY.MMDD.<minute of the day>` (UTC).

The single steps are `init-collection`, `modify-role-includes` and `build`.

## Create a GitHub release

```bash
dagger call -m ansible github-release \
  --token env://GITHUB_TOKEN \
  --group stuttgart-things \
  --repo dagger \
  --files tests/test-values.yaml,tests/registry/README.md \
  --notes "test" \
  --tag 09.1.6 \
  --title hello
```

## Versions

`dagger call -m ansible version` shows the installed release. `execute`, `execute-and-export`, `run-collection-build-pipeline` and `modify-role-includes` take another one with `--ansible-version`.

Ansible 15 needs Python 3.9 or newer on the hosts, like Ansible 14.

## Test

```bash
task test-ansible
```

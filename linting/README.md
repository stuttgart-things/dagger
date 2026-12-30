# linting

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Checks YAML, Markdown and JSON schema files, scans for secrets and runs
pre-commit hooks. No function needs a secret.

| Function | Tool | Returns |
|---|---|---|
| `lint-yaml` | yamllint | report |
| `lint-markdown` | mdl | report |
| `scan-secrets` | detect-secrets | JSON report |
| `run-pre-commit` | pre-commit | output of the hooks |
| `validate-json-schema` | | list of the checked files |

Findings do not fail a call, except for `validate-json-schema`. With
`--fail-on-finding` they do, and the error contains the report. A linter that
could not run is always an error.

## YAML and Markdown

```bash
dagger call -m linting lint-yaml --src tests/linting/yaml export --path /tmp/yaml.txt
dagger call -m linting lint-markdown --src tests/linting/markdown export --path /tmp/markdown.txt

# as a gate
dagger call -m linting lint-yaml --src . --fail-on-finding contents
```

The configuration is `.yamllint` or `.mdlrc` in the source, if there is one.
Use `--config-path` for another file, which has to exist. yamllint only fails
for errors, not for warnings.

## Secrets

```bash
dagger call -m linting scan-secrets --src . --exclude-files '\.git/|node_modules' \
  export --path /tmp/secrets.json
```

## pre-commit

The source has to be a Git repository, including `.git`.

```bash
dagger call -m linting run-pre-commit --src . export --path /tmp/pre-commit.txt

# as a gate, without two of the hooks
dagger call -m linting run-pre-commit --src . \
  --skip-hooks hadolint --skip-hooks shellcheck --fail-on-finding contents
```

| Parameter | Default | |
|---|---|---|
| `--config-path` | `.pre-commit-config.yaml` | |
| `--skip-hooks` | | hook ID, can be repeated |
| `--timeout` | `15m` | for all hooks together, then the call fails |
| `--hook-details` | `false` | show the ID and duration of every hook |

The output is visible with `--progress plain` while the hooks run, and it
contains the diff if a hook changes files. The environments of the hooks are
cached.

### hadolint

There is no Docker daemon in the container, so the hooks of `hadolint/hadolint`
do not work. The binary is installed, use it with a local hook:

```yaml
  - repo: local
    hooks:
      - id: hadolint
        name: Lint Dockerfiles with hadolint
        entry: hadolint
        language: system
        types: [dockerfile]
```

## JSON schemas

Checks that the files can be parsed, not what they contain. The error names all
broken files.

```bash
dagger call -m linting validate-json-schema --src tests/linting/schemas
dagger call -m linting validate-json-schema --src . --glob '*.json'
```

## Test

```bash
./tests/smoke/linting.sh
```

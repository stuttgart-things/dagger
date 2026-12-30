# Dependencies

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Finds outdated dependencies.

| Function | Purpose |
|---|---|
| `update-ansible-requirements` | Report outdated collections of a requirements file |
| `apply-ansible-updates` | Update all collections, returns the file |
| `update-ansible-requirements-and-apply` | Update some collections, returns the file |
| `renovate-dry-run` | Show what Renovate would do in a GitHub repository |

Every call looks up the current versions, nothing comes from the cache. A failed
lookup is an error.

## Ansible collections

```bash
# Only report
dagger call -m dependencies update-ansible-requirements \
  --requirements-file requirements.yaml

# Update all
dagger call -m dependencies apply-ansible-updates \
  --requirements-file requirements.yaml \
  export --path requirements.yaml

# Update some
dagger call -m dependencies update-ansible-requirements-and-apply \
  --requirements-file requirements.yaml \
  --collections-to-update community.general,sthings-baseos \
  export --path requirements.yaml
```

Looked up are:

- collections from Galaxy with an exact `version`
- archives from GitHub releases, `https://github.com/<owner>/<repo>/releases/download/<tag>/<name>-<version>.tar.gz`.
  Select them by `<name>`, for example `sthings-baseos`

All others are reported as `not checked`: without a version, with a range, or
with their own `source`. Only the versions in the file change, comments and
formatting stay. A version is never lowered.

`--github-token env://GITHUB_TOKEN` helps against the rate limit of GitHub and
is needed for private repositories. For your own Galaxy server, set
`--galaxy-url` on the module:

```bash
dagger call -m dependencies --galaxy-url https://galaxy.example.com \
  update-ansible-requirements --requirements-file requirements.yaml
```

## Renovate

```bash
dagger call -m dependencies renovate-dry-run \
  --repo stuttgart-things/ansible \
  --github-token env://GITHUB_TOKEN
```

Nothing is changed in the repository. The log shows with `DRY-RUN` what
Renovate would do. The call fails if Renovate fails.

`--config` takes a global Renovate configuration in addition to the one in the
repository. The version of Renovate is an argument of the module,
`--renovate-version`.

## Test

```bash
./tests/smoke/dependencies.sh
```

Needs no secrets. Collections are looked up on a local web server.

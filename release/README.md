# Release

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Runs [semantic-release](https://semantic-release.gitbook.io/) for a Git
repository and deletes release tags.

Both functions change the remote repository, so they always run: nothing comes
from the cache.

| Function | Purpose |
|---|---|
| `semantic` | Dry run, then the real release |
| `delete-tag` | Delete a tag from the remote `origin` |

## semantic

```bash
# Only show what would be released
dagger call -m release semantic \
  --src . \
  --token env://GITHUB_TOKEN \
  --dry-run-only

# Release
dagger call -m release semantic \
  --src . \
  --token env://GITHUB_TOKEN
```

`--src` needs `.git` with the full history and all tags. In GitHub Actions, set
`fetch-depth: 0` on `actions/checkout`.

The repository has to contain a
[configuration](https://semantic-release.gitbook.io/semantic-release/usage/configuration),
for example `.releaserc`:

```json
{
  "branches": ["main"],
  "plugins": [
    ["@semantic-release/commit-analyzer", {"preset": "conventionalcommits"}],
    ["@semantic-release/release-notes-generator", {"preset": "conventionalcommits"}],
    "@semantic-release/changelog",
    "@semantic-release/github",
    "@semantic-release/git"
  ]
}
```

Besides the plugins that ship with semantic-release, `changelog`, `git` and
`exec` are installed, and the presets `angular` and `conventionalcommits`.
Commands of the `exec` plugin can use `bash`, `curl`, `git`, `jq`, `make`,
`ssh` and `yq`.

Git uses the token for `github.com`, also if the remote is an SSH address. The
token is not written to `.git/config`. If the plugins expect it in another
variable than `GITHUB_TOKEN`, set `--token-name`.

## delete-tag

```bash
dagger call -m release delete-tag \
  --src . \
  --release-tag v1.0.0 \
  --git-config file://$HOME/.gitconfig
```

The Git config has to grant write access to `origin`, for example with
`url.<base>.insteadOf`. Credential helpers that are programs on your machine do
not work: they do not exist in the container.

GitHub turns the release of a deleted tag into a draft. Your local tag stays,
delete it with `git tag -d v1.0.0`.

## Versions

The version of semantic-release is an argument of the module, everything else
is pinned in `container.go`:

```bash
dagger call -m release --semantic-release-version 26.0.3 semantic \
  --src . --token env://GITHUB_TOKEN --dry-run-only
```

## Test

```bash
./tests/smoke/release.sh
```

It releases throwaway repositories on a local git daemon and needs no secrets.

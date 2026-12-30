# Go

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Lints, tests, scans, builds and releases Go projects.

| Function | Purpose |
|---|---|
| `lint` | [golangci-lint](https://golangci-lint.run/), uses the `.golangci.yml` of the project |
| `test` | `go test` with coverage |
| `security-scan` | [gosec](https://github.com/securego/gosec): unsafe patterns in your code |
| `govulncheck` | Known vulnerabilities your code can reach |
| `build-binary` | Static binary |
| `ko-build` | Image with [ko](https://ko.build/), pushed to a registry |
| `release` | GitHub release with [goreleaser](https://goreleaser.com/) |

`get-go-lang-container`, `get-ko-container` and `get-releaser-container` return
the images with caches for modules and builds, to use them on your own.

## Lint and test

```bash
dagger call -m go lint --src . stdout
dagger call -m go test --src .
```

golangci-lint refuses a `go.mod` with a newer Go than it was built with. Set
`--lint-version` then.

## build-binary

```bash
dagger call -m go build-binary \
  --src . \
  --go-main-file ./cmd/myapp \
  --bin-name myapp \
  --ldflags "-s -w; cmd.version=1.2.3; cmd.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  --package-name github.com/stuttgart-things/myapp \
  export --path /tmp/build
```

`--ldflags` takes variables as `name=value` and linker flags, separated by
semicolons. `--package-name` is put in front of every variable, here
`github.com/stuttgart-things/myapp/cmd.version`.

The default of `--go-main-file` is `main.go`. That only builds if the package
has no other files, otherwise use `.`.

## ko-build

```bash
dagger call -m go ko-build \
  --src . \
  --repo ghcr.io/stuttgart-things/myapp \
  --token env://GITHUB_TOKEN

# Only build
dagger call -m go ko-build --src . --push false
```

Returns the reference with the digest. A push always runs, it never comes from
the cache.

## release

```bash
# Check the configuration
dagger call -m go release --src . --token env://GITHUB_TOKEN --check-only contents

# Build, but do not publish
dagger call -m go release --src . --token env://GITHUB_TOKEN --snapshot contents

# Release the tag of the current commit
dagger call -m go release --src . --token env://GITHUB_TOKEN \
  export --path /tmp/goreleaser.log
```

Returns the log of goreleaser. If goreleaser fails, the call fails and the error
contains the log, an `export` does not run then. `--check-only` accepts
deprecated options, the log names them.

## security-scan

```bash
dagger call -m go security-scan --src . export --path report.txt
dagger call -m go security-scan --src . --fail-on-finding contents
```

Findings only fail the call with `--fail-on-finding`. Code that gosec cannot
analyse always does.

## govulncheck

Reads the Go vulnerability database and analyses the call graph. It only reports
vulnerabilities on a path your code can reach, which makes it usable as a gate.

```bash
dagger call -m go govulncheck --src . export --path report.txt

# Keep the report and fail for a finding: call twice
dagger call -m go govulncheck --src . --format sarif export --path report.sarif
dagger call -m go govulncheck --src . --format sarif --fail-on-finding contents
```

With `--fail-on-finding` the call returns an error, so an `export` does not run.

govulncheck only signals findings with its exit code in the format `text`. For
`json`, `sarif` and `openvex`, `--fail-on-finding` runs it once more as text.

The database changes independently of your code. `--no-cache` scans again even if
the code has not changed.

`--go-version` is a minimum: a newer version in `go.mod` wins.

## Versions

The default versions of all tools are pinned in the module and updated by
Renovate. Every function takes other ones: `--go-version`, `--lint-version`,
`--ko-version`, `--releaser-version`, `--secure-go-version` and
`--govulncheck-version`.

## Test

```bash
./tests/smoke/go.sh
```

It pushes to a throwaway registry and needs no secrets.

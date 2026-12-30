# python

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Lints, tests and scans Python projects, and builds their images.

| Function | |
|---|---|
| `lint` | lint with [ruff](https://docs.astral.sh/ruff/) |
| `format-check` | check the format with ruff |
| `test` | run [pytest](https://docs.pytest.org/) |
| `test-with-coverage` | run pytest and report the coverage |
| `security-scan` | search for insecure code with [bandit](https://bandit.readthedocs.io/) |
| `build-image` | build an image from a Dockerfile |
| `build-and-push-image` | build an image and push it |

All of them fail if they find something.

## Lint and scan

```bash
dagger call -m python lint --src tests/python
dagger call -m python format-check --src tests/python
dagger call -m python security-scan --src tests/python
```

They look at `src/`, and the first two also at `tests/`. Use `--paths src/,app.py`
or `--scan-path .` for other paths. `security-scan` ignores findings of low
severity.

New versions of ruff bring new rules and change the format. `--ruff-version`
keeps the version of a project.

## Test

```bash
dagger call -m python test --src tests/python
dagger call -m python test-with-coverage --src tests/python
```

This installs the project with its extra `dev`, which has to include pytest.
`--install-extra` takes other arguments for `pip install`:

```bash
dagger call -m python test --src . --install-extra "-r requirements-dev.txt"
```

## Image

```bash
dagger call -m python build-and-push-image \
  --src tests/python \
  --image-ref ghcr.io/myorg/myapp:1.0.0 \
  --username myuser --token env://GITHUB_TOKEN \
  --version 1.0.0
```

This returns the reference with its digest. Without `--username` and `--token`
the push is anonymous. `--version`, `--commit` and `--date` are the build
arguments `VERSION`, `COMMIT` and `DATE`.

## Versions

`--python-version` is a tag of the image `python`, e.g. `3.12-slim`.

## Test of this module

```bash
./tests/smoke/python.sh
```

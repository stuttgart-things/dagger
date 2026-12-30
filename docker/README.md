# Docker

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Lints Dockerfiles, builds images from them and pushes them to a registry. Also
collects Alpine packages for an offline installation.

| Function | Purpose |
|---|---|
| `lint` | Check a Dockerfile with [hadolint](https://github.com/hadolint/hadolint) |
| `build` | Build an image, to inspect it or to `push` it |
| `build-and-push` | Build an image and push it |
| `mirror-apk-packages` | Zip archive of Alpine packages with all dependencies |

## lint

```bash
dagger call -m docker lint --src tests/docker

# Also fail for warnings
dagger call -m docker lint --src tests/docker --threshold warning
```

The findings are returned. The call fails if one of them reaches `--threshold`
(default `error`). A `.hadolint.yaml` in the source is used.

## build

```bash
dagger call -m docker build --src tests/docker \
  --build-args VERSION=1.2.3 \
  get-container label --name version
```

Repeat `--build-args` for more arguments. A value with a comma needs CSV
quoting: `--build-args '"LIST=a,b"'`. Build arguments are not for secrets, they
stay in the image history.

`--with-directories` adds the content of more directories to the root of the
build context.

## build-and-push

```bash
# ttl.sh needs no login. The tag is the lifetime, everybody can pull the image
dagger call -m docker build-and-push \
  --source tests/docker \
  --repository-name stuttgart-things/test \
  --registry-url ttl.sh \
  --tag 1h

dagger call -m docker build-and-push \
  --source tests/docker \
  --repository-name stuttgart-things/test \
  --registry-url ghcr.io \
  --registry-username env://GITHUB_USER \
  --registry-password env://GITHUB_TOKEN \
  --build-args VERSION=1.2.3 \
  --tag 1.2.3
```

Every call builds and pushes, nothing comes from the function cache. The output
contains the reference with the digest. Tags cannot contain a `+`, so
`1.2.3+build` is pushed as `1.2.3-build`.

## mirror-apk-packages

```bash
dagger call -m docker mirror-apk-packages \
  --image alpine:3.25 \
  --apk-packages curl,git \
  export --path /tmp/apk.zip

# Package list from a file, packages of community and main
dagger call -m docker mirror-apk-packages \
  --image alpine:3.25 \
  --packages-file tests/docker/packages.yaml \
  --apk-repo community \
  export --path /tmp/apk.zip
```

The Alpine version of `--image` has to match the system that installs the
packages. `SUMMARY.txt` in the archive lists the packages and the commands for
the installation. With the archive extracted to `/mirror`:

```bash
echo /mirror/v3.25/main > /etc/apk/repositories
echo /mirror/v3.25/community >> /etc/apk/repositories
apk add git-lfs
```

## Versions

The version of hadolint is an argument of the module (`--hadolint-version`).
`--base-hadolint-container` replaces the image, for example with one from your
own registry.

## Test

```bash
./tests/smoke/docker.sh
```

It pushes to a throwaway registry in the network of the Dagger engine and needs
no secrets.

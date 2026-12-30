# crane

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Copies images between registries and resolves tags to digests with
[crane](https://github.com/google/go-containerregistry/tree/main/cmd/crane),
without a Docker daemon.

| Function | |
|---|---|
| `copy` | copy an image, returns the target with its digest |
| `digest` | digest a reference points at right now |
| `same-digest` | check that two references point at the same image |

All calls run every time, they are never served from the cache. Failures of the
connection or the server, and rate limits, are retried up to three times after
5, 15 and 45 seconds.

## copy

```bash
# to a private registry
dagger call -m crane copy \
  --source nginx:1.29 --target ghcr.io/myorg/nginx:1.29 \
  --target-username myuser --target-password env://GITHUB_TOKEN

# between private registries, for all platforms
dagger call -m crane copy \
  --source harbor.example.com/project/app:1.0 --target ghcr.io/myorg/app:1.0 \
  --source-username admin --source-password env://HARBOR_PASSWORD \
  --target-username myuser --target-password env://GITHUB_TOKEN \
  --platform all

# with the logins of Docker
dagger call -m crane copy \
  --source harbor.example.com/project/app:1.0 --target ghcr.io/myorg/app:1.0 \
  --docker-config-secret file://$HOME/.docker/config.json
```

**Only `linux/amd64` is copied by default**, also from an image for several
platforms. Use `--platform all` for the whole image, e.g. if it is signed.

`--source-registry` and `--target-registry` are only needed if the login is not
for the host of the reference. References without a host are on Docker Hub.
`--insecure` allows registries without TLS or with an invalid certificate.

## digest and same-digest

```bash
dagger call -m crane digest --ref ghcr.io/myorg/app:1.2.3

# fails if latest and the release are different images
dagger call -m crane same-digest \
  --ref-a ghcr.io/myorg/app:latest --ref-b ghcr.io/myorg/app:1.2.3
```

For an image for several platforms, this is the digest of the index, which is
the one that is signed. `--platform` returns that of one platform. Both take
`--username`, `--password`, `--registry` and `--insecure`.

## Version

`--version` is the version of crane:

```bash
dagger call -m crane --version 0.21.0 digest --ref nginx:1.29
```

## Test

```bash
./tests/smoke/crane.sh
```

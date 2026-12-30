# Cosign Dagger Module

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

A Dagger module that signs, attests and verifies container images and OCI
artefacts keylessly with Sigstore's [cosign](https://github.com/sigstore/cosign).

## Features

- Sign an artefact by digest with a Fulcio certificate and a Rekor entry
- Attach a predicate, such as a CycloneDX SBOM, as a signed attestation
- Verify signatures and attestations against an OIDC issuer and an identity
- Prove that verification refuses an identity that is not yours
- A pinned cosign release, copied from `gcr.io/projectsigstore/cosign:v<version>`

## Common Parameters

Every function takes `--cosign-version` (default `v2.6.6`). It stays on 2.x
because Kyverno does not find what cosign 3 writes by default in every registry
([kyverno#16664](https://github.com/kyverno/kyverno/issues/16664)).

Every function also takes `--registry`, `--registry-username` and
`--registry-password`. The registry is derived from `--ref` when not given. The
login runs in the same exec as cosign, with its config on a temporary mount, so
credentials never end up in a cached layer.

## Decisions

- **Digests only for signing.** `sign` and `attest` refuse a ref without
  `@sha256:`. A signature on a tag is a signature on a name somebody can move.
  Resolve the tag first with `crane digest`; for a multi-arch release that is
  the index digest. A tag in front of the digest is harmless: cosign's payload
  names the repository and the digest only.
- **The identity is the calling workflow.** Fulcio writes the workflow that
  requested the OIDC token into the certificate. Request the token in the
  repository's own workflow and pass it in. A reusable workflow template that
  signs would make every repository using it sign as the template.
- **The token is passed in, not requested.** `--identity-token` takes a token
  with audience `sigstore`. It reaches cosign as `SIGSTORE_ID_TOKEN`, never as
  an argument, and `ACTIONS_ID_TOKEN_REQUEST_*` never enter the container.
- **No default identity.** Verification needs `--certificate-oidc-issuer` and
  exactly one of `--certificate-identity` or `--certificate-identity-regexp`.
- **Verification has to be able to refuse.** `verify-refuses` succeeds only when
  cosign refuses an identity because it does not match. It fails when the
  verification passes, and also when cosign fails for any other reason, such as
  an artefact with no signature at all.
- **Never cached.** Every function is `+cache="never"` and runs cosign fresh.
  Signing writes to a registry and Rekor, and a verification is only as current
  as the state it read.
- **Locally, only verification works.** Signing needs a CI OIDC token.
- **Transient errors are retried.** See [Retries](#retries).

## Retries

Every function pulls its images before it runs cosign, and pulls them again
after a transient error: three more times, after 5, 15 and 45 seconds.

`sign` and `attest` upload an entry to Rekor. cosign's Rekor client retries a
failed upload three times without waiting in between, so a Rekor outage of a
few seconds fails the call within about a second:

```
POST https://rekor.sigstore.dev/api/v1/log/entries giving up after 4 attempt(s)
```

Both functions therefore run cosign again when it fails with a transient
error: a Sigstore client (such as the Rekor upload) that gave up after its own
retries, a 5xx answer, a rate limit or a dropped connection. Any other error (an invalid or
expired token, a refused push, a missing image, a Rekor 4xx rejection) fails
at once. When an attempt fails with such an error after an earlier transient
one, that last error is the one reported. The
retries run inside the one exec that runs cosign, so no attempt is answered
from Dagger's cache.

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `attempts` | int | `4` | Times to run cosign, at most `10`; `1` (or `0`) disables retrying |
| `retry-delay` | int | `15` | Seconds before the first retry; doubled before each further one, up to 60s or `retry-delay`, whichever is longer |

The defaults wait 15s, 30s and 60s, 105s in all. A combination that would wait
more than 300s in all is refused before cosign runs.

With retrying on, each attempt starts with a line such as
`cosign: 15:02:17Z attempt 2 of 4`, and each failed attempt's output is
followed by one such as
`cosign: 15:02:17Z transient error on attempt 2 of 4, retrying in 30s`. The
report `sign` and `attest` return covers all attempts: after a successful retry
it still holds the errors of the attempts before, and the last attempt's
output is what follows the last marker line. The identity token and the
registry password are never printed.

- **Mind the token's lifetime.** Every attempt uses the same identity token,
  and a CI token is short-lived (GitHub Actions: minutes). Keep the total wait
  well inside it, about two minutes at most. A token that expired in the
  meantime fails with a non-transient error and ends the retries.
- **Running cosign again is safe.** An upload that failed may have reached
  Rekor after all; the next attempt signs again, so the digest may then carry
  two signatures, either of which verifies. With `--replace`, `attest` drops an
  attestation an earlier attempt managed to attach.
- **The verify functions retry the same errors**, after 5, 10 and 20 seconds,
  without parameters for it. A refusal is not a transient error: it fails at
  once and stays a refusal.

## Sign

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `ref` | string | Yes | Artefact to sign, pinned to a digest |
| `identity-token` | Secret | Yes | OIDC token with audience `sigstore` |
| `attempts` | int | No | Times to run cosign on transient errors (default `4`, at most `10`), see [Retries](#retries) |
| `retry-delay` | int | No | Seconds before the first retry (default `15`), see [Retries](#retries) |

The registry credentials need push access, since the signature is stored in
the artefact's repository. Returns cosign's report, which includes the Rekor
entry and where the signature was pushed.

## Attest

| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| `ref` | string | Yes | - | Artefact to attest, pinned to a digest |
| `predicate` | File | Yes | - | Predicate document, e.g. a CycloneDX SBOM |
| `predicate-type` | string | Yes | - | cosign type name (`cyclonedx`, `spdxjson`, `slsaprovenance`, …) or URI |
| `identity-token` | Secret | Yes | - | OIDC token with audience `sigstore` |
| `replace` | bool | No | `false` | Replace earlier attestations of the same type |
| `attempts` | int | No | `4` | Times to run cosign on transient errors (at most `10`), see [Retries](#retries) |
| `retry-delay` | int | No | `15` | Seconds before the first retry, see [Retries](#retries) |

An empty predicate is refused. `verify-attestation` refuses to choose between
attestations of one type that carry different predicates, so pass `--replace`
from any job that can attest the same digest twice, e.g. on a re-run.

## Verify

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `ref` | string | Yes | Artefact to verify |
| `certificate-oidc-issuer` | string | Yes | Issuer the certificate must name |
| `certificate-identity` | string | One of | Exact identity (certificate SAN) |
| `certificate-identity-regexp` | string | One of | Identity regexp; anchor and escape it |

Returns the verified payloads as JSON. Fails when no signature verifies.

```bash
dagger call -m cosign verify \
  --ref ghcr.io/stuttgart-things/schmetterpause@sha256:72be6d814478927f4894ac586fd88bd19cb0a570792e84dda3bfc4147a07c852 \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity-regexp '^https://github\.com/stuttgart-things/schmetterpause/\.github/workflows/ci\.yml@refs/'
```

## VerifyAttestation

Takes the parameters of `verify` plus `predicate-type`, and returns the
predicate as `predicate.json`.

```bash
dagger call -m cosign verify-attestation \
  --ref ghcr.io/stuttgart-things/schmetterpause@sha256:72be6d814478927f4894ac586fd88bd19cb0a570792e84dda3bfc4147a07c852 \
  --predicate-type cyclonedx \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity-regexp '^https://github\.com/stuttgart-things/schmetterpause/\.github/workflows/ci\.yml@refs/' \
  export --path sbom.cdx.json
```

## VerifyRefuses

Takes the parameters of `verify`, with an identity that must **not** match, and
an optional `predicate-type` to check an attestation instead of a signature.

```bash
dagger call -m cosign verify-refuses \
  --ref ghcr.io/stuttgart-things/schmetterpause@sha256:72be6d814478927f4894ac586fd88bd19cb0a570792e84dda3bfc4147a07c852 \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity-regexp '^https://github\.com/stuttgart-things/not-this-repository/'
```

## GitHub Actions

Request the token and call the module in the same step, so the token lives no
longer than it has to and is not written to `GITHUB_ENV`.

```yaml
jobs:
  sign:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      packages: write   # the signature and attestation are pushed next to the image
      id-token: write   # without it there is no identity to sign as
    steps:
      - uses: actions/checkout@v5
      - name: Sign and attest
        env:
          REF: ghcr.io/myorg/app@sha256:...   # e.g. from crane digest
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
        run: |
          set -euo pipefail
          SIGSTORE_TOKEN=$(curl -fsSL \
            -H "Authorization: bearer ${ACTIONS_ID_TOKEN_REQUEST_TOKEN}" \
            "${ACTIONS_ID_TOKEN_REQUEST_URL}&audience=sigstore" | jq -r .value)
          echo "::add-mask::${SIGSTORE_TOKEN}"
          export SIGSTORE_TOKEN

          dagger call -m github.com/stuttgart-things/dagger/cosign@<version> sign \
            --ref "${REF}" \
            --identity-token env://SIGSTORE_TOKEN \
            --registry-username "${GITHUB_ACTOR}" \
            --registry-password env://GITHUB_TOKEN

          dagger call -m github.com/stuttgart-things/dagger/trivy@<version> \
            sbom --image-ref "${REF}" export --path sbom.cdx.json

          dagger call -m github.com/stuttgart-things/dagger/cosign@<version> attest \
            --ref "${REF}" \
            --predicate sbom.cdx.json \
            --predicate-type cyclonedx \
            --replace \
            --identity-token env://SIGSTORE_TOKEN \
            --registry-username "${GITHUB_ACTOR}" \
            --registry-password env://GITHUB_TOKEN
```

## Testing

```bash
task test-cosign   # runs tests/smoke/cosign.sh, including the unit tests
```

The unit tests (retry loop, predicate parsing) also run on their own:

```bash
cd cosign && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test ./...
```

## Resources

- [cosign](https://github.com/sigstore/cosign)
- [Fulcio certificate extensions](https://github.com/sigstore/fulcio/blob/main/docs/oid-info.md)
- [Dagger Documentation](https://docs.dagger.io/)

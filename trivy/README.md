# trivy

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Scans images and directories with [trivy](https://trivy.dev) and writes bills
of materials.

| Function | |
|---|---|
| `scan-image` | scan an image in a registry for vulnerabilities |
| `scan-filesystem` | scan a directory for vulnerable dependencies and secrets |
| `sbom` | write a bill of materials for one platform of an image |

All calls run every time, they are never served from the cache: tags move, and
there are new vulnerabilities every day. Only the database of vulnerabilities
is kept between calls. Failures of the connection or the server, and rate
limits, are retried up to three times after 5, 15 and 45 seconds.

## Scans

```bash
dagger call -m trivy scan-image \
  --image-ref ghcr.io/myorg/app:1.2.3 \
  --registry-user env://REGISTRY_USER --registry-password env://REGISTRY_PASSWORD \
  export --path report.json

dagger call -m trivy scan-filesystem --src . export --path report.json
```

The result is the JSON report of trivy with an additional `ParsedSummary`, which
has one line per finding:

```json
"ParsedSummary": [
  "[HIGH] CVE-2022-28948 in gopkg.in/yaml.v3 v3.0.0 (fixed in 3.0.1) -- go.mod",
  "[SECRET] CRITICAL: AWS Access Key ID (in config.txt at line 1)"
]
```

Secrets in an image are in the report, but not in the summary.

| Flag | Default | |
|---|---|---|
| `--severity` | `HIGH,CRITICAL` | severities to report |
| `--fail-on-finding` | `false` | fail if the summary is not empty |
| `--ignore-unfixed` | `false` | leave out vulnerabilities without a fix |
| `--platform` | that of the engine | platform of the image, only for `scan-image` |
| `--trivy-version` | | version of trivy |

With `--fail-on-finding`, the error lists the findings, but there is no report.
To keep it, export it without the flag and check the summary:

```bash
dagger call -m trivy scan-image --image-ref nginx:1.29 export --path report.json
jq -e '.ParsedSummary == []' report.json
```

A scan that could not run is always an error. `scan-filesystem` uses a
`.trivyignore` in the directory.

## sbom

```bash
dagger call -m trivy sbom \
  --image-ref ghcr.io/myorg/app@sha256:... --platform linux/amd64 \
  export --path sbom.cdx.json
```

The image needs a digest, a tag is refused. This returns the one of a tag:
`dagger call -m crane digest --ref ghcr.io/myorg/app:1.2.3`. `--format` is
`cyclonedx` (default) or `spdx-json`.

## Test

```bash
./tests/smoke/trivy.sh
```

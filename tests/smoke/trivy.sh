#!/usr/bin/env bash
# Smoke test for the trivy module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while a
# scan of a moved tag returns the report of the old image, because Dagger
# serves it from its cache.
#
# Runs without secrets: it scans fixtures, public images and a throwaway
# registry with a login.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=trivy
CRANE=gcr.io/go-containerregistry/crane:v0.22.1
# alpine:3.20, the index for all platforms
IMAGE=alpine@sha256:d9e853e87e55526f6b2917df91a2115c36dd7c696a35be12163d44e6e2a4b6bc
MISSING=alpine@sha256:0000000000000000000000000000000000000000000000000000000000000000
REGISTRY="trivy-smoke-registry-$$"

tmp=$(mktemp -d)
trap 'docker rm -f "${REGISTRY}" >/dev/null 2>&1 || true; rm -rf "${tmp}"' EXIT

# The checks run in the background, so failures are kept in a file.
failed() {
  echo "FAIL: $1"
  [ -z "${2:-}" ] || echo "$2"
  touch "${tmp}/failed"
}
# A group of checks in the background can also end without failed, when a
# command in it fails. Without this, nobody would notice.
set -E
trap 'failed "${BASH_SOURCE[0]##*/} stopped in line ${LINENO}" >&2' ERR

# expect_pass <description> <needle> <function and args...>
# Compared with [[ ]], not grep -F: grep takes a multi-line needle as a list of
# alternatives, and an empty line in it matches everything.
expect_pass() {
  local desc=$1 needle=$2 out
  shift 2
  if ! out=$(dagger call -m "./${MODULE}" "$@" 2>&1); then
    failed "${desc} (call failed)" "${out}"
  elif [[ "${out}" != *"${needle}"* ]]; then
    failed "${desc} (missing: ${needle})" "${out}"
  else
    echo "OK: ${desc}"
  fi
}

# expect_fail <description> <needle> <function and args...>
# The needle has to appear in the error, so a call that fails for an unrelated
# reason (a typo'd flag, a pull error) cannot pass as the refusal under test.
expect_fail() {
  local desc=$1 needle=$2 out
  shift 2
  if out=$(dagger call -m "./${MODULE}" "$@" 2>&1); then
    failed "${desc} (call succeeded)" "${out}"
  elif [[ "${out}" != *"${needle}"* ]]; then
    failed "${desc} (failed, but without: ${needle})" "${out}"
  else
    echo "OK: ${desc}"
  fi
}

# expect_json <description> <jq filter> <function and args...>
# The filter has to be true for the returned file.
expect_json() {
  local desc=$1 filter=$2 out
  shift 2
  if ! out=$(dagger call --silent -m "./${MODULE}" "$@" contents 2>"${tmp}/err.${BASHPID}"); then
    failed "${desc} (call failed)" "$(cat "${tmp}/err.${BASHPID}")"
  elif ! jq -e "${filter}" >/dev/null <<<"${out}"; then
    failed "${desc} (not true: ${filter})" "$(head -c 1500 <<<"${out}")"
  else
    echo "OK: ${desc}"
  fi
}

test_filesystem() {
  local vulnerable=(scan-filesystem --src tests/go/vulnerable)
  expect_json "scan-filesystem lists vulnerabilities" \
    '(.ParsedSummary | length > 0) and (.ParsedSummary | length) == ([.Results[].Vulnerabilities[]?] | length)' \
    "${vulnerable[@]}"
  expect_json "scan-filesystem lists secrets" '.ParsedSummary | any(startswith("[SECRET] CRITICAL: AWS"))' \
    scan-filesystem --src "${tmp}/secret"
  expect_json "scan-filesystem has an empty summary without findings" '.ParsedSummary == []' \
    scan-filesystem --src tests/go/calculator --fail-on-finding
  expect_fail "scan-filesystem --fail-on-finding fails" "gopkg.in/yaml.v2" "${vulnerable[@]}" --fail-on-finding
  expect_json "scan-filesystem uses the severities" '.ParsedSummary == []' "${vulnerable[@]}" --severity LOW
  expect_json "scan-filesystem uses a .trivyignore" '.ParsedSummary == []' scan-filesystem --src "${tmp}/ignored"
  expect_json "--trivy-version changes the version" '.ParsedSummary | length > 0' \
    "${vulnerable[@]}" --trivy-version 0.64.1
}

test_image() {
  local scan=(scan-image --image-ref "${address}/smoke/app:main" --registry-user env://TRIVY_SMOKE_USER
    --registry-password env://TRIVY_SMOKE_PASSWORD)

  push alpine:3.20
  expect_json "scan-image logs in and scans" '.Metadata.OS.Name | startswith("3.20.")' "${scan[@]}"
  push alpine:3.21
  expect_json "scan-image scans a moved tag again" '.Metadata.OS.Name | startswith("3.21.")' "${scan[@]}"

  # Debian has vulnerabilities that it does not fix.
  expect_json "scan-image lists vulnerabilities without a fix" \
    '.ParsedSummary | any(contains("no fix available"))' scan-image --image-ref debian:12-slim --platform linux/arm64
  expect_json "scan-image --ignore-unfixed leaves them out" \
    '(.ParsedSummary | any(contains("no fix available")) | not) and .Metadata.ImageConfig.architecture == "arm64"' \
    scan-image --image-ref debian:12-slim --platform linux/arm64 --ignore-unfixed
}

test_sbom() {
  expect_json "sbom writes CycloneDX" '.bomFormat == "CycloneDX" and (.components | length > 0)' \
    sbom --image-ref "${IMAGE}"
  expect_json "sbom writes SPDX" '(.spdxVersion | startswith("SPDX-")) and (.packages | length > 0)' \
    sbom --image-ref "${IMAGE}" --format spdx-json --platform linux/arm64
}

test_errors() {
  expect_fail "sbom refuses a tag" "not pinned to a digest" sbom --image-ref alpine:3.20
  expect_fail "sbom: a missing image is an error" "MANIFEST_UNKNOWN" sbom --image-ref "${MISSING}"
  expect_fail "sbom: a missing platform is an error" "no child with platform" \
    sbom --image-ref "${IMAGE}" --platform linux/mips64
  expect_fail "scan-image: a missing image is an error" "MANIFEST_UNKNOWN" scan-image --image-ref "${MISSING}"
  expect_fail "scan-image: a missing login is an error" "UNAUTHORIZED" \
    scan-image --image-ref "${address}/smoke/app:main"
  expect_fail "scan-image: a user without a password is an error" "needs both a user and a password" \
    scan-image --image-ref "${IMAGE}" --registry-user env://TRIVY_SMOKE_USER
  # Not run by a shell, and not scanned as if nothing was wrong.
  expect_fail "an invalid severity is an error" "trivy fs failed" \
    scan-filesystem --src tests/go/calculator --severity 'HIGH; echo {}'
}

if ! (cd "${MODULE}" && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test ./...); then
  echo "FAIL: unit tests"
  touch "${tmp}/failed"
fi

# Put together here, so that scanners do not find it in this file.
mkdir "${tmp}/secret"
printf 'aws_access_key_id = %s%s\n' AKIA "$(od -An -N8 -tx1 /dev/urandom | tr -d ' \n' | tr 'a-f0189' 'A-F2345')" \
  >"${tmp}/secret/credentials.txt"

# Ignores everything that trivy finds in the fixture.
cp -R tests/go/vulnerable "${tmp}/ignored"
dagger call --silent -m "./${MODULE}" scan-filesystem --src tests/go/vulnerable contents 2>/dev/null |
  jq -r '.Results[].Vulnerabilities[]?.VulnerabilityID' >"${tmp}/ignored/.trivyignore"

# The random password only guards this registry.
TRIVY_SMOKE_USER=smoke
TRIVY_SMOKE_PASSWORD=$(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')
export TRIVY_SMOKE_USER TRIVY_SMOKE_PASSWORD
docker run --rm --entrypoint htpasswd httpd:2.4-alpine -Bbn "${TRIVY_SMOKE_USER}" "${TRIVY_SMOKE_PASSWORD}" >"${tmp}/htpasswd"
docker run -d --name "${REGISTRY}" -v "${tmp}/htpasswd:/htpasswd:ro" \
  -e REGISTRY_AUTH=htpasswd -e REGISTRY_AUTH_HTPASSWD_REALM=smoke \
  -e REGISTRY_AUTH_HTPASSWD_PATH=/htpasswd registry:3 >/dev/null
address=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "${REGISTRY}"):5000
mkdir "${tmp}/docker"
printf '{"auths":{"%s":{"auth":"%s"}}}' "${address}" \
  "$(printf '%s:%s' "${TRIVY_SMOKE_USER}" "${TRIVY_SMOKE_PASSWORD}" | base64 -w0)" >"${tmp}/docker/config.json"
chmod 755 "${tmp}" "${tmp}/docker"

# push <image>: copies it to the tag main
push() {
  docker run --rm -v "${tmp}/docker:/docker:ro" -e DOCKER_CONFIG=/docker "${CRANE}" \
    copy --platform linux/amd64 "$1" "${address}/smoke/app:main" >/dev/null 2>&1 || failed "push of $1"
}

test_filesystem &
test_image &
test_sbom &
test_errors &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

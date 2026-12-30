#!/usr/bin/env bash
# Smoke test for the crossplane module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while the
# container cannot be built, a repeated push pushes nothing because Dagger
# serves it from its cache, or verify reports success without having checked
# anything. The CLI and the core of Crossplane are separate downloads that both
# moved before (#295, #331), and render needs them to work together.
#
# Runs without secrets: it uses a fixture and two throwaway registries, one of
# them with a login.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=crossplane
CONFIG=tests/crossplane/config
OPEN="crossplane-smoke-open-$$"
LOGIN="crossplane-smoke-login-$$"

tmp=$(mktemp -d)
trap 'docker rm -f "${OPEN}" "${LOGIN}" >/dev/null 2>&1 || true; rm -rf "${tmp}"' EXIT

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

# digest_of <address> <repository> <tag>: asks the registry
digest_of() {
  curl -sI -u "smoke:${CROSSPLANE_SMOKE_PASSWORD}" \
    -H 'Accept: application/vnd.docker.distribution.manifest.v2+json' \
    -H 'Accept: application/vnd.oci.image.index.v1+json' -H 'Accept: application/vnd.oci.image.manifest.v1+json' \
    "http://$1/v2/$2/manifests/$3" | tr -d '\r' | sed -n 's/^docker-content-digest: //Ip'
}

# expect_pushed <description> <address> <repository> <tag>
expect_pushed() {
  if [[ "$(digest_of "$2" "$3" "$4")" == sha256:* ]]; then echo "OK: $1"; else failed "$1"; fi
}

# forget <address> <repository> <tag>: deletes it in the registry
forget() {
  curl -sf -u "smoke:${CROSSPLANE_SMOKE_PASSWORD}" -X DELETE "http://$1/v2/$2/manifests/$(digest_of "$@")" ||
    failed "$2:$3 could not be deleted"
  [ -z "$(digest_of "$@")" ] || failed "$2:$3 is still in the registry"
}

# address <container>
address() {
  echo "$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$1"):5000"
}

test_verify() {
  expect_pass "verify runs all checks" \
    "xr.yaml: XRD-valid, render-ok, object-valid, status-valid, embedded-valid" verify --src "${CONFIG}"
  expect_fail "verify finds a wrong field in an example" "additional properties 'wrong' not allowed" \
    verify --src "${tmp}/xr"
  expect_fail "verify finds a status that the definition does not have" "status-INVALID" verify --src "${tmp}/status"
  expect_fail "verify finds a wrong field in a manifest" "embedded-INVALID" verify --src "${tmp}/embedded"
  expect_fail "verify: no examples are an error" "nothing could be verified" verify --src "${tmp}/none"
  expect_fail "verify: a missing provider version is an error" "v0.0.1 could not be pulled" \
    verify --src "${CONFIG}" --provider-kubernetes-version v0.0.1
}

test_package() {
  expect_pass "package builds an .xpkg" ".xpkg" package --src "${CONFIG}" entries
  expect_pass "generate-definition takes flags for the version" "name: v1beta1" generate-definition \
    --kcl-schema tests/crossplane/xrd-schema.k --cli-flags="-i cloudinit.k,-v v1beta1,-o xrd.yaml" contents
  expect_pass "modify-definition changes the API version" "apiVersion: apiextensions.crossplane.io/v2" \
    modify-definition --xrd tests/registry/apis/definition.yaml contents
  expect_pass "modify-definition changes the name" "singular: my\"name" \
    modify-definition --xrd tests/registry/apis/definition.yaml --singular-name 'my"name' contents
  expect_pass "--cli-version changes the version" "Client Version: v2.4.1" --cli-version v2.4.1 --core-version v2.4.0 \
    get-xplane-container with-exec --args crossplane,version,--client stdout
}

test_push() {
  local push=(push --src "${CONFIG}" --registry "${login_address}" --username smoke
    --password env://CROSSPLANE_SMOKE_PASSWORD --destination "${login_address}/smoke/app:v1.0.0")
  expect_pass "push logs in and returns the digest" "${login_address}/smoke/app:v1.0.0@sha256:" "${push[@]}"
  expect_pushed "push: the package is in the registry" "${login_address}" smoke/app v1.0.0
  forget "${login_address}" smoke/app v1.0.0
  expect_pass "push: a repeated call succeeds" "@sha256:" "${push[@]}"
  expect_pushed "push: a repeated call pushes again" "${login_address}" smoke/app v1.0.0
  expect_fail "push: a wrong password is an error" "push of ${login_address}/smoke/app:v1.0.0 failed" \
    push --src "${CONFIG}" --registry "${login_address}" --username smoke \
    --password env://CROSSPLANE_SMOKE_WRONG --destination "${login_address}/smoke/app:v1.0.0"
}

test_preview() {
  local preview=(push-preview --src "${CONFIG}" --registry "${open_address}" --prefix pr1 --ttl 1h)
  expect_pass "push-preview returns the manifest" "package: ${open_address}/pr1/smoke:1h" "${preview[@]}"
  forget "${open_address}" pr1/smoke 1h
  expect_pass "push-preview: a repeated call succeeds" "name: smoke-preview" "${preview[@]}"
  expect_pushed "push-preview: a repeated call pushes again" "${open_address}" pr1/smoke 1h
}

if ! (cd "${MODULE}" && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test ./...); then
  echo "FAIL: unit tests"
  touch "${tmp}/failed"
fi

for variant in xr status embedded none; do cp -R "${CONFIG}" "${tmp}/${variant}"; done
echo '  wrong: field' >>"${tmp}/xr/examples/xr.yaml"
sed -i 's/configMap: smoke/unknown: smoke/' "${tmp}/status/apis/composition.yaml"
sed -i 's/^\( *\)data:$/\1wrong: field\n&/' "${tmp}/embedded/apis/composition.yaml"
rm "${tmp}/none/examples/xr.yaml"

# The random password only guards the registry.
CROSSPLANE_SMOKE_PASSWORD=$(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')
CROSSPLANE_SMOKE_WRONG=wrong
export CROSSPLANE_SMOKE_PASSWORD CROSSPLANE_SMOKE_WRONG
docker run --rm --entrypoint htpasswd httpd:2.4-alpine -Bbn smoke "${CROSSPLANE_SMOKE_PASSWORD}" >"${tmp}/htpasswd"
docker run -d --name "${OPEN}" -e REGISTRY_STORAGE_DELETE_ENABLED=true registry:3 >/dev/null
docker run -d --name "${LOGIN}" -v "${tmp}/htpasswd:/htpasswd:ro" \
  -e REGISTRY_STORAGE_DELETE_ENABLED=true -e REGISTRY_AUTH=htpasswd -e REGISTRY_AUTH_HTPASSWD_REALM=smoke \
  -e REGISTRY_AUTH_HTPASSWD_PATH=/htpasswd registry:3 >/dev/null
open_address=$(address "${OPEN}")
login_address=$(address "${LOGIN}")

test_verify &
test_package &
test_push &
test_preview &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

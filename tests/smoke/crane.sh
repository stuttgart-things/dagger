#!/usr/bin/env bash
# Smoke test for the crane module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while a
# repeated copy reports success and copies nothing, because Dagger serves it
# from its cache.
#
# Runs without secrets: it copies a public image between two throwaway
# registries with different logins.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=crane
IMAGE=registry.k8s.io/pause:3.10
OTHER_IMAGE=registry.k8s.io/pause:3.9
FIRST="crane-smoke-first-$$"
SECOND="crane-smoke-second-$$"

tmp=$(mktemp -d)
trap 'docker rm -f "${FIRST}" "${SECOND}" >/dev/null 2>&1 || true; rm -rf "${tmp}"' EXIT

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

# digest_of <address> <user> <password> <repository> <tag>: asks the registry
digest_of() {
  curl -sI -u "$2:$3" -H 'Accept: application/vnd.docker.distribution.manifest.v2+json' \
    -H 'Accept: application/vnd.docker.distribution.manifest.list.v2+json' \
    -H 'Accept: application/vnd.oci.image.index.v1+json' -H 'Accept: application/vnd.oci.image.manifest.v1+json' \
    "http://$1/v2/$4/manifests/$5" | tr -d '\r' | sed -n 's/^docker-content-digest: //Ip'
}

# expect_equal <description> <got> <want>
expect_equal() {
  if [ -n "$3" ] && [ "$2" = "$3" ]; then
    echo "OK: $1"
  else
    echo "FAIL: $1 (got '$2', want '$3')"
    touch "${tmp}/failed"
  fi
}

test_copy() {
  local first=(copy --insecure --source "${IMAGE}" --target "${first_address}/smoke/app:main" --platform all
    --target-username first --target-password env://CRANE_SMOKE_FIRST)
  local second=(copy --insecure --source "${first_address}/smoke/app:main" --target "${second_address}/smoke/app:1"
    --platform all --source-username first --source-password env://CRANE_SMOKE_FIRST
    --target-username second --target-password env://CRANE_SMOKE_SECOND)

  expect_pass "copy returns the target with its digest" "${first_address}/smoke/app:main@sha256:" "${first[@]}"
  expect_pass "copy logs in to both registries" "${second_address}/smoke/app:1@sha256:" "${second[@]}"
  expect_equal "copy --platform all keeps the index" \
    "$(digest_of "${second_address}" second "${CRANE_SMOKE_SECOND}" smoke/app 1)" "${index}"

  # The tag moves, then the very same copy has to take the new image.
  expect_pass "copy moves a tag" "sha256:" copy --insecure --source "${OTHER_IMAGE}" --platform all \
    --target "${first_address}/smoke/app:main" --docker-config-secret "file://${tmp}/config.json"
  expect_pass "copy: a repeated call succeeds" "sha256:" "${second[@]}"
  expect_equal "copy: a repeated call copies the new image" \
    "$(digest_of "${second_address}" second "${CRANE_SMOKE_SECOND}" smoke/app 1)" \
    "$(digest_of "${first_address}" first "${CRANE_SMOKE_FIRST}" smoke/app main)"

  expect_pass "copy takes one platform by default" "sha256:" copy --insecure --source "${IMAGE}" \
    --target "${first_address}/smoke/amd64:1" --target-username first --target-password env://CRANE_SMOKE_FIRST
  expect_equal "copy: the platform is linux/amd64" \
    "$(digest_of "${first_address}" first "${CRANE_SMOKE_FIRST}" smoke/amd64 1)" "${amd64}"
}

test_digest() {
  expect_pass "digest returns the digest of the index" "${index}" digest --ref "${IMAGE}"
  expect_pass "digest returns the digest of a platform" "${amd64}" digest --ref "${IMAGE}" --platform linux/amd64
  expect_pass "same-digest accepts a tag and its digest" "${index}" \
    same-digest --ref-a "${IMAGE}" --ref-b "${IMAGE%:*}@${index}"
  expect_fail "same-digest refuses different images" "point at different digests" \
    same-digest --ref-a "${IMAGE}" --ref-b "${OTHER_IMAGE}"
  expect_pass "--version changes the version" "${index}" --version 0.21.0 digest --ref "${IMAGE}"
}

test_errors() {
  expect_fail "digest: a missing image is an error" "MANIFEST_UNKNOWN" digest --ref "${IMAGE%:*}:does-not-exist"
  expect_fail "copy: a wrong password is an error" "401 Unauthorized" copy --insecure --source "${IMAGE}" \
    --target "${second_address}/smoke/no:1" --target-username second --target-password env://CRANE_SMOKE_FIRST
  expect_fail "copy: a login without a password is an error" "needs both a username and a password" \
    copy --source "${IMAGE}" --target "${second_address}/smoke/no:1" --target-username second
  # Docker Hub refuses the login, so it was used.
  expect_fail "copy logs in to Docker Hub without a host" "incorrect username or password" \
    copy --source "${IMAGE}" --target crane-smoke/no:1 \
    --target-username crane-smoke --target-password env://CRANE_SMOKE_FIRST
}

if ! (cd "${MODULE}" && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test ./...); then
  echo "FAIL: unit tests"
  touch "${tmp}/failed"
fi

# The random passwords only guard these registries.
CRANE_SMOKE_FIRST=$(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')
CRANE_SMOKE_SECOND=$(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')
export CRANE_SMOKE_FIRST CRANE_SMOKE_SECOND

# start_registry <container> <user> <password>: prints the address
start_registry() {
  docker run --rm --entrypoint htpasswd httpd:2.4-alpine -Bbn "$2" "$3" >"${tmp}/$2"
  docker run -d --name "$1" -v "${tmp}/$2:/htpasswd:ro" \
    -e REGISTRY_AUTH=htpasswd -e REGISTRY_AUTH_HTPASSWD_REALM=smoke \
    -e REGISTRY_AUTH_HTPASSWD_PATH=/htpasswd registry:3 >/dev/null
  echo "$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$1"):5000"
}
first_address=$(start_registry "${FIRST}" first "${CRANE_SMOKE_FIRST}")
second_address=$(start_registry "${SECOND}" second "${CRANE_SMOKE_SECOND}")
printf '{"auths":{"%s":{"auth":"%s"}}}' "${first_address}" \
  "$(printf 'first:%s' "${CRANE_SMOKE_FIRST}" | base64 -w0)" >"${tmp}/config.json"

# What the registry says, without crane.
manifest=$(curl -sL -H 'Accept: application/vnd.docker.distribution.manifest.list.v2+json' \
  "https://${IMAGE%%/*}/v2/pause/manifests/${IMAGE##*:}")
index=sha256:$(printf '%s' "${manifest}" | sha256sum | cut -d' ' -f1)
amd64=$(jq -r '[.manifests[]|select(.platform.architecture=="amd64" and .platform.os=="linux")][0].digest' <<<"${manifest}")

test_copy &
test_digest &
test_errors &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

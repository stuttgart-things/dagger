#!/usr/bin/env bash
# Smoke test for the docker module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while a
# repeated push comes from the cache and pushes nothing, the linter ignores its
# threshold, or an archive of packages cannot be installed offline. Only using
# the results shows it.
#
# Runs without secrets. Dagger only pushes over plain HTTP to localhost, so the
# throwaway registry with login runs in the network of the engine container.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=docker
FIXTURES=tests/docker
# The random password only guards the throwaway registry.
REGISTRY_USER=smoke
REGISTRY_PASSWORD=$(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')
export REGISTRY_USER REGISTRY_PASSWORD

tmp=$(mktemp -d)
registry=
cleanup() {
  [ -z "${registry}" ] || docker rm -f -v "${registry}" >/dev/null
  rm -rf "${tmp}"
}
trap cleanup EXIT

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

# expect_tags <description> <expected answer of the registry>
expect_tags() {
  local desc=$1 want=$2 got
  got=$(docker exec "${registry}" wget -qO- \
    "http://${REGISTRY_USER}:${REGISTRY_PASSWORD}@127.0.0.1:${port}/v2/smoke/web/tags/list" 2>&1 || true)
  if [[ "${got}" == *"${want}"* ]]; then
    echo "OK: ${desc}"
  else
    failed "${desc} (want ${want}, got ${got})"
  fi
}

test_lint() {
  # DL3003 is a warning, DL3020 an error.
  mkdir "${tmp}/warning" "${tmp}/error"
  printf 'FROM alpine:3.25\nRUN cd /tmp\n' >"${tmp}/warning/Dockerfile"
  printf 'FROM alpine:3.25\nADD file /file\n' >"${tmp}/error/Containerfile"

  expect_pass "lint returns findings below the threshold" "DL3003" lint --src "${tmp}/warning"
  expect_fail "lint: the threshold counts" "DL3003" lint --src "${tmp}/warning" --threshold warning
  expect_fail "lint fails for an error in another file" "DL3020" \
    lint --src "${tmp}/error" --dockerfile Containerfile
}

test_build() {
  expect_pass "build uses the default of a build argument" "dev" \
    build --src "${FIXTURES}" get-container label --name version
  expect_pass "build passes build arguments" "1.2.3=x" \
    build --src "${FIXTURES}" --build-args VERSION=1.2.3=x --build-args OTHER=y \
    get-container label --name version
  expect_fail "build: a build argument without value is an error" 'build argument "VERSION" is not NAME=VALUE' \
    build --src "${FIXTURES}" --build-args VERSION get-container label --name version
}

test_push() {
  local target=(--source "${FIXTURES}" --repository-name smoke/web --registry-url "${address}" --tag 1.0.0+b1)
  local login=(--registry-username env://REGISTRY_USER --registry-password env://REGISTRY_PASSWORD)

  expect_pass "build-and-push returns the pushed reference" \
    "Successfully built and pushed ${address}/smoke/web:1.0.0-b1@sha256:" \
    build-and-push "${target[@]}" "${login[@]}"
  expect_tags "build-and-push pushes" '["1.0.0-b1"]'

  # Empty the registry: the very same call has to push again.
  docker exec "${registry}" rm -rf /var/lib/registry/docker
  expect_pass "build-and-push: a repeated call succeeds" "smoke/web:1.0.0-b1@sha256:" \
    build-and-push "${target[@]}" "${login[@]}"
  expect_tags "build-and-push: a repeated call is not served from the cache" '["1.0.0-b1"]'

  expect_fail "build-and-push: a user without password is an error" "have to be set together" \
    build-and-push "${target[@]}" --registry-username env://REGISTRY_USER
  expect_fail "build-and-push: the registry needs the login" "no basic auth credentials" \
    build-and-push "${target[@]}"
}

# mirror <repository> <package> <args...>: installs the package offline
mirror() {
  local repo=$1 package=$2 out dir="${tmp}/mirror-$1"
  shift 2
  if ! out=$(dagger call -m "./${MODULE}" mirror-apk-packages --image alpine:3.25 --apk-repo "${repo}" "$@" \
    export --path "${dir}.zip" 2>&1); then
    failed "mirror-apk-packages ${repo} (call failed)" "${out}"
    return
  fi
  mkdir "${dir}"
  unzip -q "${dir}.zip" -d "${dir}"
  # The commands come from the summary, so its instructions are tested as well.
  if out=$(docker run --rm --network none -v "${dir}:/mirror:ro" alpine:3.25 \
    sh -ec "$(sed -n '/^Usage/,$p' "${dir}/SUMMARY.txt" | tail -n +2)
      apk info -e ${package}" 2>&1); then
    echo "OK: mirror-apk-packages ${repo} can be installed offline"
  else
    failed "mirror-apk-packages ${repo} (offline installation)" "${out}"
  fi
}

test_mirror_errors() {
  expect_fail "mirror-apk-packages: no packages is an error" "no packages" mirror-apk-packages size
  expect_fail "mirror-apk-packages: an unknown package is an error" "no-such-package (no such package)" \
    mirror-apk-packages --image alpine:3.25 --apk-packages no-such-package size
}

# The first call starts the engine and loads the module for all others.
dagger call -m "./${MODULE}" --help >/dev/null 2>&1
engine=${DAGGER_ENGINE:-}
engine=${engine#container://}
[ -n "${engine}" ] ||
  engine=$(docker ps -q --filter "name=^dagger-engine-$(dagger version | grep -oE 'v[0-9]+\.[0-9]+\.[0-9]+' | head -1)")
port=$((20000 + RANDOM % 10000))
address="localhost:${port}"
mkdir "${tmp}/auth"
docker run --rm httpd:2.4-alpine htpasswd -Bbn "${REGISTRY_USER}" "${REGISTRY_PASSWORD}" >"${tmp}/auth/htpasswd"
registry=$(docker run -d --network "container:${engine}" -v "${tmp}/auth:/auth:ro" \
  -e "REGISTRY_HTTP_ADDR=127.0.0.1:${port}" -e OTEL_TRACES_EXPORTER=none \
  -e REGISTRY_AUTH=htpasswd -e REGISTRY_AUTH_HTPASSWD_REALM=smoke \
  -e REGISTRY_AUTH_HTPASSWD_PATH=/auth/htpasswd registry:3)

test_lint &
test_build &
test_push &
mirror main curl --packages-file "${FIXTURES}/packages.yaml" &
mirror community git-lfs --apk-packages git-lfs &
test_mirror_errors &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

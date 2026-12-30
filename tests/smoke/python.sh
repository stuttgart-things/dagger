#!/usr/bin/env bash
# Smoke test for the python module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while
# security-scan reports success without having scanned anything, a repeated push
# comes from the cache and pushes nothing, or a new version of a tool does not
# run on the image of Python.
#
# Runs without secrets. Dagger only pushes over plain HTTP to localhost, so the
# throwaway registry with login runs in the network of the engine container.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=python
FIXTURES=tests/python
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
    "http://${REGISTRY_USER}:${REGISTRY_PASSWORD}@127.0.0.1:${port}/v2/smoke/app/tags/list" 2>&1 || true)
  if [[ "${got}" == *"${want}"* ]]; then
    echo "OK: ${desc}"
  else
    failed "${desc} (want ${want}, got ${got})"
  fi
}

test_ruff() {
  expect_pass "lint accepts good code" "All checks passed!" lint --src "${FIXTURES}" --paths "src/, tests/"
  expect_fail "lint finds an unused import" "F401" lint --src "${tmp}/project" --paths bad
  expect_pass "format-check accepts formatted code" "files already formatted" format-check --src "${FIXTURES}"
  expect_fail "format-check finds unformatted code" "would be reformatted" \
    format-check --src "${tmp}/project" --paths bad
}

test_pytest() {
  expect_pass "test installs the project and runs its tests" "2 passed" test --src "${FIXTURES}"
  expect_pass "test takes a requirements file" "2 passed" \
    test --src "${tmp}/project" --install-extra "-r requirements-dev.txt"
  expect_fail "test: a failing test is an error" "1 failed" test --src "${tmp}/project" --test-path bad/test_bad.py
  expect_pass "test-with-coverage reports the coverage" "TOTAL" \
    test-with-coverage --src "${FIXTURES}" --install-extra "pytest >= 8"
}

test_security() {
  expect_pass "security-scan accepts good code" "No issues identified." security-scan --src "${FIXTURES}"
  expect_fail "security-scan finds a shell injection" "B602" security-scan --src "${tmp}/project" --scan-path bad
  expect_fail "security-scan: a missing path is an error" "nope does not exist" \
    security-scan --src "${FIXTURES}" --scan-path nope
}

test_push() {
  local call=(build-and-push-image --src "${FIXTURES}" --image-ref "${address}/smoke/app:1.0.0")
  local login=(--username "${REGISTRY_USER}" --token env://REGISTRY_PASSWORD)

  expect_pass "build-image passes the version" "1.2.3" \
    build-image --src "${FIXTURES}" --version 1.2.3 label --name version
  expect_pass "build-and-push-image returns the digest" "${address}/smoke/app:1.0.0@sha256:" "${call[@]}" "${login[@]}"
  expect_tags "build-and-push-image pushes" '["1.0.0"]'

  # Empty the registry: the very same call has to push again.
  docker exec "${registry}" rm -rf /var/lib/registry/docker
  expect_pass "build-and-push-image: a repeated call succeeds" "smoke/app:1.0.0@sha256:" "${call[@]}" "${login[@]}"
  expect_tags "build-and-push-image: a repeated call is not served from the cache" '["1.0.0"]'

  expect_fail "build-and-push-image: a token without user is an error" "have to be set together" \
    "${call[@]}" --token env://REGISTRY_PASSWORD
  expect_fail "build-and-push-image: the registry needs the login" "no basic auth credentials" "${call[@]}"
}

if ! (cd "${MODULE}" && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test ./...); then
  failed "unit tests"
fi

cp -R "${FIXTURES}" "${tmp}/project"
echo 'pytest' >"${tmp}/project/requirements-dev.txt"
mkdir "${tmp}/project/bad"
printf 'import os, sys\nimport subprocess\nsubprocess.call("ls " + sys.argv[1], shell=True)\n' >"${tmp}/project/bad/bad.py"
printf 'def test_bad():\n    assert False\n' >"${tmp}/project/bad/test_bad.py"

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

test_ruff &
test_pytest &
test_security &
test_push &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

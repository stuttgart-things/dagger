#!/usr/bin/env bash
# Smoke test for the pvectl module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while a
# list shows VMs as they were in an earlier run, or a repeated promotion does
# nothing and still reports success.
#
# Runs without secrets, against a fake of the Proxmox API.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=pvectl
FIXTURES=tests/pvectl
PROXMOX="pvectl-smoke-proxmox-$$"

tmp=$(mktemp -d)
trap 'docker rm -f "${PROXMOX}" >/dev/null 2>&1 || true; rm -rf "${tmp}"' EXIT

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

# api <method> <path>: asks the fake without the module
api() {
  docker exec -e "TOKEN=${PVECTL_SMOKE_TOKEN}" "${PROXMOX}" python -c '
import os, ssl, sys, urllib.request
print(urllib.request.urlopen(urllib.request.Request(
    "https://127.0.0.1:8006/api2/json" + sys.argv[2], method=sys.argv[1],
    headers={"Authorization": "PVEAPIToken=smoke@pve!test=" + os.environ["TOKEN"]}),
    context=ssl._create_unverified_context()).read().decode())' "$@"
}

mkdir "${tmp}/tls"
docker run --rm -v "${tmp}/tls:/w" -w /w -e "OWNER=$(id -u):$(id -g)" alpine:3.25 sh -ec '
  apk add -q openssl
  openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 2 -subj /CN=proxmox \
    -keyout key.pem -out cert.pem 2>/dev/null
  openssl x509 -in cert.pem -noout -fingerprint -sha256 | cut -d= -f2 >fingerprint
  chown -R "$OWNER" .'
fingerprint=$(<"${tmp}/tls/fingerprint")

export PVECTL_SMOKE_TOKEN_ID='smoke@pve!test'
PVECTL_SMOKE_TOKEN="smoke-$$-${RANDOM}"
export PVECTL_SMOKE_TOKEN
docker run -d --name "${PROXMOX}" -v "${tmp}/tls:/tls:ro" -v "$PWD/${FIXTURES}/proxmox.py:/proxmox.py:ro" \
  python:3.14-alpine python /proxmox.py "${PVECTL_SMOKE_TOKEN}" >/dev/null
url="https://$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "${PROXMOX}"):8006/api2/json"

token=(--token-id env://PVECTL_SMOKE_TOKEN_ID --token-secret env://PVECTL_SMOKE_TOKEN)
login=(--url "${url}" --fingerprint "${fingerprint}" "${token[@]}")

test_read() {
  expect_pass "tls works without login" '"pinned"' --url "${url}" --fingerprint "${fingerprint}" tls
  expect_fail "another certificate is an error" "exit 1" \
    --url "${url}" --fingerprint "${fingerprint/${fingerprint:0:2}/00}" "${token[@]}" vms
  expect_fail "no credentials are an error" "credentials required" --url "${url}" --fingerprint "${fingerprint}" vms
  expect_fail "a failed check is an error" "exit 4" "${login[@]}" config --vmid 101
  local config
  config=$(dagger call --silent -m "./${MODULE}" "${login[@]}" config --vmid 100) || true
  if [[ "${config}" == *ubuntu26-base* && "${config}" != *must-not-be-shown* ]]; then
    echo "OK: config does not show the description"
  else
    failed "config does not show the description"
  fi
  expect_fail "a VM that does not exist is an error" "exit 3" "${login[@]}" config --vmid 999
}

# One after the other: they change the same template.
test_promote() {
  local promote=("${login[@]}" template-promote --vmid 100)
  local list=("${login[@]}" vms --templates --filter ubuntu26)
  expect_pass "vms lists the template" '"node": "ul-pve01"' "${list[@]}"
  expect_pass "template-promote shows a plan" '"planned"' "${promote[@]}"
  if [ "$(api GET /cluster/tasks)" = '{"data": []}' ]; then
    echo "OK: template-promote without --apply writes nothing"
  else
    failed "template-promote without --apply writes nothing"
  fi
  expect_pass "template-promote --apply" '"done"' "${promote[@]}" --apply
  expect_pass "vms does not come from the cache" '"node": "ul-pve11"' "${list[@]}"
  expect_pass "template-promote --apply made a copy" '"qmtemplate"' "${login[@]}" tasks

  # The answer alone proves nothing: an old one from the cache looks the same.
  api POST /nodes/ul-pve11/qemu/100/reset >/dev/null
  expect_pass "template-promote --apply: a repeated call succeeds" '"done"' "${promote[@]}" --apply
  if [ "$(api GET /cluster/tasks | grep -o '"qmigrate"' | wc -l)" = 2 ]; then
    echo "OK: template-promote --apply: a repeated call migrates again"
  else
    failed "template-promote --apply: a repeated call migrates again"
  fi
}

test_read &
test_promote &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

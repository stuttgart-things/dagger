#!/usr/bin/env bash
# Smoke test for the terraform module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while an
# apply is answered from the cache and changes nothing, or --refuse-destroy lets
# a plan through that deletes.
#
# Runs without secrets. The web server that is bound and that serves a state is
# a throwaway container.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=terraform
FIXTURES=tests/terraform

tmp=$(mktemp -d)
web=
cleanup() {
  [ -z "${web}" ] || docker rm -f -v "${web}" >/dev/null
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

# expect_export <description> <directory> <function and args...>
expect_export() {
  local desc=$1 dir=$2
  shift 2
  expect_pass "${desc}" "" "$@" export --path "${dir}"
}

# check <description> <command...>
check() {
  local desc=$1 out
  shift
  if out=$("$@" 2>&1); then
    echo "OK: ${desc}"
  else
    failed "${desc}" "${out}"
  fi
}

no_plan_files() {
  [ -d "$1" ] && ! compgen -G "$1/tfplan*"
}

# The version is read from the module, so the pin stays in one place. New's
# +default has to be the same.
version_checks() {
  local expected
  expected=$(sed -n 's/^const defaultTerraformVersion = "\(.*\)"/\1/p' "${MODULE}/container.go")
  expect_pass "version: the pinned Terraform" "Terraform v${expected:?}" version
  check "version: same default in main.go" grep -qF "// +default=\"${expected}\"" "${MODULE}/main.go"
  expect_pass "version: --terraform-version" "Terraform v1.15.9" --terraform-version 1.15.9 version
  expect_pass "version: --base-image" "Terraform v${expected}" \
    --base-image cgr.dev/chainguard/wolfi-base:latest version
}

plan_checks() {
  local out=${tmp}/plan
  expect_export "plan" "${out}" execute --terraform-dir "${FIXTURES}" --operation plan \
    --ca-certs tests/terraform-cacerts/ca.pem
  check "plan: summary counts two to add" jq -e \
    '.add == 2 and .change == 0 and .destroy == 0 and (.resources | length) == 2' "${out}/plan-summary.json"
  check "plan: text shows the resource" grep -q "null_resource.example" "${out}/plan.txt"
  check "plan: no plan files, they hold values" no_plan_files "${out}"

  expect_fail "ca-certs: refuses a file that is not PEM" "00.pem is not a PEM certificate" \
    execute --terraform-dir "${FIXTURES}" --operation plan --ca-certs tests/terraform-cacerts/not-a-cert.pem sync
  expect_fail "execute: refuses an unknown operation" "unsupported terraform operation: aply" \
    execute --terraform-dir "${FIXTURES}" --operation aply sync
  expect_fail "refuse-destroy: only with apply" "refuseDestroy only applies to operation apply" \
    execute --terraform-dir "${FIXTURES}" --operation plan --refuse-destroy sync
}

lifecycle_checks() {
  local out=${tmp}/state
  expect_export "apply" "${out}" execute --terraform-dir "${FIXTURES}" --operation apply \
    --variables "food=goulash" --secret-json-variables "file://${FIXTURES}/terraform.tfvars.json"
  expect_pass "output: --variables wins over the JSON file" "for arnold, who likes goulash" \
    output --terraform-dir "${out}"
  expect_export "destroy" "${tmp}/destroyed" execute --terraform-dir "${out}" --operation destroy
  check "destroy: the state is empty" jq -e '.resources == []' "${tmp}/destroyed/terraform.tfstate"
}

targets_checks() {
  local out=${tmp}/targets
  expect_export "targets" "${out}" execute --terraform-dir "${FIXTURES}" --operation apply \
    --targets null_resource.example --refuse-destroy
  check "targets: only the named resource is in the state" jq -e \
    '[.resources[].name] == ["example"]' "${out}/terraform.tfstate"
  check "refuse-destroy: no plan files, they hold values" no_plan_files "${out}"
  # A changed name replaces null_resource.example.
  expect_fail "refuse-destroy: refuses a plan that replaces" "null_resource.example delete+create" \
    execute --terraform-dir "${out}" --operation apply --variables "name=somebody-else" \
    --targets null_resource.example --refuse-destroy sync
}

# The same call twice has to apply twice.
cache_checks() {
  local first second
  stamp() {
    dagger call -m "./${MODULE}" execute --terraform-dir tests/terraform-stamp --operation apply \
      --export-tf-output file --path output.json contents 2>"${tmp}/stamp.log" | jq -er .stamp.value
  }
  if first=$(stamp) && second=$(stamp); then
    check "execute: runs on every call" [ "${first}" != "${second}" ]
  else
    failed "execute: runs on every call (call failed)" "$(cat "${tmp}/stamp.log")"
  fi
}

extra_files_checks() {
  local out=${tmp}/extra extra=tests/terraform-extra-files
  expect_export "extra-files" "${out}" execute --terraform-dir "${extra}/code" --operation apply \
    --extra-files "${extra}/extra/extra.txt" --export-tf-output
  check "extra-files: readable next to the code" jq -e '.extra.value == "hello from an extra file"' "${out}/output.json"
  check "extra-files: not in the returned directory" [ ! -e "${out}/extra.txt" ]
  expect_pass "extra-files: output" "hello from an extra file" \
    output --terraform-dir "${out}" --extra-files "${extra}/extra/extra.txt"
  expect_fail "extra-files: refuses to replace a file" "already exists in terraformDir" \
    execute --terraform-dir "${extra}/code" --operation init --extra-files "${extra}/extra/main.tf" sync
}

# terraform init has to resolve the registry, so it shows which resolver is used.
resolver_checks() {
  printf 'nameserver 127.0.0.1\noptions timeout:1 attempts:1\n' >"${tmp}/nowhere.conf"
  printf 'nameserver 1.1.1.1\nnameserver 8.8.8.8\n' >"${tmp}/public.conf"
  expect_fail "resolv-conf: replaces the resolver" "lookup registry.terraform.io on 127.0.0.1" \
    execute --terraform-dir "${FIXTURES}" --operation init --resolv-conf "${tmp}/nowhere.conf" sync
  expect_pass "resolv-conf: a public resolver" "" \
    execute --terraform-dir "${FIXTURES}" --operation init --resolv-conf "${tmp}/public.conf" sync
  expect_fail "resolv-conf: not together with bind-service" "resolvConf and bindService are exclusive" \
    execute --terraform-dir "${FIXTURES}" --resolv-conf "${tmp}/public.conf" \
    --bind-service "tcp://${web_ip}:80" --bind-service-alias pinned.dagger-smoke.test sync
}

serve_state() {
  printf '{"version":4,"terraform_version":"1.15.0","serial":1,"lineage":"smoke","outputs":{"value":{"value":"%s","type":"string"}},"resources":[]}' "$1" |
    docker exec -i "${web}" sh -c 'cat >/www/state.json'
}

web_checks() {
  # A name that no DNS knows.
  expect_pass "bind-service: reaches the service by name" '"value": 200' \
    execute --terraform-dir tests/terraform-bind --operation apply --export-tf-output \
    --bind-service "tcp://${web_ip}:80" --bind-service-alias pinned.dagger-smoke.test \
    file --path output.json contents

  mkdir "${tmp}/remote"
  sed "s/STATE_SERVER/${web_ip}/" tests/terraform-remote-state/main.tf >"${tmp}/remote/main.tf"
  serve_state first
  expect_pass "output: reads the remote state" '"value": "first"' output --terraform-dir "${tmp}/remote"
  serve_state second
  expect_pass "output: reads it again on the next call" '"value": "second"' output --terraform-dir "${tmp}/remote"
}

web=$(docker run -d --rm busybox:1.38 sh -c 'mkdir /www && echo ok >/www/index.html && exec httpd -f -h /www')
web_ip=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "${web}")

# The first call builds the module once, the others find it in the cache.
version_checks
plan_checks &
lifecycle_checks &
targets_checks &
cache_checks &
extra_files_checks &
resolver_checks &
web_checks &
wait
trap - ERR
[ ! -e "${tmp}/failed" ]

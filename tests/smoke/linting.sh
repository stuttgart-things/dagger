#!/usr/bin/env bash
# Smoke test for the linting module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while a
# linter that never ran returns a report that looks clean: lint-yaml only
# returned a stack trace for every source without a .yamllint.
#
# Runs without secrets.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=linting
FIXTURES=tests/linting

tmp=$(mktemp -d)
trap 'rm -rf "${tmp}"' EXIT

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

test_yaml() {
  expect_pass "lint-yaml returns findings" "error    syntax error" lint-yaml --src "${FIXTURES}/yaml" contents
  expect_fail "lint-yaml --fail-on-finding fails for an error" "yamllint found problems" \
    lint-yaml --src "${FIXTURES}/yaml" --fail-on-finding contents
  expect_pass "lint-yaml works without a configuration" "too many spaces" lint-yaml --src "${tmp}/plain" contents
  expect_fail "lint-yaml: a missing configuration is an error" "missing.yaml does not exist" \
    lint-yaml --src "${tmp}/plain" --config-path missing.yaml contents
  expect_fail "lint-yaml: a broken configuration is an error" "yamllint failed" \
    lint-yaml --src "${tmp}/plain" --config-path broken.conf contents
}

test_markdown() {
  expect_pass "lint-markdown returns findings" "invalid.md:" lint-markdown --src "${FIXTURES}/markdown" contents
  expect_fail "lint-markdown --fail-on-finding fails for a finding" "mdl found problems" \
    lint-markdown --src "${FIXTURES}/markdown" --fail-on-finding contents
  expect_pass "lint-markdown passes for clean files" "0" \
    lint-markdown --src "${tmp}/plain" --fail-on-finding size
}

test_secrets() {
  expect_pass "scan-secrets returns findings" "Private Key" scan-secrets --src "${tmp}/secret" contents
  expect_fail "scan-secrets --fail-on-finding fails for a finding" "detect-secrets found problems" \
    scan-secrets --src "${tmp}/secret" --fail-on-finding contents
  expect_pass "scan-secrets leaves out files" '"results": {}' \
    scan-secrets --src "${tmp}/secret" --exclude-files 'key$' --fail-on-finding contents
  expect_fail "scan-secrets: an invalid pattern is an error" "detect-secrets failed" \
    scan-secrets --src "${tmp}/secret" --exclude-files '(' contents
}

test_pre_commit() {
  expect_pass "run-pre-commit returns the diff of a failed hook" "+fixed" \
    run-pre-commit --src "${tmp}/hooks" --skip-hooks slow contents
  expect_fail "run-pre-commit --fail-on-finding fails for a failed hook" "pre-commit found problems" \
    run-pre-commit --src "${tmp}/hooks" --skip-hooks slow --fail-on-finding contents
  expect_pass "run-pre-commit skips hooks and has hadolint" "- duration: " \
    run-pre-commit --src "${tmp}/hooks" --skip-hooks slow --skip-hooks fix --fail-on-finding --hook-details contents
  expect_fail "run-pre-commit stops after the timeout" "did not finish within 5s" \
    run-pre-commit --src "${tmp}/hooks" --skip-hooks fix --timeout 5s contents
  expect_fail "run-pre-commit: a source without git is an error" "pre-commit failed" \
    run-pre-commit --src "${tmp}/plain" contents
}

test_schemas() {
  expect_pass "validate-json-schema checks all directories" "all 2 files are valid JSON" \
    validate-json-schema --src "${FIXTURES}/schemas"
  expect_fail "validate-json-schema names a broken file" "broken.schema.json: " \
    validate-json-schema --src "${FIXTURES}/schemas-invalid"
  expect_pass "validate-json-schema takes a pattern" "all 2 files are valid JSON" \
    validate-json-schema --src "${FIXTURES}/schemas" --glob '*.json'
}

mkdir "${tmp}/plain" "${tmp}/secret" "${tmp}/hooks"
printf -- '---\na:   1\n' >"${tmp}/plain/a.yaml"
printf 'rules: {nonsense: enable}\n' >"${tmp}/plain/broken.conf"
printf '# Title\n\nText.\n' >"${tmp}/plain/a.md"
printf -- '-----BEGIN %s KEY-----\n' "RSA PRIVATE" >"${tmp}/secret/key"
printf 'FROM alpine:3.25\n' >"${tmp}/hooks/Dockerfile"
echo original >"${tmp}/hooks/file"
cat >"${tmp}/hooks/.pre-commit-config.yaml" <<'EOF'
repos:
  - repo: local
    hooks:
      - {id: hadolint, name: hadolint, entry: hadolint, language: system, types: [dockerfile]}
      - {id: fix, name: fix, entry: "sh -c 'echo fixed >file'", language: system, pass_filenames: false}
      - {id: slow, name: slow, entry: sleep 60, language: system, pass_filenames: false}
EOF
git -C "${tmp}/hooks" init -q -b main
git -C "${tmp}/hooks" add .
git -C "${tmp}/hooks" -c user.name=smoke -c user.email=smoke@example.com -c commit.gpgsign=false commit -q -m init

test_yaml &
test_markdown &
test_secrets &
test_pre_commit &
test_schemas &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

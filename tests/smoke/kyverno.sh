#!/usr/bin/env bash
# Smoke test for the kyverno module.
#
# WHY THIS EXISTS. The module's CI (this-test-modules.yaml) runs `dagger
# functions`, `dagger generate` and golangci-lint — all of which pass whether or
# not the CLI in the container is the pinned one, and whether or not Test can
# tell a policy that still refuses from one that admits everything. Both are
# runtime properties:
#
#   - the CLI version decides which policies run at all: 1.20 refuses the
#     kyverno.io/v1 ClusterPolicies that 1.19 still accepts;
#   - a test run is only worth something if a wrong expectation fails it, and
#     if a directory without tests is not reported as a pass;
#   - the CLI reports success when it has found no policy or no resource, and
#     silently skips resources in subdirectories.
#
# Runs without secrets, a cluster or a registry login, which is what makes it
# CI-eligible. The fixtures under tests/kyverno/test* need no network.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=kyverno
FIXTURES=tests/kyverno

# EXPECTED VERSION IS READ FROM main.go SO THE PIN STAYS SINGLE-SOURCED.
want=$(sed -n 's/.*defaultKyvernoVersion *= *"\(.*\)".*/\1/p' "${MODULE}/main.go" | head -1)
if [ -z "${want}" ]; then
  echo "FAIL: could not read defaultKyvernoVersion from ${MODULE}/main.go"
  exit 1
fi
# No ".go: " in output: setup-go's problem matcher turns such a line into a
# failure annotation on a green job.
echo "kyverno CLI pin (read from ${MODULE}/main.go) is ${want}"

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
expect_pass() {
  local desc=$1 needle=$2 out
  shift 2
  if ! out=$(dagger call -m "./${MODULE}" "$@" 2>&1); then
    failed "${desc} (call failed)" "${out}"
  elif ! grep -qF -- "${needle}" <<<"${out}"; then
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
  elif ! grep -qF -- "${needle}" <<<"${out}"; then
    failed "${desc} (failed, but without: ${needle})" "${out}"
  else
    echo "OK: ${desc}"
  fi
}

# The last release that still runs kyverno.io/v1 ClusterPolicies.
LEGACY=v1.19.2

if (cd "${MODULE}" && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test -count=1 ./...); then
  echo "OK: unit tests"
else
  failed "unit tests"
fi

# Kyverno itself finds only the good pod in "nested".
mkdir -p "${tmp}/nested/sub/dir" "${tmp}/readme" "${tmp}/names"
cp "${FIXTURES}/resource-good/pod-good.yaml" "${tmp}/nested/"
cp "${FIXTURES}/resource-bad/pod-bad.yaml" "${tmp}/nested/sub/dir/"
echo "no manifest" >"${tmp}/readme/README.md"
cp "${FIXTURES}/resource-good/pod-good.yaml" "${tmp}/names/a, b.yaml"
printf 'kind: Kustomization\n' >"${tmp}/names/kustomization.yaml"

test_version() {
  expect_pass "CLI defaults to the pinned ${want}" \
    "Version: ${want}" \
    version
  expect_pass "kyvernoVersion selects the CLI" \
    "Version: ${LEGACY}" \
    version --kyverno-version "${LEGACY}"
  expect_fail "version: an unknown release is an error" \
    "0.0.0" \
    version --kyverno-version 0.0.0
  expect_pass "a release without v works" \
    "Version: ${LEGACY}" \
    version --kyverno-version "${LEGACY#v}"
}

test_test() {
  expect_pass "test: policy refuses latest-tag and admits pinned-tag" \
    "2 tests passed and 0 tests failed" \
    test --src "${FIXTURES}/test"
  expect_fail "test: inverted expectations fail" \
    "2 tests failed" \
    test --src "${FIXTURES}/test-mismatch"
  expect_fail "test: a directory without tests is not a pass" \
    "no tests found" \
    test --src "${FIXTURES}/policies"
}

test_legacy() {
  expect_fail "test: ${want} refuses the legacy ClusterPolicy" \
    "removed execution of legacy" \
    test --src "${FIXTURES}/test-deprecated"
  expect_pass "test: ${LEGACY} still runs the legacy ClusterPolicy" \
    "2 tests passed and 0 tests failed" \
    test --src "${FIXTURES}/test-deprecated" --kyverno-version "${LEGACY}"
  expect_fail "test: ${LEGACY} refuses it with --warnings-as-errors" \
    "deprecation warning" \
    test --src "${FIXTURES}/test-deprecated" --kyverno-version "${LEGACY}" --warnings-as-errors
}

test_validate() {
  expect_pass "validate: good resource passes and returns the table" \
    "disallow-latest-tag" \
    validate --policy "${FIXTURES}/policies" --resource "${FIXTURES}/resource-good"
  expect_fail "validate: bad resource fails and the error names the policy" \
    "restrict-privileged" \
    validate --policy "${FIXTURES}/policies" --resource "${FIXTURES}/resource-bad"
  expect_pass "validate: an exception admits the bad resource" \
    "Skip" \
    validate --policy "${FIXTURES}/policies" --resource "${FIXTURES}/resource-bad" \
    --exceptions "${FIXTURES}/exceptions/allow-bad-pod.yaml"
}

test_nothing() {
  expect_fail "validate: a bad resource in a subdirectory fails" \
    "bad-pod" \
    validate --policy "${FIXTURES}/policies" --resource "${tmp}/nested"
  expect_fail "validate: no policy is an error" \
    "no policy found" \
    validate --policy "${tmp}/readme" --resource "${FIXTURES}/resource-good"
  expect_fail "validate: no resource is an error" \
    "nothing would be checked" \
    validate --policy "${FIXTURES}/policies" --resource "${tmp}/readme"
  expect_pass "validate: ${LEGACY} works, too" \
    "disallow-latest-tag" \
    validate --policy "${FIXTURES}/policies" --resource "${tmp}/names" --kyverno-version "${LEGACY}"
}

test_version &
test_test &
test_legacy &
test_validate &
test_nothing &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

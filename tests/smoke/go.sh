#!/usr/bin/env bash
# Smoke test for the go module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while a
# failed release or an impossible scan is reported as a success, a repeated push
# comes from the cache, or linker flags get lost. Only using the results shows
# it.
#
# Runs without secrets: images go to a throwaway registry on the Docker bridge,
# which the Dagger engine reaches, and goreleaser only builds a snapshot. Not
# covered is what needs GitHub: publishing a release.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=go
CALCULATOR=tests/go/calculator
VULNERABLE=tests/go/vulnerable
# goreleaser wants a token, but a snapshot does not use it.
UNUSED_TOKEN=unused
export UNUSED_TOKEN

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

# project <name>: a small clean Go project
project() {
  mkdir "${tmp}/$1"
  printf 'module example.com/app\n\ngo 1.26\n' >"${tmp}/$1/go.mod"
  printf 'package main\n\nvar version = "unset"\n\nfunc main() {\n\tprintln(version)\n}\n' >"${tmp}/$1/main.go"
}

test_static() {
  expect_pass "lint passes for clean code" "0 issues" lint --src "${tmp}/clean" stdout
  expect_fail "lint fails for a finding" "(errcheck)" lint --src "${CALCULATOR}" stdout
  expect_pass "test returns results and coverage" "coverage:" test --src "${CALCULATOR}"
  expect_fail "test fails for a failing test" "--- FAIL: TestFails" test --src "${tmp}/failing"
}

test_unit() {
  local out
  # The variables only satisfy the init of the generated Dagger client.
  if out=$(cd "${MODULE}" && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test -count=1 ./... 2>&1); then
    echo "OK: unit tests"
  else
    failed "unit tests" "${out}"
  fi
}

test_build() {
  local out
  if out=$(dagger call -m "./${MODULE}" build-binary --src "${tmp}/clean" --bin-name app \
    --ldflags '-s -w; main.version=1.0 of today' export --path "${tmp}/bin" 2>&1) &&
    out=$("${tmp}/bin/app" 2>&1) && [ "${out}" = "1.0 of today" ] &&
    ! grep -q '\.debug_info' "${tmp}/bin/app"; then
    echo "OK: build-binary uses all ldflags"
  else
    failed "build-binary uses all ldflags" "${out}"
  fi
}

test_scan() {
  expect_pass "security-scan returns the report" "Summary:" security-scan --src "${tmp}/clean" --fail-on-finding contents
  expect_pass "security-scan returns findings" "G404" security-scan --src "${tmp}/unsafe" contents
  expect_fail "security-scan --fail-on-finding fails for a finding" "gosec found issues" \
    security-scan --src "${tmp}/unsafe" --fail-on-finding contents
  expect_fail "security-scan: code that cannot be analysed is an error" "could not analyse" \
    security-scan --src "${tmp}/broken" contents
}

test_vuln() {
  expect_pass "govulncheck passes without vulnerabilities" "No vulnerabilities found" \
    govulncheck --src "${CALCULATOR}" --fail-on-finding --no-cache contents
  # govulncheck exits 0 for sarif even if it finds something, so this needs the
  # extra pass in text format. See #337.
  expect_fail "govulncheck --fail-on-finding works for sarif" "reachable vulnerabilities" \
    govulncheck --src "${VULNERABLE}" --format sarif --fail-on-finding contents
}

test_ko() {
  local build=(ko-build --src "${CALCULATOR}" --repo "${address}/app")
  expect_pass "ko-build returns the reference" "${address}/app/" "${build[@]}"
  # Empty the registry: the very same call has to push again.
  docker exec "${registry}" rm -rf /var/lib/registry/docker
  expect_pass "ko-build: a repeated call succeeds" "@sha256:" "${build[@]}"
  if [[ "$(curl -fsS "http://${address}/v2/_catalog")" == *'"app/'* ]]; then
    echo "OK: ko-build: a repeated call is not served from the cache"
  else
    failed "ko-build: a repeated call is not served from the cache"
  fi
  expect_pass "ko-build builds without a push" "@sha256:" ko-build --src "${CALCULATOR}" --push false
}

test_release() {
  local release=(release --src "${tmp}/release" --token env://UNUSED_TOKEN)
  expect_pass "release --check-only accepts a valid configuration" "1 configuration file(s) validated" \
    "${release[@]}" --check-only contents
  expect_pass "release --snapshot builds" "release succeeded" "${release[@]}" --snapshot contents
  expect_fail "release: a failed release is an error with the log" "release failed" "${release[@]}" contents
}

project clean
project failing
printf 'package main\n\nimport "testing"\n\nfunc TestFails(t *testing.T) { t.Fatal() }\n' >"${tmp}/failing/main_test.go"
project broken
printf '\nfunc broken() { undefined() \n' >>"${tmp}/broken/main.go"
project unsafe
printf 'package main\n\nimport "math/rand"\n\nfunc init() { println(rand.Int()) }\n' >"${tmp}/unsafe/rand.go"
project release
printf 'version: 2\nbuilds:\n  - goos: [linux]\n    goarch: [amd64]\n' >"${tmp}/release/.goreleaser.yaml"
git -C "${tmp}/release" init -q -b main
git -C "${tmp}/release" remote add origin https://github.com/example/app.git
git -C "${tmp}/release" add .
git -C "${tmp}/release" -c user.name=smoke -c user.email=smoke@example.com -c commit.gpgsign=false commit -q -m init

bridge=$(docker network inspect bridge --format '{{(index .IPAM.Config 0).Gateway}}')
registry=$(docker run -d -p "${bridge}::5000" -e OTEL_TRACES_EXPORTER=none registry:3)
address=$(docker port "${registry}" 5000/tcp | head -1)

test_unit &
test_static &
test_build &
test_scan &
test_vuln &
test_ko &
test_release &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

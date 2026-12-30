#!/usr/bin/env bash
# Smoke test for the homerun module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while
# generate-password returns the same password every time, or Redis listens on
# another port than the one that is forwarded.
#
# Runs without secrets.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=homerun
FIXTURES=tests/homerun

tmp=$(mktemp -d)
up=
cleanup() {
  [ -z "${up}" ] || kill "${up}" 2>/dev/null || true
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

test_password() {
  local first second
  first=$(dagger call --silent -m "./${MODULE}" generate-password --length 20)
  second=$(dagger call --silent -m "./${MODULE}" generate-password --length 20)
  if [ "${#first}" = 20 ] && [ "${#second}" = 20 ] && [ "${first}" != "${second}" ]; then
    echo "OK: generate-password returns another password every time"
  else
    failed "generate-password returns another password every time"
  fi
}

test_connection() {
  expect_pass "test-redis-connection without password" "PONG" test-redis-connection
  # shellcheck disable=SC2016 # The $ belongs to the password.
  expect_pass "test-redis-connection with a password with special characters" "PONG" \
    test-redis-connection --password 'a$b;c&d'
  expect_fail "a password with a space is an error" "the password contains a space" \
    test-redis-connection --password 'a b'
  expect_pass "redis-cli logs in, and JSON is available" "[1]" redis-cli --password smoke \
    with-exec --args "sh,-c,redis-cli -h redis JSON.SET k . [1] && redis-cli -h redis JSON.GET k" stdout
}

test_go() {
  expect_pass "run-test-with-redis runs the tests" "ok  	homerun-test" \
    run-test-with-redis --source "${FIXTURES}" --test-path .
  expect_fail "run-test-with-redis: a failing test is an error" "--- FAIL: TestFail" \
    run-test-with-redis --source "${tmp}/failing" --test-path .
}

# From the host, as with a real application.
test_up() {
  local port=$((20000 + RANDOM % 10000)) answer=
  dagger call -m "./${MODULE}" run-redis --port "${port}" --password smoke up >"${tmp}/up.log" 2>&1 &
  up=$!
  for _ in $(seq 60); do
    answer=$(docker run --rm --network host -e REDISCLI_AUTH=smoke redis:8.8.6-alpine \
      redis-cli -h 127.0.0.1 -p "${port}" ping 2>&1) || true
    [ "${answer}" != PONG ] || break
    kill -0 "${up}" 2>/dev/null || break
    sleep 1
  done
  kill "${up}" 2>/dev/null || true
  if [ "${answer}" = PONG ]; then
    echo "OK: run-redis up answers on another port"
  else
    failed "run-redis up answers on another port (${answer})" "$(tail -20 "${tmp}/up.log")"
  fi
}

if ! (cd "${MODULE}" && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test ./...); then
  failed "unit tests"
fi

cp -R "${FIXTURES}" "${tmp}/failing"
printf 'package main\n\nimport "testing"\n\nfunc TestFail(t *testing.T) { t.Fatal("expected") }\n' >"${tmp}/failing/fail_test.go"

test_password &
test_connection &
test_go &
test_up &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

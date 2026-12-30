#!/usr/bin/env bash
# Smoke test for the templating module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while a
# template from a URL comes from the cache, large numbers are rendered as 1e+06,
# or render-inline does not know the functions that the README promises.
#
# Runs without secrets. One check reads a fixture from GitHub.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=templating
FIXTURES=tests/templating
# A fixed commit, so that the content stays the same.
URL=https://raw.githubusercontent.com/stuttgart-things/dagger/bc55519b/tests/templating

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

test_render() {
  local call=(render --src "${FIXTURES}" --variables-file example-vars.yaml)
  expect_pass "render: variables override the file" "namespace: flag" \
    "${call[@]}" --templates service.yaml.tmpl --variables "appName=app,namespace=flag" file --path service.yaml contents
  expect_pass "render: true and false are booleans" "logging_is_boolean_true: \"YES" \
    "${call[@]}" --templates boolean-strict-test.yaml.tmpl --variables "enableLogging=true" \
    file --path boolean-strict-test.yaml contents
  expect_pass "render: several templates" $'deployment.yaml\nservice.yaml' \
    "${call[@]}" --templates "deployment.yaml.tmpl, service.yaml.tmpl" --variables appName=app entries
  expect_pass "render: JSON allows commas" "name: a,b-service" \
    "${call[@]}" --templates service.yaml.tmpl --variables '{"appName":"a,b"}' file --path service.yaml contents
  expect_fail "render: strict mode finds a missing variable" 'no entry for key "appName"' \
    "${call[@]}" --templates service.yaml.tmpl --strict-mode entries
  expect_fail "render: no templates are an error" "no templates given" "${call[@]}" --templates "" entries
}

test_file() {
  expect_pass "render-from-file: YAML" "name: myapplication-config" render-from-file --src "${FIXTURES}" \
    --templates config.yaml.tmpl --data-file data.yaml file --path config.yaml contents
  expect_pass "render-from-file: large numbers in JSON" "n: 1000000" render-from-file --src "${tmp}" \
    --templates n.tmpl --data-file n.json file --path n contents
  expect_pass "render-from-file: URLs without --src" "config.yaml" render-from-file \
    --templates "${URL}/config.yaml.tmpl?query=1" --data-file "${URL}/data.yaml" entries
  expect_fail "render-from-file: a missing URL is an error" "HTTP 404" render-from-file \
    --templates "${URL}/missing.tmpl" --data-file "${URL}/data.yaml" entries
  expect_fail "render-from-file: two results with one name are an error" "would both be written to config.yaml" \
    render-from-file --src "${FIXTURES}" --templates "config.yaml.tmpl,${URL}/config.yaml.tmpl" \
    --data-file data.yaml entries
}

test_inline() {
  local first second
  expect_pass "render-inline knows the functions of sprig" "hello APP" \
    render-inline --template-data 'hello {{ .name | upper }}' --variables '{"name":"app"}'
  expect_fail "render-inline: strict mode finds a missing variable" 'no entry for key "name"' \
    render-inline --template-data '{{ .name }}' --strict-mode
  first=$(dagger call --silent -m "./${MODULE}" render-inline --template-data '{{ uuidv4 }}')
  second=$(dagger call --silent -m "./${MODULE}" render-inline --template-data '{{ uuidv4 }}')
  if [ -n "${first}" ] && [ -n "${second}" ] && [ "${first}" != "${second}" ]; then
    echo "OK: the result does not come from the cache"
  else
    failed "the result comes from the cache" "${first} ${second}"
  fi
}

if ! (cd "${MODULE}" && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test ./...); then
  failed "unit tests"
fi

echo 'n: {{ .n }}' >"${tmp}/n.tmpl"
echo '{"n": 1000000}' >"${tmp}/n.json"

test_render &
test_file &
test_inline &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

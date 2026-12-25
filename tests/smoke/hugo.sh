#!/usr/bin/env bash
# Smoke test for the hugo module.
#
# WHY THIS EXISTS. Hugo removes deprecated functions in minor releases, and the
# default theme (reveal-hugo) does not always keep up. The module then still
# loads, generates and lints, but every build fails. Only a real build shows it.
#
# Runs without secrets. Needs network for the theme (GitHub). sync-minio-bucket
# and build-sync-export need an S3 endpoint and are not covered.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=hugo
FIXTURES=tests/hugo
SITE=(--name blog --config "${FIXTURES}/hugo.toml" --content "${FIXTURES}/content")

# EXPECTED VERSION IS READ FROM main.go SO THE PIN STAYS SINGLE-SOURCED.
want=$(sed -n 's/^const defaultHugoVersion = "\(.*\)"$/\1/p' "${MODULE}/main.go")
if [ -z "${want}" ]; then
  echo "FAIL: could not read defaultHugoVersion from ${MODULE}/main.go"
  exit 1
fi
echo "Hugo pin (read from ${MODULE}/main.go) is ${want}"

fail=0

# expect_pass <description> <needle> <function and args...>
# Compared with [[ ]], not grep -F: grep takes a multi-line needle as a list of
# alternatives, and an empty line in it matches everything.
expect_pass() {
  local desc=$1 needle=$2 out
  shift 2
  if ! out=$(dagger call -m "./${MODULE}" "$@" 2>&1); then
    echo "FAIL: ${desc} (call failed)"
    echo "${out}"
    fail=1
  elif [[ "${out}" != *"${needle}"* ]]; then
    echo "FAIL: ${desc} (missing: ${needle})"
    echo "${out}"
    fail=1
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
    echo "FAIL: ${desc} (call succeeded)"
    echo "${out}"
    fail=1
  elif [[ "${out}" != *"${needle}"* ]]; then
    echo "FAIL: ${desc} (failed, but without: ${needle})"
    echo "${out}"
    fail=1
  else
    echo "OK: ${desc}"
  fi
}

expect_pass "init-site vendors the theme" \
  "layouts/" \
  init-site "${SITE[@]}" \
  directory --path _vendor/github.com/joshed-io/reveal-hugo entries

expect_pass "build-and-export: built by the pinned Hugo ${want}" \
  "Hugo ${want}" \
  build-and-export "${SITE[@]}" file --path index.html contents
expect_pass "build-and-export: slides are rendered" \
  "KUBERNETES BACKUP" \
  build-and-export "${SITE[@]}" file --path index.html contents
expect_pass "build-and-export: theme assets are exported" \
  "reveal-js/" \
  build-and-export "${SITE[@]}" entries
expect_fail "build-and-export: a removed config key is an error" \
  "Use locale instead" \
  build-and-export --name blog --config "${FIXTURES}/hugo-removed-key.toml" --content "${FIXTURES}/content" entries

expect_pass "merge-markdowns sorts by order, not by position" \
  $'## FIRST\n\n\n---\n\n## SECOND' \
  merge-markdowns --src "${FIXTURES}/merge-local" --presentation-file "${FIXTURES}/merge-local/presentation.yaml" contents
expect_fail "merge-markdowns: a missing slide is an error" \
  "stat b.md: no such file" \
  merge-markdowns --src "${FIXTURES}/content" --presentation-file "${FIXTURES}/merge-local/presentation-missing.yaml" contents

exit "${fail}"

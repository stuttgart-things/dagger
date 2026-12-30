#!/usr/bin/env bash
# Smoke test for the slidev module.
#
# WHY THIS EXISTS. Slidev moves features into separate packages between
# releases, so a deck can stop building although the module still loads,
# generates and lints. The fixture uses `mdc: true`, which broke that way.
#
# Runs without secrets. Needs network for npm and the Playwright image.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=slidev
FIXTURES=tests/slidev
DECK=(--slides "${FIXTURES}/slides.md" --style "${FIXTURES}/style.css" --extras "${FIXTURES}")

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

expect_pass "build: a deck with mdc builds" \
  "Slidev Dagger Test" \
  build "${DECK[@]}" file --path index.html contents
expect_pass "build: --theme is used without naming it in the slides" \
  "index.html" \
  build "${DECK[@]}" --theme @slidev/theme-seriph@0.25.0 file --path index.html name

# Reading the file, not listing the directory: the call fails if it is missing,
# while its name alone also shows up in the trace of the command line.
# Three slides: the cover, the included partial and the last one.
expect_pass "export: png has one file per slide" \
  "3.png" \
  export "${DECK[@]}" --format png file --path 3.png name
expect_pass "export: pdf is written" \
  "slides-export.pdf" \
  export "${DECK[@]}" file --path slides-export.pdf name
expect_fail "export: an unknown format is an error" \
  "use pdf, pptx or png" \
  export "${DECK[@]}" --format gif entries

exit "${fail}"

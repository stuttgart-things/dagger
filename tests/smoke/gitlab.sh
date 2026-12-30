#!/usr/bin/env bash
# Smoke test for the gitlab module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while the
# API calls are wrong: wait-for-gitlab-pipeline once asked for a project path
# that cannot exist, and merge requests beyond the first page were not found.
#
# Runs without secrets: it reads a public project on gitlab.com anonymously,
# with an empty token. What it reads (a merged MR, the oldest titles) does not
# change anymore. Writing is only covered by the unit tests, against a fake
# server: update-merge-request-state needs a token and a project to write to.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=gitlab
PROJECT=gitlab-org/charts/gitlab-runner
GITLAB_ANONYMOUS=
WRONG_TOKEN=wrong
export GITLAB_ANONYMOUS WRONG_TOKEN
API=(--server gitlab.com --token env://GITLAB_ANONYMOUS)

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

# Pipelines get deleted over time, so ask for a current one.
pipeline=$(curl -fsS "https://gitlab.com/api/v4/projects/${PROJECT//\//%2F}/pipelines?status=success&per_page=1" |
  sed -n 's/^\[{"id":\([0-9]*\),.*/\1/p')
if [ -z "${pipeline}" ]; then
  echo "FAIL: could not get a pipeline of ${PROJECT}"
  exit 1
fi

# The variables only satisfy the init of the generated Dagger client.
if (cd "${MODULE}" && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test -count=1 ./...); then
  echo "OK: unit tests"
else
  echo "FAIL: unit tests"
  fail=1
fi

# shellcheck disable=SC2016 # the backticks are part of the title
expect_pass "get-merge-request-id finds an old merge request" \
  $'\n100' \
  get-merge-request-id "${API[@]}" --project-id "${PROJECT}" \
  --merge-request-title 'Removed `runAsUser` property from securityContext of gitlab-runner deployment'
expect_pass "list-merge-request-changes lists a deleted file" \
  "scripts/check_token.sh" \
  list-merge-request-changes "${API[@]}" --project-id "${PROJECT}" --merge-request-id 513
expect_pass "print-merge-request-file-changes marks a deleted file and goes on" \
  "=== File: scripts/check_token.sh (deleted) ===" \
  print-merge-request-file-changes "${API[@]}" --project-id "${PROJECT}" --merge-request-id 513 \
  --repo-url "https://gitlab.com/${PROJECT}.git" --branch v0.74.0

expect_pass "wait-for-gitlab-pipeline returns a finished pipeline" \
  '"status":"success"' \
  wait-for-gitlab-pipeline --repository "${PROJECT}" --pipeline-id "${pipeline}" --token env://GITLAB_ANONYMOUS
expect_fail "wait-for-gitlab-pipeline: an unknown pipeline is an error" \
  "404" \
  wait-for-gitlab-pipeline --repository "${PROJECT}" --pipeline-id 1 --token env://GITLAB_ANONYMOUS
expect_fail "list-projects: a wrong token is an error" \
  "401 Unauthorized" \
  list-projects --server gitlab.com --token env://WRONG_TOKEN --group-path gitlab-org/charts

exit "${fail}"

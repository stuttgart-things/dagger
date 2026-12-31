#!/usr/bin/env bash
# Integration test for the git module. WRITES to the given repository: branches,
# commits, one issue and two pull requests, all prefixed with "dagger-test". It
# removes its branches and closes the issue and the pull requests again.
#
#   gh repo create <owner>/<name> --private --add-readme
#   GITHUB_TOKEN=$(gh auth token) ./tests/git/integration.sh <owner>/<name>
#
# WHY THIS IS NOT A SMOKE TEST. Every function needs a token and most of them
# write, so it cannot run in CI without secrets. Run it by hand after changes.
#
# WHAT IT GUARDS. The module once served writes from the Dagger cache: creating
# a deleted branch again reported success without creating it. So the checks ask
# GitHub what happened instead of trusting the output of the module.
set -euo pipefail

REPO=${1:?usage: $0 <owner>/<repo to write to>}
: "${GITHUB_TOKEN:?}"
export GITHUB_TOKEN GH_TOKEN=${GITHUB_TOKEN}
cd "$(git rev-parse --show-toplevel)"

FIXTURES=tests/git/folder
BRANCH="dagger-test/$(date +%s)"
IN=(--repository "${REPO}" --token env://GITHUB_TOKEN)
base=$(gh api "repos/${REPO}" --jq .default_branch)
fail=0

call() { dagger call -m ./git "$@" 2>&1; }
# gh prints the error body to stdout, so drop the output of a failed call.
tip() {
  local sha
  if sha=$(gh api "repos/${REPO}/git/ref/heads/$1" --jq .object.sha 2>/dev/null); then echo "${sha}"; fi
}
content() { gh api "repos/${REPO}/contents/$2?ref=$1" -H 'Accept: application/vnd.github.raw' 2>/dev/null || true; }

# check <description> <got> <want>
check() {
  if [ "$2" = "$3" ]; then echo "OK: $1"; else
    echo "FAIL: $1 (got: '$2', want: '$3')"
    fail=1
  fi
}

# expect_fail <description> <needle> <function and args...>
expect_fail() {
  local desc=$1 needle=$2 out
  shift 2
  if out=$(call "$@"); then
    echo "FAIL: ${desc} (call succeeded)"
    fail=1
  elif [[ "${out}" != *"${needle}"* ]]; then
    printf 'FAIL: %s (failed, but without: %s)\n%s\n' "${desc}" "${needle}" "${out}"
    fail=1
  else
    echo "OK: ${desc}"
  fi
}

cleanup() {
  gh api -X DELETE "repos/${REPO}/git/refs/heads/${BRANCH}" --silent 2>/dev/null || true
}
trap cleanup EXIT

base_sha=$(tip "${base}")

create=(create-github-branch "${IN[@]}" --base-branch "${base}" --new-branch "${BRANCH}")
call "${create[@]}" >/dev/null || true
check "create-github-branch creates the branch" "$(tip "${BRANCH}")" "${base_sha}"
gh api -X DELETE "repos/${REPO}/git/refs/heads/${BRANCH}" --silent
call "${create[@]}" >/dev/null || true
check "the same call creates a deleted branch again" "$(tip "${BRANCH}")" "${base_sha}"

message=$'dagger-test: "quotes" and $HOME\n\nBody'
call add-file-to-github-branch "${IN[@]}" --branch "${BRANCH}" --commit-message "${message}" \
  --source-file "${FIXTURES}/one.txt" --destination-path "deep/er/file.txt" >/dev/null || true
check "add-file-to-github-branch writes the file" "$(content "${BRANCH}" deep/er/file.txt)" "one"
check "the commit message is taken literally" \
  "$(gh api "repos/${REPO}/commits/$(tip "${BRANCH}")" --jq .commit.message)" "${message}"
expect_fail "add-file-to-github-branch: no changes is an error" "no changes to commit" \
  add-file-to-github-branch "${IN[@]}" --branch "${BRANCH}" --commit-message again \
  --source-file "${FIXTURES}/one.txt" --destination-path "deep/er/file.txt"

call add-folder-to-github-branch "${IN[@]}" --branch "${BRANCH}" --commit-message "dagger-test: folder" \
  --source-dir "${FIXTURES}" --destination-path "folder/" --author-name Tester --author-email t@example.com >/dev/null || true
check "add-folder-to-github-branch writes nested files" "$(content "${BRANCH}" folder/sub/two.txt)" "two"
check "the author is used" "$(gh api "repos/${REPO}/commits/$(tip "${BRANCH}")" --jq .commit.author.name)" "Tester"
call add-files-to-github-branch "${IN[@]}" --branch "${BRANCH}" --commit-message "dagger-test: files" \
  --source-dir "${FIXTURES}" --destination-path "files" >/dev/null || true
check "add-files-to-github-branch writes the files" "$(content "${BRANCH}" files/one.txt)" "one"
expect_fail "a missing branch is an error" "dagger-test/missing" \
  add-file-to-github-branch "${IN[@]}" --branch dagger-test/missing --commit-message x \
  --source-file "${FIXTURES}/one.txt" --destination-path x

check "clone-github checks out the branch" \
  "$(dagger call -m ./git clone-github "${IN[@]}" --ref "${BRANCH}" file --path files/one.txt contents 2>/dev/null)" "one"

pr=$(dagger call -m ./git create-github-pull-request "${IN[@]}" --head-branch "${BRANCH}" --base-branch "${base}" \
  --title "dagger-test" --body "Created by tests/git/integration.sh" 2>/dev/null) || true
check "create-github-pull-request opens a pull request" \
  "$(gh pr view "${pr:-0}" --repo "${REPO}" --json headRefName --jq .headRefName 2>/dev/null)" "${BRANCH}"
check "by default the pull request is not a draft" \
  "$(gh pr view "${pr:-0}" --repo "${REPO}" --json isDraft --jq .isDraft 2>/dev/null)" "false"
# GitHub allows one open pull request per branch, so close it before the next.
[ -z "${pr}" ] || gh pr close "${pr}" --repo "${REPO}" >/dev/null 2>&1
pr=$(dagger call -m ./git create-github-pull-request "${IN[@]}" --head-branch "${BRANCH}" --base-branch "${base}" \
  --title "dagger-test draft" --body "Created by tests/git/integration.sh" --draft 2>/dev/null) || true
check "create-github-pull-request --draft opens a draft" \
  "$(gh pr view "${pr:-0}" --repo "${REPO}" --json isDraft --jq .isDraft 2>/dev/null)" "true"
issue=$(dagger call -m ./git create-github-issue "${IN[@]}" --title "dagger-test" \
  --body "Created by tests/git/integration.sh" --label bug,documentation 2>/dev/null) || true
check "create-github-issue sets all labels" \
  "$(gh issue view "${issue:-0}" --repo "${REPO}" --json labels --jq '[.labels[].name] | sort | join(",")' 2>/dev/null)" "bug,documentation"
[ -z "${pr}" ] || gh pr close "${pr}" --repo "${REPO}" >/dev/null 2>&1
[ -z "${issue}" ] || gh issue close "${issue}" --repo "${REPO}" >/dev/null 2>&1

work_sha=$(tip "${BRANCH}")
call "${create[@]}" --if-exists keep >/dev/null || true
check "if-exists keep leaves the commits" "$(tip "${BRANCH}")" "${work_sha}"
expect_fail "by default an existing branch is an error" "already exists" "${create[@]}"
check "the refused call leaves the commits" "$(tip "${BRANCH}")" "${work_sha}"
call "${create[@]}" --if-exists reset >/dev/null || true
check "if-exists reset resets the branch" "$(tip "${BRANCH}")" "${base_sha}"

call delete-github-branch "${IN[@]}" --branch "${BRANCH}" >/dev/null || true
check "delete-github-branch deletes the branch" "$(tip "${BRANCH}")" ""
expect_fail "delete-github-branch: a missing branch is an error" "Reference does not exist" \
  delete-github-branch "${IN[@]}" --branch "${BRANCH}"

exit "${fail}"

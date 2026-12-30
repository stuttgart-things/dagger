#!/usr/bin/env bash
# Smoke test for the release module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while the
# plugins do not fit semantic-release, a preset is missing, or a repeated call
# comes from the cache and releases nothing. Only a real release shows it.
#
# Runs without secrets: it releases throwaway repositories on a git daemon on
# the Docker bridge, which the Dagger engine reaches. Not covered is what needs
# GitHub: the push over HTTPS and the GitHub release itself.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=release
# Only looked at by the test itself, never sent anywhere.
FAKE_TOKEN=smoke-$(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')
export FAKE_TOKEN

tmp=$(mktemp -d)
daemon=
cleanup() {
  [ -z "${daemon}" ] || docker rm -f "${daemon}" >/dev/null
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

# expect_tags <description> <repository> <expected tags, space separated>
expect_tags() {
  local desc=$1 repo=$2 want=$3 got
  got=$(git ls-remote --tags --refs "${remote}/${repo}" | sed 's|.*refs/tags/||' | xargs)
  if [ "${got}" = "${want}" ]; then
    echo "OK: ${desc}"
  else
    failed "${desc} (want tags '${want}', got '${got}')"
  fi
}

bridge=$(docker network inspect bridge --format '{{(index .IPAM.Config 0).Gateway}}')
daemon=$(docker run -d -p "${bridge}::9418" alpine:3.23 sh -ec '
  apk add --no-cache git git-daemon >/dev/null
  git init -q --bare -b main /srv/semantic
  git init -q --bare -b main /srv/delete
  exec git daemon --reuseaddr --export-all --enable=receive-pack --base-path=/srv')
remote="git://$(docker port "${daemon}" 9418/tcp | head -1)"
for _ in $(seq 60); do
  git ls-remote "${remote}/delete" >/dev/null 2>&1 && break
  sleep 1
done

# create_repo <name>: a repository with one commit, pushed to the daemon
create_repo() {
  local dir="${tmp}/$1"
  git init -q -b main "${dir}"
  git -C "${dir}" config user.name smoke
  git -C "${dir}" config user.email smoke@example.com
  git -C "${dir}" config commit.gpgsign false
  git -C "${dir}" config tag.gpgsign false
  git -C "${dir}" remote add origin "${remote}/$1"
  [ "$1" != semantic ] || release_config "${dir}"
  echo "$1" >"${dir}/file"
  git -C "${dir}" add .
  git -C "${dir}" commit -q -m "feat: first feature"
  git -C "${dir}" push -q origin main
}

# All plugins the module installs, and the preset that does not ship with
# semantic-release.
release_config() {
  cat >"$1/.releaserc" <<EOF
{
  "branches": ["main"],
  "repositoryUrl": "${remote}/semantic",
  "plugins": [
    ["@semantic-release/commit-analyzer", {"preset": "conventionalcommits"}],
    ["@semantic-release/release-notes-generator", {"preset": "conventionalcommits"}],
    "@semantic-release/changelog",
    ["@semantic-release/exec", {"verifyConditionsCmd": "sh ./check-credentials.sh"}],
    "@semantic-release/git"
  ]
}
EOF
  cat >"$1/check-credentials.sh" <<'EOF'
set -e
sent=$(printf 'protocol=https\nhost=github.com\n\n' | git credential fill | sed -n 's/^password=//p')
test "$sent" = "$GITHUB_TOKEN"
test "$(git ls-remote --get-url git@github.com:owner/repo.git)" = https://github.com/owner/repo.git
! grep -rqF "$GITHUB_TOKEN" .git "$HOME/.gitconfig"
echo CREDENTIALS-OK
EOF
}

test_semantic() {
  # A copy, because the git commands below change .git: only with the same
  # source would a repeated call come from the cache.
  cp -R "${tmp}/semantic" "${tmp}/source"
  local release=(semantic --src "${tmp}/source" --token env://FAKE_TOKEN)

  expect_pass "semantic: git gets the token without storing it" \
    "CREDENTIALS-OK" "${release[@]}" --dry-run-only
  expect_pass "semantic --dry-run-only announces the version" \
    "the next release version is 1.0.0" "${release[@]}" --dry-run-only
  expect_tags "semantic --dry-run-only does not release" semantic ""

  expect_pass "semantic releases" "Release 1.0.0 published" "${release[@]}"
  expect_tags "semantic pushes the tag" semantic "v1.0.0"
  if git -C "${tmp}/semantic" fetch -q origin &&
    git -C "${tmp}/semantic" show origin/main:CHANGELOG.md | grep "first feature" >/dev/null; then
    echo "OK: semantic pushes the changelog"
  else
    failed "semantic pushes the changelog"
  fi

  # Undo the release on the remote: the very same call has to release again.
  git -C "${tmp}/semantic" push -q --force origin main:main :refs/tags/v1.0.0
  expect_pass "semantic: a repeated call succeeds" "Release 1.0.0 published" "${release[@]}"
  expect_tags "semantic: a repeated call is not served from the cache" semantic "v1.0.0"
}

test_delete() {
  local delete=(delete-tag --src "${tmp}/delete" --git-config "file://${tmp}/gitconfig")
  printf '[user]\n\tname = smoke\n' >"${tmp}/gitconfig"
  git -C "${tmp}/delete" tag v1.0.0
  git -C "${tmp}/delete" tag v1.1.0
  git -C "${tmp}/delete" push -q origin --tags

  expect_pass "delete-tag returns the repository without the tag" \
    "v1.1.0" "${delete[@]}" --release-tag v1.0.0 directory --path .git/refs/tags entries
  expect_tags "delete-tag deletes only this tag" delete "v1.1.0"

  git -C "${tmp}/delete" push -q origin v1.0.0
  expect_pass "delete-tag: a repeated call succeeds" \
    "v1.1.0" "${delete[@]}" --release-tag v1.0.0 directory --path .git/refs/tags entries
  expect_tags "delete-tag: a repeated call is not served from the cache" delete "v1.1.0"

  expect_fail "delete-tag: an unknown tag is an error" \
    "refs/tags/v9.9.9 does not exist on origin" "${delete[@]}" --release-tag v9.9.9
}

create_repo semantic
create_repo delete

test_semantic &
test_delete &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

#!/usr/bin/env bash
# Smoke test for the dependencies module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while a
# failed lookup looks like "no updates": Galaxy answered 503 and Renovate could
# not log in, and both calls were successful. A cached call hides new versions.
#
# Runs without secrets: collections are looked up on a throwaway web server on
# the Docker bridge, which the Dagger engine reaches. GitHub releases are
# covered by the unit tests, the anonymous rate limit is too low for CI.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=dependencies
WRONG_TOKEN=wrong
export WRONG_TOKEN

tmp=$(mktemp -d)
galaxy=
cleanup() {
  [ -z "${galaxy}" ] || docker rm -f "${galaxy}" >/dev/null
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

# publish <version>: the latest version of ansible.posix on the fake Galaxy
publish() {
  local dir="${tmp}/galaxy/api/v3/plugin/ansible/content/published/collections/index/ansible/posix"
  mkdir -p "${dir}"
  echo "{\"highest_version\":{\"version\":\"$1\"}}" >"${dir}/index.html"
}

test_ansible() {
  local check=(--galaxy-url "${url}" update-ansible-requirements --requirements-file "${tmp}/requirements.yaml")

  expect_pass "update-ansible-requirements reports an update" "ansible.posix 1.0.0 -> 2.0.0" "${check[@]}"
  if dagger call -m "./${MODULE}" --galaxy-url "${url}" apply-ansible-updates \
    --requirements-file "${tmp}/requirements.yaml" export --path "${tmp}/updated.yaml" >"${tmp}/out" 2>&1 &&
    diff <(sed 's/1\.0\.0/2.0.0/' "${tmp}/requirements.yaml") "${tmp}/updated.yaml"; then
    echo "OK: apply-ansible-updates only changes the version"
  else
    failed "apply-ansible-updates only changes the version" "$(cat "${tmp}/out")"
  fi
  publish 3.0.0
  expect_pass "update-ansible-requirements is not served from the cache" "ansible.posix 1.0.0 -> 3.0.0" "${check[@]}"

  expect_fail "a collection that is not in the file is an error" "acme.other is not in the requirements file" \
    --galaxy-url "${url}" update-ansible-requirements-and-apply \
    --requirements-file "${tmp}/requirements.yaml" --collections-to-update acme.other contents
  expect_fail "a failed lookup is an error" "404 Not Found" \
    --galaxy-url "${url}/missing" update-ansible-requirements --requirements-file "${tmp}/requirements.yaml"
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

cat >"${tmp}/requirements.yaml" <<'EOF'
---
collections:
  # keep   this comment
  - name: ansible.posix
    version: "1.0.0"   # and this one


EOF
publish 2.0.0
chmod -R a+rX "${tmp}"
bridge=$(docker network inspect bridge --format '{{(index .IPAM.Config 0).Gateway}}')
galaxy=$(docker run -d -p "${bridge}::80" -v "${tmp}/galaxy:/usr/local/apache2/htdocs:ro" httpd:2.4-alpine)
url="http://$(docker port "${galaxy}" 80/tcp | head -1)"
for _ in $(seq 30); do
  curl -s -o /dev/null "${url}" && break
  sleep 1
done

test_unit &
test_ansible &
expect_fail "renovate-dry-run: a wrong token is an error" "Authentication failure" \
  renovate-dry-run --repo stuttgart-things/dagger --github-token env://WRONG_TOKEN &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

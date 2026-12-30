#!/usr/bin/env bash
# Smoke test for the techdocs module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while the
# pinned tools do not fit together, or a repeated publish uploads nothing and
# still reports success.
#
# Runs without secrets, against a fake of S3.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=techdocs
FIXTURES=tests/techdocs
S3="techdocs-smoke-s3-$$"

tmp=$(mktemp -d)
trap 'docker rm -f "${S3}" >/dev/null 2>&1 || true; rm -rf "${tmp}"' EXIT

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

# keys [method]: asks the fake without the module
keys() {
  docker exec "${S3}" python -c '
import sys, urllib.request
print(urllib.request.urlopen(urllib.request.Request("http://127.0.0.1:9000/keys", method=sys.argv[1])).read().decode())' "${1:-GET}"
}

# expect_keys <description> <key> <key that must be missing>
expect_keys() {
  local found
  found=$(keys)
  if grep -qxF "$2" <<<"${found}" && ! grep -qF "$3" <<<"${found}"; then
    echo "OK: $1"
  else
    failed "$1" "${found}"
  fi
}

export TECHDOCS_SMOKE_KEY="smoke$$"
export TECHDOCS_SMOKE_WRONG=wrong
docker run -d --name "${S3}" -v "$PWD/${FIXTURES}/s3.py:/s3.py:ro" python:3.14-alpine python /s3.py "${TECHDOCS_SMOKE_KEY}" >/dev/null
endpoint="http://$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "${S3}"):9000"

test_generate() {
  # The Component with techdocs-ref, not the System before it.
  expect_pass "entity from a file with several documents" "default/component/techdocs-smoke" \
    entity --src "${FIXTURES}"
  # Backstage reads this file first. Without it, the page stays empty.
  expect_pass "generate writes techdocs_metadata.json" '"site_name": "techdocs-smoke"' \
    generate --src "${FIXTURES}" file --path techdocs_metadata.json contents
  expect_pass "generate renders the page" "techdocs smoke test" \
    generate --src "${FIXTURES}" file --path index.html contents
  expect_fail "generate without mkdocs.yml and docs is an error" "docs" generate --src "${tmp}/empty" entries
}

# One after the other: they change the same bucket.
test_publish() {
  local to=(--bucket techdocs --endpoint "${endpoint}" --secret-key env://TECHDOCS_SMOKE_KEY)
  local login=(--access-key env://TECHDOCS_SMOKE_KEY)
  local all=(generate-and-publish --src "${FIXTURES}" "${to[@]}" "${login[@]}")
  local prefix=default/component/techdocs-smoke

  expect_fail "publish: a wrong key is an error" "exit code" \
    publish --site "${tmp}/site" --entity "${prefix}" "${to[@]}" --access-key env://TECHDOCS_SMOKE_WRONG
  expect_fail "publish: a directory that is not a site is an error" "techdocs_metadata.json" \
    publish --site "${FIXTURES}" --entity "${prefix}" "${to[@]}" "${login[@]}"
  expect_pass "publish" "Successfully published" \
    publish --site "${tmp}/site" --entity "${prefix}" "${to[@]}" "${login[@]}"
  expect_keys "publish uploads the site" "${prefix}/old.html" nothing
  expect_pass "generate-and-publish" "published ${prefix} to" "${all[@]}"
  expect_keys "generate-and-publish removes old files" "${prefix}/index.html" old.html
  keys DELETE >/dev/null
  expect_pass "generate-and-publish: a repeated call succeeds" "published ${prefix} to" "${all[@]}"
  expect_keys "generate-and-publish: a repeated call uploads again" "${prefix}/index.html" nothing
}

if ! (cd "${MODULE}" && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test ./...); then
  failed "unit tests"
fi

mkdir "${tmp}/site" "${tmp}/empty"
echo '{}' >"${tmp}/site/techdocs_metadata.json"
echo old >"${tmp}/site/old.html"

test_generate &
test_publish &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

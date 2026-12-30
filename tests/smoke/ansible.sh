#!/usr/bin/env bash
# Smoke test for the ansible module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while a
# playbook is answered from the cache and changes nothing, or a collection is
# built without half of its files.
#
# Runs without secrets. The remote host is a throwaway container with SSH, the
# release goes to GitHub with an invalid token and is refused.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=ansible
FIXTURES=tests/ansible

# The random password only guards the throwaway host.
SSH_USER=smoke
SSH_PASSWORD=$(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')
SMOKE_ENV=$(printf '# comment\nSMOKE_VALUE=from dotenv\n')
INVALID_TOKEN=invalid
export SSH_USER SSH_PASSWORD SMOKE_ENV INVALID_TOKEN

tmp=$(mktemp -d)
cleanup() {
  # The host is started in the background, so its id is kept in a file.
  [ ! -s "${tmp}/host" ] || docker rm -f -v "$(cat "${tmp}/host")" >/dev/null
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

# expect_equal <description> <expected> <actual>
expect_equal() {
  if [ "$2" = "$3" ]; then
    echo "OK: $1"
  else
    failed "$1 (want $2, got $3)"
  fi
}

test_unit() {
  local out
  if out=$(cd "${MODULE}" && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test ./... 2>&1); then
    echo "OK: unit tests"
  else
    failed "unit tests" "${out}"
  fi
}

test_execute() {
  local expected first second
  # The expected version is read from the module, so the pin stays in one place.
  expected=$(sed -n 's/.*defaultAnsibleVersion = "\(.*\)".*/\1/p' "${MODULE}/container.go")
  [ -n "${expected}" ] || failed "defaultAnsibleVersion not found"
  expect_pass "version is the pinned one" "ansible package: ${expected}" version

  expect_pass "execute runs several playbooks" "true" \
    execute --src "${FIXTURES}" --playbooks "hello.yaml, hello2.yaml"
  expect_fail "execute: a failing playbook is an error" "failed on purpose" \
    execute --src "${FIXTURES}" --playbooks hello.yaml,fail.yaml
  expect_fail "execute: no playbook is an error" "no playbook given" execute --src "${FIXTURES}" --playbooks " , "

  first=$(stamp)
  second=$(stamp)
  if [ -n "${first}" ] && [ -n "${second}" ] && [ "${first}" != "${second}" ]; then
    echo "OK: the same call runs the playbook again"
  else
    failed "the same call runs the playbook again (${first}, then ${second})"
  fi
  expect_fail "execute-and-export: two files with one name are refused" "would both be exported as stamp" \
    execute-and-export --src "${FIXTURES}" --playbooks stamp.yaml --export-paths /tmp/stamp,/var/stamp
}

stamp() {
  dagger call -m "./${MODULE}" execute-and-export --src "${FIXTURES}" --playbooks stamp.yaml \
    --export-paths /tmp/stamp file --path stamp contents 2>/dev/null
}

test_remote() {
  local ip
  docker build -q -t dagger-smoke-ansible-host - >/dev/null <<'DOCKERFILE'
FROM debian:13-slim
RUN apt-get update && apt-get install -y --no-install-recommends openssh-server python3 sudo && mkdir -p /run/sshd
RUN useradd -m smoke && echo 'smoke ALL=(ALL) NOPASSWD: ALL' >/etc/sudoers.d/smoke
CMD ["sh", "-c", "echo \"smoke:${SSH_PASSWORD}\" | chpasswd && exec /usr/sbin/sshd -D -e"]
DOCKERFILE
  docker run -d --cidfile "${tmp}/host" -e SSH_PASSWORD dagger-smoke-ansible-host >/dev/null
  ip=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$(cat "${tmp}/host")")
  printf '[all]\n%s\n' "${ip}" >"${tmp}/inventory"

  for run in first second; do
    expect_pass "execute runs against a host over SSH, ${run} time" "true" \
      execute --src "${FIXTURES}" --playbooks remote.yaml --inventory "${tmp}/inventory" \
      --ssh-user env://SSH_USER --ssh-password env://SSH_PASSWORD --env-secrets env://SMOKE_ENV \
      --parameters '{"nested": {"list": [1, 2]}}'
  done
  expect_equal "both runs reached the host" 2 "$(docker exec "$(cat "${tmp}/host")" sh -c 'wc -l </tmp/smoke-runs')"
}

test_collection() {
  local out=${tmp}/collection archive content
  if ! content=$(dagger call -m "./${MODULE}" run-collection-build-pipeline --src "${FIXTURES}/collection" \
    --version 1.2.3 export --path "${out}" 2>&1); then
    failed "the collection is built" "${content}"
    return
  fi
  archive=${out}/sthings-container-1.2.3.tar.gz
  if [ ! -e "${archive}" ]; then
    failed "the collection is built with the given version" "$(ls "${out}")"
    return
  fi
  echo "OK: the collection is built with the given version"

  content=$(tar -tzf "${archive}")
  for file in playbooks/k3s.yaml playbooks/tools.yaml playbooks/vars/tools.yaml roles/install_configure_docker/; do
    if grep -qxF "${file}" <<<"${content}"; then
      echo "OK: the collection contains ${file}"
    else
      failed "the collection contains ${file}" "${content}"
    fi
  done
  expect_equal "no role has a dash in its name" "" "$(grep -E '^roles/[^/]*-[^/]*/$' <<<"${content}" || true)"
}

test_refusals() {
  mkdir "${tmp}/unnamed" "${tmp}/broken"
  printf 'playbooks:\n  - name: a\n    play: x\n' >"${tmp}/unnamed/a.yaml"
  cp "${FIXTURES}/collection/tools.yaml" "${tmp}/broken/"
  printf 'name: a\nnamespace: b\nplaybooks: [\n' >"${tmp}/broken/collection.yaml"
  expect_fail "a collection without a name is refused" "sets both name and namespace" \
    run-collection-build-pipeline --src "${tmp}/unnamed"
  expect_fail "a file with invalid YAML is an error" "failed to parse collection.yaml" \
    run-collection-build-pipeline --src "${tmp}/broken"

  expect_fail "github-release reaches GitHub, which refuses the token" "HTTP 401" \
    github-release --group stuttgart-things --repo dagger --tag smoke-test --title smoke --notes smoke \
    --files "${FIXTURES}/hello.yaml" --token env://INVALID_TOKEN
}

test_unit &
test_execute &
test_remote &
test_collection &
test_refusals &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

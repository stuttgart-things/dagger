#!/usr/bin/env bash
# Smoke test for the helm module.
#
# WHY THIS EXISTS. The module runs six tools from four sources. Listing
# functions, generating and linting all pass while a download is gone or a new
# helm version renamed a flag. Only a call shows it.
#
# Runs without secrets and without a cluster: execute, diff, test and
# helmfile-operation are only covered up to their argument checks. For push it
# starts a throwaway registry with login on the Docker bridge, which the Dagger
# engine reaches.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=helm
CHART=tests/helm/test-chart
VALUES=tests/helm/test-values.yaml

tmp=$(mktemp -d)
registry=
cleanup() {
  [ -z "${registry}" ] || docker rm -f "${registry}" >/dev/null
  rm -rf "${tmp}"
}
trap cleanup EXIT

# The checks run in the background. A failed one leaves a file behind, because
# a background job cannot set a variable of this shell.
failed() {
  touch "${tmp}/failed"
  printf 'FAIL: %s\n%s\n' "$1" "$2"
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

# A chart with a leftover package and a policy that every chart violates.
cp -R "${CHART}" "${tmp}/chart"
echo leftover >"${tmp}/chart/aaa-old-0.0.1.tgz"
mkdir "${tmp}/policy"
cat >"${tmp}/policy/deny.rego" <<'EOF'
package main

import rego.v1

deny contains "smoke: refused" if input.kind == "Service"
EOF

# Throwaway registry with login. The random password only guards this registry.
REGISTRY_PASSWORD=$(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')
WRONG_PASSWORD=wrong
export REGISTRY_PASSWORD WRONG_PASSWORD
docker run --rm httpd:2.4-alpine htpasswd -Bbn smoke "${REGISTRY_PASSWORD}" >"${tmp}/htpasswd"
bridge=$(docker network inspect bridge --format '{{(index .IPAM.Config 0).Gateway}}')
registry=$(docker run -d -p "${bridge}::5000" -v "${tmp}/htpasswd:/htpasswd:ro" \
  -e REGISTRY_STORAGE_DELETE_ENABLED=true -e REGISTRY_AUTH=htpasswd \
  -e REGISTRY_AUTH_HTPASSWD_REALM=smoke -e REGISTRY_AUTH_HTPASSWD_PATH=/htpasswd registry:2)
address=$(docker port "${registry}" 5000/tcp | head -1)
PUSH=(push --src "${CHART}" --registry "${address}" --repository smoke --username smoke --plain-http)

manifest() {
  curl -s -o /dev/null -D - -w '%{http_code}' "$@" -u "smoke:${REGISTRY_PASSWORD}" \
    -H 'Accept: application/vnd.oci.image.manifest.v1+json' "http://${address}/v2/smoke/test-chart/manifests/${ref}"
}

# Delete the manifest, then push the same chart again: the registry only has it
# afterwards if the second call really pushed.
check_push() {
  expect_pass "push returns the digest" "Digest: sha256:" "${PUSH[@]}" --password env://REGISTRY_PASSWORD
  local ref=0.1.0 digest gone back
  digest=$(manifest | tr -d '\r' | sed -n 's/^[Dd]ocker-[Cc]ontent-[Dd]igest: //p')
  ref=${digest} manifest -X DELETE >/dev/null
  gone=$(manifest | tail -1)
  dagger call -m "./${MODULE}" "${PUSH[@]}" --password env://REGISTRY_PASSWORD >/dev/null 2>&1 || true
  back=$(manifest | tail -1)
  if [ "${gone} ${back}" = "404 200" ]; then
    echo "OK: a repeated push really pushes"
  else
    failed "a repeated push really pushes" "after delete: ${gone}, after push: ${back}"
  fi
}

# First alone: it fills the cache with the image and the tools for the others.
expect_pass "version runs every tool" "=== kubectl ===" version

expect_pass "lint accepts the chart" "0 chart(s) failed" lint --src "${CHART}" &
expect_pass "render uses the values file" "type: LoadBalancer" render --src "${CHART}" --values-file "${VALUES}" &
expect_pass "render-helmfile renders the releases" "kind: StatefulSet" render-helmfile --src tests/helm &
expect_pass "kubeconform validates the manifests" '"invalid": 0' kubeconform --src "${CHART}" &
expect_fail "conftest: a violated policy is an error" "smoke: refused" \
  conftest --src "${CHART}" --policy-dir "${tmp}/policy" &
expect_pass "validate-chart returns the Polaris report" '"PolarisOutputVersion"' validate-chart --src "${CHART}" contents &
expect_pass "package ignores a leftover package" "test-chart-0.1.0.tgz" package --src "${tmp}/chart" name &
expect_fail "execute: an unknown operation is an error" 'invalid operation "delete"' \
  execute --release-name x --namespace x --operation delete &
check_push &
expect_fail "push: a wrong password is an error" "401" "${PUSH[@]}" --password env://WRONG_PASSWORD &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

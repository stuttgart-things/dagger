#!/usr/bin/env bash
# Smoke test for the oci module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while a
# push is broken: push-artifacts once built an invalid address for every
# subdirectory, and a repeated push came from the cache and pushed nothing. Only
# a real push shows it.
#
# Runs without secrets: it starts a throwaway registry with login on the Docker
# bridge, which the Dagger engine reaches. Flux uses plain HTTP for private IPs.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=oci
FIXTURES=tests/oci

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

# Throwaway registry with login. The random password only guards this registry.
REGISTRY_PASSWORD=$(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')
WRONG_PASSWORD=wrong
export REGISTRY_PASSWORD WRONG_PASSWORD
auth=$(mktemp -d)
registry=
service=
# shellcheck disable=SC2329 # called by the trap
cleanup() {
  [ -z "${service}" ] || kill "${service}" 2>/dev/null || true
  [ -z "${registry}" ] || docker rm -f "${registry}" >/dev/null
  rm -rf "${auth}"
}
trap cleanup EXIT

docker run --rm httpd:2.4-alpine htpasswd -Bbn smoke "${REGISTRY_PASSWORD}" >"${auth}/htpasswd"
bridge=$(docker network inspect bridge --format '{{(index .IPAM.Config 0).Gateway}}')
registry=$(docker run -d -p "${bridge}::5000" -v "${auth}:/auth:ro" \
  -e REGISTRY_STORAGE_DELETE_ENABLED=true -e REGISTRY_AUTH=htpasswd -e REGISTRY_AUTH_HTPASSWD_REALM=smoke \
  -e REGISTRY_AUTH_HTPASSWD_PATH=/auth/htpasswd registry:3)
address=$(docker port "${registry}" 5000/tcp | head -1)
for _ in $(seq 30); do
  curl -s -o /dev/null "http://${address}/v2/" && break
  sleep 1
done

LOGIN=(--registry "${address}" --username smoke --password env://REGISTRY_PASSWORD)

expect_pass "push-artifact returns the reference with tag and digest" \
  "${address}/smoke/one:v1@sha256:" \
  push-artifact --src "${FIXTURES}/artifacts/ingress" --artifact "oci://${address}/smoke/one:v1" "${LOGIN[@]}"
expect_fail "push-artifact: a wrong password is an error" \
  "401 Unauthorized" \
  push-artifact --src "${FIXTURES}/artifacts/ingress" --artifact "oci://${address}/smoke/one:v1" \
  --registry "${address}" --username smoke --password env://WRONG_PASSWORD

# Delete the manifest, then push the same content again: the registry only has
# it afterwards if the second call really pushed.
manifest() {
  curl -s -o /dev/null -D - -w '%{http_code}' "$@" -u "smoke:${REGISTRY_PASSWORD}" \
    -H 'Accept: application/vnd.oci.image.manifest.v1+json' "http://${address}/v2/smoke/one/manifests/${ref}"
}
ref=v1
digest=$(manifest | tr -d '\r' | sed -n 's/^[Dd]ocker-[Cc]ontent-[Dd]igest: //p')
ref=${digest} manifest -X DELETE >/dev/null
gone=$(manifest | tail -1)
dagger call -m "./${MODULE}" push-artifact --src "${FIXTURES}/artifacts/ingress" \
  --artifact "oci://${address}/smoke/one:v1" "${LOGIN[@]}" >/dev/null 2>&1 || true
back=$(manifest | tail -1)
if [ "${gone} ${back}" = "404 200" ]; then
  echo "OK: a repeated push really pushes"
else
  echo "FAIL: a repeated push really pushes (after delete: ${gone}, after push: ${back})"
  fail=1
fi

expect_pass "push-artifacts pushes every subdirectory" \
  "${address}/smoke/many/ingress:v1@sha256:" \
  push-artifacts --src "${FIXTURES}/artifacts" --artifact "oci://${address}/smoke/many" --tag v1 "${LOGIN[@]}"
expect_fail "push-artifacts: a source without subdirectories is an error" \
  "no subdirectories found" \
  push-artifacts --src "${FIXTURES}/no-subdirs" --artifact "oci://${address}/smoke/none" --tag v1 "${LOGIN[@]}"

# THE REGISTRY, NOT THE MODULE, HAS THE LAST WORD ON WHAT WAS PUSHED.
catalog=$(curl -fsS -u "smoke:${REGISTRY_PASSWORD}" "http://${address}/v2/_catalog")
if [ "$(tr -d ' \n' <<<"${catalog}")" = '{"repositories":["smoke/many/app-config","smoke/many/ingress","smoke/one"]}' ]; then
  echo "OK: the registry holds exactly the expected artifacts"
else
  echo "FAIL: unexpected registry content: ${catalog}"
  fail=1
fi

# The registry of the module itself, with its self-signed certificate.
dagger call -m "./${MODULE}" registry-service up --ports 15443:5000 >/dev/null 2>&1 &
service=$!
code=
for _ in $(seq 60); do
  code=$(curl -ks -o /dev/null -w '%{http_code}' https://localhost:15443/v2/ || true)
  [ "${code}" = 200 ] && break
  sleep 1
done
if [ "${code}" = 200 ]; then
  echo "OK: registry-service answers over TLS"
else
  echo "FAIL: registry-service answers over TLS (got: ${code})"
  fail=1
fi

exit "${fail}"

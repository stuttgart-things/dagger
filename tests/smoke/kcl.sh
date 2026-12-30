#!/usr/bin/env bash
# Smoke test for the kcl module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while the
# output is damaged: run removed the empty lines from every text with several
# lines, and convert-crd used tools that the image does not have.
#
# Runs without secrets. Pushes go to a throwaway registry, which kcl and oras
# reach on the address of its container.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=kcl
FIXTURES=tests/kcl
REGISTRY="kcl-smoke-$$"

tmp=$(mktemp -d)
trap 'docker rm -f "${REGISTRY}" >/dev/null 2>&1 || true; rm -rf "${tmp}"' EXIT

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

test_run() {
  expect_pass "run keeps empty lines in texts" $'line1\n\n    line3' run --source "${tmp}/list" contents
  expect_pass "run keeps the first line of plain values" "app: nginx" run --source "${FIXTURES}/test-kcl-project" contents
  expect_pass "run --output-format json writes JSON" '"kind": "ConfigMap"' \
    run --source "${tmp}/list" --output-format json contents
  expect_pass "run prefers --parameters over the file" "name: flag" \
    run --source "${tmp}/options" --parameters-file "${tmp}/params.yaml" --parameters 'name=flag' contents
  expect_pass "run keeps texts of the parameter file" $'first\n\n  third' \
    run --source "${tmp}/options" --parameters-file "${tmp}/params.yaml" contents
  expect_pass "run takes quotes and lists as parameters" "it's \$HOME" \
    run --source "${tmp}/options" --parameters "name=it's \$HOME,list=[\"a\",\"b\"]" contents
  expect_pass "run --subpath finds modules next to the configuration" "hello, dagger" \
    run --source "${tmp}/mono" --subpath consumer contents
}

test_errors() {
  expect_pass "--kcl-version changes the version" "0.13.3" --kcl-version v0.13.3 kcl-version
  expect_fail "run shows the error of kcl" "name 'missing' is not defined" run --source "${tmp}/broken" contents
  expect_fail "run needs a source" "a source or an OCI source is required" run contents
  expect_fail "run refuses an unknown format" 'invalid output format "xml"' \
    run --source "${tmp}/list" --output-format xml contents
  expect_pass "validate-kcl accepts a valid configuration" "main.k is valid" \
    validate-kcl --source "${FIXTURES}/test-kcl-project"
  expect_fail "validate-kcl refuses a broken configuration" "kcl run failed" validate-kcl --source "${tmp}/broken"
}

test_kustomize() {
  expect_pass "render-kustomize-base writes a file per resource" "service-test-app.yaml" \
    render-kustomize-base --source "${FIXTURES}/test-kustomize-project" \
    --parameters-file "${FIXTURES}/test-kustomize-project/params.yaml" file --path kustomization.yaml contents
  expect_pass "render-install-yaml builds the base" "image: nginx:1.25" \
    render-install-yaml --source "${FIXTURES}/test-kustomize-project" \
    --parameters-file "${FIXTURES}/test-kustomize-project/params.yaml" contents
  expect_fail "render-kustomize-base refuses a configuration without resources" "no Kubernetes resources" \
    render-kustomize-base --source "${FIXTURES}/test-kcl-project" entries
}

test_crd() {
  expect_pass "convert-crd converts a file" "v1beta1/tf_upbound_io_v1beta1_workspace.k" \
    convert-crd --crd-file "${FIXTURES}/test-crd.yaml" glob --pattern '**/*.k'
  expect_pass "convert-crd converts a URL" "v1/gateway_networking_k8s_io_v1_gateway_class.k" convert-crd \
    --crd-source https://raw.githubusercontent.com/kubernetes-sigs/gateway-api/v1.2.0/config/crd/standard/gateway.networking.k8s.io_gatewayclasses.yaml glob --pattern '**/*.k'
  expect_fail "convert-crd needs a CRD" "a CRD is required" convert-crd entries
}

test_registry() {
  expect_pass "render-clusterbook-cluster renders a module of a registry" "kind: " \
    render-clusterbook-cluster --parameters-file tests/argocd/clusterbook-cluster-philly.yaml contents
  expect_fail "run does not ignore the version of an OCI source" "0.0.99" \
    run --oci-source ghcr.io/stuttgart-things/clusterbook-cluster-gen:0.0.99 contents
}

# expect_tag <description> <repository> <tag>
expect_tag() {
  local code
  code=$(curl -s -o /dev/null -w '%{http_code}' -u "smoke:${KCL_SMOKE_PASSWORD}" \
    -H 'Accept: application/vnd.oci.image.manifest.v1+json' "http://${address}/v2/$2/manifests/$3")
  if [ "${code}" = 200 ]; then
    echo "OK: $1 reaches the registry"
  else
    echo "FAIL: $1 did not reach the registry (HTTP ${code})"
    touch "${tmp}/failed"
  fi
}

# Every push has to reach the registry, also a repeated one.
test_push() {
  local module=(push-module --src "${tmp}/mono/shared" --address "oci://${address}/smoke" --module-name shared --plain-http)
  local base=(push-kustomize-base --source "${tmp}/list" --address "${address}/smoke/base" --tag v1 --plain-http)
  local login=(--user env://KCL_SMOKE_USER --password env://KCL_SMOKE_PASSWORD)

  expect_fail "push-module: a wrong password is an error" "exit code: 1" \
    "${module[@]}" --user env://KCL_SMOKE_USER --password env://KCL_SMOKE_USER
  expect_fail "push-module needs both parts of a login" "both a user and a password" \
    "${module[@]}" --user env://KCL_SMOKE_USER

  expect_pass "push-module pushes a module" "shared" "${module[@]}" "${login[@]}"
  expect_tag "push-module" smoke/shared 0.1.0
  expect_pass "push-kustomize-base returns the reference" "${address}/smoke/base:v1" "${base[@]}" "${login[@]}"
  expect_tag "push-kustomize-base" smoke/base v1

  # Empty the registry: the very same calls have to push again.
  docker exec "${REGISTRY}" rm -rf /var/lib/registry/docker/registry/v2/repositories/smoke
  expect_pass "push-module runs again" "shared" "${module[@]}" "${login[@]}"
  expect_tag "push-module again" smoke/shared 0.1.0
  expect_pass "push-kustomize-base runs again" "${address}/smoke/base:v1" "${base[@]}" "${login[@]}"
  expect_tag "push-kustomize-base again" smoke/base v1
}

if ! (cd "${MODULE}" && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test ./...); then
  echo "FAIL: unit tests"
  touch "${tmp}/failed"
fi

mkdir -p "${tmp}/list" "${tmp}/options" "${tmp}/broken" "${tmp}/mono/shared" "${tmp}/mono/consumer"
cat >"${tmp}/list/main.k" <<'EOF'
items = [
    {apiVersion = "v1", kind = "ConfigMap", metadata.name = "a", data.text = "line1\n\nline3\n"}
    {apiVersion = "v1", kind = "ConfigMap", metadata.name = "b"}
]
EOF
cat >"${tmp}/options/main.k" <<'EOF'
name = option("name")
text = option("text")
list = option("list")
EOF
printf 'name: file\ntext: |\n  first\n\n  third\n' >"${tmp}/params.yaml"
echo 'a = missing' >"${tmp}/broken/main.k"
for package in shared consumer; do
  printf '[package]\nname = "%s"\nedition = "v0.11.0"\nversion = "0.1.0"\n' "${package}" >"${tmp}/mono/${package}/kcl.mod"
done
printf '\n[dependencies]\nshared = { path = "../shared" }\n' >>"${tmp}/mono/consumer/kcl.mod"
printf 'greet = lambda name: str -> str {\n    "hello, " + name\n}\n' >"${tmp}/mono/shared/lib.k"
printf 'import shared.lib as lib\nmessage = lib.greet("dagger")\n' >"${tmp}/mono/consumer/main.k"

# Throwaway registry with login. The random password only guards this registry.
KCL_SMOKE_USER=smoke
KCL_SMOKE_PASSWORD=$(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')
export KCL_SMOKE_USER KCL_SMOKE_PASSWORD
docker run --rm --entrypoint htpasswd httpd:2.4-alpine -Bbn smoke "${KCL_SMOKE_PASSWORD}" >"${tmp}/htpasswd"
docker run -d --name "${REGISTRY}" -v "${tmp}/htpasswd:/htpasswd:ro" \
  -e REGISTRY_AUTH=htpasswd -e REGISTRY_AUTH_HTPASSWD_REALM=smoke \
  -e REGISTRY_AUTH_HTPASSWD_PATH=/htpasswd registry:3 >/dev/null
address=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "${REGISTRY}"):5000

test_run &
test_errors &
test_kustomize &
test_crd &
test_registry &
test_push &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

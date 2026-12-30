#!/usr/bin/env bash
# Smoke test for the argocd module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while the
# container cannot be built: a new wolfi-base:latest without /usr/local/bin
# broke add-cluster completely.
#
# Runs without secrets and without a cluster. add-cluster runs against a stub
# of the argocd CLI, and with the real one against a server that it must not
# trust.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=argocd
FIXTURES=tests/argocd
SERVER="argocd-smoke-$$"

tmp=$(mktemp -d)
trap 'docker rm -f "${SERVER}" >/dev/null 2>&1 || true; rm -rf "${tmp}"' EXIT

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

add_cluster=(add-cluster --kube-config "file://${tmp}/kubeconfig" --username admin
  --password env://ARGOCD_SMOKE_PASSWORD --cluster-name demo)
export ARGOCD_SMOKE_PASSWORD=smoke

# shellcheck disable=SC2016 # $HOME has to reach argocd unexpanded
test_add_cluster() {
  local stub="http://${address}/argocd" first second

  expect_pass "add-cluster registers the renamed context" "argocd cluster add demo --yes" \
    "${add_cluster[@]}" --argocd-server argocd.invalid --argocd-download-url "${stub}"
  expect_pass "add-cluster passes labels unchanged" 'argocd cluster set demo --label a=$HOME --label b=x y' \
    "${add_cluster[@]}" --argocd-server argocd.invalid --argocd-download-url "${stub}" \
    --labels 'a=$HOME' --labels 'b=x y'
  expect_pass "add-cluster passes the flags for TLS and updates" "--grpc-web --insecure" \
    "${add_cluster[@]}" --argocd-server argocd.invalid --argocd-download-url "${stub}" --plaintext=false --upsert

  first=$(dagger call --silent -m "./${MODULE}" "${add_cluster[@]}" --argocd-server argocd.invalid \
    --argocd-download-url "${stub}" 2>/dev/null | grep '^run ' || true)
  second=$(dagger call --silent -m "./${MODULE}" "${add_cluster[@]}" --argocd-server argocd.invalid \
    --argocd-download-url "${stub}" 2>/dev/null | grep '^run ' || true)
  if [ -n "${first}" ] && [ -n "${second}" ] && [ "${first}" != "${second}" ]; then
    echo "OK: add-cluster runs again on every call"
  else
    echo "FAIL: add-cluster was served from the cache (${first:-nothing})"
    touch "${tmp}/failed"
  fi
}

test_errors() {
  expect_fail "add-cluster does not log in to a server with an invalid certificate" "server certificate had error" \
    "${add_cluster[@]}" --argocd-server "${address}" --plaintext=false --insecure=false
  if [[ "$(docker logs "${SERVER}" 2>&1)" == *"POST /session"* ]]; then
    echo "FAIL: the server with the invalid certificate got the password"
    touch "${tmp}/failed"
  else
    echo "OK: the server with the invalid certificate did not get the password"
  fi
  expect_fail "add-cluster refuses a label without a value" 'invalid label "env"' \
    "${add_cluster[@]}" --argocd-server argocd.invalid --labels env
  expect_fail "base-container: a missing CLI is an error" "404" \
    base-container --argocd-download-url "http://${address}/missing" with-exec --args true stdout
}

test_catalog() {
  expect_pass "verify-catalog accepts a valid catalog" "all 2 charts are valid" \
    verify-catalog --src "${FIXTURES}/verify-catalog-happy"
  expect_fail "verify-catalog finds charts with the same name" "collision: chart-a, chart-b" \
    verify-catalog --src "${FIXTURES}/verify-catalog-dup"
  expect_pass "verify-catalog accepts names per cluster" "Applications: cluster-a" \
    verify-catalog --src "${tmp}/catalog/good"
  expect_fail "verify-catalog finds a shared name next to one per cluster" "overwrite each other: shared" \
    verify-catalog --src "${tmp}/catalog"
  expect_fail "verify-catalog names all charts that failed" "2 of 3 charts failed" \
    verify-catalog --src "${tmp}/catalog"
  expect_fail "verify-catalog contains the output of the tool" "missing property 'spec'" \
    verify-catalog --src "${tmp}/invalid"
}

if ! (cd "${MODULE}" && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test ./...); then
  echo "FAIL: unit tests"
  touch "${tmp}/failed"
fi

cat >"${tmp}/kubeconfig" <<'EOF'
apiVersion: v1
kind: Config
current-context: default
contexts: [{name: default, context: {cluster: c, user: u}}]
clusters: [{name: c, cluster: {server: "https://cluster.invalid"}}]
users: [{name: u, user: {}}]
EOF

application() {
  printf -- '---\napiVersion: argoproj.io/v1alpha1\nkind: Application\nmetadata: {name: %s}\n' "$1"
  printf 'spec:\n  project: default\n  destination: {server: "{{ .Values.destination.server }}"}\n'
  printf '  source: {repoURL: https://example.invalid, targetRevision: main, path: .}\n'
}
for chart in good shared broken; do
  mkdir -p "${tmp}/catalog/${chart}/templates"
  printf 'apiVersion: v2\nname: %s\nversion: 0.1.0\n' "${chart}" >"${tmp}/catalog/${chart}/Chart.yaml"
  echo 'destination: {server: https://default.invalid}' >"${tmp}/catalog/${chart}/values.yaml"
  application '{{ (urlParse .Values.destination.server).host | splitList "." | first }}' \
    >"${tmp}/catalog/${chart}/templates/app.yaml"
done
application shared >>"${tmp}/catalog/shared/templates/app.yaml"
echo '{{ fail "broken on purpose" }}' >"${tmp}/catalog/broken/templates/fail.yaml"

mkdir -p "${tmp}/invalid/chart/templates"
cp "${tmp}/catalog/good/"*.yaml "${tmp}/invalid/chart/"
grep -v '^ \|^spec' "${tmp}/catalog/good/templates/app.yaml" >"${tmp}/invalid/chart/templates/app.yaml"

mkdir "${tmp}/www"
cat >"${tmp}/www/argocd" <<'EOF'
#!/bin/sh
echo "argocd $*"
echo "run $(cat /proc/sys/kernel/random/uuid)"
EOF
openssl req -x509 -newkey rsa:2048 -nodes -keyout "${tmp}/www/key.pem" -out "${tmp}/www/cert.pem" \
  -days 1 -subj /CN=untrusted.invalid 2>/dev/null
cat >"${tmp}/www/server.conf" <<'EOF'
server {
  listen 80;
  listen 443 ssl;
  http2 on;
  ssl_certificate /www/cert.pem;
  ssl_certificate_key /www/key.pem;
  location / { root /www; }
}
EOF
chmod -R a+rX "${tmp}/www"
docker run -d --name "${SERVER}" -v "${tmp}/www:/www:ro" \
  -v "${tmp}/www/server.conf:/etc/nginx/conf.d/default.conf:ro" nginx:1.29-alpine >/dev/null
address=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "${SERVER}")

test_add_cluster &
test_errors &
test_catalog &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

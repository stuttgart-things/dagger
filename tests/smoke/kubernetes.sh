#!/usr/bin/env bash
# Smoke test for the kubernetes module.
#
# WHY THIS EXISTS. The module once reported success for almost everything: an
# apply that came from the cache, a failed kubectl call, a resource on a cluster
# that was down. So the checks look into the cluster instead of trusting the
# output of the module.
#
# Runs without secrets: it starts a throwaway k3s container on the Docker
# bridge, which the Dagger engine reaches. To use a cluster of your own, set
# SMOKE_KUBECONFIG to its kubeconfig. The test only writes to the namespace
# dagger-smoke and deletes it at the end.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=kubernetes
NS=dagger-smoke

tmp=$(mktemp -d)
cluster=
created=
k() { docker run --rm --network host -v "${tmp}/kubeconfig:/kc:ro" -e KUBECONFIG=/kc alpine/k8s:1.36.8 kubectl "$@"; }
cleanup() {
  if [ -n "${cluster}" ]; then
    docker rm -f -v "${cluster}" >/dev/null
  elif [ -n "${created}" ]; then
    k delete namespace "${NS}" --wait=false >/dev/null
  fi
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

# check <description> <got> <want>
check() {
  if [ "$2" = "$3" ]; then echo "OK: $1"; else failed "$1" "got: '$2', want: '$3'"; fi
}

if [ -n "${SMOKE_KUBECONFIG:-}" ]; then
  cp "${SMOKE_KUBECONFIG}" "${tmp}/kubeconfig"
else
  bridge=$(docker network inspect bridge --format '{{(index .IPAM.Config 0).Gateway}}')
  cluster=$(docker run -d --privileged -p "${bridge}::6443" rancher/k3s:v1.36.2-k3s1 \
    server --disable traefik,metrics-server,servicelb --tls-san "${bridge}")
  address=$(docker port "${cluster}" 6443/tcp | head -1)
  for _ in $(seq 60); do
    docker exec "${cluster}" kubectl get serviceaccount default >/dev/null 2>&1 && break
    sleep 1
  done
  docker exec "${cluster}" cat /etc/rancher/k3s/k3s.yaml | sed "s#127.0.0.1:6443#${address}#" >"${tmp}/kubeconfig"
fi
# k reads it as root in a container, the module through the Dagger CLI.
chmod 600 "${tmp}/kubeconfig"
sed -E 's#(server: https://[^:]+):[0-9]+#\1:1#' "${tmp}/kubeconfig" >"${tmp}/down"

k create namespace "${NS}" >/dev/null
created=1
k -n "${NS}" create secret generic present --from-literal=key=smoke-value >/dev/null
printf 'apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: applied\n' >"${tmp}/cm.yaml"
echo smoke-kubeconfig >"${tmp}/other"

CLUSTER=(--kube-config "file://${tmp}/kubeconfig" --namespace "${NS}")
DOWN=(--kube-config "file://${tmp}/down" --namespace "${NS}")
stdout() { dagger call -m "./${MODULE}" "$@" 2>/dev/null || true; }

# Delete the resource, then apply the same file again: it only exists afterwards
# if the second call really reached the cluster.
check_apply() {
  local apply=(kubectl "${CLUSTER[@]}" --source-file "${tmp}/cm.yaml")
  expect_pass "kubectl applies a file" "configmap/applied created" "${apply[@]}"
  k -n "${NS}" delete configmap applied >/dev/null
  stdout "${apply[@]}" >/dev/null
  check "a repeated apply really applies" "$(k -n "${NS}" get configmap applied -o name 2>&1)" configmap/applied
  expect_pass "kubectl deletes a file" "deleted" kubectl "${CLUSTER[@]}" --source-file "${tmp}/cm.yaml" --operation delete
}

check_secret() {
  stdout create-kubeconfig-secret --namespace "${NS}" --secret-name kc \
    --to-be-created-kubeconfig-secret "file://${tmp}/other" --kube-config-cluster "file://${tmp}/kubeconfig" >/dev/null
  check "create-kubeconfig-secret stores the kubeconfig" \
    "$(k -n "${NS}" get secret kc -o jsonpath='{.data.config}' | base64 -d)" smoke-kubeconfig
}

# First alone: it fills the cache with the image for the others.
expect_pass "command lists the resources of a namespace" "present" command "${CLUSTER[@]}" --resource-kind secrets

check_apply &
check_secret &
check "command: additional-command filters the output" "$(stdout command "${CLUSTER[@]}" \
  --resource-kind "secret present -o jsonpath='{.data.key}'" --additional-command "base64 -d")" smoke-value &
check "command: a filter without a match is not an error" \
  "$(dagger call -m "./${MODULE}" command "${CLUSTER[@]}" --additional-command "grep nothing" 2>/dev/null; echo "rc=$?")" "rc=0" &
check "command: a filter may stop reading early" "$(stdout command "${CLUSTER[@]}" \
  --resource-kind "secret present -o name" --additional-command "head -c 6")" secret &
expect_fail "command: a failing filter is an error" "additional-command failed" \
  command "${CLUSTER[@]}" --additional-command "no-such-tool" &
expect_fail "command: a missing resource is an error" "NotFound" \
  command "${CLUSTER[@]}" --resource-kind "secret missing" &
expect_fail "command: a missing resource is an error with a filter as well" "NotFound" \
  command "${CLUSTER[@]}" --resource-kind "secret missing" --additional-command cat &
expect_pass "command: ignore-errors returns the message" "NotFound" \
  command "${CLUSTER[@]}" --resource-kind "secret missing" --ignore-errors &
wait

STATUS=(check-resource-status --kind secret)
check "check-resource-status: true" "$(stdout "${STATUS[@]}" "${CLUSTER[@]}" --name present)" true &
check "check-resource-status: false" "$(stdout "${STATUS[@]}" "${CLUSTER[@]}" --name missing)" false &
expect_fail "check-resource-status: an unreachable cluster is an error" "kubectl get failed" \
  "${STATUS[@]}" "${DOWN[@]}" --name present &
expect_fail "a missing kubeconfig is an error" "kubeconfig for the cluster is required" command &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

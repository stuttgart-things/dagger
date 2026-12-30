#!/usr/bin/env bash
# Smoke test for the clusterbook module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while
# reserve-ip hides a failed DNS record, or a retry leaks an address. Only a real
# server shows it.
#
# Runs without secrets: it starts two throwaway clusterbook servers on the
# Docker bridge, which the Dagger engine reaches. The PowerDNS of one accepts
# everything, the PowerDNS of the other cannot be reached.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=clusterbook
IMAGE=ghcr.io/stuttgart-things/clusterbook:v1.29.0

tmp=$(mktemp -d)
containers=()
# Addresses of the servers, set by start_server
good=
broken=
cleanup() {
  [ "${#containers[@]}" -eq 0 ] || docker rm -f "${containers[@]}" >/dev/null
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

# start_server <name> <PowerDNS URL>: sets the variable <name> to its address
start_server() {
  local id
  mkdir "${tmp}/$1"
  cat >"${tmp}/$1/config.yaml" <<'EOF'
10.0.1:
  "4": {status: "", cluster: ""}
  "5": {status: "", cluster: ""}
10.0.2:
  "8": {status: ASSIGNED, cluster: two}
  "7": {status: ASSIGNED, cluster: two}
  "9": {status: ASSIGNED, cluster: other}
EOF
  chmod -R a+rwX "${tmp}/$1"
  id=$(docker run -d --user "$(id -u)" -p "${bridge}::8080" -v "${tmp}/$1:/data" \
    -e LOAD_CONFIG_FROM=disk -e CONFIG_LOCATION=/data -e CONFIG_NAME=config.yaml \
    -e PDNS_ENABLED=true -e PDNS_URL="$2" -e PDNS_TOKEN=unused -e PDNS_ZONE=example.com. "${IMAGE}")
  containers+=("${id}")
  printf -v "$1" %s "$(docker port "${id}" 8080/tcp | head -1)"
  for _ in $(seq 30); do
    curl -s -o /dev/null "http://${!1}/health" && return
    sleep 1
  done
  docker logs "${id}"
  exit 1
}

test_reserve() {
  local reserve=(reserve-ip --server "${good}" --network-key 10.0.1 --cluster new)

  # The answer of the first call names a random address, so only its flag is checked.
  expect_pass "reserve-ip reserves an address" '"reused":false,"status":"ASSIGNED"' "${reserve[@]}"
  expect_pass "reserve-ip adds DNS to a held address" '"reused":true,"status":"ASSIGNED:DNS"' "${reserve[@]}" --create-dns
  expect_pass "reserve-ip saves DNS and holds one address" \
    '"cluster":"new","ip_count":1' list-clusters --server "${good}"
  expect_pass "get-cluster returns the DNS name" "new.example.com" get-cluster --server "${good}" --cluster-name new
  expect_pass "reserve-ip renews the lease of a held address" '"reused":true' "${reserve[@]}" --lease-duration-seconds 3600
  expect_pass "the lease is saved" '"lease_expires_at":' get-network-ips --server "${good}" --network-key 10.0.1
}

test_specific() {
  local reserve=(reserve-ip --server "${good}" --network-key 10.0.2)
  expect_pass "reserve-ip returns the lowest of several addresses" '"ip":"10.0.2.7","reused":true' \
    "${reserve[@]}" --cluster two
  expect_pass "reserve-ip --ip returns the given address" '"ip":"10.0.2.8","reused":true' \
    "${reserve[@]}" --cluster two --ip 10.0.2.8
  expect_fail "reserve-ip --ip does not take an address from another cluster" "is not free" \
    "${reserve[@]}" --cluster two --ip 10.0.2.9
  expect_pass "assign-ip overwrites and names the previous cluster" '"previous_cluster":"other"' \
    assign-ip --server "${good}" --network-key 10.0.2 --ip 10.0.2.9 --cluster third --status PENDING
}

test_networks() {
  expect_pass "get-zone returns the zone" "example.com" get-zone --server "${good}"
  expect_pass "create-network-from-cidr creates a network" "10.0.3" \
    create-network-from-cidr --server "http://${good}/" --cidr 10.0.3.0/29 --reserved 1
  expect_pass "add-ips adds an address" "ok" add-ips --server "${good}" --network-key 10.0.3 --ips 99
  expect_pass "the added address is in the network" "10.0.3.99" get-network-ips --server "${good}" --network-key 10.0.3
  expect_pass "delete-ip deletes an address" "ok" delete-ip --server "${good}" --network-key 10.0.3 --ip 99
  expect_pass "delete-network deletes the network" "ok" delete-network --server "${good}" --network-key 10.0.3
  expect_fail "a deleted network is an error" "network not found" \
    get-network-ips --server "${good}" --network-key 10.0.3
}

test_dns_failure() {
  local reserve=(reserve-ip --server "${broken}" --network-key 10.0.1 --cluster new --create-dns)
  expect_fail "reserve-ip: a failed DNS record is an error" "its DNS record failed" "${reserve[@]}"
  expect_fail "reserve-ip: a retry tries the DNS record again" "its DNS record failed" "${reserve[@]}"
  expect_pass "reserve-ip: a retry does not take another address" '"cluster":"new","ip_count":1' \
    list-clusters --server "${broken}"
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

bridge=$(docker network inspect bridge --format '{{(index .IPAM.Config 0).Gateway}}')
echo 'server { listen 80; location / { return 204; } }' >"${tmp}/pdns.conf"
chmod 755 "${tmp}"
pdns=$(docker run -d -v "${tmp}/pdns.conf:/etc/nginx/conf.d/default.conf:ro" nginx:1.31.11-alpine)
containers+=("${pdns}")
pdns_ip=$(docker inspect "${pdns}" --format '{{.NetworkSettings.Networks.bridge.IPAddress}}')
start_server good "http://${pdns_ip}"
start_server broken http://127.0.0.1:1

test_unit &
test_reserve &
test_specific &
test_networks &
test_dns_failure &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

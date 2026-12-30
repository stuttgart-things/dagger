#!/usr/bin/env bash
# Smoke test for the packer module.
#
# WHY THIS EXISTS. Listing functions, generating and linting all pass while a
# failed build is reported as success, a repeated build only returns the log of
# the first one from the cache, or a VM is not deleted because the login failed.
#
# Runs without secrets and without a real hypervisor: builds use the source
# "null", vCenter is the simulator vcsim, and Proxmox a small fake.
#
# Kept as a script rather than inline Taskfile cmds so CI can run it without
# Task, whose remote `includes:` needs an interactive trust prompt.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=packer
FIXTURES=tests/packer
VCSIM="packer-smoke-vcsim-$$"
PROXMOX="packer-smoke-proxmox-$$"
SSH="packer-smoke-ssh-$$"

tmp=$(mktemp -d)
trap 'docker rm -f "${VCSIM}" "${PROXMOX}" "${SSH}" >/dev/null 2>&1 || true; rm -rf "${tmp}"' EXIT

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

# address <container>
address() {
  docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$1"
}

# govc <args...>: asks the simulator without the module
govc() {
  docker run --rm --network "container:${VCSIM}" -e GOVC_URL=https://user:pass@127.0.0.1:8989/sdk -e GOVC_INSECURE=true \
    "vmware/govc:v0.56.2" /govc "$@"
}

# expect_vms <description> <paths...>: compares all VMs in the simulator
expect_vms() {
  local desc=$1 got
  shift
  got=$(govc find / -type m | sort | xargs)
  if [ "${got}" = "$*" ]; then echo "OK: ${desc}"; else failed "${desc}" "want $*, got ${got}"; fi
}

test_bake() {
  local vars=(--local-dir "${tmp}/vars" --build-path template.pkr.hcl)
  local first second
  expect_pass "bake: vars override vars-file and sops-file" "name=flag" \
    bake "${vars[@]}" --vars-file vars.yaml --sops-file secrets.enc.yaml --sops-age-key "file://${tmp}/age.key" \
    --vars "name=flag" &
  expect_pass "bake reads vars-file" "owner=stuttgart-things" bake "${vars[@]}" --vars-file vars.yaml &
  expect_pass "bake decrypts sops-file" "api_token_len=47" \
    bake "${vars[@]}" --sops-file secrets.enc.yaml --sops-age-key "file://${tmp}/age.key" &
  expect_fail "bake: a sops-file without key is an error" "Failed to get the data key" \
    bake "${vars[@]}" --sops-file secrets.enc.yaml &
  expect_fail "bake: a failed build is an error" "Script exited with non-zero exit status: 3" \
    bake --local-dir "${FIXTURES}" --build-path fail/fail.pkr.hcl &
  expect_pass "bake --packer-version selects the version" "Packer version: 1.12.0" \
    bake --packer-version 1.12.0 --local-dir "${FIXTURES}" --build-path hello/hello.pkr.hcl &
  first=$(dagger call --silent -m "./${MODULE}" bake --local-dir "${FIXTURES}" --build-path hello/hello.pkr.hcl)
  second=$(dagger call --silent -m "./${MODULE}" bake --local-dir "${FIXTURES}" --build-path hello/hello.pkr.hcl)
  if [[ "${first}" == *"yes overridden"* && "${first}" != "${second}" ]]; then
    echo "OK: bake: a repeated call builds again"
  else
    failed "bake: a repeated call builds again" "${second}"
  fi
  wait
}

test_ansible() {
  expect_pass "bake runs Ansible with a password on another host" "changed=1" \
    bake --local-dir "${FIXTURES}" --build-path ansible/ansible.pkr.hcl \
    --vars "host=$(address "${SSH}"),password=${PACKER_SMOKE_TOKEN}"
}

test_vcenter() {
  local login=(--vcenter env://PACKER_SMOKE_VCENTER --username env://PACKER_SMOKE_USER --password env://PACKER_SMOKE_USER)
  local rename=(vcenteroperation "${login[@]}" --operation rename --source /DC0/vm/one --target two)

  expect_pass "vcenteroperation renames" "" "${rename[@]}"
  expect_vms "vcenteroperation rename: the VM has the new name" /DC0/vm/template /DC0/vm/two
  govc vm.change -vm /DC0/vm/two -name one
  expect_pass "vcenteroperation: a repeated call succeeds" "" "${rename[@]}"
  expect_vms "vcenteroperation: a repeated call renames again" /DC0/vm/template /DC0/vm/two

  expect_pass "vcenteroperation moves" "" \
    vcenteroperation "${login[@]}" --operation move --source /DC0/vm/two --target /DC0/vm/golden
  expect_vms "vcenteroperation move: the VM is in the folder" /DC0/vm/golden/two /DC0/vm/template
  expect_fail "vcenteroperation: a missing source is an error" "not found" \
    vcenteroperation "${login[@]}" --operation move --source /DC0/vm/missing --target /DC0/vm/golden

  expect_pass "vcenteroperation deletes a template" "" \
    vcenteroperation "${login[@]}" --operation delete --source /DC0/vm/template --target template
  expect_vms "vcenteroperation delete: the template is gone" /DC0/vm/golden/two
  expect_pass "vcenteroperation: deleting a missing VM is not an error" "" \
    vcenteroperation "${login[@]}" --operation delete --source /DC0/vm/template
  expect_fail "vcenteroperation: delete needs the connection" "connection refused" \
    vcenteroperation --vcenter env://PACKER_SMOKE_UNREACHABLE --username env://PACKER_SMOKE_USER \
    --password env://PACKER_SMOKE_USER --operation delete --source /DC0/vm/golden/two

  expect_pass "check-datastores lists the free space" "Free:" check-datastores "${login[@]}" --datacenter DC0 contents
  expect_pass "check-networks lists the types" "DistributedVirtualPortgroup  /DC0/network/DC0_DVPG0" \
    check-networks "${login[@]}" contents
  expect_pass "check-networks --datacenter" "./network/VM Network" \
    check-networks "${login[@]}" --datacenter DC0 contents
  expect_fail "check-networks: an unknown datacenter is an error" "datacenter 'NODC' not found" \
    check-networks "${login[@]}" --datacenter NODC contents
}

test_proxmox() {
  local login=(--proxmox-url env://PACKER_SMOKE_PROXMOX --token-id env://PACKER_SMOKE_TOKEN_ID
    --token-secret env://PACKER_SMOKE_TOKEN --proxmox-fingerprint "${fingerprint}")
  local rename=(proxmoxoperation "${login[@]}" --operation rename --node pve1 --vmid 100 --target new)
  local find=(get-proxmox-template-id-by-name "${login[@]}")

  expect_pass "get-proxmox-template-id-by-name finds the VM" "100" "${find[@]}" --name old
  expect_pass "proxmoxoperation renames" "UPID:pve1" "${rename[@]}"
  expect_fail "get-proxmox-template-id-by-name does not come from the cache" "old" "${find[@]}" --name old
  expect_pass "proxmoxoperation renames back" "UPID:pve1" \
    proxmoxoperation "${login[@]}" --operation rename --node pve1 --vmid 100 --target old
  expect_pass "proxmoxoperation: a repeated call succeeds" "UPID:pve1" "${rename[@]}"
  expect_pass "proxmoxoperation: a repeated call renames again" "100" "${find[@]}" --name new
  expect_fail "proxmox: another certificate is an error" "certificate" \
    list-proxmox-resources --proxmox-fingerprint "${fingerprint/${fingerprint:0:2}/00}" \
    --proxmox-url env://PACKER_SMOKE_PROXMOX --token-id env://PACKER_SMOKE_TOKEN_ID \
    --token-secret env://PACKER_SMOKE_TOKEN
}

if ! (cd "${MODULE}" && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test ./...); then
  failed "unit tests"
fi

# The keys and passwords are only for this run.
PACKER_SMOKE_TOKEN=$(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')
PACKER_SMOKE_TOKEN_ID='smoke@pve!test'
PACKER_SMOKE_USER=user
export PACKER_SMOKE_TOKEN PACKER_SMOKE_TOKEN_ID PACKER_SMOKE_USER
cp -R "${FIXTURES}/vars" "${tmp}/vars"
mkdir "${tmp}/tls"
docker run --rm -v "${tmp}:/w" -w /w -e "OWNER=$(id -u):$(id -g)" alpine:3.25 sh -ec '
  apk add -q age openssl sops
  age-keygen -o age.key 2>/dev/null
  sops encrypt --age "$(age-keygen -y age.key)" vars/secrets.plain.yaml >vars/secrets.enc.yaml
  openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 2 -subj /CN=proxmox \
    -keyout tls/key.pem -out tls/cert.pem 2>/dev/null
  openssl x509 -in tls/cert.pem -noout -fingerprint -sha256 | cut -d= -f2 >tls/fingerprint
  chown -R "$OWNER" .'
fingerprint=$(<"${tmp}/tls/fingerprint")

docker run -d --name "${SSH}" alpine:3.25 sh -ec "
  apk add -q openssh python3
  echo root:${PACKER_SMOKE_TOKEN} | chpasswd
  ssh-keygen -A
  exec /usr/sbin/sshd -D -e -o PermitRootLogin=yes" >/dev/null
docker run -d --name "${PROXMOX}" -v "${tmp}/tls:/tls:ro" -v "$PWD/${FIXTURES}/proxmox.py:/proxmox.py:ro" \
  python:3.14-alpine python /proxmox.py "${PACKER_SMOKE_TOKEN}" >/dev/null
docker run -d --name "${VCSIM}" vmware/vcsim:v0.56.2 -l 0.0.0.0:8989 -cluster 0 -autostart=false >/dev/null
PACKER_SMOKE_PROXMOX="https://$(address "${PROXMOX}"):8006"
PACKER_SMOKE_VCENTER="https://$(address "${VCSIM}"):8989/sdk"
PACKER_SMOKE_UNREACHABLE="https://$(address "${VCSIM}"):1/sdk"
export PACKER_SMOKE_PROXMOX PACKER_SMOKE_VCENTER PACKER_SMOKE_UNREACHABLE

# Two VMs that are switched off, one of them as a template, and a folder.
govc vm.change -vm /DC0/vm/DC0_H0_VM0 -name one
govc vm.change -vm /DC0/vm/DC0_H0_VM1 -name template
govc vm.markastemplate /DC0/vm/template
govc folder.create /DC0/vm/golden

test_bake &
test_ansible &
test_vcenter &
test_proxmox &
wait

trap - ERR
[ ! -e "${tmp}/failed" ]

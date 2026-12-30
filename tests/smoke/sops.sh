#!/usr/bin/env bash
# Smoke test for the sops module (#404). Runs against the real container with
# throwaway age keys generated here -- never real keys.
#
# Key handling: the private keys only live in a 0700 temp dir that is removed
# on exit, and reach dagger as file: secrets. Nothing secret is echoed; checks
# compare values inside the shell.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

MODULE=./sops
FIXTURE=tests/sops/secret.yaml

TMP=$(mktemp -d)
chmod 700 "${TMP}"
trap 'rm -rf "${TMP}"' EXIT

call() { dagger call -m "${MODULE}" "$@"; }

# Ends the group of checks it is called in. The groups run in the background, so
# the failure is kept in a file.
fail() {
  echo "FAIL: $*"
  touch "${TMP}/failed"
  exit 1
}

# Assert that a top-level or nested YAML line is plaintext / encrypted.
expect_plain() { grep -qE "^$2$" "$1" || fail "$3: expected plaintext line '$2'"; }
expect_enc() { grep -qE "^$2 ENC\[AES256_GCM" "$1" || fail "$3: expected '$2' to be encrypted"; }

if (cd "${MODULE}" && DAGGER_SESSION_PORT=1 DAGGER_SESSION_TOKEN=unused go test -count=1 .); then
  echo "OK: unit tests"
else
  fail "unit tests"
fi

# --- throwaway keys ------------------------------------------------------
call generate-age-key export --path "${TMP}/key1.txt" >/dev/null &
call generate-age-key export --path "${TMP}/key2.txt" >/dev/null &
call generate-age-key --post-quantum export --path "${TMP}/pq.txt" >/dev/null &
wait
chmod 600 "${TMP}"/key*.txt "${TMP}/pq.txt"
# generate-age-key used to be served from Dagger's cache: same key every call.
cmp -s "${TMP}/key1.txt" "${TMP}/key2.txt" && fail "generate-age-key returned the same key twice"
echo "OK: generate-age-key returns a fresh key per call"

PUB1=$(call age-public-key --age-key "file://${TMP}/key1.txt")
PUB2=$(call age-public-key --age-key "file://${TMP}/key2.txt")
PUBPQ=$(call age-public-key --age-key "file://${TMP}/pq.txt")
[[ "${PUB1}" == age1* && "${PUB2}" == age1* && "${PUB1}${PUB2}" != *age1pq1* ]] || fail "age-public-key did not return age1... keys"
[[ "${PUBPQ}" == age1pq1* ]] || fail "generate-age-key --post-quantum did not return a post-quantum key"
# The derived key must match the one age-keygen wrote into the key file.
grep -q "# public key: ${PUB1}$" "${TMP}/key1.txt" || fail "age-public-key does not match the key file"
echo "OK: age-public-key"

# Public keys are not secret; dagger takes them as secrets only because
# --age-key is a Secret.
export PUB1 PUB2 PUBPQ

# --- generate-sops-config ------------------------------------------------
call generate-sops-config --age-public-key "${PUB1}" \
  --encrypted-regex '^(data|stringData)$' \
  export --path "${TMP}/flux.sops.yaml" >/dev/null
grep -q "encrypted_regex: '^(data|stringData)\$'" "${TMP}/flux.sops.yaml" || fail "generate-sops-config: no encrypted_regex"
grep -q "path_regex: '.\*\\\\.yaml'" "${TMP}/flux.sops.yaml" || fail "generate-sops-config: no path_regex per extension"
echo "OK: generate-sops-config --encrypted-regex"
call generate-sops-config --age-public-key "${PUB1},${PUB2}" \
  --encrypted-regex '^(data|stringData)$' \
  export --path "${TMP}/two.sops.yaml" >/dev/null

# --- repro from #404: only data/stringData encrypted ---------------------
check_flux_secret() {
  local f=$1 what=$2
  expect_plain "${f}" "apiVersion: v1" "${what}"
  expect_plain "${f}" "kind: Secret" "${what}"
  expect_plain "${f}" "    name: dummy" "${what}"
  expect_plain "${f}" "type: Opaque" "${what}"
  expect_enc "${f}" "    foo:" "${what}"
  echo "OK: ${what} keeps apiVersion/kind/metadata readable, stringData encrypted"
}

test_values() {
  call encrypt --age-key env://PUB1 --plaintext-file "${FIXTURE}" \
    --encrypted-regex '^(data|stringData)$' \
    export --path "${TMP}/via-regex.enc.yaml" >/dev/null
  check_flux_secret "${TMP}/via-regex.enc.yaml" "encrypt --encrypted-regex"

  # --- decrypt --extract ---------------------------------------------------
  got=$(call decrypt --age-key "file://${TMP}/key1.txt" \
    --encrypted-file "${TMP}/via-regex.enc.yaml" \
    --extract '["stringData"]["foo"]' contents)
  [ "${got}" = "bar" ] || fail "decrypt --extract: unexpected value"
  echo "OK: decrypt --extract"

  # --- round trip: encrypt -> set -> decrypt -------------------------------
  NEW_VALUE="rotated-$(date +%s)"
  export NEW_VALUE
  call set --encrypted-file "${TMP}/via-regex.enc.yaml" \
    --path '["stringData"]["foo"]' --value env://NEW_VALUE \
    --age-key "file://${TMP}/key1.txt" \
    export --path "${TMP}/set.enc.yaml" >/dev/null
  expect_plain "${TMP}/set.enc.yaml" "kind: Secret" "set"
  expect_enc "${TMP}/set.enc.yaml" "    foo:" "set"
  grep -q "${NEW_VALUE}" "${TMP}/set.enc.yaml" && fail "set: the new value is in the file in plaintext"

  call decrypt --age-key "file://${TMP}/key1.txt" --encrypted-file "${TMP}/set.enc.yaml" \
    export --path "${TMP}/set.dec.yaml" >/dev/null
  grep -q "^    foo: ${NEW_VALUE}$" "${TMP}/set.dec.yaml" || fail "set: decrypted value is not the new one"
  grep -q "^    other: unchanged$" "${TMP}/set.dec.yaml" || fail "set: other values changed"
  echo "OK: encrypt -> set -> decrypt"
}

test_update_keys() {
  call encrypt --age-key env://PUB1 --plaintext-file "${FIXTURE}" \
    --sops-config "${TMP}/flux.sops.yaml" \
    export --path "${TMP}/via-config.enc.yaml" >/dev/null
  check_flux_secret "${TMP}/via-config.enc.yaml" "encrypt --sops-config"

  # --- update-keys: add a second recipient ---------------------------------
  if call decrypt --age-key "file://${TMP}/key2.txt" --encrypted-file "${TMP}/via-config.enc.yaml" \
    contents >/dev/null 2>&1; then
    fail "update-keys: key2 can decrypt before it was added"
  fi

  call update-keys --encrypted-file "${TMP}/via-config.enc.yaml" \
    --sops-config "${TMP}/two.sops.yaml" --age-key "file://${TMP}/key1.txt" \
    export --path "${TMP}/two.enc.yaml" >/dev/null
  [ "$(grep -c 'recipient: age1' "${TMP}/two.enc.yaml")" -eq 2 ] || fail "update-keys: expected two recipients"

  got=$(call decrypt --age-key "file://${TMP}/key2.txt" --encrypted-file "${TMP}/two.enc.yaml" \
    --extract '["stringData"]["foo"]' contents)
  [ "${got}" = "bar" ] || fail "update-keys: key2 cannot decrypt after update"
  echo "OK: update-keys adds a second recipient"
}

test_config_recipients() {
  # --- encrypt with recipients from the config only ------------------------
  # --age-key used to be required and, set as SOPS_AGE_RECIPIENTS, replaced the
  # config's recipients: a .sops.yaml naming two keys still produced a file only
  # one of them could open.
  call encrypt --plaintext-file "${FIXTURE}" --sops-config "${TMP}/two.sops.yaml" \
    export --path "${TMP}/config-only.enc.yaml" >/dev/null
  [ "$(grep -c 'recipient: age1' "${TMP}/config-only.enc.yaml")" -eq 2 ] \
    || fail "encrypt --sops-config: expected both recipients from the config"
  for k in key1 key2; do
    got=$(call decrypt --age-key "file://${TMP}/${k}.txt" --encrypted-file "${TMP}/config-only.enc.yaml" \
      --extract '["stringData"]["foo"]' contents)
    [ "${got}" = "bar" ] || fail "encrypt --sops-config: ${k} cannot decrypt"
  done
  if call encrypt --plaintext-file "${FIXTURE}" contents >/dev/null 2>&1; then
    fail "encrypt without --age-key and --sops-config should be refused"
  fi
  echo "OK: encrypt takes the recipients from --sops-config"
}

# A rule for one directory only applies to a file there.
test_file_path() {
  cat >"${TMP}/paths.sops.yaml" <<EOF
creation_rules:
  - path_regex: ^clusters/dev/.*\.enc\.yaml$
    encrypted_regex: ^stringData$
    age: ${PUB2}
EOF
  call encrypt --plaintext-file "${FIXTURE}" --sops-config "${TMP}/paths.sops.yaml" \
    --file-path clusters/dev/a.enc.yaml export --path "${TMP}/path.enc.yaml" >/dev/null
  check_flux_secret "${TMP}/path.enc.yaml" "encrypt --file-path"
  grep -q "recipient: ${PUB2}$" "${TMP}/path.enc.yaml" || fail "encrypt --file-path: not the recipient of the rule"
  if call encrypt --plaintext-file "${FIXTURE}" --sops-config "${TMP}/paths.sops.yaml" \
    --file-path clusters/prod/a.enc.yaml contents >"${TMP}/path.log" 2>&1; then
    fail "encrypt --file-path: a path without a rule passes"
  fi
  grep -q "no matching creation rules" "${TMP}/path.log" || fail "encrypt --file-path: another error than expected"

  sed -i "s/age: .*/age: ${PUB2},${PUB1}/" "${TMP}/paths.sops.yaml"
  call update-keys --encrypted-file "${TMP}/path.enc.yaml" --sops-config "${TMP}/paths.sops.yaml" \
    --file-path clusters/dev/a.enc.yaml --age-key "file://${TMP}/key2.txt" \
    export --path "${TMP}/path2.enc.yaml" >/dev/null
  [ "$(grep -c 'recipient: age1' "${TMP}/path2.enc.yaml")" -eq 2 ] || fail "update-keys --file-path: expected two recipients"
  echo "OK: encrypt and update-keys use the rule for --file-path"
}

test_json() {
  call encrypt --age-key env://PUB1 --plaintext-file tests/sops/tfvars.json --file-extension json \
    export --path "${TMP}/tfvars.enc.json" >/dev/null
  grep -q '"region": "ENC\[' "${TMP}/tfvars.enc.json" || fail "json: not encrypted, or not JSON"
  call decrypt --age-key "file://${TMP}/key1.txt" --encrypted-file "${TMP}/tfvars.enc.json" \
    export --path "${TMP}/tfvars.dec.json" >/dev/null
  diff <(jq -S . tests/sops/tfvars.json) <(jq -S . "${TMP}/tfvars.dec.json") >/dev/null || fail "json: another content after decrypt"
  echo "OK: json"
}

test_post_quantum() {
  call encrypt --age-key env://PUBPQ --plaintext-file "${FIXTURE}" \
    export --path "${TMP}/pq.enc.yaml" >/dev/null
  local got
  got=$(call decrypt --age-key "file://${TMP}/pq.txt" --encrypted-file "${TMP}/pq.enc.yaml" \
    --extract '["stringData"]["foo"]' contents)
  [ "${got}" = "bar" ] || fail "post-quantum: cannot decrypt"
  echo "OK: encrypt and decrypt with a post-quantum key"
}

test_mixed_keys() {
  local both got key
  both="${PUB1},${PUBPQ}"
  export both
  call encrypt --age-key env://both --plaintext-file "${FIXTURE}" \
    export --path "${TMP}/mixed.enc.yaml" >/dev/null
  for key in key1 pq; do
    got=$(call decrypt --age-key "file://${TMP}/${key}.txt" --encrypted-file "${TMP}/mixed.enc.yaml" \
      --extract '["stringData"]["foo"]' contents)
    [ "${got}" = "bar" ] || fail "mixed keys: ${key} cannot decrypt"
  done
  echo "OK: a file for a classic and a post-quantum key"
}

# Everything Dagger prints or sends as a trace is in this output.
test_key_not_shown() {
  local out private
  out=$(dagger --progress plain -vvv call -m "${MODULE}" generate-age-key export --path "${TMP}/shown.txt" 2>&1)
  private=$(grep -o 'AGE-SECRET-KEY-1[0-9A-Z]*' "${TMP}/shown.txt") || fail "generate-age-key: no private key"
  if grep -q "${private}" <<<"${out}"; then
    fail "generate-age-key: the private key is in the output"
  fi
  echo "OK: generate-age-key does not show the private key"
}

pids=()
for group in values update_keys config_recipients file_path json post_quantum mixed_keys key_not_shown; do
  "test_${group}" &
  pids+=("$!")
done
# A group can also end without fail, when a call in it fails.
for pid in "${pids[@]}"; do
  wait "${pid}" || touch "${TMP}/failed"
done

if [ -e "${TMP}/failed" ]; then
  echo "FAILED: sops"
  exit 1
fi
echo "ALL OK: sops"

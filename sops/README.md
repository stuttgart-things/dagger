# sops

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Encrypts and decrypts files with [SOPS](https://github.com/getsops/sops) and
[age](https://age-encryption.org) keys.

| Function | |
|---|---|
| `generate-age-key` | create a key file, a new one in every call |
| `age-public-key` | get the public key of a private key |
| `generate-sops-config` | write a `.sops.yaml` |
| `encrypt` | encrypt a file, all of it or only some values |
| `decrypt` | decrypt a file or a single value |
| `set` | change one value in an encrypted file |
| `update-keys` | encrypt a file for the recipients that `.sops.yaml` now lists |

Private keys and values are secrets: pass them as `file://PATH` or `env://NAME`.
The decrypted file is a normal file, though, so its content stays in the cache of
the Dagger engine. Use an engine that only you or the job can reach.

## Create a key

```bash
dagger call -m sops generate-age-key export --path age-key.txt
export AGE_PUB=$(dagger call -m sops age-public-key --age-key file://age-key.txt)
```

`--post-quantum` creates a key that quantum computers cannot break, as
`age-keygen` does by default since age 1.4. It needs
sops 3.12, or kustomize-controller 1.9 in Flux. A file can have recipients of both kinds, but is then
only as safe as the classic one.

## Encrypt a Secret for Flux

Flux needs `apiVersion`, `kind` and `metadata` in plain text, so encrypt only the
values:

```bash
dagger call -m sops encrypt \
  --age-key env://AGE_PUB \
  --plaintext-file secret.yaml \
  --encrypted-regex '^(data|stringData)$' \
  export --path secret.enc.yaml
```

`--age-key` takes several public keys, separated by commas. For another format
than YAML, pass `--file-extension json` or `env`.

## Use a .sops.yaml

```bash
dagger call -m sops generate-sops-config \
  --age-public-key "$AGE_PUB" \
  --path-regex '.*\.enc\.yaml$' \
  --encrypted-regex '^(data|stringData)$' \
  export --path .sops.yaml

dagger call -m sops encrypt \
  --plaintext-file secret.yaml \
  --sops-config .sops.yaml \
  --file-path clusters/dev/secret.enc.yaml \
  export --path clusters/dev/secret.enc.yaml
```

- The module does not know where a file is. `--file-path` tells it, relative to
  the `.sops.yaml`, so that the right rule applies. Without it, `encrypt` looks
  for a rule for `encrypted.<file-extension>`, and `update-keys` for one for the
  name of the file.
- With `--age-key`, the recipients of the rule are ignored. Its
  `encrypted_regex` still applies.

## Decrypt

```bash
dagger call -m sops decrypt \
  --age-key file://age-key.txt \
  --encrypted-file secret.enc.yaml \
  --extract '["stringData"]["password"]' \
  contents
```

Without `--extract` it is the whole file.

## Change a value

```bash
dagger call -m sops set \
  --age-key file://age-key.txt \
  --encrypted-file secret.enc.yaml \
  --path '["stringData"]["password"]' \
  --value env://NEW_PASSWORD \
  export --path secret.enc.yaml
```

The value is a string. With `--json-value` it is JSON, e.g. a number or an
object.

## Add or remove a recipient

Change `.sops.yaml`, then:

```bash
dagger call -m sops update-keys \
  --age-key file://age-key.txt \
  --encrypted-file secret.enc.yaml \
  --sops-config .sops.yaml \
  export --path secret.enc.yaml
```

Someone who has been removed can still decrypt the old versions in Git, so
change the values, too.

## Test

```bash
./tests/smoke/sops.sh   # throwaway keys, no secrets needed
```

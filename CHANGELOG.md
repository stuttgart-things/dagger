# [1.1.0](https://github.com/stuttgart-things/dagger/compare/v1.0.1...v1.1.0) (2026-12-31)


### Features

* **git:** add a draft option for pull requests ([#506](https://github.com/stuttgart-things/dagger/issues/506)) ([fffc933](https://github.com/stuttgart-things/dagger/commit/fffc933793f063980eff0282e027651cc47c09b6))

## [1.0.1](https://github.com/stuttgart-things/dagger/compare/v1.0.0...v1.0.1) (2026-12-31)


### Bug Fixes

* **kcl:** log in with oras, so pushes to registries with TLS work again ([#507](https://github.com/stuttgart-things/dagger/issues/507)) ([ccf3156](https://github.com/stuttgart-things/dagger/commit/ccf31560c5f933512f78a9986e77a2272a00566e))

# [1.0.0](https://github.com/stuttgart-things/dagger/compare/v0.143.1...v1.0.0) (2026-12-30)


* feat!: migrate ansible, cosign, crossplane, sops, techdocs and terraform to Dagger 1.0 ([#449](https://github.com/stuttgart-things/dagger/issues/449)) ([7930e5b](https://github.com/stuttgart-things/dagger/commit/7930e5bd19f028dfc56d00aa22f62f43add9cb4a))
* feat!: migrate helm, linting, argocd, go, homerun, hugo and oci to Dagger 1.0 ([#450](https://github.com/stuttgart-things/dagger/issues/450)) ([016750d](https://github.com/stuttgart-things/dagger/commit/016750d78f394c7c9a783fca33879d57af2abccd))
* feat!: migrate the remaining 17 modules to Dagger 1.0 ([#452](https://github.com/stuttgart-things/dagger/issues/452)) ([3c73fc0](https://github.com/stuttgart-things/dagger/commit/3c73fc0f44b9fc5ce5baa3367300fbe2768722b0))
* feat!: prepare the repo for Dagger 1.0 ([#446](https://github.com/stuttgart-things/dagger/issues/446)) ([4c13cc5](https://github.com/stuttgart-things/dagger/commit/4c13cc59127a91ca9c214c71d9d90d3ffede2004))
* feat(ansible)!: run playbooks on every call, and use Ansible 15 ([#494](https://github.com/stuttgart-things/dagger/issues/494)) ([b29e408](https://github.com/stuttgart-things/dagger/commit/b29e408b335db6337280fe1309a8341ce57f3fd2))
* feat(argocd)!: fix the broken container and do not log in to untrusted servers ([#475](https://github.com/stuttgart-things/dagger/issues/475)) ([1650304](https://github.com/stuttgart-things/dagger/commit/16503047a9a706c115ca437d4c8dc451e682f21a)), closes [argocd#41](https://github.com/argocd/issues/41)
* feat(clusterbook)!: report failed DNS records and add renew-ip ([#472](https://github.com/stuttgart-things/dagger/issues/472)) ([5b76fb0](https://github.com/stuttgart-things/dagger/commit/5b76fb096f7da629b3745d66f2493b21556c1a7b))
* feat(crane)!: never serve copies from the cache, and retry transient errors ([#480](https://github.com/stuttgart-things/dagger/issues/480)) ([9a3177d](https://github.com/stuttgart-things/dagger/commit/9a3177d98cbe0e914cd2d6a6b5ef13b2a1a3886f)), closes [#386](https://github.com/stuttgart-things/dagger/issues/386)
* feat(crossplane)!: fix functions that crashed, and never serve pushes from the cache ([#482](https://github.com/stuttgart-things/dagger/issues/482)) ([5fdc2de](https://github.com/stuttgart-things/dagger/commit/5fdc2de551b5fd027cbc9e79652afc5e08cdf43f))
* feat(dependencies)!: report failed lookups instead of "no updates" ([#471](https://github.com/stuttgart-things/dagger/issues/471)) ([003dc76](https://github.com/stuttgart-things/dagger/commit/003dc7655cc1b9181db5262ee4d60032b150c8a8))
* feat(docker)!: build arguments, and never serve pushes from the cache ([#470](https://github.com/stuttgart-things/dagger/issues/470)) ([2ad45fd](https://github.com/stuttgart-things/dagger/commit/2ad45fd078843da59861de0aae758a6b92a48478)), closes [#231](https://github.com/stuttgart-things/dagger/issues/231)
* feat(flux)!: remove the module in favour of oci ([#466](https://github.com/stuttgart-things/dagger/issues/466)) ([a957404](https://github.com/stuttgart-things/dagger/commit/a957404652bdf66e126760d0cb34e2252b3f30d2)), closes [#465](https://github.com/stuttgart-things/dagger/issues/465) [#444](https://github.com/stuttgart-things/dagger/issues/444)
* feat(flux)!: update to Flux 2.10 and return the pushed references ([#457](https://github.com/stuttgart-things/dagger/issues/457)) ([63623b5](https://github.com/stuttgart-things/dagger/commit/63623b514d8eff22aa4eb87822f9ccd36332ba28)), closes [#455](https://github.com/stuttgart-things/dagger/issues/455) [#444](https://github.com/stuttgart-things/dagger/issues/444)
* feat(git)!: fail if the branch to create already exists ([#464](https://github.com/stuttgart-things/dagger/issues/464)) ([29208dd](https://github.com/stuttgart-things/dagger/commit/29208ddcd69e73e11d4c039424a4a2b1dd46d735)), closes [#444](https://github.com/stuttgart-things/dagger/issues/444)
* feat(git)!: never serve writes from the cache ([#462](https://github.com/stuttgart-things/dagger/issues/462)) ([153c32d](https://github.com/stuttgart-things/dagger/commit/153c32d27831cd39fa8ba70f126e5e40a3c9909d)), closes [#444](https://github.com/stuttgart-things/dagger/issues/444)
* feat(gitlab)!: read all pages and fix waiting for pipelines ([#461](https://github.com/stuttgart-things/dagger/issues/461)) ([42aefae](https://github.com/stuttgart-things/dagger/commit/42aefaefe831efdcf3deaec49dcc5c17bd374ec4)), closes [#444](https://github.com/stuttgart-things/dagger/issues/444)
* feat(go)!: report failed releases and scans, never push from the cache ([#473](https://github.com/stuttgart-things/dagger/issues/473)) ([dc707dc](https://github.com/stuttgart-things/dagger/commit/dc707dc3e88b10f077d4a3b0d51f0295e96f5d9d))
* feat(helm)!: never serve deployments and pushes from the cache ([#467](https://github.com/stuttgart-things/dagger/issues/467)) ([a0255d5](https://github.com/stuttgart-things/dagger/commit/a0255d5ac05063ca0139cbc3087a74a8123d98f2)), closes [#444](https://github.com/stuttgart-things/dagger/issues/444) [#463](https://github.com/stuttgart-things/dagger/issues/463)
* feat(hugo)!: pin Hugo and the theme and fix builds with current Hugo ([#456](https://github.com/stuttgart-things/dagger/issues/456)) ([9257407](https://github.com/stuttgart-things/dagger/commit/9257407b2e56615b6510659de0fd70b78d346b64)), closes [#311](https://github.com/stuttgart-things/dagger/issues/311) [#444](https://github.com/stuttgart-things/dagger/issues/444)
* feat(kcl)!: do not damage the output, and never serve pushes from the cache ([#479](https://github.com/stuttgart-things/dagger/issues/479)) ([b655308](https://github.com/stuttgart-things/dagger/commit/b655308aafbae7e1a3b9770e032232db390cd8e9))
* feat(kubernetes)!: report failures and never serve calls from the cache ([#468](https://github.com/stuttgart-things/dagger/issues/468)) ([8cb5771](https://github.com/stuttgart-things/dagger/commit/8cb5771007fbdfd43ca3a527e274d90fb4495010)), closes [#444](https://github.com/stuttgart-things/dagger/issues/444) [#463](https://github.com/stuttgart-things/dagger/issues/463)
* feat(kyverno)!: migrate to Dagger 1.0 ([#447](https://github.com/stuttgart-things/dagger/issues/447)) ([09b9a11](https://github.com/stuttgart-things/dagger/commit/09b9a11e1bde1c2ca0bf26c99ad0b107ad38f16f))
* feat(kyverno)!: update to Kyverno 1.20 and return validate results ([#448](https://github.com/stuttgart-things/dagger/issues/448)) ([61e545c](https://github.com/stuttgart-things/dagger/commit/61e545c5acf98313ec9d8bf1d42608ca3aa73c9c))
* feat(kyverno)!: validate fails if nothing is checked, and reads subdirectories ([#490](https://github.com/stuttgart-things/dagger/issues/490)) ([ca5bd81](https://github.com/stuttgart-things/dagger/commit/ca5bd81944fe7b7e6f1cfdd53586303d916fb23c))
* feat(linting)!: report linters that could not run, add gates and a timeout ([#474](https://github.com/stuttgart-things/dagger/issues/474)) ([6b92715](https://github.com/stuttgart-things/dagger/commit/6b9271503913a9ea51e604feb3bd7eb27f0304ab)), closes [#385](https://github.com/stuttgart-things/dagger/issues/385)
* feat(oci)!: fix pushes that did nothing and take over the flux module's code ([#465](https://github.com/stuttgart-things/dagger/issues/465)) ([b0149a3](https://github.com/stuttgart-things/dagger/commit/b0149a3b3759b2f1188510c70ce812a5f4edddce)), closes [#458](https://github.com/stuttgart-things/dagger/issues/458) [#444](https://github.com/stuttgart-things/dagger/issues/444) [#463](https://github.com/stuttgart-things/dagger/issues/463)
* feat(packer)!: fail if a build fails, and never serve builds from the cache ([#485](https://github.com/stuttgart-things/dagger/issues/485)) ([70a6cfd](https://github.com/stuttgart-things/dagger/commit/70a6cfd1c3aec03467a18095998156244d3c5231))
* feat(python)!: fail if nothing is scanned, and never serve pushes from the cache ([#484](https://github.com/stuttgart-things/dagger/issues/484)) ([95e46e6](https://github.com/stuttgart-things/dagger/commit/95e46e60fecda554c40c7cb54df5e127320f75e4))
* feat(release)!: never serve releases from the cache ([#469](https://github.com/stuttgart-things/dagger/issues/469)) ([f846dac](https://github.com/stuttgart-things/dagger/commit/f846dac59027e8de162aadb948d03f651995359e))
* feat(slidev)!: pin Slidev and fix decks with mdc ([#459](https://github.com/stuttgart-things/dagger/issues/459)) ([ac63bc8](https://github.com/stuttgart-things/dagger/commit/ac63bc8f321ce7b0f48a996f68288446ada038b9)), closes [#454](https://github.com/stuttgart-things/dagger/issues/454) [#444](https://github.com/stuttgart-things/dagger/issues/444)
* feat(trivy)!: never serve scans from the cache, and add --ignore-unfixed ([#481](https://github.com/stuttgart-things/dagger/issues/481)) ([bc55519](https://github.com/stuttgart-things/dagger/commit/bc55519b2bccd3978e2346d598a48bed85a1b234)), closes [#386](https://github.com/stuttgart-things/dagger/issues/386)
* feat(vault)!: remove the module ([#477](https://github.com/stuttgart-things/dagger/issues/477)) ([b43bcf0](https://github.com/stuttgart-things/dagger/commit/b43bcf0e96611c8ec32ea069ac4187eac6adcfd2)), closes [#432](https://github.com/stuttgart-things/dagger/issues/432)
* fix(homerun)!: return a new password every time, and use the port in run-redis ([#486](https://github.com/stuttgart-things/dagger/issues/486)) ([61c2200](https://github.com/stuttgart-things/dagger/commit/61c2200910e845b4626ff1cfdff193e927bb6e51))


### Bug Fixes

* **gitlab:** pin the alpine/git image ([#453](https://github.com/stuttgart-things/dagger/issues/453)) ([7bb7c2d](https://github.com/stuttgart-things/dagger/commit/7bb7c2d2aff2e0484c62d8b2ad49532e22dba8f1)), closes [#444](https://github.com/stuttgart-things/dagger/issues/444)
* **pvectl:** never serve results from the cache, and use pvectl 0.6.4 ([#487](https://github.com/stuttgart-things/dagger/issues/487)) ([25e3b52](https://github.com/stuttgart-things/dagger/commit/25e3b525239e630e65bdd17712a450da0be1e48f))
* resolve the golangci-lint findings that block CI on Dagger 1.0 ([#460](https://github.com/stuttgart-things/dagger/issues/460)) ([6dfa488](https://github.com/stuttgart-things/dagger/commit/6dfa4883c84e91f2e8699148dc6e8d7f0d680ebc)), closes [#456](https://github.com/stuttgart-things/dagger/issues/456) [#453](https://github.com/stuttgart-things/dagger/issues/453) [#456](https://github.com/stuttgart-things/dagger/issues/456)
* run functions that return files once per call ([#495](https://github.com/stuttgart-things/dagger/issues/495)) ([68eb652](https://github.com/stuttgart-things/dagger/commit/68eb6525c4d852d56189a057bb8fba0b94c314b0))
* **techdocs:** publish in every run, and use techdocs-core 2.0 ([#492](https://github.com/stuttgart-things/dagger/issues/492)) ([868418e](https://github.com/stuttgart-things/dagger/commit/868418e3fc752e2a5b734fdad042e5d2e5b6a40f))


### Features

* **cosign:** retry image pulls and verifications, and use cosign 2.6.6 ([#489](https://github.com/stuttgart-things/dagger/issues/489)) ([e3c2628](https://github.com/stuttgart-things/dagger/commit/e3c2628e315ac809758bc85a7e6fb7c4b1913f08))
* **sops:** add post-quantum keys and --file-path, and use the image of sops ([#491](https://github.com/stuttgart-things/dagger/issues/491)) ([a898cf1](https://github.com/stuttgart-things/dagger/commit/a898cf1026ef219bb626052b3bcc31387a578376))
* **templating:** read URLs again in every run, and add sprig to render-inline ([#483](https://github.com/stuttgart-things/dagger/issues/483)) ([ac27d3c](https://github.com/stuttgart-things/dagger/commit/ac27d3cc3e8293f41d81886f19703c121c94765d))
* **terraform:** run on every call, and use Terraform 1.17 ([#496](https://github.com/stuttgart-things/dagger/issues/496)) ([3a6684a](https://github.com/stuttgart-things/dagger/commit/3a6684a213c4a92640683e9a9564bd7aa9567122))


### BREAKING CHANGES

* the constructor arguments ansibleContainer and
githubContainer are gone, they had no effect. Calls that did nothing or
dropped files, such as an empty list of playbooks or invalid YAML in a
collection, fail now.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* validate is an error if there is no policy or no resource. It
checks resources in subdirectories, which were skipped silently, so a file
there that is not a Kubernetes resource is an error.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* generate-password returns as many characters as --length says.
Passwords with spaces, quotes or one of \ * ? [ are an error. redis-cli returns
a container and needs terminal to open it.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* bake returns an error if the build fails, instead of a text
that starts with BUILD FAILED. The default is Packer 1.16.3. The output of
check-networks is a list with type and path. The function base-image is removed.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* The defaults are Python 3.14, ruff 0.17.8 and bandit 1.9.4.
security-scan fails if the path does not exist. build-and-push-image fails if
only one of --username and --token is set.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* verify fails without examples/xr*.yaml instead of passing.
push returns the reference with its digest instead of the output of
crossplane. The function constructor is replaced by --xplane-container.

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>

* feat(crossplane)!: raise Crossplane to 2.5 and remove the init functions

The defaults are now CLI v2.5.1 and core v2.5.0. init-package and
init-custom-package are removed: init-custom-package created files with empty
fields, and nobody calls them.
* init-package and init-custom-package are removed.
Compositions are rendered with core v2.5.0. Use --cli-version and
--core-version to select other versions.

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>
* a registry user without a password, or the other way round,
is an error instead of being ignored. ParsedSummary is [] instead of null
without findings.

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>

* test(trivy): use cp -R

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>
* a username without a password, or the other way round, is an
error instead of being ignored. copy returns the reference of the target
instead of nothing. base-image is gone, it could not be set.

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>

* docs(crane): remove outdated examples

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>
* create-kubeconfig-secret is gone, it never worked, use that of
the kubernetes module. convert-crd-to-directory and test-kcl are gone. The
output of run changes where it was damaged. A configuration without resources
is an error for render-kustomize-base, render-install-yaml and
push-kustomize-base.

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>

* docs(kcl): use an existing version in the example

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>
* --base-image is gone. add-cluster fails for a server without
TLS or with an invalid certificate, unless --plaintext or --insecure is set.
verify-catalog fails if any Application has the same name for every cluster,
not only if all have.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* a linter that could not run is an error now, e.g. pre-commit
for a source without .git. A --config-path that does not exist is an error,
except for the default. validate-json-schema rejects empty files. The function
base-image is gone.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* failed releases and scans are errors now. The module
arguments --src, --go-lang-container, --ko-container, --go-lang-version and
--variant and the functions src, go-lang-container and ko-container are gone,
nothing used them. gosec comes from ghcr.io.

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>

* docs(go): fix the merge of the README

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>
* the module vault is gone. Use WithSecretVariable for VAULT_ROLE_ID, VAULT_SECRET_ID and VAULT_ADDR.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* calls that succeeded despite a failed DNS record now fail.
The address is saved in that case, reserve-ip can be called again.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* failed lookups, a failed Renovate run and collections that
are not in the file are errors. Collections without an exact version are no
longer changed. The report of update-ansible-requirements has a new format.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* --build-container and get-base-hadolint-container are gone,
use --build-args and --hadolint-version. mirror-apk-packages no longer accepts
the repository "testing", which never worked. lint fails if a finding reaches
--threshold.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* --semantic-release-version is now an argument of the module
instead of the functions and takes the version of semantic-release, not an
image tag. --release-tag of delete-tag is required.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* command fails if kubectl fails, unless ignore-errors is
set. additional-command now really filters, so a filter without output
returns nothing. check-resource-status fails if the cluster cannot answer.
The read-only base-image field is gone.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* execute fails for unknown operations instead of installing
the chart. The read-only base-image field is gone.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* The flux module is gone. Use oci: push-artifact and
push-artifacts take the same parameters.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* test-push-artifact and test-push-artifacts are gone, a
smoke test replaces them. The read-only base-image field is gone.
push-artifacts returns one reference per line instead of the raw output of
flux and ignores files next to the subdirectories.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* create-github-branch fails if the branch exists. Set
if-exists to reset for the old behaviour, or to keep to commit on top.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* The read-only base-image field is gone.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* print-merge-request-file-changes returns the file contents
instead of nothing. list-merge-requests returns all merge requests instead
of the newest 20.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* The base-image field is gone. A theme given with --theme
overrides the theme named in the slides, unless it is the default theme.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* push-artifacts returns one reference per line instead of
the raw output of flux and ignores files next to the subdirectories. The
base-image field is gone, the module uses the official Flux CLI image.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* In generated clients alias-name and insecure of
sync-minio-bucket and build-sync-export are optional arguments now, and
base-image is gone. CLI calls of the other functions are unchanged.
hugo.toml files with languageCode need locale instead, because Hugo 0.173
rejects the old key.

Co-authored-by: Claude Opus 5.6 <noreply@anthropic.com>
* these modules need a Dagger 1.0 CLI and engine.


Claude-Session: https://claude.ai/code/session_01HLoEB5trfWQfje5DBJBZAo

Co-authored-by: Claude <noreply@anthropic.com>
* these modules need a Dagger 1.0 CLI and engine.


Claude-Session: https://claude.ai/code/session_01HLoEB5trfWQfje5DBJBZAo

Co-authored-by: Claude <noreply@anthropic.com>
* these modules need a Dagger 1.0 CLI and engine.


Claude-Session: https://claude.ai/code/session_01HLoEB5trfWQfje5DBJBZAo

Co-authored-by: Claude <noreply@anthropic.com>
* the default CLI refuses kyverno.io/v1 policies; pin
--kyverno-version 1.19.2 to keep running them. --base-image is gone.


Claude-Session: https://claude.ai/code/session_01HLoEB5trfWQfje5DBJBZAo

Co-authored-by: Claude <noreply@anthropic.com>
* kyverno needs a Dagger 1.0 CLI and engine.


Claude-Session: https://claude.ai/code/session_01HLoEB5trfWQfje5DBJBZAo

Co-authored-by: Claude <noreply@anthropic.com>
* linting no longer provides auto-fix-secrets.

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>
Claude-Session: https://claude.ai/code/session_01HLoEB5trfWQfje5DBJBZAo

* ci: test modules with Dagger 1.0.0 and both config formats

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>
Claude-Session: https://claude.ai/code/session_01HLoEB5trfWQfje5DBJBZAo

* docs: use env:// for secrets and update the 1.0 migration rules

Dagger CLI 1.0 rejects the env:NAME short form.

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>
Claude-Session: https://claude.ai/code/session_01HLoEB5trfWQfje5DBJBZAo

* fix(sops): use file:// for secret files in smoke test and docs

Dagger CLI 1.0 rejects the file:PATH short form like env:NAME.

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>
Claude-Session: https://claude.ai/code/session_01HLoEB5trfWQfje5DBJBZAo

## [0.143.1](https://github.com/stuttgart-things/dagger/compare/v0.143.0...v0.143.1) (2026-12-29)


### Bug Fixes

* **argocd:** repair the container and do not log in to untrusted servers ([#478](https://github.com/stuttgart-things/dagger/issues/478)) ([f8e2180](https://github.com/stuttgart-things/dagger/commit/f8e21809dc3680d5e653bb7b9ff10537034824c1))

# [0.143.0](https://github.com/stuttgart-things/dagger/compare/v0.142.1...v0.143.0) (2026-12-11)


### Features

* **cosign:** retry sign and attest on transient Sigstore errors ([#443](https://github.com/stuttgart-things/dagger/issues/443)) ([ed94e45](https://github.com/stuttgart-things/dagger/commit/ed94e45d02a49d22b01f6214a3710403fec9dea3))

## [0.142.1](https://github.com/stuttgart-things/dagger/compare/v0.142.0...v0.142.1) (2026-11-30)


### Bug Fixes

* drop otel/log v0.16.0 replaces — import cycle with otel-go v1.47 ([#442](https://github.com/stuttgart-things/dagger/issues/442)) ([ad1b1b1](https://github.com/stuttgart-things/dagger/commit/ad1b1b1cbfdeb81deec570cb0b25032ec1bc2d76))

# [0.142.0](https://github.com/stuttgart-things/dagger/compare/v0.141.3...v0.142.0) (2026-11-28)


### Features

* **terraform:** plan operation (plan.txt + plan-summary.json) and caCerts added to the trust bundle ([#441](https://github.com/stuttgart-things/dagger/issues/441)) ([d17b9a4](https://github.com/stuttgart-things/dagger/commit/d17b9a4d97c0adca2aca8bfc3e1959f90c5336ed))

## [0.141.3](https://github.com/stuttgart-things/dagger/compare/v0.141.2...v0.141.3) (2026-11-25)


### Bug Fixes

* **helm:** set Vault AppRole env inline instead of via the vault module ([#438](https://github.com/stuttgart-things/dagger/issues/438)) ([f8733c7](https://github.com/stuttgart-things/dagger/commit/f8733c76de7f9044c31722c662d8a5bb9a9bfad3)), closes [#432](https://github.com/stuttgart-things/dagger/issues/432) [stuttgart-things/blueprints#235](https://github.com/stuttgart-things/blueprints/issues/235)
* **homerun:** default Go version 1.27.3, in line with the go module ([#439](https://github.com/stuttgart-things/dagger/issues/439)) ([f5695eb](https://github.com/stuttgart-things/dagger/commit/f5695ebcce7b04471f8838f4d7785ad5624a7f09)), closes [#400](https://github.com/stuttgart-things/dagger/issues/400) [stuttgart-things/blueprints#235](https://github.com/stuttgart-things/blueprints/issues/235)

## [0.141.2](https://github.com/stuttgart-things/dagger/compare/v0.141.1...v0.141.2) (2026-11-25)


### Bug Fixes

* **deps:** update module github.com/gorilla/websocket to v1.5.3 [security] ([#437](https://github.com/stuttgart-things/dagger/issues/437)) ([d2cb070](https://github.com/stuttgart-things/dagger/commit/d2cb070f0e0791bf5d53f5c8a55382a1a07a8ec3))

## [0.141.1](https://github.com/stuttgart-things/dagger/compare/v0.141.0...v0.141.1) (2026-11-22)


### Bug Fixes

* **pvectl:** default image pvectl v0.6.1 ([#436](https://github.com/stuttgart-things/dagger/issues/436)) ([530986d](https://github.com/stuttgart-things/dagger/commit/530986d906d1396ad160c7acf94d6049a29983c8))

# [0.141.0](https://github.com/stuttgart-things/dagger/compare/v0.140.0...v0.141.0) (2026-11-22)


### Features

* **packer:** Proxmox functions on the pvectl library with verified TLS ([#435](https://github.com/stuttgart-things/dagger/issues/435)) ([b426404](https://github.com/stuttgart-things/dagger/commit/b426404dad7e2c7ce0aba8a122548ce6479dfb9f))

# [0.140.0](https://github.com/stuttgart-things/dagger/compare/v0.139.2...v0.140.0) (2026-11-21)


### Features

* **pvectl:** module for LabUL Proxmox template work via pvectl ([#434](https://github.com/stuttgart-things/dagger/issues/434)) ([40b910c](https://github.com/stuttgart-things/dagger/commit/40b910ca9c7eea700030097540b1ea5858a9c971))

## [0.139.2](https://github.com/stuttgart-things/dagger/compare/v0.139.1...v0.139.2) (2026-11-17)


### Bug Fixes

* **ansible:** engineVersion back to v0.21.9 ([#433](https://github.com/stuttgart-things/dagger/issues/433)) ([07e7c4e](https://github.com/stuttgart-things/dagger/commit/07e7c4e573ba917cc941766883f40faa1686fec6)), closes [#432](https://github.com/stuttgart-things/dagger/issues/432) [stuttgart-things/stuttgart-things#4681](https://github.com/stuttgart-things/stuttgart-things/issues/4681)

## [0.139.1](https://github.com/stuttgart-things/dagger/compare/v0.139.0...v0.139.1) (2026-11-17)


### Bug Fixes

* **ansible:** set Vault AppRole env inline instead of via the vault module ([#432](https://github.com/stuttgart-things/dagger/issues/432)) ([3c46652](https://github.com/stuttgart-things/dagger/commit/3c46652871417710d75c45813427510587990cd3)), closes [stuttgart-things/stuttgart-things#4681](https://github.com/stuttgart-things/stuttgart-things/issues/4681)

# [0.139.0](https://github.com/stuttgart-things/dagger/compare/v0.138.0...v0.139.0) (2026-10-24)


### Features

* **go:** pin golangci-lint version in lint, bump go defaults to 1.27.3 ([#430](https://github.com/stuttgart-things/dagger/issues/430)) ([955a597](https://github.com/stuttgart-things/dagger/commit/955a5975302ae5929523338c7a010410cbb4817c))

# [0.138.0](https://github.com/stuttgart-things/dagger/compare/v0.137.4...v0.138.0) (2026-10-18)


### Features

* **techdocs:** build Backstage TechDocs in CI and publish them to S3/MinIO ([#425](https://github.com/stuttgart-things/dagger/issues/425)) ([978d3aa](https://github.com/stuttgart-things/dagger/commit/978d3aa399e4680147fe030609003de711236e3e))

## [0.137.4](https://github.com/stuttgart-things/dagger/compare/v0.137.3...v0.137.4) (2026-10-15)


### Bug Fixes

* **linting:** install ruby-dev and build-base so mdl builds ([#422](https://github.com/stuttgart-things/dagger/issues/422)) ([5a94da8](https://github.com/stuttgart-things/dagger/commit/5a94da89d4bcf30e268ecf36eb4c709aeb86b7f5))

## [0.137.3](https://github.com/stuttgart-things/dagger/compare/v0.137.2...v0.137.3) (2026-10-07)


### Bug Fixes

* random secret names for registry and MinIO credentials ([#417](https://github.com/stuttgart-things/dagger/issues/417)) ([172bc68](https://github.com/stuttgart-things/dagger/commit/172bc68575847c3770b72505ada3e0a411adbb32)), closes [#403](https://github.com/stuttgart-things/dagger/issues/403) [#411](https://github.com/stuttgart-things/dagger/issues/411)

## [0.137.2](https://github.com/stuttgart-things/dagger/compare/v0.137.1...v0.137.2) (2026-10-07)


### Bug Fixes

* **deps:** update module github.com/redis/go-redis/v9 to v9.23.0 ([#413](https://github.com/stuttgart-things/dagger/issues/413)) ([e823f01](https://github.com/stuttgart-things/dagger/commit/e823f01560a830325f47f675bcfb8439f1be3ef4))

## [0.137.1](https://github.com/stuttgart-things/dagger/compare/v0.137.0...v0.137.1) (2026-10-07)


### Bug Fixes

* **sops:** random set-secret names, config recipients for encrypt, verified age, pinned base image ([#411](https://github.com/stuttgart-things/dagger/issues/411)) ([ee3d04c](https://github.com/stuttgart-things/dagger/commit/ee3d04c507d7e0e5dda5a334f6cea79f5d658098))

# [0.137.0](https://github.com/stuttgart-things/dagger/compare/v0.136.3...v0.137.0) (2026-10-07)


### Features

* **sops:** partial encryption, extract, set, update-keys, age-public-key; pin sops/age ([#407](https://github.com/stuttgart-things/dagger/issues/407)) ([0bad2ea](https://github.com/stuttgart-things/dagger/commit/0bad2ea361022e8b53adbf5bafb3f0c0bd12dc5f)), closes [#404](https://github.com/stuttgart-things/dagger/issues/404) [#404](https://github.com/stuttgart-things/dagger/issues/404) [#124](https://github.com/stuttgart-things/dagger/issues/124) [#404](https://github.com/stuttgart-things/dagger/issues/404)

## [0.136.3](https://github.com/stuttgart-things/dagger/compare/v0.136.2...v0.136.3) (2026-10-07)


### Bug Fixes

* **deps:** update module github.com/creasty/defaults to v1.11.0 ([#375](https://github.com/stuttgart-things/dagger/issues/375)) ([2f2d32d](https://github.com/stuttgart-things/dagger/commit/2f2d32d1ebb937f782d8d5c5781ab62a416acad4))

## [0.136.2](https://github.com/stuttgart-things/dagger/compare/v0.136.1...v0.136.2) (2026-10-07)


### Bug Fixes

* keep registry and git credentials out of --progress plain ([#318](https://github.com/stuttgart-things/dagger/issues/318)) ([#403](https://github.com/stuttgart-things/dagger/issues/403)) ([0c2769a](https://github.com/stuttgart-things/dagger/commit/0c2769a7e4612ab24093307a2df10b1885484988)), closes [#285](https://github.com/stuttgart-things/dagger/issues/285)

## [0.136.1](https://github.com/stuttgart-things/dagger/compare/v0.136.0...v0.136.1) (2026-10-07)


### Bug Fixes

* **ansible:** pass parameters as their own --extra-vars ([#402](https://github.com/stuttgart-things/dagger/issues/402)) ([c01f079](https://github.com/stuttgart-things/dagger/commit/c01f07918ca8070ff65f54213ba59358be3a0a80)), closes [stuttgart-things/blueprints#217](https://github.com/stuttgart-things/blueprints/issues/217)
* drop golang:1.22 image from templating, Go 1.27.1 build defaults ([#400](https://github.com/stuttgart-things/dagger/issues/400)) ([#401](https://github.com/stuttgart-things/dagger/issues/401)) ([2a2d1fc](https://github.com/stuttgart-things/dagger/commit/2a2d1fca77611bb455bdfc756069cd48ffdd09ae))

# [0.136.0](https://github.com/stuttgart-things/dagger/compare/v0.135.0...v0.136.0) (2026-10-05)


### Features

* **terraform:** --extra-files places files next to the Terraform code ([#399](https://github.com/stuttgart-things/dagger/issues/399)) ([8a80248](https://github.com/stuttgart-things/dagger/commit/8a80248d9d82a7aa8bc8aa0db4e14dfa49ad630d)), closes [stuttgart-things/harvester#364](https://github.com/stuttgart-things/harvester/issues/364)

# [0.135.0](https://github.com/stuttgart-things/dagger/compare/v0.134.0...v0.135.0) (2026-10-03)


### Features

* **terraform:** Terraform 1.16.5, terraformVersion as a constructor arg, resolvConf for Execute/Output ([#398](https://github.com/stuttgart-things/dagger/issues/398)) ([6e4c863](https://github.com/stuttgart-things/dagger/commit/6e4c8639cd7bcb3d65c2234a1d42471c53d63d30))

# [0.134.0](https://github.com/stuttgart-things/dagger/compare/v0.133.1...v0.134.0) (2026-09-29)


### Features

* **kcl:** resolve kcl-lang dependencies from the stuttgart-things mirror ([#395](https://github.com/stuttgart-things/dagger/issues/395)) ([8de8549](https://github.com/stuttgart-things/dagger/commit/8de85490d9a19fb17fc3cdbec165aca890b879a7)), closes [stuttgart-things/kcl#323](https://github.com/stuttgart-things/kcl/issues/323)

## [0.133.1](https://github.com/stuttgart-things/dagger/compare/v0.133.0...v0.133.1) (2026-09-29)


### Bug Fixes

* **kcl:** render with the push's credentials, retry registry rate limits, surface kcl's error ([#392](https://github.com/stuttgart-things/dagger/issues/392)) ([f49f635](https://github.com/stuttgart-things/dagger/commit/f49f635bca62cc5fdbbad0f2e204a2ca76f9851c)), closes [#391](https://github.com/stuttgart-things/dagger/issues/391)

# [0.133.0](https://github.com/stuttgart-things/dagger/compare/v0.132.0...v0.133.0) (2026-09-22)


### Features

* **terraform:** targets, refuse-destroy and bind-service for Execute ([#390](https://github.com/stuttgart-things/dagger/issues/390)) ([0ef8ebb](https://github.com/stuttgart-things/dagger/commit/0ef8ebbb97c2f51d8f25851c328991f4a1202098))

# [0.132.0](https://github.com/stuttgart-things/dagger/compare/v0.131.0...v0.132.0) (2026-09-17)


### Features

* **crossplane:** verify passes every non-XR example manifest as an extra resource ([#388](https://github.com/stuttgart-things/dagger/issues/388)) ([26b76f4](https://github.com/stuttgart-things/dagger/commit/26b76f445aad3395d47913ca4edd422d078f2c2a)), closes [stuttgart-things/crossplane-configurations#470](https://github.com/stuttgart-things/crossplane-configurations/issues/470) [crossplane-configurations#470](https://github.com/crossplane-configurations/issues/470)

# [0.131.0](https://github.com/stuttgart-things/dagger/compare/v0.130.0...v0.131.0) (2026-09-15)


### Features

* **cosign:** add a module to sign, attest and verify keylessly ([#384](https://github.com/stuttgart-things/dagger/issues/384)) ([bde856a](https://github.com/stuttgart-things/dagger/commit/bde856ab00709813f83bf72b5f181123bb0217fe)), closes [stuttgart-things/schmetterpause#230](https://github.com/stuttgart-things/schmetterpause/issues/230) [#318](https://github.com/stuttgart-things/dagger/issues/318) [#376](https://github.com/stuttgart-things/dagger/issues/376)

# [0.130.0](https://github.com/stuttgart-things/dagger/compare/v0.129.5...v0.130.0) (2026-09-15)


### Features

* **crane:** add Digest and SameDigest, and make Version pin crane ([#381](https://github.com/stuttgart-things/dagger/issues/381)) ([06cd2d4](https://github.com/stuttgart-things/dagger/commit/06cd2d48963c7174f7396dd3013d43615d2e8694)), closes [stuttgart-things/schmetterpause#177](https://github.com/stuttgart-things/schmetterpause/issues/177) [stuttgart-things/schmetterpause#179](https://github.com/stuttgart-things/schmetterpause/issues/179) [#378](https://github.com/stuttgart-things/dagger/issues/378)
* **kyverno:** add Test and pin the CLI per call ([#382](https://github.com/stuttgart-things/dagger/issues/382)) ([e344519](https://github.com/stuttgart-things/dagger/commit/e3445199fde8f550eb8e200ea5e55297b8fdbffb)), closes [#379](https://github.com/stuttgart-things/dagger/issues/379)
* **trivy:** add Sbom for one platform of a digest-pinned image ([#380](https://github.com/stuttgart-things/dagger/issues/380)) ([7912175](https://github.com/stuttgart-things/dagger/commit/7912175fabe8f7199b2c7471dbd6afa9985a35da)), closes [stuttgart-things/schmetterpause#230](https://github.com/stuttgart-things/schmetterpause/issues/230) [#377](https://github.com/stuttgart-things/dagger/issues/377)

## [0.129.5](https://github.com/stuttgart-things/dagger/compare/v0.129.4...v0.129.5) (2026-09-08)


### Bug Fixes

* **deps:** update module github.com/redis/go-redis/v9 to v9.22.0 ([#365](https://github.com/stuttgart-things/dagger/issues/365)) ([4daabc6](https://github.com/stuttgart-things/dagger/commit/4daabc6c3e07071ba1993578a2a7b099fc3b05f9))
* **kcl:** rewrite an inline :tag in an OCI source to the ?tag= form ([#369](https://github.com/stuttgart-things/dagger/issues/369)) ([8791f47](https://github.com/stuttgart-things/dagger/commit/8791f47a2706b646ae5466d8a1d9d7f160987b30)), closes [stuttgart-things/kcl#231](https://github.com/stuttgart-things/kcl/issues/231) [stuttgart-things/kcl#237](https://github.com/stuttgart-things/kcl/issues/237)
* **trivy:** make ScanFilesystem parse vulnerabilities and gate on findings ([#360](https://github.com/stuttgart-things/dagger/issues/360)) ([92f6128](https://github.com/stuttgart-things/dagger/commit/92f612809848e13df733eaf5157ec1bc6f8484c1)), closes [#355](https://github.com/stuttgart-things/dagger/issues/355) [#351](https://github.com/stuttgart-things/dagger/issues/351)

## [0.129.4](https://github.com/stuttgart-things/dagger/compare/v0.129.3...v0.129.4) (2026-09-05)


### Bug Fixes

* **tests:** repair the curl pin in the valid Dockerfile fixture ([#357](https://github.com/stuttgart-things/dagger/issues/357)) ([fa8303e](https://github.com/stuttgart-things/dagger/commit/fa8303e71816e47a172d5f012c3b74e117b43ed9)), closes [#349](https://github.com/stuttgart-things/dagger/issues/349)

## [0.129.3](https://github.com/stuttgart-things/dagger/compare/v0.129.2...v0.129.3) (2026-09-05)


### Bug Fixes

* **deps:** update module github.com/redis/go-redis/v9 to v9.7.3 [security] ([#344](https://github.com/stuttgart-things/dagger/issues/344)) ([14a6adb](https://github.com/stuttgart-things/dagger/commit/14a6adb23e36ce69c98d32fe6553e38f5cb0d9c0))

## [0.129.2](https://github.com/stuttgart-things/dagger/compare/v0.129.1...v0.129.2) (2026-09-05)


### Bug Fixes

* **ci:** upgrade Dagger engine to v0.21.9 and Go to 1.26.7 ([#352](https://github.com/stuttgart-things/dagger/issues/352)) ([f4c73f9](https://github.com/stuttgart-things/dagger/commit/f4c73f931537bca7600e54f5cd2c9da137eb14fd)), closes [#347](https://github.com/stuttgart-things/dagger/issues/347) [#350](https://github.com/stuttgart-things/dagger/issues/350)

## [0.129.1](https://github.com/stuttgart-things/dagger/compare/v0.129.0...v0.129.1) (2026-09-05)


### Bug Fixes

* **ci:** move repository linting off its v0.19.3 pin ([#356](https://github.com/stuttgart-things/dagger/issues/356)) ([c9e4fa1](https://github.com/stuttgart-things/dagger/commit/c9e4fa1173f9b3b915edcd9e7689452fadb76560)), closes [#352](https://github.com/stuttgart-things/dagger/issues/352)

# [0.129.0](https://github.com/stuttgart-things/dagger/compare/v0.128.6...v0.129.0) (2026-09-05)


### Features

* **trivy:** gate ScanImage on findings, and parse them for real ([#351](https://github.com/stuttgart-things/dagger/issues/351)) ([9e69829](https://github.com/stuttgart-things/dagger/commit/9e6982996a0383a162770732600df631b61b943c))

## [0.128.6](https://github.com/stuttgart-things/dagger/compare/v0.128.5...v0.128.6) (2026-09-05)


### Bug Fixes

* **deps:** bump otel otlp exporters to v1.46.0 ([#350](https://github.com/stuttgart-things/dagger/issues/350)) ([79a7345](https://github.com/stuttgart-things/dagger/commit/79a73453d492af6b87cb205540824dbd395de277)), closes [#27](https://github.com/stuttgart-things/dagger/issues/27)

## [0.128.5](https://github.com/stuttgart-things/dagger/compare/v0.128.4...v0.128.5) (2026-09-05)


### Bug Fixes

* **deps:** require go 1.26.5 in all modules ([#347](https://github.com/stuttgart-things/dagger/issues/347)) ([d9d6f1d](https://github.com/stuttgart-things/dagger/commit/d9d6f1dbd0b6135d10a1fb0277bca7e2640480fe)), closes [#27](https://github.com/stuttgart-things/dagger/issues/27)

## [0.128.4](https://github.com/stuttgart-things/dagger/compare/v0.128.3...v0.128.4) (2026-09-05)


### Bug Fixes

* **deps:** bump otel core to v1.46.0, keep the SDK's log pins ([#27](https://github.com/stuttgart-things/dagger/issues/27)) ([3510388](https://github.com/stuttgart-things/dagger/commit/3510388b64073cfb79f23d00998a811b74dec0d0)), closes [#72](https://github.com/stuttgart-things/dagger/issues/72) [#306](https://github.com/stuttgart-things/dagger/issues/306) [#72](https://github.com/stuttgart-things/dagger/issues/72) [#306](https://github.com/stuttgart-things/dagger/issues/306)

## [0.128.3](https://github.com/stuttgart-things/dagger/compare/v0.128.2...v0.128.3) (2026-09-05)


### Bug Fixes

* **deps:** update module github.com/vektah/gqlparser/v2 to v2.5.37 ([#306](https://github.com/stuttgart-things/dagger/issues/306)) ([767c88d](https://github.com/stuttgart-things/dagger/commit/767c88dce1b4689a89573ecbd5b07741fe054604))

## [0.128.2](https://github.com/stuttgart-things/dagger/compare/v0.128.1...v0.128.2) (2026-09-05)


### Bug Fixes

* **deps:** update module github.com/gookit/validate to v1.6.0 ([#72](https://github.com/stuttgart-things/dagger/issues/72)) ([7b2e7a1](https://github.com/stuttgart-things/dagger/commit/7b2e7a1ec2b941fe6ff2861946dae9f6e31553a9)), closes [#310](https://github.com/stuttgart-things/dagger/issues/310)

## [0.128.1](https://github.com/stuttgart-things/dagger/compare/v0.128.0...v0.128.1) (2026-09-05)


### Bug Fixes

* **ci:** repair the detect-secrets exclude list and allowlist a false positive ([#346](https://github.com/stuttgart-things/dagger/issues/346)) ([0ff2fd9](https://github.com/stuttgart-things/dagger/commit/0ff2fd93551912db310ddc6fae1c288b828fecb0))

# [0.128.0](https://github.com/stuttgart-things/dagger/compare/v0.127.3...v0.128.0) (2026-09-05)


### Features

* **go:** add Govulncheck for reachable vulnerability scanning ([#342](https://github.com/stuttgart-things/dagger/issues/342)) ([55c5dac](https://github.com/stuttgart-things/dagger/commit/55c5dac18288439a35b0d1c609d6d72b751a6aa4)), closes [#337](https://github.com/stuttgart-things/dagger/issues/337)

## [0.127.3](https://github.com/stuttgart-things/dagger/compare/v0.127.2...v0.127.3) (2026-09-05)


### Bug Fixes

* **ci:** align engineVersion across all modules and guard against drift ([#341](https://github.com/stuttgart-things/dagger/issues/341)) ([691556a](https://github.com/stuttgart-things/dagger/commit/691556a7e356df11d7acf588a9edb1058c511919)), closes [#338](https://github.com/stuttgart-things/dagger/issues/338)

## [0.127.2](https://github.com/stuttgart-things/dagger/compare/v0.127.1...v0.127.2) (2026-09-05)


### Bug Fixes

* **deps:** drop three unused module dependencies ([#340](https://github.com/stuttgart-things/dagger/issues/340)) ([c898af4](https://github.com/stuttgart-things/dagger/commit/c898af4007c3b736e4638417cd5c0610808469df)), closes [#339](https://github.com/stuttgart-things/dagger/issues/339)

## [0.127.1](https://github.com/stuttgart-things/dagger/compare/v0.127.0...v0.127.1) (2026-09-05)


### Bug Fixes

* **deps:** update module github.com/99designs/gqlgen to v0.17.95 ([#336](https://github.com/stuttgart-things/dagger/issues/336)) ([e4a9653](https://github.com/stuttgart-things/dagger/commit/e4a96537e1edd358cac254793a11fd005db1a707))

# [0.127.0](https://github.com/stuttgart-things/dagger/compare/v0.126.1...v0.127.0) (2026-08-25)


### Features

* add idempotent reserve-ip and https support to clusterbook module ([#335](https://github.com/stuttgart-things/dagger/issues/335)) ([06a1d21](https://github.com/stuttgart-things/dagger/commit/06a1d21cdf5a49b692cdeca2c25fe423cb6f74a6))

## [0.126.1](https://github.com/stuttgart-things/dagger/compare/v0.126.0...v0.126.1) (2026-08-23)


### Bug Fixes

* **kcl:** run mit formatOutput zerstoerte einzelne Manifeste ([#334](https://github.com/stuttgart-things/dagger/issues/334)) ([ddeb614](https://github.com/stuttgart-things/dagger/commit/ddeb614d2a13f1e91860b8986811807b0e388a33))

# [0.126.0](https://github.com/stuttgart-things/dagger/compare/v0.125.0...v0.126.0) (2026-08-21)


### Features

* **ansible:** install the kubernetes python library in the container ([#333](https://github.com/stuttgart-things/dagger/issues/333)) ([117dafb](https://github.com/stuttgart-things/dagger/commit/117dafb5fa4f22c1c020470f822590aa97b74d58))

# [0.125.0](https://github.com/stuttgart-things/dagger/compare/v0.124.0...v0.125.0) (2026-08-21)


### Features

* **ansible:** pass extra environment into the container as secrets ([#332](https://github.com/stuttgart-things/dagger/issues/332)) ([542632c](https://github.com/stuttgart-things/dagger/commit/542632c282ee7b8fd69b4f7134c143d4477b911d))

# [0.124.0](https://github.com/stuttgart-things/dagger/compare/v0.123.0...v0.124.0) (2026-08-21)


### Features

* **crossplane:** CLI v2.4.1 plus gepinntes Core-Binary statt Docker-Container ([#331](https://github.com/stuttgart-things/dagger/issues/331)) ([e2d7a06](https://github.com/stuttgart-things/dagger/commit/e2d7a06637cfa2432639eebe1da9ddd1ae5f40db)), closes [#295](https://github.com/stuttgart-things/dagger/issues/295) [#300](https://github.com/stuttgart-things/dagger/issues/300) [#295](https://github.com/stuttgart-things/dagger/issues/295) [stuttgart-things/crossplane-configurations#349](https://github.com/stuttgart-things/crossplane-configurations/issues/349) [#295](https://github.com/stuttgart-things/dagger/issues/295) [#300](https://github.com/stuttgart-things/dagger/issues/300)

# [0.123.0](https://github.com/stuttgart-things/dagger/compare/v0.122.0...v0.123.0) (2026-08-21)


### Features

* **ansible,terraform:** bump to ansible 14.3.1 / terraform 1.15.9, fix CI engine pin ([#325](https://github.com/stuttgart-things/dagger/issues/325)) ([b3e5abd](https://github.com/stuttgart-things/dagger/commit/b3e5abd83a4afa80a0812d61cf32de2ed74975b6))

# [0.122.0](https://github.com/stuttgart-things/dagger/compare/v0.121.0...v0.122.0) (2026-08-16)


### Features

* **crossplane:** verify the rendered status against the XRD (Layer 4) ([#323](https://github.com/stuttgart-things/dagger/issues/323)) ([3f2e668](https://github.com/stuttgart-things/dagger/commit/3f2e66846162c7e7dc5c0b7a84b1276c56e18f9e)), closes [stuttgart-things/crossplane-configurations#283](https://github.com/stuttgart-things/crossplane-configurations/issues/283)

# [0.121.0](https://github.com/stuttgart-things/dagger/compare/v0.120.0...v0.121.0) (2026-07-28)


### Features

* **ansible:** accept a caller-supplied collection version ([#322](https://github.com/stuttgart-things/dagger/issues/322)) ([dc536d4](https://github.com/stuttgart-things/dagger/commit/dc536d40e6aa3af4923b3f4d027a3eb399c5e4a2)), closes [stuttgart-things/ansible#1043](https://github.com/stuttgart-things/ansible/issues/1043)

# [0.120.0](https://github.com/stuttgart-things/dagger/compare/v0.119.0...v0.120.0) (2026-07-28)


### Bug Fixes

* **ansible:** derive galaxy.yml metadata from collection.yaml ([#320](https://github.com/stuttgart-things/dagger/issues/320)) ([18aadb0](https://github.com/stuttgart-things/dagger/commit/18aadb07a89d2aa4f6f7d266a735ca2d729549bd)), closes [#34](https://github.com/stuttgart-things/dagger/issues/34) [#34](https://github.com/stuttgart-things/dagger/issues/34)
* **deps:** update dependency @semantic-release/changelog to v7 ([#319](https://github.com/stuttgart-things/dagger/issues/319)) ([8134533](https://github.com/stuttgart-things/dagger/commit/8134533215ea1ab21ff5b8d2a7725976979cf259))
* **deps:** update module github.com/99designs/gqlgen to v0.17.91 ([#305](https://github.com/stuttgart-things/dagger/issues/305)) ([e21c26f](https://github.com/stuttgart-things/dagger/commit/e21c26fd81bb988bfb95c7fc52ef6582a2c7dced))
* **deps:** update module github.com/99designs/gqlgen to v0.17.94 ([#314](https://github.com/stuttgart-things/dagger/issues/314)) ([8af0322](https://github.com/stuttgart-things/dagger/commit/8af03222aa4bedef9c8c81d11ed83c7b2b5d82d7))
* **deps:** update module github.com/dagger/otel-go to v1.43.0 ([#259](https://github.com/stuttgart-things/dagger/issues/259)) ([9afa3f6](https://github.com/stuttgart-things/dagger/commit/9afa3f6b991764cd9bd253b5fbaec44197004705))
* **deps:** update module go.opentelemetry.io/otel/sdk to v1.43.0 [security] ([#199](https://github.com/stuttgart-things/dagger/issues/199)) ([1a6ed14](https://github.com/stuttgart-things/dagger/commit/1a6ed14b5752343e9fffde7a588580f466203858))
* **deps:** update module golang.org/x/sync to v0.21.0 ([#307](https://github.com/stuttgart-things/dagger/issues/307)) ([d5e4e38](https://github.com/stuttgart-things/dagger/commit/d5e4e38e141a84cda7630d750f3014ae4121e186))
* **deps:** update module golang.org/x/sync to v0.22.0 ([#316](https://github.com/stuttgart-things/dagger/issues/316)) ([5e4f6ac](https://github.com/stuttgart-things/dagger/commit/5e4f6ac1c84ac741d2f326a47e1ff0787c11a0d8))
* **packer:** use POST for proxmox template rename ([#312](https://github.com/stuttgart-things/dagger/issues/312)) ([a1b245f](https://github.com/stuttgart-things/dagger/commit/a1b245fc3968acba0f3b94affb64fb9705228969))


### Features

* feat/update-readme-ansible-lic ([b3d915e](https://github.com/stuttgart-things/dagger/commit/b3d915e244a6c4a8f77ace34348c9e41cd4cca78))

# [0.119.0](https://github.com/stuttgart-things/dagger/compare/v0.118.1...v0.119.0) (2026-06-15)


### Features

* **linting:** bundle hadolint binary so the pre-commit hook works [#302](https://github.com/stuttgart-things/dagger/issues/302) ([36aa80f](https://github.com/stuttgart-things/dagger/commit/36aa80fa6fa4ae5b8b009aada7ed0556d3ac133d))

## [0.118.1](https://github.com/stuttgart-things/dagger/compare/v0.118.0...v0.118.1) (2026-06-09)


### Bug Fixes

* **crossplane:** run render Functions as Dagger services [#300](https://github.com/stuttgart-things/dagger/issues/300) ([0483584](https://github.com/stuttgart-things/dagger/commit/0483584c64a5c75cd9a94b4f5696929dcbb958c5))

# [0.118.0](https://github.com/stuttgart-things/dagger/compare/v0.117.0...v0.118.0) (2026-06-08)


### Bug Fixes

* **crossplane:** tolerate crossplane bucket's mismatched crank.sha256 [#295](https://github.com/stuttgart-things/dagger/issues/295) ([#298](https://github.com/stuttgart-things/dagger/issues/298)) ([e5d19ed](https://github.com/stuttgart-things/dagger/commit/e5d19edf2dc65958c51356996151d6b2c1b19704)), closes [#296](https://github.com/stuttgart-things/dagger/issues/296) [#291](https://github.com/stuttgart-things/dagger/issues/291) [#291](https://github.com/stuttgart-things/dagger/issues/291) [#291](https://github.com/stuttgart-things/dagger/issues/291)


### Features

* fix/crossplane-cli ([15d98b3](https://github.com/stuttgart-things/dagger/commit/15d98b3c262de63fc289d92267167bdd0f111d36))

# [0.117.0](https://github.com/stuttgart-things/dagger/compare/v0.116.0...v0.117.0) (2026-06-08)


### Bug Fixes

* **crossplane:** harden crossplane CLI install against flaky downloads ([#291](https://github.com/stuttgart-things/dagger/issues/291)) ([a5cfb42](https://github.com/stuttgart-things/dagger/commit/a5cfb42145f1e13f1da9c22ba83398642235c4bd))
* **crossplane:** pin crank CLI to v2.2.2 (render-compatible) [#295](https://github.com/stuttgart-things/dagger/issues/295) ([#296](https://github.com/stuttgart-things/dagger/issues/296)) ([29a1a17](https://github.com/stuttgart-things/dagger/commit/29a1a17d34788114c2d454b14fa57e4e422f46a3))
* **linting:** pin pre-commit base image to alpine:3.21 ([#292](https://github.com/stuttgart-things/dagger/issues/292)) ([69c7e74](https://github.com/stuttgart-things/dagger/commit/69c7e745bf31cd0b6eb703fe78e68dadf62b0058)), closes [#288](https://github.com/stuttgart-things/dagger/issues/288)
* pin unpinned alpine/redis base images in docker, sops, homerun ([#288](https://github.com/stuttgart-things/dagger/issues/288) follow-up) ([#293](https://github.com/stuttgart-things/dagger/issues/293)) ([08c52ab](https://github.com/stuttgart-things/dagger/commit/08c52ab261d28a900deca266076a22b0c1d0d6ea))


### Features

* feat/update-readme ([464b7c3](https://github.com/stuttgart-things/dagger/commit/464b7c389c69c0352eda03797fee33dd484346e3))

# [0.116.0](https://github.com/stuttgart-things/dagger/compare/v0.115.2...v0.116.0) (2026-06-03)


### Features

* **crossplane:** add PushPreview for anonymous ttl.sh preview packages ([#290](https://github.com/stuttgart-things/dagger/issues/290)) ([29b888c](https://github.com/stuttgart-things/dagger/commit/29b888c39d5448238f5031a485ccefe84526e139)), closes [#289](https://github.com/stuttgart-things/dagger/issues/289)

## [0.115.2](https://github.com/stuttgart-things/dagger/compare/v0.115.1...v0.115.2) (2026-05-29)


### Bug Fixes

* **crossplane:** supply EnvironmentConfigs to verify render ([#287](https://github.com/stuttgart-things/dagger/issues/287)) ([eaba3ea](https://github.com/stuttgart-things/dagger/commit/eaba3eafcd7f33dbc437340530fb1d24a1a40c9d))

## [0.115.1](https://github.com/stuttgart-things/dagger/compare/v0.115.0...v0.115.1) (2026-05-29)


### Bug Fixes

* **crossplane:** skip missing CRD schemas in verify Layer 3 ([#286](https://github.com/stuttgart-things/dagger/issues/286)) ([acac7c5](https://github.com/stuttgart-things/dagger/commit/acac7c5c31469cc670e3e151e8d72e108c320b7b))

# [0.115.0](https://github.com/stuttgart-things/dagger/compare/v0.114.0...v0.115.0) (2026-05-28)


### Features

* **ci:** add .golangci.yml and wire into per-module CI ([#274](https://github.com/stuttgart-things/dagger/issues/274)) ([bda97c9](https://github.com/stuttgart-things/dagger/commit/bda97c9eefa53163661fb7c18df36b2eae9af2c7)), closes [#262](https://github.com/stuttgart-things/dagger/issues/262) [#262](https://github.com/stuttgart-things/dagger/issues/262)
* **ci:** add per-module PR test workflow ([#273](https://github.com/stuttgart-things/dagger/issues/273)) ([dd58cae](https://github.com/stuttgart-things/dagger/commit/dd58cae14d70133e8bad89336f0bbb31074a1174)), closes [#262](https://github.com/stuttgart-things/dagger/issues/262)
* **crossplane:** add Verify for offline Configuration checks ([#278](https://github.com/stuttgart-things/dagger/issues/278)) ([210c6e0](https://github.com/stuttgart-things/dagger/commit/210c6e0cd6d876a5d4f37637807c4bf589335556)), closes [#277](https://github.com/stuttgart-things/dagger/issues/277)
* feat/add-update-vault-module ([ac9631e](https://github.com/stuttgart-things/dagger/commit/ac9631ee207cfcaddb41894a4e6a70b284ec293d))
* **vault:** extract shared AppRole env helper module ([#281](https://github.com/stuttgart-things/dagger/issues/281)) ([8f38d23](https://github.com/stuttgart-things/dagger/commit/8f38d238594cbdfb389ec25040f433add08f81b9)), closes [#264](https://github.com/stuttgart-things/dagger/issues/264) [#262](https://github.com/stuttgart-things/dagger/issues/262)

# [0.114.0](https://github.com/stuttgart-things/dagger/compare/v0.113.0...v0.114.0) (2026-05-18)


### Features

* fix/kcl-render ([0396d77](https://github.com/stuttgart-things/dagger/commit/0396d77dc11c6a1e5484ecfc9620869375591d49))

# [0.113.0](https://github.com/stuttgart-things/dagger/compare/v0.112.1...v0.113.0) (2026-05-14)


### Features

* feat/add-slidev-export ([35150a0](https://github.com/stuttgart-things/dagger/commit/35150a04a8b968dfb94d2d16eb49407b6430cb61))

## [0.112.1](https://github.com/stuttgart-things/dagger/compare/v0.112.0...v0.112.1) (2026-05-10)


### Bug Fixes

* **kubernetes:** set KUBECONFIG env var alongside the mount ([#268](https://github.com/stuttgart-things/dagger/issues/268)) ([1040fa8](https://github.com/stuttgart-things/dagger/commit/1040fa84923320712ac5b367dab7a1c70f5ae629)), closes [stuttgart-things/blueprints#165](https://github.com/stuttgart-things/blueprints/issues/165)

# [0.112.0](https://github.com/stuttgart-things/dagger/compare/v0.111.0...v0.112.0) (2026-05-10)


### Bug Fixes

* **git:** cache-bust gh repo clone to avoid stale origin HEAD ([#267](https://github.com/stuttgart-things/dagger/issues/267)) ([80d9dee](https://github.com/stuttgart-things/dagger/commit/80d9deea6ba19bef24fa36e1ee0a48bb3baf3ecd)), closes [blueprints#158](https://github.com/blueprints/issues/158)


### Features

* align all modules to dagger engine + sdk v0.20.8 ([6402b60](https://github.com/stuttgart-things/dagger/commit/6402b60305858ffa27ab9ce74f0ca3d210bd00b8)), closes [#262](https://github.com/stuttgart-things/dagger/issues/262)
* pin every module's go.mod to go 1.26.0 ([#266](https://github.com/stuttgart-things/dagger/issues/266)) ([0a01b0c](https://github.com/stuttgart-things/dagger/commit/0a01b0c9fe71410daa2e7f0463da2acd7efccc2f)), closes [#262](https://github.com/stuttgart-things/dagger/issues/262)

# [0.111.0](https://github.com/stuttgart-things/dagger/compare/v0.110.0...v0.111.0) (2026-05-09)


### Features

* feat/add-slidev ([1905c7c](https://github.com/stuttgart-things/dagger/commit/1905c7c2a913db18c0c69295e55f110bccba8c63))
* **kcl:** add render-install-yaml for one-shot kubectl apply ([71f480d](https://github.com/stuttgart-things/dagger/commit/71f480dc5edb656e9afa96d86f234ebd154737b8))
* **slidev:** add module for scaffolding, serving, and building decks ([3629e13](https://github.com/stuttgart-things/dagger/commit/3629e13142edfd5815b7de5eb51e204d80499a22))

# [0.110.0](https://github.com/stuttgart-things/dagger/compare/v0.109.0...v0.110.0) (2026-04-27)


### Features

* fix/update-gi ([830affb](https://github.com/stuttgart-things/dagger/commit/830affba4b63e75178f5d02265ca18dbf982fd21))

# [0.109.0](https://github.com/stuttgart-things/dagger/compare/v0.108.0...v0.109.0) (2026-04-26)


### Features

* fix/ansible-gh-release-name ([9b48ad6](https://github.com/stuttgart-things/dagger/commit/9b48ad6abc2d4fdf22b8d0da1bd3712609280fd9))

# [0.108.0](https://github.com/stuttgart-things/dagger/compare/v0.107.1...v0.108.0) (2026-04-26)


### Features

* ffix/gh-release ([72a314e](https://github.com/stuttgart-things/dagger/commit/72a314eb7fef7789d1b00cf6453f2b979fe8df36))

## [0.107.1](https://github.com/stuttgart-things/dagger/compare/v0.107.0...v0.107.1) (2026-04-26)


### Bug Fixes

* **ansible:** pin gh dep to gh/v0.11.0 to fix apko cache permission error ([fe9c3ec](https://github.com/stuttgart-things/dagger/commit/fe9c3ec5464c44c0c057efbdba5eb137a921b709))
* fix/gh-release-apko-cache ([5b3f51f](https://github.com/stuttgart-things/dagger/commit/5b3f51f06e96b31f2536e86492c81317636dbc1f))

# [0.107.0](https://github.com/stuttgart-things/dagger/compare/v0.106.0...v0.107.0) (2026-04-25)


### Features

* feat/add-argoc-clusterbook ([3f0c489](https://github.com/stuttgart-things/dagger/commit/3f0c489c02012933b276007e11f4fe47f9bffc7b))

# [0.106.0](https://github.com/stuttgart-things/dagger/compare/v0.105.0...v0.106.0) (2026-04-25)


### Features

* feat/rework-packer-proxmox ([a2f9487](https://github.com/stuttgart-things/dagger/commit/a2f948768c932003a68d9f497014c4b3a53ff5ae))

# [0.105.0](https://github.com/stuttgart-things/dagger/compare/v0.104.0...v0.105.0) (2026-04-25)


### Bug Fixes

* **helm:** bump helmfile/polaris/kubeconform/conftest/vals ([#240](https://github.com/stuttgart-things/dagger/issues/240)) ([54f213c](https://github.com/stuttgart-things/dagger/commit/54f213c60643a3525f7b807b1757ef432a514213)), closes [#239](https://github.com/stuttgart-things/dagger/issues/239)
* **helm:** resolve latent issues in push/validate/render-helmfile ([#244](https://github.com/stuttgart-things/dagger/issues/244)) ([2649dd4](https://github.com/stuttgart-things/dagger/commit/2649dd406e58264e4eda5213a72be2ede04e0aa7)), closes [#239](https://github.com/stuttgart-things/dagger/issues/239)


### Features

* feat/release-helm-upgrade ([da1d373](https://github.com/stuttgart-things/dagger/commit/da1d373f6a848fc050242debbb4617cf9e38620d))
* **helm:** add Version, Test, Diff + lifecycle flags on Execute ([#245](https://github.com/stuttgart-things/dagger/issues/245)) ([67b938c](https://github.com/stuttgart-things/dagger/commit/67b938cb09c5250293326ea8a8270ab03b979c0d)), closes [#242](https://github.com/stuttgart-things/dagger/issues/242) [#239](https://github.com/stuttgart-things/dagger/issues/239)
* **helm:** bump helm to v4.1.4 ([#241](https://github.com/stuttgart-things/dagger/issues/241)) ([cfe31f1](https://github.com/stuttgart-things/dagger/commit/cfe31f1130cd22f740d03b1c5856cff47f9d7cad)), closes [#239](https://github.com/stuttgart-things/dagger/issues/239)

# [0.104.0](https://github.com/stuttgart-things/dagger/compare/v0.103.0...v0.104.0) (2026-04-25)


### Features

* feat/update-helm-verify ([b624929](https://github.com/stuttgart-things/dagger/commit/b624929956e976947bb6d0e60b33c5a71e804bbb))

# [0.102.0](https://github.com/stuttgart-things/dagger/compare/v0.101.0...v0.102.0) (2026-04-24)


### Features

* feat/add-argocd-verify ([cc1e4a1](https://github.com/stuttgart-things/dagger/commit/cc1e4a1bd2c9f6c3d70821dbbbe5591730328626))

# [0.101.0](https://github.com/stuttgart-things/dagger/compare/v0.100.0...v0.101.0) (2026-04-23)


### Features

* feat/update-packer ([1311958](https://github.com/stuttgart-things/dagger/commit/1311958ac582bafe82c05000db0bcd13c56116e6))

# [0.100.0](https://github.com/stuttgart-things/dagger/compare/v0.99.0...v0.100.0) (2026-04-23)


### Features

* feat/add-argocd-lint ([a2d1617](https://github.com/stuttgart-things/dagger/commit/a2d16171b8def17d5ac5d1bf0e3bd0d82983d2b7))
* **flux:** add module for building and pushing OCI artifacts ([f11fc6d](https://github.com/stuttgart-things/dagger/commit/f11fc6deefc3a0b20b1d2d2058aadd0dd548879a))

# [0.99.0](https://github.com/stuttgart-things/dagger/compare/v0.98.0...v0.99.0) (2026-04-22)


### Features

* feat/helm-kubeconform ([3f6e010](https://github.com/stuttgart-things/dagger/commit/3f6e01093841b31efa156220eee97b57e18847ac))

# [0.98.0](https://github.com/stuttgart-things/dagger/compare/v0.97.0...v0.98.0) (2026-04-19)


### Features

* feat/rewrite-argocd-module ([3589aa6](https://github.com/stuttgart-things/dagger/commit/3589aa61af02c926947a678f6b8d86dab1f3e2ab))

# [0.97.0](https://github.com/stuttgart-things/dagger/compare/v0.96.0...v0.97.0) (2026-04-17)


### Features

* feat/fix-argo-cluster ([2ab8663](https://github.com/stuttgart-things/dagger/commit/2ab8663a22291d2281d5f495c346f0c890dc8365))

# [0.96.0](https://github.com/stuttgart-things/dagger/compare/v0.95.0...v0.96.0) (2026-04-17)


### Features

* feat/add-argocd-app ([a17aabb](https://github.com/stuttgart-things/dagger/commit/a17aabb396cbc6fdc3573965318a212e0726bab4))

# [0.95.0](https://github.com/stuttgart-things/dagger/compare/v0.94.0...v0.95.0) (2026-04-17)


### Features

* feat/add-argocd ([85aad89](https://github.com/stuttgart-things/dagger/commit/85aad8987cc47e4de9044230d74dbca110a03f4f))

# [0.94.0](https://github.com/stuttgart-things/dagger/compare/v0.93.1...v0.94.0) (2026-04-16)


### Features

* feat/add-oci ([bda2292](https://github.com/stuttgart-things/dagger/commit/bda2292119da53d9b5f751da264b65693487adb0))

## [0.93.1](https://github.com/stuttgart-things/dagger/compare/v0.93.0...v0.93.1) (2026-04-13)


### Bug Fixes

* **kcl:** rename workspace flag to subpath to avoid collision ([85a1431](https://github.com/stuttgart-things/dagger/commit/85a143196b649cc657e942b2af47a2b1ef486023))

# [0.93.0](https://github.com/stuttgart-things/dagger/compare/v0.92.1...v0.93.0) (2026-04-13)


### Features

* feat/add-workspace-kcl-parameter ([8a96e63](https://github.com/stuttgart-things/dagger/commit/8a96e63e2635ced1bd3eff7251f79fc69cc77012))

## [0.92.1](https://github.com/stuttgart-things/dagger/compare/v0.92.0...v0.92.1) (2026-04-13)


### Bug Fixes

* **kcl:** skip post-processor for multi-document YAML output ([2f4d8d0](https://github.com/stuttgart-things/dagger/commit/2f4d8d085e64b60629221d8b2c4c9560d8372515))

# [0.92.0](https://github.com/stuttgart-things/dagger/compare/v0.91.0...v0.92.0) (2026-04-13)


### Features

* feat/update-packer-module ([fd6c88b](https://github.com/stuttgart-things/dagger/commit/fd6c88bb127c260f2be463a4cda792ae92e0528b))
* main ([a37b8ba](https://github.com/stuttgart-things/dagger/commit/a37b8ba0a47dd8afd63433a43d0008678e9efb8d))

# [0.91.0](https://github.com/stuttgart-things/dagger/compare/v0.90.3...v0.91.0) (2026-04-06)


### Features

* fix/update-tf-output ([3a5c456](https://github.com/stuttgart-things/dagger/commit/3a5c4567a9be029363f05f1d9115a473b51b4449))

## [0.90.3](https://github.com/stuttgart-things/dagger/compare/v0.90.2...v0.90.3) (2026-04-06)


### Bug Fixes

* fix/tf-module ([d40a4df](https://github.com/stuttgart-things/dagger/commit/d40a4df9aa5c878dbbec3442c5b18ebc3dbb63b3))

## [0.90.2](https://github.com/stuttgart-things/dagger/compare/v0.90.1...v0.90.2) (2026-04-06)


### Bug Fixes

* fix/update-tf-module ([07e43c7](https://github.com/stuttgart-things/dagger/commit/07e43c7fe6abcd1ed731ec551d3c53d93429e4b7))

## [0.90.1](https://github.com/stuttgart-things/dagger/compare/v0.90.0...v0.90.1) (2026-03-31)


### Bug Fixes

* **docker:** remove disaster37/dagger-library-go dependency ([bc06961](https://github.com/stuttgart-things/dagger/commit/bc06961d6f4ca1fcec467da2b10fe0d6e442b0f3))
* fix/remove-unsued-import ([6bf6ac5](https://github.com/stuttgart-things/dagger/commit/6bf6ac5e916df84c1e4f39f4aca2e6a2b48c194d))

# [0.90.0](https://github.com/stuttgart-things/dagger/compare/v0.89.0...v0.90.0) (2026-03-31)


### Features

* fix/update-docker-dagger-deps ([3d07d8d](https://github.com/stuttgart-things/dagger/commit/3d07d8da7b6b45782c7f3ab32453772c7efce4dc))

# [0.89.0](https://github.com/stuttgart-things/dagger/compare/v0.88.0...v0.89.0) (2026-03-31)


### Bug Fixes

* use -F for boolean force param in gh api PATCH ([459c433](https://github.com/stuttgart-things/dagger/commit/459c43343ea4e1cdc1c5c167897274fa6e14af2c))


### Features

* feat/update-dagger-module-versions ([e1fe05e](https://github.com/stuttgart-things/dagger/commit/e1fe05eddd0aea4600cea1c07796b4eda8dace64))

# [0.88.0](https://github.com/stuttgart-things/dagger/compare/v0.87.1...v0.88.0) (2026-03-30)


### Bug Fixes

* use govc vm.markasvm to convert template before delete ([172715c](https://github.com/stuttgart-things/dagger/commit/172715c9d368013a9af9b72b251480e65b3b554a))


### Features

* fix/packer-delete-templarte ([75f68db](https://github.com/stuttgart-things/dagger/commit/75f68db1f96b437c0751d4d7eab24af72557e803))

## [0.87.1](https://github.com/stuttgart-things/dagger/compare/v0.87.0...v0.87.1) (2026-03-28)


### Bug Fixes

* **git:** make CreateGithubBranch idempotent ([24bd060](https://github.com/stuttgart-things/dagger/commit/24bd060ae515ef151ec0232885940f3230daa583))

# [0.87.0](https://github.com/stuttgart-things/dagger/compare/v0.86.0...v0.87.0) (2026-03-27)


### Bug Fixes

* **git:** use GH_TOKEN instead of GITHUB_TOKEN for gh CLI auth ([ba2ef5f](https://github.com/stuttgart-things/dagger/commit/ba2ef5fa4d1f7aa10b3430b4e09ad42db9f3b785)), closes [#206](https://github.com/stuttgart-things/dagger/issues/206)


### Features

* feat/update-git-readme ([26e880d](https://github.com/stuttgart-things/dagger/commit/26e880d2df8c8711fda9ffd08c827c8925cd422c))
* **git:** merge examples.md into README with correct function names ([ed679fa](https://github.com/stuttgart-things/dagger/commit/ed679faeb13d79a6516af8c255da5ba9f67b3dd2))

# [0.86.0](https://github.com/stuttgart-things/dagger/compare/v0.85.0...v0.86.0) (2026-03-17)


### Features

* add reusable Python Dagger module ([36e93d7](https://github.com/stuttgart-things/dagger/commit/36e93d79d2959c632b60ef95a5ccf5a14c1d5af4))
* feat/add-pythin-module ([3985651](https://github.com/stuttgart-things/dagger/commit/39856514a57df01d7c25bb932f7443716a5b9b4e))

# [0.85.0](https://github.com/stuttgart-things/dagger/compare/v0.84.0...v0.85.0) (2026-03-14)


### Features

* feat/add-clusterbook ([ee59857](https://github.com/stuttgart-things/dagger/commit/ee59857c367764124e1979a9781fead7592de575))

# [0.84.0](https://github.com/stuttgart-things/dagger/compare/v0.83.0...v0.84.0) (2026-03-04)


### Features

* ffeat/add-jmspath ([218fa11](https://github.com/stuttgart-things/dagger/commit/218fa111396d827fb1384bd722ef1cdc2d00fc5b))

## [0.82.1](https://github.com/stuttgart-things/dagger/compare/v0.82.0...v0.82.1) (2026-03-01)


### Bug Fixes

* configure git remote with token for semantic-release push ([e3ddf12](https://github.com/stuttgart-things/dagger/commit/e3ddf128b6ba91e74c1fcd1ad53227444cf2bca7))

# [0.82.0](https://github.com/stuttgart-things/dagger/compare/v0.81.0...v0.82.0) (2026-03-01)


### Features

* feat/add-kustomize-kcl ([c8d2a01](https://github.com/stuttgart-things/dagger/commit/c8d2a01521d4869b796aad524083b8632913162f))

# [0.81.0](https://github.com/stuttgart-things/dagger/compare/v0.80.0...v0.81.0) (2026-02-18)


### Features

* feat/add-gh-pr-list ([a507722](https://github.com/stuttgart-things/dagger/commit/a5077228d69434ffaef979b487fb8605bb45b9c0))

# [0.80.0](https://github.com/stuttgart-things/dagger/compare/v0.79.0...v0.80.0) (2026-02-17)


### Features

* feat/add-auto-lint ([8a149b3](https://github.com/stuttgart-things/dagger/commit/8a149b33c0716dbca10169dc538830de4824d0d8))

# [0.79.0](https://github.com/stuttgart-things/dagger/compare/v0.78.0...v0.79.0) (2026-02-09)


### Features

* feat/update-tf-module ([30226f9](https://github.com/stuttgart-things/dagger/commit/30226f9a1d8f664921f58e6bf83c283af22b28be))

# [0.78.0](https://github.com/stuttgart-things/dagger/compare/v0.77.0...v0.78.0) (2026-02-08)


### Features

* feat/add-tf-s3-vars ([b90d322](https://github.com/stuttgart-things/dagger/commit/b90d32257357cf465a1b3a65465813ca0199638d))

# [0.77.0](https://github.com/stuttgart-things/dagger/compare/v0.76.0...v0.77.0) (2026-02-01)


### Features

* feat/rework-crane-readme ([ce83a19](https://github.com/stuttgart-things/dagger/commit/ce83a19daa6aa731a09bcff38f3b7ffd449288ad))

# [0.76.0](https://github.com/stuttgart-things/dagger/compare/v0.75.0...v0.76.0) (2026-01-30)


### Features

* feat/fix-kcl-render ([16d36e3](https://github.com/stuttgart-things/dagger/commit/16d36e334c099f8afa9a9bb6bcd8601191eba885))

# [0.75.0](https://github.com/stuttgart-things/dagger/compare/v0.74.0...v0.75.0) (2026-01-30)


### Features

* fix/update-sops-module ([ea1913b](https://github.com/stuttgart-things/dagger/commit/ea1913b06608c4d87eb8256b3166b4ff7153d9eb))

# [0.74.0](https://github.com/stuttgart-things/dagger/compare/v0.73.0...v0.74.0) (2026-01-27)


### Features

* fix/repair-kcl-params ([a77ebf6](https://github.com/stuttgart-things/dagger/commit/a77ebf640c296e47f89d426e9ac2c294690c6fe7))

# [0.73.0](https://github.com/stuttgart-things/dagger/compare/v0.72.0...v0.73.0) (2026-01-26)


### Features

* feat/update-sops.module ([65148b9](https://github.com/stuttgart-things/dagger/commit/65148b92f952c7fa225d70368d679e6a64c38ffe))

# [0.72.0](https://github.com/stuttgart-things/dagger/compare/v0.71.0...v0.72.0) (2026-01-26)


### Features

* feat/add-slide-ordering ([aa33935](https://github.com/stuttgart-things/dagger/commit/aa3393593f04d4ad49010751abd7097d5b701608))

# [0.71.0](https://github.com/stuttgart-things/dagger/compare/v0.70.0...v0.71.0) (2026-01-12)


### Features

* feat/update-go-,odule ([b542aeb](https://github.com/stuttgart-things/dagger/commit/b542aebebc1879cfcc433524862fc8ea869cc61c))

# [0.70.0](https://github.com/stuttgart-things/dagger/compare/v0.69.0...v0.70.0) (2026-01-03)


### Features

* fix/kubernetes-command-failed ([ab4cbd4](https://github.com/stuttgart-things/dagger/commit/ab4cbd438cc94fac3855072864cb188cf5ec4344))

# [0.69.0](https://github.com/stuttgart-things/dagger/compare/v0.68.0...v0.69.0) (2026-01-03)


### Features

* feat/add-mardown-merge ([d69e6db](https://github.com/stuttgart-things/dagger/commit/d69e6dbebdc3af06842add829117ea27236a4f9f))

# [0.68.0](https://github.com/stuttgart-things/dagger/compare/v0.67.0...v0.68.0) (2026-01-02)


### Features

* feat/add-get-resource-status ([5ebaecd](https://github.com/stuttgart-things/dagger/commit/5ebaecd82889dc072149c9401924f04c18a34aca))

# [0.67.0](https://github.com/stuttgart-things/dagger/compare/v0.66.0...v0.67.0) (2026-01-02)


### Features

* feat/add-jq-yq-kubernetes ([4d9409f](https://github.com/stuttgart-things/dagger/commit/4d9409f750782c54978b87515d4800f4d909b6ee))

# [0.66.0](https://github.com/stuttgart-things/dagger/compare/v0.65.0...v0.66.0) (2026-01-02)


### Features

* feat/add-kubeconfig-file-creation ([ef93898](https://github.com/stuttgart-things/dagger/commit/ef938987163f4b4905399ff9c39eee9d241e256f))

# [0.65.0](https://github.com/stuttgart-things/dagger/compare/v0.64.0...v0.65.0) (2026-01-02)


### Features

* fix/kcl-run-format ([3aae30c](https://github.com/stuttgart-things/dagger/commit/3aae30c38b6d9a51f41717c839c7f13a075324cf))

# [0.64.0](https://github.com/stuttgart-things/dagger/compare/v0.63.0...v0.64.0) (2025-12-29)


### Features

* feat/enable-server-side-apply ([ec8f672](https://github.com/stuttgart-things/dagger/commit/ec8f672ae38e9a763fe84b8d97ebcff26437ab20))

# [0.63.0](https://github.com/stuttgart-things/dagger/compare/v0.62.0...v0.63.0) (2025-12-25)


### Features

* fix/fix-render-include ([8ab4f1f](https://github.com/stuttgart-things/dagger/commit/8ab4f1ff08f8118b79ebe8d1f2097b7e676f4638))

# [0.62.0](https://github.com/stuttgart-things/dagger/compare/v0.61.0...v0.62.0) (2025-12-25)


### Features

* feat/add-goreleaser-go ([b0082f1](https://github.com/stuttgart-things/dagger/commit/b0082f1fc34bce00a5e8a9b7afa80116b59fb5f5))

# [0.61.0](https://github.com/stuttgart-things/dagger/compare/v0.60.0...v0.61.0) (2025-12-24)


### Features

* feat/add-inline-templating ([fb29c85](https://github.com/stuttgart-things/dagger/commit/fb29c8507c815fe2dd5d8668e13acee755218402))

# [0.60.0](https://github.com/stuttgart-things/dagger/compare/v0.59.0...v0.60.0) (2025-12-22)


### Features

* feat/add-xrd-creation ([2c709e3](https://github.com/stuttgart-things/dagger/commit/2c709e3d92e458e56e482a8d63e3299bc7f0faf8))

# [0.59.0](https://github.com/stuttgart-things/dagger/compare/v0.58.0...v0.59.0) (2025-12-21)


### Features

* feat/add-push ([48bfdae](https://github.com/stuttgart-things/dagger/commit/48bfdae50fd079a5d920cd9c663cb774ed00c1e1))

# [0.58.0](https://github.com/stuttgart-things/dagger/compare/v0.57.0...v0.58.0) (2025-12-21)


### Features

* feat/update-crossplane-base ([d384cf5](https://github.com/stuttgart-things/dagger/commit/d384cf59efeff918b2a69b5162508813c94242c7))

# [0.57.0](https://github.com/stuttgart-things/dagger/compare/v0.56.0...v0.57.0) (2025-12-17)


### Features

* feat/add-kubectl-kustomize ([9271c36](https://github.com/stuttgart-things/dagger/commit/9271c367a234156dc3e18fdb8a0e19425d404dd2))

# [0.56.0](https://github.com/stuttgart-things/dagger/compare/v0.55.0...v0.56.0) (2025-12-17)


### Features

* feat/add-kcl-format-option ([52828fd](https://github.com/stuttgart-things/dagger/commit/52828fdd0fc4bcfb0d315579e5db0ebf440ab93a))

# [0.55.0](https://github.com/stuttgart-things/dagger/compare/v0.54.1...v0.55.0) (2025-12-16)


### Features

* feat/add-helmfile-params ([2900d8f](https://github.com/stuttgart-things/dagger/commit/2900d8f8246d3e35e5a2311b0167eaac3475f8cf))

## [0.54.1](https://github.com/stuttgart-things/dagger/compare/v0.54.0...v0.54.1) (2025-12-14)


### Bug Fixes

* fix/add-jq-kcl ([5322d95](https://github.com/stuttgart-things/dagger/commit/5322d9563ada70bf25eff6461951ec30f83c11da))

# [0.54.0](https://github.com/stuttgart-things/dagger/compare/v0.53.0...v0.54.0) (2025-12-11)


### Features

* feat/add-varsfile-kcl ([0805bd3](https://github.com/stuttgart-things/dagger/commit/0805bd30ad1314bab86fae8c4463d7f27fd3cc6f))

# [0.53.0](https://github.com/stuttgart-things/dagger/compare/v0.52.0...v0.53.0) (2025-12-03)


### Features

* fix/helm-apply ([f2a254e](https://github.com/stuttgart-things/dagger/commit/f2a254efd574368dcf297a3471e3592a28d1894b))

# [0.52.0](https://github.com/stuttgart-things/dagger/compare/v0.51.0...v0.52.0) (2025-12-03)


### Features

* feat/add-helm-apply ([bea4d0b](https://github.com/stuttgart-things/dagger/commit/bea4d0b5e559d319019d0e444098371ecaa6ce87))

# [0.51.0](https://github.com/stuttgart-things/dagger/compare/v0.50.1...v0.51.0) (2025-12-02)


### Features

* feat/add-apk-image-mirror ([56af0cf](https://github.com/stuttgart-things/dagger/commit/56af0cf5b6acea7f8fe263c09eab96c8354e16c2))

## [0.50.1](https://github.com/stuttgart-things/dagger/compare/v0.50.0...v0.50.1) (2025-12-01)


### Bug Fixes

* fix/gh-clone ([eff18a1](https://github.com/stuttgart-things/dagger/commit/eff18a19cae8c0c1c1d5aad7a8cc495f445a6a2e))

# [0.50.0](https://github.com/stuttgart-things/dagger/compare/v0.49.11...v0.50.0) (2025-12-01)


### Features

* feat/update-kcl-run ([dc0f7fc](https://github.com/stuttgart-things/dagger/commit/dc0f7fc92fa3e9124337bca4f7a7144fd3dddee2))

## [0.49.11](https://github.com/stuttgart-things/dagger/compare/v0.49.10...v0.49.11) (2025-11-30)


### Bug Fixes

* fix/branch-pr ([cffcab7](https://github.com/stuttgart-things/dagger/commit/cffcab797c82cb55421e46def3027e1f3620b04a))

## [0.49.8](https://github.com/stuttgart-things/dagger/compare/v0.49.7...v0.49.8) (2025-11-29)


### Bug Fixes

* fix/git-clone ([34d449f](https://github.com/stuttgart-things/dagger/commit/34d449f45589d83c0ecda526aff516fa84e488b3))

## [0.49.7](https://github.com/stuttgart-things/dagger/compare/v0.49.6...v0.49.7) (2025-11-29)


### Bug Fixes

* fix/clone-test-again ([be088d5](https://github.com/stuttgart-things/dagger/commit/be088d543aecd3aabddf2b99211e074e9cb6355d))

## [0.49.6](https://github.com/stuttgart-things/dagger/compare/v0.49.5...v0.49.6) (2025-11-29)


### Bug Fixes

* fix/update-add-folder-to-branch ([cf36ca8](https://github.com/stuttgart-things/dagger/commit/cf36ca8927c8954022f47a13b25b970aaa8224e2))

## [0.49.5](https://github.com/stuttgart-things/dagger/compare/v0.49.4...v0.49.5) (2025-11-29)


### Bug Fixes

* fix/clone-again ([88c2c9a](https://github.com/stuttgart-things/dagger/commit/88c2c9a75107d53db2f7dbc3acebc1350950dd75))

## [0.49.4](https://github.com/stuttgart-things/dagger/compare/v0.49.3...v0.49.4) (2025-11-29)


### Bug Fixes

* fix/gitclonje ([68a55a4](https://github.com/stuttgart-things/dagger/commit/68a55a403c3e0cf6d2ae77cedd752316e9defda0))

## [0.49.3](https://github.com/stuttgart-things/dagger/compare/v0.49.2...v0.49.3) (2025-11-29)


### Bug Fixes

* fix/update-git-clone ([f7f2655](https://github.com/stuttgart-things/dagger/commit/f7f2655fa1466c6ab90cf29d215e82c90e48ffb9))
* use filename from input ([aa44ed1](https://github.com/stuttgart-things/dagger/commit/aa44ed1f8e4eac355e21e84f4154fe81b4785ebb))

## [0.49.2](https://github.com/stuttgart-things/dagger/compare/v0.49.1...v0.49.2) (2025-11-25)


### Bug Fixes

* fix/srx-nil-templating ([94c5fd7](https://github.com/stuttgart-things/dagger/commit/94c5fd7840b7a1b91e528f54369c7888c67db35b))

## [0.49.1](https://github.com/stuttgart-things/dagger/compare/v0.49.0...v0.49.1) (2025-11-25)


### Bug Fixes

* fix/remove-sry-mandatory-from-file-renderung ([c3cbd53](https://github.com/stuttgart-things/dagger/commit/c3cbd530a24fb4a4e888572ee955990e2951ad1e))

# [0.49.0](https://github.com/stuttgart-things/dagger/compare/v0.48.0...v0.49.0) (2025-11-25)


### Features

* feat/add-hhtps-file-templating-download-func ([dde5f6e](https://github.com/stuttgart-things/dagger/commit/dde5f6e03c1bd349edc645f1ad69d6e07dfdb709))

# [0.48.0](https://github.com/stuttgart-things/dagger/compare/v0.47.0...v0.48.0) (2025-11-24)


### Features

* feat/add-template-config ([7d21f9f](https://github.com/stuttgart-things/dagger/commit/7d21f9f1fe0ece7a77da6779395ed28cdbf4f4fd))

# [0.47.0](https://github.com/stuttgart-things/dagger/compare/v0.46.0...v0.47.0) (2025-11-24)


### Features

* feat/add-renovate-module ([0bf4d42](https://github.com/stuttgart-things/dagger/commit/0bf4d4209db9b4a611839dbebb5a19c2cd6bfa99))

# [0.46.0](https://github.com/stuttgart-things/dagger/compare/v0.45.0...v0.46.0) (2025-11-23)


### Features

* fix/update-template-rendering ([d82c162](https://github.com/stuttgart-things/dagger/commit/d82c16228703e461e93e8c68bec8b7fe339a22c3))

# [0.45.0](https://github.com/stuttgart-things/dagger/compare/v0.44.0...v0.45.0) (2025-11-23)


### Features

* feat/add-branch-creation ([d55c1d2](https://github.com/stuttgart-things/dagger/commit/d55c1d2c0de2e6213d2efd25836aaf0ecc94ac52))

# [0.44.0](https://github.com/stuttgart-things/dagger/compare/v0.43.0...v0.44.0) (2025-11-22)


### Features

* feat/add-vmware-network-datastore-infor ([1866f9c](https://github.com/stuttgart-things/dagger/commit/1866f9ce186c7e9015f17b534b7a2bd5bd48f8f4))

# [0.43.0](https://github.com/stuttgart-things/dagger/compare/v0.42.0...v0.43.0) (2025-11-22)


### Features

* feat/add-templating-module ([89704d8](https://github.com/stuttgart-things/dagger/commit/89704d847bcbcbefc8ac5e14abb3ebfbe495aeea))

# [0.42.0](https://github.com/stuttgart-things/dagger/compare/v0.41.0...v0.42.0) (2025-11-18)


### Features

* fix/homerun-test-func ([188c3f5](https://github.com/stuttgart-things/dagger/commit/188c3f5ff009e7fd762403661297af0b7f067f42))

# [0.41.0](https://github.com/stuttgart-things/dagger/compare/v0.40.0...v0.41.0) (2025-11-18)


### Features

* feat/add-homerun-ci-module ([4fdff76](https://github.com/stuttgart-things/dagger/commit/4fdff76af64cde6cbfd25837ac6dcfe8e7667bcd))

# [0.40.0](https://github.com/stuttgart-things/dagger/compare/v0.39.0...v0.40.0) (2025-11-17)


### Features

* fix/enable-all-namespace-helm-config ([498942c](https://github.com/stuttgart-things/dagger/commit/498942c3f8a4d34fe048a5eb78dd9bad48e574fe))

# [0.39.0](https://github.com/stuttgart-things/dagger/compare/v0.38.1...v0.39.0) (2025-11-16)


### Features

* feat/add-talk-with-k8s ([28f6663](https://github.com/stuttgart-things/dagger/commit/28f66632dc1f7bc1608e8b0e55654357130a718a))

## [0.38.1](https://github.com/stuttgart-things/dagger/compare/v0.38.0...v0.38.1) (2025-11-12)


### Bug Fixes

* fix/docker-version ([229900d](https://github.com/stuttgart-things/dagger/commit/229900dce81d0467d2b601b9eab9faf63c379fe0))

# [0.38.0](https://github.com/stuttgart-things/dagger/compare/v0.37.0...v0.38.0) (2025-11-12)


### Features

* feat/add-pre-commit ([1e65767](https://github.com/stuttgart-things/dagger/commit/1e657670676477b95c1d3b84c67c520f5f5cd2f8))
* feat/update-golang-version ([33ad62f](https://github.com/stuttgart-things/dagger/commit/33ad62f27526cb4755c93e40bf51a33cf39de4e2))
* main ([83b7a7f](https://github.com/stuttgart-things/dagger/commit/83b7a7fc2b6b996a6172592474f31ba934a2ea9f))

# [0.37.0](https://github.com/stuttgart-things/dagger/compare/v0.36.0...v0.37.0) (2025-10-28)


### Features

* feat/add-github-issue-creation ([6c10414](https://github.com/stuttgart-things/dagger/commit/6c10414079d269d5b7803306f5c4cdfa87c7d5c9))
* feat/add-kcl-push ([0005251](https://github.com/stuttgart-things/dagger/commit/00052518abd1835b441ac23a7bb1be22003c94b5))
* fix/remove-node-modules ([6565383](https://github.com/stuttgart-things/dagger/commit/65653833e33f646c759d1632dbec78c6a5d2937b))
* main ([8bf7a94](https://github.com/stuttgart-things/dagger/commit/8bf7a943f6fe5ef1b806388d7661a5c2760d7867))

# [0.36.0](https://github.com/stuttgart-things/dagger/compare/v0.35.0...v0.36.0) (2025-10-24)


### Features

* add .container-use documentation folder ([6f0d104](https://github.com/stuttgart-things/dagger/commit/6f0d104cffb73369a7819bcac4c84c5f0895ef7c))
* feat/add-liniting-module ([e98c7dc](https://github.com/stuttgart-things/dagger/commit/e98c7dc8c439af856719a22ce8f20334f1aff320))

# [0.35.0](https://github.com/stuttgart-things/dagger/compare/v0.34.0...v0.35.0) (2025-10-22)


### Features

* feat/add-kcl-module ([7986b62](https://github.com/stuttgart-things/dagger/commit/7986b62bee0a1296ef71831e8509dd0d0e7ebedd))
* main ([e092ac3](https://github.com/stuttgart-things/dagger/commit/e092ac3e7570b70a4e232227fec5275562142257))

# [0.34.0](https://github.com/stuttgart-things/dagger/compare/v0.33.0...v0.34.0) (2025-10-11)


### Features

* feat/fix-ansible-version ([1ad3abe](https://github.com/stuttgart-things/dagger/commit/1ad3abe458a75f6da79a1407e18e7cadcb6d8d99))

# [0.33.0](https://github.com/stuttgart-things/dagger/compare/v0.32.0...v0.33.0) (2025-09-16)


### Bug Fixes

* main ([6ed3237](https://github.com/stuttgart-things/dagger/commit/6ed32376a9ecbb72177ce0a96ac4993cb3bc7e11))


### Features

* feat/add-acl-to-ansible-container ([f4c7840](https://github.com/stuttgart-things/dagger/commit/f4c7840a11068bdfed99bfdeca399b9c32472944))
* feat/add-vals-to-helmfile ([741ad5e](https://github.com/stuttgart-things/dagger/commit/741ad5e20df9ef976890055b1f4a1ec9abc6e2ab))

# [0.32.0](https://github.com/stuttgart-things/dagger/compare/v0.31.2...v0.32.0) (2025-09-02)


### Features

* feat/add-helmfile-deployment ([63fee92](https://github.com/stuttgart-things/dagger/commit/63fee927de6cfef16a5f6a1926eb91fbd65c41f0))

## [0.31.2](https://github.com/stuttgart-things/dagger/compare/v0.31.1...v0.31.2) (2025-08-05)


### Bug Fixes

* fix/kyverno-module-dag ([bef36b3](https://github.com/stuttgart-things/dagger/commit/bef36b38ebe8f4a8d9b7e4cda59bd6664d5feec0))

## [0.31.1](https://github.com/stuttgart-things/dagger/compare/v0.31.0...v0.31.1) (2025-07-28)


### Bug Fixes

* fix/go-package-name ([2df7541](https://github.com/stuttgart-things/dagger/commit/2df75419e0f4e75e3404c02342799733c06ddc93))

# [0.31.0](https://github.com/stuttgart-things/dagger/compare/v0.30.0...v0.31.0) (2025-07-28)


### Features

* fix/go-module ([65b1138](https://github.com/stuttgart-things/dagger/commit/65b113821d948854d58842b9a48706bde2fe2ed8))

# [0.30.0](https://github.com/stuttgart-things/dagger/compare/v0.29.0...v0.30.0) (2025-07-28)


### Bug Fixes

* feat/update-go-ldflags ([095e909](https://github.com/stuttgart-things/dagger/commit/095e909f8631f168a0997ce9799b41d77bf93a67))


### Features

* feat/add-package-for-ldflags ([7d63c43](https://github.com/stuttgart-things/dagger/commit/7d63c435e8b061288728b960ee8510acb7210dee))

# [0.29.0](https://github.com/stuttgart-things/dagger/compare/v0.28.0...v0.29.0) (2025-07-25)


### Features

* feat/add-remove-release ([95edcc1](https://github.com/stuttgart-things/dagger/commit/95edcc13a2156b758fb0ce8a095438d850700c06))

# [0.28.0](https://github.com/stuttgart-things/dagger/compare/v0.27.0...v0.28.0) (2025-07-24)


### Features

* feat/add-semantic-release ([e0ff155](https://github.com/stuttgart-things/dagger/commit/e0ff155a78d001500e8843aec71ad96581f734e3))
* feat/add-semantic-release ([f6c9ae5](https://github.com/stuttgart-things/dagger/commit/f6c9ae533deeb40a5749ccf91573fd3615576608))

# [0.27.0](https://github.com/stuttgart-things/dagger/compare/v0.26.0...v0.27.0) (2025-07-19)


### Features

* feat/add-helm-polaris-scan ([223c34f](https://github.com/stuttgart-things/dagger/commit/223c34f022d9c99cccdbdd83ea5c0125dd5a19c9))

# [0.26.0](https://github.com/stuttgart-things/dagger/compare/v0.25.0...v0.26.0) (2025-07-18)


### Features

* feat/restructure-ansible ([c869387](https://github.com/stuttgart-things/dagger/commit/c8693877eb2c1c8e84876f360a7c17ac423c3cdd))

# [0.25.0](https://github.com/stuttgart-things/dagger/compare/v0.24.0...v0.25.0) (2025-07-15)


### Features

* feat/add-helmfile-render ([f8c3b3b](https://github.com/stuttgart-things/dagger/commit/f8c3b3b9ba4b512804972b4b0a831702df0d806a))

# [0.24.0](https://github.com/stuttgart-things/dagger/compare/v0.23.1...v0.24.0) (2025-07-15)


### Features

* feat/update-helm-functions ([96b2e65](https://github.com/stuttgart-things/dagger/commit/96b2e6524f85cc3a5ac6e4246d67a8db576a8463))
* feat/update-helm-functions ([4f3ab59](https://github.com/stuttgart-things/dagger/commit/4f3ab59c1413fc853cac297f23cb419c69e1bcee))
* feat/update-helm-functions ([f4f8b96](https://github.com/stuttgart-things/dagger/commit/f4f8b96bdc36dd4e68c85bfb5bd3dfa9cf0204ac))

## [0.23.1](https://github.com/stuttgart-things/dagger/compare/v0.23.0...v0.23.1) (2025-07-14)


### Bug Fixes

* fix/ansible-container ([cbb024f](https://github.com/stuttgart-things/dagger/commit/cbb024ffc62b2758fbdf22d647a59d16b9c79b0f))

# [0.23.0](https://github.com/stuttgart-things/dagger/compare/v0.22.0...v0.23.0) (2025-07-12)


### Features

* feat/add-docker-reg-secret ([81371b8](https://github.com/stuttgart-things/dagger/commit/81371b8eef7e75bde869334b4f2e4459559532e4))

# [0.22.0](https://github.com/stuttgart-things/dagger/compare/v0.21.0...v0.22.0) (2025-07-11)


### Features

* feat/add-vault-to-terraform ([a7e73b6](https://github.com/stuttgart-things/dagger/commit/a7e73b6d6202308833c8ec97256c56b41df85ded))

# [0.21.0](https://github.com/stuttgart-things/dagger/compare/v0.20.0...v0.21.0) (2025-07-11)


### Bug Fixes

* feat/fix-terraform-module ([ede60cc](https://github.com/stuttgart-things/dagger/commit/ede60cc35e95bd9535535953ae60ec2296e77e89))


### Features

* main ([52cf437](https://github.com/stuttgart-things/dagger/commit/52cf437e2ae4b500145fdc01b89cc7af8ad10eec))

# [0.20.0](https://github.com/stuttgart-things/dagger/compare/v0.19.1...v0.20.0) (2025-07-11)


### Features

* feat/restructure-docker ([cb784d2](https://github.com/stuttgart-things/dagger/commit/cb784d2940e7e523e2f40489d3383e7f8ad95342))

## [0.19.1](https://github.com/stuttgart-things/dagger/compare/v0.19.0...v0.19.1) (2025-07-10)


### Bug Fixes

* fix/ko-build ([c5afaed](https://github.com/stuttgart-things/dagger/commit/c5afaed10dc7de3712ca7429c6ddfde9d3e29ce0))

# [0.19.0](https://github.com/stuttgart-things/dagger/compare/v0.18.0...v0.19.0) (2025-07-09)


### Features

* feat/add-trivy ([cd7c019](https://github.com/stuttgart-things/dagger/commit/cd7c019ba192636ccb3f1c4c05922a396b6ea9c2))
* feat/add-trivy ([7cec314](https://github.com/stuttgart-things/dagger/commit/7cec31401ce087d71bb975c259ab1696a309a48a))
* feat/add-trivy ([0c4d8b1](https://github.com/stuttgart-things/dagger/commit/0c4d8b103a03bcb80eac63264ee0070240e6e7f0))

# [0.18.0](https://github.com/stuttgart-things/dagger/compare/v0.17.0...v0.18.0) (2025-07-07)


### Features

* feat/add-terraform-secret-vars ([bf20909](https://github.com/stuttgart-things/dagger/commit/bf20909f49514b50dfbdd1bec46f7ce371d5ab66))

# [0.17.0](https://github.com/stuttgart-things/dagger/compare/v0.16.0...v0.17.0) (2025-07-06)


### Features

* feat/rework-golang ([4a4473e](https://github.com/stuttgart-things/dagger/commit/4a4473eac55d889026797cd241bfbf18ed7ad48c))

# [0.16.0](https://github.com/stuttgart-things/dagger/compare/v0.15.3...v0.16.0) (2025-07-04)


### Features

* feat/add-template-output ([eff9832](https://github.com/stuttgart-things/dagger/commit/eff983285b3cc7912f394d9e22d60059c0b8c801))

## [0.15.3](https://github.com/stuttgart-things/dagger/compare/v0.15.2...v0.15.3) (2025-06-29)


### Bug Fixes

* feat/add-git-branch ([aa02833](https://github.com/stuttgart-things/dagger/commit/aa02833959b697b0f9fc998dbc00e369b686ba0e))

## [0.15.2](https://github.com/stuttgart-things/dagger/compare/v0.15.1...v0.15.2) (2025-06-26)


### Bug Fixes

* fix/packer-bake-func ([0295b93](https://github.com/stuttgart-things/dagger/commit/0295b93efab12102266e77e35fbc5b10383895e6))

## [0.15.1](https://github.com/stuttgart-things/dagger/compare/v0.15.0...v0.15.1) (2025-06-25)


### Bug Fixes

* fix/packer-remove-clone ([ab6145f](https://github.com/stuttgart-things/dagger/commit/ab6145fab78b46bc2a4f531a53b839804ef066fb))

# [0.15.0](https://github.com/stuttgart-things/dagger/compare/v0.14.0...v0.15.0) (2025-06-25)


### Features

* feat/add-vcenter-operation ([42999f4](https://github.com/stuttgart-things/dagger/commit/42999f4b78e22bede2455f6b3c3db2637a2bf304))

# [0.14.0](https://github.com/stuttgart-things/dagger/compare/v0.13.6...v0.14.0) (2025-06-18)


### Features

* feat/ansible-execution ([6fb588d](https://github.com/stuttgart-things/dagger/commit/6fb588d97d47aecc1ddf9eb9678169dbc4279387))
* feat/ansible-execution ([bf8a89b](https://github.com/stuttgart-things/dagger/commit/bf8a89beb07d5cac144fa83eef964e59c785dce4))

## [0.13.6](https://github.com/stuttgart-things/dagger/compare/v0.13.5...v0.13.6) (2025-06-16)


### Bug Fixes

* fix/terraform-execute ([770a9b2](https://github.com/stuttgart-things/dagger/commit/770a9b2becc39c8a97759b8f735c34ecf9aac16c))

## [0.13.5](https://github.com/stuttgart-things/dagger/compare/v0.13.4...v0.13.5) (2025-06-15)


### Bug Fixes

* fix/remove-tf-struct ([c6d8632](https://github.com/stuttgart-things/dagger/commit/c6d86322563b09039e90527e6c7f02ed7b80d369))

## [0.13.4](https://github.com/stuttgart-things/dagger/compare/v0.13.3...v0.13.4) (2025-06-15)


### Bug Fixes

* fix/terraform-execute3 ([54a7a6c](https://github.com/stuttgart-things/dagger/commit/54a7a6c03174f150002e56f944458170fb70358a))

## [0.13.3](https://github.com/stuttgart-things/dagger/compare/v0.13.2...v0.13.3) (2025-06-15)


### Bug Fixes

* fix/terraform-test ([9fe3fbc](https://github.com/stuttgart-things/dagger/commit/9fe3fbc3f1a661a59b7552b8b940665525cd0c5f))

## [0.13.2](https://github.com/stuttgart-things/dagger/compare/v0.13.1...v0.13.2) (2025-06-15)


### Bug Fixes

* fix/terraform-execute ([c986a77](https://github.com/stuttgart-things/dagger/commit/c986a7781e0bee8f2cd401e118f02690f327d38e))

## [0.13.1](https://github.com/stuttgart-things/dagger/compare/v0.13.0...v0.13.1) (2025-06-15)


### Bug Fixes

* fix/remove-sops-for-tf-execute ([0893289](https://github.com/stuttgart-things/dagger/commit/089328966148b17c89f81ccc6564244f169d0571))

# [0.13.0](https://github.com/stuttgart-things/dagger/compare/v0.12.0...v0.13.0) (2025-06-13)


### Features

* feat/add-sops ([0cc2aa0](https://github.com/stuttgart-things/dagger/commit/0cc2aa02459cb4109e76c453a1f664fc2d94527f))
* feat/add-sops ([c69cc1a](https://github.com/stuttgart-things/dagger/commit/c69cc1a802b69b27a1d9791ee3954845d9f457a0))
* feat/add-sops ([6d656ad](https://github.com/stuttgart-things/dagger/commit/6d656adfd11e713160ed9823c6642defed03c4f7))
* feat/add-sops ([bd1e535](https://github.com/stuttgart-things/dagger/commit/bd1e53562af20191ea4c8fe6c13e2ee35bb26c10))
* feat/add-terraform-module ([147f123](https://github.com/stuttgart-things/dagger/commit/147f1239e31122fdd92e874f66c5e96e7c2775e8))
* feat/add-terraform-module ([2834e86](https://github.com/stuttgart-things/dagger/commit/2834e86850f2d404da14f2cdd16f62c6c5a76ec6))
* feat/add-terraform-module ([04244ff](https://github.com/stuttgart-things/dagger/commit/04244ffff7387df9d6ad1005f78652e5bfb1abb0))
* feat/add-terraform-module ([c4960e3](https://github.com/stuttgart-things/dagger/commit/c4960e3f0e6fdf8f1e50c8f9da04740b30ad1115))
* feat/add-terraform-module ([0840ace](https://github.com/stuttgart-things/dagger/commit/0840aced6e819e860f5ac6765c1343ac2905a139))

# [0.12.0](https://github.com/stuttgart-things/dagger/compare/v0.11.1...v0.12.0) (2025-06-04)


### Bug Fixes

* fix/hugo-bucket-export ([1e2174e](https://github.com/stuttgart-things/dagger/commit/1e2174e62dbfce8cb17055a3afce6c7ed74354d5))
* fix/update-hugo-img-rewrites ([28e9c3f](https://github.com/stuttgart-things/dagger/commit/28e9c3f7b2506dc308efce9be1d0688ea2397ac7))


### Features

* fix/update-hugo-img-rewrites ([76bcb5c](https://github.com/stuttgart-things/dagger/commit/76bcb5ca23125d981ba0e8e75a0b35621274cd56))
* fix/update-hugo-img-rewrites ([309376b](https://github.com/stuttgart-things/dagger/commit/309376b6bef8ab930e88aeabf163cb38e04189d1))

## [0.11.1](https://github.com/stuttgart-things/dagger/compare/v0.11.0...v0.11.1) (2025-05-28)


### Bug Fixes

* fix/hugo ([2f7ae5c](https://github.com/stuttgart-things/dagger/commit/2f7ae5c86d9908805fa6ca0543b69c5200d16f1f))

# [0.11.0](https://github.com/stuttgart-things/dagger/compare/v0.10.2...v0.11.0) (2025-05-19)


### Bug Fixes

* fix/export-hugo-static ([3014a95](https://github.com/stuttgart-things/dagger/commit/3014a9502d0ad9a3a51f26c6b9f1b956604d32d2))
* fix/serve-with-port ([11eaf52](https://github.com/stuttgart-things/dagger/commit/11eaf52374da0ec3a712dae35d06d0d4334de22e))


### Features

* main ([560af63](https://github.com/stuttgart-things/dagger/commit/560af6363a6006cb5a4d95feefadb648ff097415))

## [0.10.2](https://github.com/stuttgart-things/dagger/compare/v0.10.1...v0.10.2) (2025-05-13)


### Bug Fixes

* feat/add-hugo-extract ([e264a56](https://github.com/stuttgart-things/dagger/commit/e264a5633e0a05a619954c90e94bf5fadc726af8))

## [0.10.1](https://github.com/stuttgart-things/dagger/compare/v0.10.0...v0.10.1) (2025-05-13)


### Bug Fixes

* fix/update-gitlab-project-search ([f91f492](https://github.com/stuttgart-things/dagger/commit/f91f492611441bd422606464dad0e7b74bd0a655))

# [0.10.0](https://github.com/stuttgart-things/dagger/compare/v0.9.0...v0.10.0) (2025-05-06)


### Features

* feat/add-hugo-serve ([c283468](https://github.com/stuttgart-things/dagger/commit/c28346885d015f34bc0d0f0258416af8dd472172))
* main ([97817fe](https://github.com/stuttgart-things/dagger/commit/97817fef09b3f812584d2439889903dad6d981bd))
* main ([5dfd93a](https://github.com/stuttgart-things/dagger/commit/5dfd93a016f3a7b6205aab6c78f5eb07da32504c))
* main ([1e1be33](https://github.com/stuttgart-things/dagger/commit/1e1be3399eb1c82c3d39cfee0dfc8fe93103e6ef))

# [0.9.0](https://github.com/stuttgart-things/dagger/compare/v0.8.0...v0.9.0) (2025-04-28)


### Features

* feat/add-kyverno ([a5dc8e0](https://github.com/stuttgart-things/dagger/commit/a5dc8e08dd2ea7d47d87961d9d057f005dd6696b))

# [0.8.0](https://github.com/stuttgart-things/dagger/compare/v0.7.1...v0.8.0) (2025-04-28)


### Features

* feat/add-gitlab-close-mr ([854154c](https://github.com/stuttgart-things/dagger/commit/854154c523e880acbc2bbf9d644a8160074b5791))
* feat/add-gitlab-module ([3f9f326](https://github.com/stuttgart-things/dagger/commit/3f9f326f88333e494ac607ae24d0d926d86f5d1c))
* main ([3ce7e71](https://github.com/stuttgart-things/dagger/commit/3ce7e71cc76fb1b71b639567c1b183dcc12faa58))
* main ([68793b1](https://github.com/stuttgart-things/dagger/commit/68793b152eb8047c811dd5180f24507705eea67c))

## [0.7.1](https://github.com/stuttgart-things/dagger/compare/v0.7.0...v0.7.1) (2025-04-22)


### Bug Fixes

* feature/add-crane-multi-reg ([33687b6](https://github.com/stuttgart-things/dagger/commit/33687b6028f58fea49f30035fafda32c660548a3))

# [0.7.0](https://github.com/stuttgart-things/dagger/compare/v0.6.4...v0.7.0) (2025-04-16)


### Features

* feat/add-crane ([adec8c9](https://github.com/stuttgart-things/dagger/commit/adec8c9ea73ab76576b5bbb77406c47e1891554f))
* feat/add-crane ([74198e8](https://github.com/stuttgart-things/dagger/commit/74198e8e26031d8271935347b9933da4de82f295))

## [0.6.4](https://github.com/stuttgart-things/dagger/compare/v0.6.3...v0.6.4) (2025-03-23)


### Bug Fixes

* fix/docker-push-build ([6224a48](https://github.com/stuttgart-things/dagger/commit/6224a4867d9297fba0d3d0594c60e2fc2c3ce4f3))
* fix/go-trivy-build ([7be1d79](https://github.com/stuttgart-things/dagger/commit/7be1d79de1288c8305a0f5a17039ac0de73b54fe))

## [0.6.3](https://github.com/stuttgart-things/dagger/compare/v0.6.2...v0.6.3) (2025-03-19)


### Bug Fixes

* fix/crossplane-push ([b4f8236](https://github.com/stuttgart-things/dagger/commit/b4f823676f227bc22fc1073181c1d5de97ad8ff5))

## [0.6.2](https://github.com/stuttgart-things/dagger/compare/v0.6.1...v0.6.2) (2025-03-15)


### Bug Fixes

* fix/trivy-reg-login ([38e2fab](https://github.com/stuttgart-things/dagger/commit/38e2fabe00711080ce54035cf1c6383a00d89079))

## [0.6.1](https://github.com/stuttgart-things/dagger/compare/v0.6.0...v0.6.1) (2025-03-14)


### Bug Fixes

* fix/add-trivy-reg-login ([ccd474a](https://github.com/stuttgart-things/dagger/commit/ccd474a61d5f5fe092bd9279eaa33401d6b20df7))

# [0.6.0](https://github.com/stuttgart-things/dagger/compare/v0.5.0...v0.6.0) (2025-03-14)


### Features

* feature/add-image-build ([8f735ea](https://github.com/stuttgart-things/dagger/commit/8f735ea8122db1d3b3f63d12c5c6d9be17a4c8a2))
* feature/add-image-build ([7b71c98](https://github.com/stuttgart-things/dagger/commit/7b71c98c59e01df9383db96e0fe0d5cd23d5abe3))
* feature/add-image-build ([286b7c2](https://github.com/stuttgart-things/dagger/commit/286b7c23bb0caa96a627a145b653105bc88d69e1))

# [0.5.0](https://github.com/stuttgart-things/dagger/compare/v0.4.4...v0.5.0) (2025-03-02)


### Features

* fix/add-ldflg-for-build ([6686520](https://github.com/stuttgart-things/dagger/commit/668652097b1ba889ace0bc726987f27cdd9dba61))

## [0.4.4](https://github.com/stuttgart-things/dagger/compare/v0.4.3...v0.4.4) (2025-03-02)


### Bug Fixes

* fix/fix-go-build ([d6b4e61](https://github.com/stuttgart-things/dagger/commit/d6b4e61cdff938b74462515f7f6ad6cc0d1c6b95))

## [0.4.3](https://github.com/stuttgart-things/dagger/compare/v0.4.2...v0.4.3) (2025-03-02)


### Bug Fixes

* fix/docker-build ([979a662](https://github.com/stuttgart-things/dagger/commit/979a662e53ae6d8bcae19c9736f7610bf613f409))

## [0.4.2](https://github.com/stuttgart-things/dagger/compare/v0.4.1...v0.4.2) (2025-03-02)


### Bug Fixes

* fix/go-ko-build ([63a671b](https://github.com/stuttgart-things/dagger/commit/63a671bffabc86b3ea70794b6519f4b2e830ce6c))

## [0.4.1](https://github.com/stuttgart-things/dagger/compare/v0.4.0...v0.4.1) (2025-03-02)


### Bug Fixes

* fix/update-sec-scan ([9a35e6d](https://github.com/stuttgart-things/dagger/commit/9a35e6d634c640f1d4e8ba1b6f76ea3a1a97cf6e))

# [0.4.0](https://github.com/stuttgart-things/dagger/compare/v0.3.0...v0.4.0) (2025-03-01)


### Features

* feature/update-ko-build ([a45afcd](https://github.com/stuttgart-things/dagger/commit/a45afcd75c0a3afe9ac83f7edf87a65fe91a0543))
* feature/update-ko-build ([3838b64](https://github.com/stuttgart-things/dagger/commit/3838b644fc937e3249e533f197f50984fe7fa19b))
* feature/update-ko-build ([7beef2d](https://github.com/stuttgart-things/dagger/commit/7beef2dfb93873e5ff8810cbf68d293f6cc41665))
* feature/update-ko-build ([d7bb166](https://github.com/stuttgart-things/dagger/commit/d7bb166b77e5446cd8eafb90c06ab300ca069491))
* feature/update-ko-build ([b6770ed](https://github.com/stuttgart-things/dagger/commit/b6770edaf207d9adb85ad642c5a4538bc8f741ea))

# [0.3.0](https://github.com/stuttgart-things/dagger/compare/v0.2.3...v0.3.0) (2025-02-12)


### Features

* fix/add-bin-name-for-go-build ([159c2f8](https://github.com/stuttgart-things/dagger/commit/159c2f8f178b29acf9ed4864f4afc19c629de239))

## [0.2.3](https://github.com/stuttgart-things/dagger/compare/v0.2.2...v0.2.3) (2025-02-12)


### Bug Fixes

* fix/rework-go-build ([cadc061](https://github.com/stuttgart-things/dagger/commit/cadc0617025c7f35245e424692c09ae003f0ade9))

## [0.2.2](https://github.com/stuttgart-things/dagger/compare/v0.2.1...v0.2.2) (2025-02-10)


### Bug Fixes

* fix/fix-timeout-for-go-lint ([c402d80](https://github.com/stuttgart-things/dagger/commit/c402d808f264271ac6291cc4bb8adb353b418e7f))
* fix/fix-timeout-for-go-lint ([ab3474a](https://github.com/stuttgart-things/dagger/commit/ab3474a41b7a1dabbb7bfc08808fbf1fba55c3f0))
* fix/update-readme ([41b083b](https://github.com/stuttgart-things/dagger/commit/41b083bbdfb7d0c73454841c697c17cfdf8ee280))

## [0.2.1](https://github.com/stuttgart-things/dagger/compare/v0.2.0...v0.2.1) (2025-02-03)


### Bug Fixes

* fix/update-ansible-release ([19a71a6](https://github.com/stuttgart-things/dagger/commit/19a71a6b97e31c389742bdc2c1bf9e53f031fad4))

# [0.2.0](https://github.com/stuttgart-things/dagger/compare/v0.1.4...v0.2.0) (2025-01-24)


### Features

* updated ansible module for gh release and orchestarate pipeline ([3713d00](https://github.com/stuttgart-things/dagger/commit/3713d0064680ab0593e531bf44edf53ebfe2ab7f))

## [0.1.4](https://github.com/stuttgart-things/dagger/compare/v0.1.3...v0.1.4) (2025-01-11)


### Bug Fixes

* updated dep update ([efc8949](https://github.com/stuttgart-things/dagger/commit/efc89491a0a8774931cb8c1790daf5897dba0132))

## [0.1.3](https://github.com/stuttgart-things/dagger/compare/v0.1.2...v0.1.3) (2025-01-11)


### Bug Fixes

* update helm dep update ([5e8769d](https://github.com/stuttgart-things/dagger/commit/5e8769dbfae6608eca36509c7100e1fada0d1617))

## [0.1.2](https://github.com/stuttgart-things/dagger/compare/v0.1.1...v0.1.2) (2025-01-09)


### Bug Fixes

* update playbook dir in ansible collection creation ([3676308](https://github.com/stuttgart-things/dagger/commit/367630827168dfe7c5fb24d4eb82e96af149129e))

## [0.1.1](https://github.com/stuttgart-things/dagger/compare/v0.1.0...v0.1.1) (2025-01-07)


### Bug Fixes

* **deps:** update golang.org/x/exp digest to 7d7fa50 ([99f2b6b](https://github.com/stuttgart-things/dagger/commit/99f2b6ba207a57a7f7bf29d4d11e73a13c9a88ac))
* **deps:** update module go.opentelemetry.io/proto/otlp to v1.4.0 ([6f3f06e](https://github.com/stuttgart-things/dagger/commit/6f3f06e1cac8e6bbf69af9100d11fed8cdafb39d))
* **deps:** update module golang.org/x/sync to v0.10.0 ([b6755ea](https://github.com/stuttgart-things/dagger/commit/b6755eada0d327f00de66ce58a8c270552d9ddc0))

# [0.1.0](https://github.com/stuttgart-things/dagger/compare/v0.0.4...v0.1.0) (2025-01-05)


### Features

* add semver ([9eb08e3](https://github.com/stuttgart-things/dagger/commit/9eb08e3100a8f437f4efc4a99956f4833faf1efa))

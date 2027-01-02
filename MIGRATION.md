# Migration auf Dagger 1.0

Stand der Analyse: 23.12.2026, geprüft gegen die Migrationsdocs und den Quellcode von Dagger v0.21.9 und v1.0.0. Seit dem 24.12.2026 mit `kyverno` als Pilot auf Engine 1.0.0 getestet, siehe [Erfahrungen aus dem Piloten](#erfahrungen-aus-dem-piloten).

Docs: <https://docs.dagger.io/migrate-to-v1>

## Grundregeln

- `main` bleibt auf 0.21, bis ein Repo vollständig migriert ist. Gearbeitet wird in `feature/dagger-1.0`, mit kleinen PRs dorthin. Fertig seit dem 30.12.2026: `dagger` mit `v1.0.0`, `blueprints` mit `v4.0.0`, `github-workflow-templates` mit `v3.0.0`.
- Den Abschluss-PR mit einem Merge-Commit mergen, nicht mit Squash. semantic-release wertet das `!` in `feat!:` nicht, nur `BREAKING CHANGE:` im Text eines Commits.
- Im Migrationsbranch arbeiten alle mit CLI 1.0.0, in `main` mit 0.21.9.
- Erst alle Module migrieren, dann inhaltlich aktualisieren (entschieden am 24.12.2026):
  1. Reine Migration auf 1.0, ohne fachliche Änderungen, gebündelt in wenigen PRs nach `feature/dagger-1.0`.
  2. Inhaltliches Update als eigener PR pro Modul: Versionen der verwendeten Tools, Funktionen optimieren, ergänzen oder entfernen, README, Examples und Tests.
- Vor dem Entfernen oder Umbenennen einer Funktion die Aufrufer in `blueprints` und `github-workflow-templates` suchen und im PR nennen.
- Generierter Code wird erzeugt, committet und nie von Hand geändert.
- Vorerst bleibt es bei `package main` und dem globalen `dag`-Client. Der Umstieg auf `dagger.io/dagger/core` ist optional und kein Teil dieser Migration.
- Jedes Repo bekommt nach Abschluss ein Major-Release. Alte Tags bleiben für 0.21-Nutzer bestehen.

## Kompatibilität

| CLI/Engine | `dagger.json` (alt) | `dagger-module.toml` (neu) |
| --- | --- | --- |
| 1.0.0 | lädt, außer das Modul nutzt entfernte APIs | lädt, wenn der generierte Code committet ist |
| 0.21.9 | lädt | lädt nicht |

Alte und neue Module dürfen im Branch nebeneinander liegen.

## Reihenfolge der Repos

1. `dagger`
2. `blueprints`
3. `github-workflow-templates`
4. Repos, die die Templates oder Module aufrufen, siehe [Aufrufer](#aufrufer)

## Vorgehen pro Modul

Einmalig pro Repo, im Root (in `dagger` erledigt):

```shell
dagger init -y
```

Dann je Modul:

```shell
dagger module migrate ./<modul> --no-apply   # Vorschau
dagger module migrate ./<modul> -y
dagger generate -y
dagger api functions -m ./<modul>
./tests/smoke/<modul>.sh                     # falls vorhanden
```

Fertig ist ein Modul, wenn:

- [ ] `dagger-module.toml` existiert und `dagger.json` weg ist
- [ ] Name, Abhängigkeiten und Einstellungen wie `disableDefaultFunctionCaching` mit der alten Datei abgeglichen sind
- [ ] der generierte Code committet ist und die `.gitignore` ihn nicht mehr ausschließt
- [ ] die Go-Version in `go.mod` geprüft ist (das SDK kann sie auf 1.27 anheben)
- [ ] Funktionen und Smoke-Test aus einem frischen Checkout laufen
- [ ] die CI das Modul wirklich getestet und nicht übersprungen hat

## Befehle

| 0.21 | 1.0 | Status |
| --- | --- | --- |
| `dagger develop` | `dagger generate` | alter Befehl entfernt |
| `dagger init` (Modul) | `dagger module init` | `init` legt jetzt einen Workspace an |
| `dagger install <ref>` (Abhängigkeit) | `dagger module client add <ref> --sdk=go` | `install` hat neue Bedeutung |
| `dagger update` | `dagger lock update` oder `dagger module update` | alter Befehl schlägt fehl |
| `dagger call` | `dagger api call` | alter Name läuft noch |
| `dagger functions` | `dagger api functions` | alter Name läuft noch |

## Erfahrungen aus dem Piloten

`kyverno` ließ sich ohne Änderung am eigenen Go-Code migrieren. Migration und Codegenerierung dauern unter einer Minute, alle 9 Smoke-Tests sind vorher und nachher grün.

- **Generierter Code:** pro Modul rund 16.000 Zeilen, die im Review nicht gelesen werden müssen. Die CI prüft, dass er aktuell ist.
- **Go-Version:** Das SDK hebt `go.mod` auf Go 1.27 und aktualisiert die OpenTelemetry-Pakete.
- **API-Stand:** `migrate` lässt `engineVersion = "v0.21.9"` stehen. Das Modul läuft damit auf 1.0 gegen die alte API. In `dagger` sind seit dem 30.12.2026 alle Module gemeinsam auf `v1.0.0`: Wert in `dagger-module.toml` ändern, dann `dagger generate -y`. Einen eigenen Befehl dafür gibt es nicht. Am eigenen Go-Code war nichts zu ändern. In anderen Repos genauso vorgehen, am Ende für alle Module zusammen, sonst schlägt der `engineVersion`-Check an. Was sich in der API ändert, steht unter <https://docs.dagger.io/migration/sdks/go>.
- **`dagger.toml` und `dagger.lock`** liegen im Root und werden committet. Jede Migration trägt ihr Modul in `dagger.toml` ein, parallele PRs treffen sich also in dieser Datei.
- **Lockfile:** Jeder Aufruf kann `dagger.lock` ändern, auch ein Smoke-Test. Er schreibt die Digests der benutzten Images hinein, auch für `latest`. Das passiert auch in Git-Repos, die ein Modul nur aufrufen; wer die Datei dort committet, friert `latest` ein. Solche Änderungen nicht nebenbei mitcommitten.
- **Images ohne Tag:** Dagger 1.0 löst sie auf das neueste Release-Tag auf statt auf `latest`. Das kann fehlschlagen (`alpine/git`: `2.56.1` und `v2.56.1` gelten als gleichwertig) oder eine Vorabversion liefern (`alpine`: `3.25.0_alpha20261128`). Beobachtet mit Engine 1.0.0, in den Migrationsdocs nicht beschrieben. Immer ein Tag angeben.
- **Funktions-Cache:** Eine Funktion mit `// +cache="never"` läuft bei jeder Abfrage ihres Ergebnisses neu. Liest ein Aufrufer aus dem zurückgegebenen Verzeichnis zwei Dateien, läuft sie zweimal, samt Playbook oder Release. Gemessen mit Engine 1.0.0 und mit beiden API-Ständen, in der Doku nicht beschrieben. Regel: `never` nur bei Text und Zahlen, bei `*dagger.Directory`, `*dagger.File` und anderen Objekten `// +cache="session"`. Damit läuft jeder Aufruf von außen neu, aber nur einmal. Die CI prüft das, Ausnahmen stehen in `tests/check-cache-policy.py`.
- **Alte Module:** `dagger generate` erzeugt für Module mit `dagger.json` keinen Code. `golangci-lint` und die Unit-Tests von `cosign` laufen im Branch deshalb erst nach der Migration des Moduls.
- **Lokale Abhängigkeiten:** Ein Modul lässt sich erst migrieren, wenn für seine schon migrierten Abhängigkeiten `dagger generate -y` gelaufen ist. Bei `argocd` also erst `helm` und `linting` migrieren, generieren, dann `argocd` migrieren und noch einmal generieren.
- **Externe Abhängigkeiten:** `golangci-lint` von `sagikazarmark` läuft unter 1.0 weiter, obwohl es selbst nicht migriert ist.
- **Versteckte CLI-Flags:** CLI 1.0 hat neue globale Flags, die `--help` nicht zeigt, etwa `--profile`, `--env` und `--workspace`. Heißt ein Parameter genauso, bricht jeder Aufruf der Funktion mit `flag already exists` ab. `dagger api functions` merkt das nicht, erst ein echter Aufruf. In `blueprints` traf es `vm bake-local-by-profile`, dort heißt der Parameter jetzt `--profile-file`.
- **Namen ändern sich mit `engineVersion`:** Mit `v1.0.0` heißen generierte Felder anders (`OciSource` wird `OCISource`), und Flags mit zwei Abkürzungen hintereinander werden anders getrennt: `vaultCACert` wird von `--vault-cacert` zu `--vault-ca-cert`. Wer das Flag behalten will, schreibt den Parameter `vaultCacert`. Vor dem Anheben `--help` vorher und nachher vergleichen.
- **`dagger/dagger-for-github`:** Die Action (v8.4.1) ruft `dagger --silent version` auf, was CLI 1.0 ablehnt. Der erste Schritt eines Jobs läuft, jeder weitere bricht ab, ebenso jeder auf einem Runner mit installiertem Dagger 1.0. Stattdessen `dagger` direkt aufrufen.
- **Neue Module:** `dagger module init go` legt das neue Layout an (`dagger.io/dagger/core`, `[entrypoint]`), nicht `package main` wie bei den migrierten.

## Repo `dagger` (29 Module)

### Vorarbeiten

- [x] `linting/secrets.go`: `AutoFixSecrets` entfernen, samt Abschnitt in `linting/README.md`. Die Funktion nutzt `dag.Env`, `WithEnv` und `work.Env()`, die es nicht mehr gibt. Entschieden am 23.12.2026. Der Ausbau kommt in `feature/dagger-1.0`, nicht in `main`.
- [x] `this-test-modules.yaml`: `DAGGER_VERSION` auf 1.0.0, `dagger develop` durch `dagger generate` ersetzen.
- [x] `this-test-modules.yaml`: `detect-modules` sucht nur `dagger.json`. Auf beide Dateinamen erweitern, sonst werden migrierte Module still übersprungen.
- [x] `this-test-modules.yaml`: Der `engineVersion`-Check liest nur `*/dagger.json` per `jq`. Auch TOML auswerten.
- [x] `this-lint-repo.yaml`: `dagger-version` und `dagger-module-version` gemeinsam anheben, sobald ein migriertes Release existiert.
- [x] `Taskfile.yaml`: `install-cli` auf 1.0.0.
- [x] `Taskfile.yaml` und `README.md`: `create` und die Entwickler-Beispiele auf `dagger module init` umbauen.
- [x] `CLAUDE.md`: Verweise auf `dagger.json` und `dagger develop` anpassen und auf diese Datei verlinken.
- [x] Secrets als `env://NAME` und `file://PFAD` statt `env:NAME` und `file:PFAD` übergeben. CLI 1.0 lehnt die Kurzform ab, 0.21.9 versteht beide. Betrifft `Taskfile.yaml`, `tests/smoke/cosign.sh`, `tests/smoke/sops.sh` und die READMEs.

### Gruppen

Ein PR pro Gruppe:

1. Pilot: kyverno (migriert)
2. Mit Smoke-Test: ansible, cosign, crossplane, sops, techdocs, terraform (migriert)
3. Abhängigkeiten und Services: helm, linting, argocd, go (bindet `sagikazarmark/daggerverse/golangci-lint` ein), homerun, hugo, oci (migriert)
4. Rest: clusterbook, crane, dependencies, docker, git, gitlab, kcl, kubernetes, packer, pvectl, python, release, slidev, templating, trivy (migriert)

## Repo `blueprints` (14 Module)

Fertig mit `v4.0.0`.

- [x] `repository-linting` (`analyze.go`, `issue.go`): nutzt ebenfalls `dag.Env`. Es hängt außerdem an `linting`.
- [x] `repository-linting/secrets.go`: ruft `dag.Linting().AutoFixSecrets` auf. Die Funktion samt Abschnitt in `repository-linting/README.md` entfernen, sobald `blueprints` auf das neue `dagger`-Release geht, sonst kompiliert das Modul nicht mehr.
- [x] `kubernetes-microservice` (`config.go`, `helmfile.go`): nutzt ebenfalls `dag.Env`.
- [x] Secrets als `env://NAME` und `file://PFAD` statt `env:NAME` und `file:PFAD` übergeben: `Taskfile.yaml`, `tests/configuration/vm-ansible.yaml` prüfen, READMEs und `docs/`.
- [x] `this-test-modules.yaml`: `dagger develop`, `dagger install` und `DAGGER_VERSION` anpassen, Modulerkennung prüfen.

Reihenfolge nach lokalen Abhängigkeiten:

1. configuration, crossplane-configuration, go-microservice, helm, kubernetes-deployment, kubernetes-microservice, presentations, repository-linting, secrets
2. secrets/tests, argocd, flux, vm
3. vmtemplate

## Repo `github-workflow-templates` (27 Workflows mit Dagger-Bezug)

- [x] CLI-Default und Modulversionen im selben Release anheben.
- [x] Prüfen, dass `dagger-version` zur Modulversion passt, und sonst mit klarer Meldung abbrechen. An einzelnen Stellen gibt es das schon.
- [x] Fest eingetragene Modul-Tags (v0.141.1) suchen und anheben.
- [x] Prüfen, ob die gepinnte `dagger-for-github`-Action mit CLI 1.0 läuft. Sie läuft nicht, siehe oben. Die Vorlagen rufen `dagger` jetzt direkt auf.
- [x] Secrets als `env://NAME` statt `env:NAME` übergeben (13 Workflows), bevor der CLI-Default auf 1.0 geht.
- [x] Renovate-PR #278 (CLI-Default 0.21.12 auf 1.0.0) nicht einzeln mergen, sondern erst mit den Modulversionen.
- [x] Major-Release mit Hinweis: Wer `dagger-version` selbst auf 0.21 setzt, muss den Override entfernen.

## Aufrufer

Stand: 02.01.2027. Durchsucht sind Workflows, Taskfiles und Skripte aller 120 nicht archivierten Repos der Organisation (Default-Branch). READMEs sind nicht geprüft. Nirgends liegt noch eine `dagger.json`.

Umgestellt:

- [x] Alle Workflows, die Dagger direkt oder über die Templates nutzen, laufen mit Dagger 1.0 (Templates ab v3.0.0).
- [x] Aus der früheren Liste der offenen Repos: `ai-personas`, `docs`, `function-homerun2-pitcher`, `helm`, `homerun2-ai-pitcher`, `machinery`, `machinery-catalog-locator`, `machinery-catalog-publisher`, `machinery-status-collector`, `provider-clusterbook`, `provider-kubeconfig`, `provider-vspherevm`, `pvectl`, `run-things`, `sops-secrets-operator`, `terraform-provider-clusterbook`

Offen, nur noch Taskfiles, die von Hand gestartet werden:

- [ ] `homerun2-omni-pitcher` (`stage-image`) und `sthings-backstage` (Push nach ghcr.io): `TARGET_PASSWORD: env:GITHUB_TOKEN` auf `env://GITHUB_TOKEN` ändern
- [ ] `configure-rke-node`, `deploy-configure-rke` (`build-collection`): Modul `ansible` v0.1.2 anheben und `--token=env:GITHUB_TOKEN` auf `env://GITHUB_TOKEN` ändern. Der Task nutzt auch das fremde Modul `sagikazarmark/daggerverse/gh@main`, das mit Dagger 1.0 noch zu testen ist.

Nicht dringend:

- `ansible` und weitere Repos rufen Templates v3.0.0 auf. Das ist schon Dagger 1.0, Renovate hebt sie an.
- `download-install-binary` bleibt beim Molecule-Template auf `golang-1.24.0`: Ab v3 pinnt es eine Action per Commit, die die Freigabeliste der Organisation nicht zulässt. Mit Dagger hat das nichts zu tun.
- `run-things` ruft im Taskfile das fremde Modul `jpadams/daggerverse/trivy@v0.3.0` auf, mit Dagger 1.0 nicht getestet.
- `docs`: Zwei Vortragsbeispiele in `presentations/dagger/examples/` zeigen noch den alten Stand (`gitlab-ci.yaml` mit `env:GITLAB_TOKEN`, `gh-action.yaml` mit Dagger 0.18.9).
- `flux`: `DAGGER_CROSSPLANE_MODULE_VERSION: v0.0.2` im Taskfile wird nicht verwendet und kann weg.

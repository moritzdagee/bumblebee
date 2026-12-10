# GitHub-Testlaeufe abgeschaltet (2026-12-10)

Was: die drei Workflow-Dateien `ci.yml`, `release.yml` (beide aus dem Originalprojekt)
und `tests.yml` (eigener Lauf seit 23.09.2026), Original-Pfad `.github/workflows/`.

Warum: Moritz will keine GitHub-Testlaeufe, in keinem Projekt (Ausnahme goose). Der Fork ist
oeffentlich und fiel deshalb nicht unter die Abschaltung fuer private Projekte. Am 09.12.2026
blieb der macOS-Job von `ci.yml` viermal ohne Runner haengen und meldete Fehlschlaege.
GitHub Actions ist fuer das Repo zusaetzlich abgeschaltet
(`gh api -X PUT repos/moritzdagee/bumblebee/actions/permissions -F enabled=false`).

Tests laufen lokal (`go test ./...`) und taeglich ueber `vibe-suite/routinen/tests-taeglich`.

Restore: Dateien zurueck nach `.github/workflows/` verschieben und
`gh api -X PUT repos/moritzdagee/bumblebee/actions/permissions -F enabled=true`.

**Deutsch** · [English](CONTRIBUTING.en.md)

# An Trofeo Studio mitarbeiten

Neue Funktionen beginnen auf einem eigenen Branch ab `develop`. Für 1.8.x starten `fix/*` und `hotfix/*` auf `maintenance/1.8` und gehen per PR dorthin. Pull Requests gegen `develop` beschreiben die Änderung, die geprüften Plattformen und offene Hardwaretests. Bei Änderungen der Oberfläche gern einen Screenshot mit Beispieldaten beilegen.

Oberfläche und Dokumentation bei Änderungen auf Deutsch und Englisch pflegen. Technische Schlüssel und Einheiten beibehalten.

## Lokal prüfen

Go gemäß [go.mod](go.mod), Node.js und Python 3 verwenden. Unter Linux zusätzlich die [Build-Abhängigkeiten](docs/Linux.md) installieren. Die CI verwendet Rust 1.91.1.

```sh
go vet ./...
go test -count=1 ./...
node --check web/i18n.js
node --check web/app.js
node --check web/editor.js
node --check web/setup.js
node --check web/system.js
python3 tools/ci_package.py test
```

Unter Linux mit C-Compiler zusätzlich `go test -race ./...` ausführen. Für den nativen Build mit Vorschautests dient `bash linux/build.sh`. Der [Browser-Test](README.md#tests-und-dokumentation) benötigt Playwright und Chromium. Keine privaten Profile, Medien oder lokalen Diagnosedaten einchecken.

## Vor dem Merge

- Die [Prüfungen](docs/TESTING.md) für betroffene Funktionen wiederholen. Simulierte und am Gerät gemessene Ergebnisse unterscheiden.
- Bei neuen Sensorrollen Einheiten, fehlende Werte, 0 RPM sowie globale und lokale Zuordnungen testen.
- Die Jobs test, windows und linux prüfen. Stabile Veröffentlichungen laufen über `main`, Vorabversionen über `develop`. Ein Tag kann direkt ein öffentliches Release auslösen. Siehe [Release-Ablauf](docs/RELEASE.md).

## Atlas

Prüfe neue Vorlagen in beiden Ausrichtungen mit deutscher und englischer Oberfläche. Dokumentiere die Herkunft neuer Medien und die Erlaubnis zur Weitergabe. [Atlas und Update](docs/ATLAS.md)

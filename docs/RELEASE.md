# Release-Checkliste

## Quellcode veröffentlichen

1. Nur das entpackte GitHub-Paket verwenden. Die README gehört ins Stammverzeichnis des Repos. Versteckte Dateien einschließlich `.gitignore`, `.gitattributes` und `.github/workflows/ci.yml` mitnehmen.
2. Falls das Repo schon besteht, zuerst einen frischen Checkout verwenden. Das Quellpaket dort integrieren und bestehende Dateien vor dem Ersetzen vergleichen.
3. Mit `git status --short --untracked-files=all` prüfen, welche Dateien neu sind. Danach die gewünschten Dateien vormerken und mit `git diff --cached --name-only` und `git diff --cached --check` kontrollieren.
4. Eine .gitignore wirkt nicht rückwirkend auf bereits versionierte Dateien. Bei bereits veröffentlichten Geheimnissen müssen betroffene Zugangsdaten unabhängig von der Dateibereinigung ersetzt werden.
5. Tests aus der [README](../README.md#entwicklung) ausführen. Nach dem Push die Screenshots und die Actions-Ausgabe kontrollieren.

## Windows-Release

- Ein separates GitHub-Release für den passenden Tag anlegen, beispielsweise `v1.1.0`. Das fertige Windows-ZIP als Release-Datei hochladen. Nicht in das Quellverzeichnis entpacken.
- Für neue Versionen in einem leeren Ausgabeordner starten. Nur die frisch gebaute Studio-EXE, den geprüften Renderer, Dokumentation, Lizenzen und die zugehörigen Quellen aufnehmen. Nie einen benutzten Programmordner rekursiv archivieren.
- Die EXE-Prüfsummen mit `Get-FileHash -Algorithm SHA256` ermitteln und zusammen mit dem Release bereitstellen. Bei einem neuen Renderer Herkunft, Lizenzhinweise, Abhängigkeiten, zugehörigen Quellstand und Hash erneut prüfen.
- Vor der Freigabe [Hardwaretests](TESTING.md) durchführen. Offene Punkte und Signaturstatus in den Release Notes nennen.

## Ausschlussliste

Keine privaten Hintergründe, alten Screenshots, LHM-Dumps, Sensorprotokolle, Profile, Sicherungen, Sitzungsadressen oder personenbezogenen Daten hochladen. Die fünf neutralen Screenshots unter `docs/screenshots` sind die einzigen für die Dokumentation vorgesehenen Bilder. Die Schriftdateien des Renderer-Quellstands liegen ausschließlich im Windows-Release.

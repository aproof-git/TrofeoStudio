**Deutsch** · [English](RELEASE.en.md)

# Build · Pulse

Go (siehe go.mod) · Rust 1.91.1 · Python 3 · Git · Node.js

Im Quellarchiv aus dem Installationspaket fehlen die GIFs. Kopiere BG/Atlas nach artwork/Atlas. Der Git-Checkout enthält die GIFs bereits.

```sh
go test ./...
cargo test --locked --release --manifest-path display/Cargo.toml
python3 tools/ci_package.py test
```

**Linux** · `bash linux/build.sh`

**Windows** · [CI](../.github/workflows/ci.yml) · Inno Setup · `installer/build.ps1`

Der Build bindet die SHA-256-Prüfsumme von Trofeo Display in Studio ein. Ein Tag auf main erzeugt über GitHub Actions die Windows- und Linux-Pakete samt SHA256SUMS.txt. Das Windows-Setup ist unsigniert.

## Wartung von Pulse 1.8.x

- `main` enthält den stabilen Stand. Der veröffentlichte Stand ist durch seinen Tag festgelegt. Neue Funktionen entstehen auf `develop`.
- Starte im Git-Bash-Terminal mit `bash tools/maintenance.sh hotfix lcd` für einen dringenden Fehler oder `bash tools/maintenance.sh fix editor` für eine reguläre Korrektur. Das Skript erstellt einen eigenen Arbeitsordner neben dem Repository.
- Öffne den PR gegen `maintenance/1.8`. Prüfe bei Änderungen der Ausgabe beide Ausrichtungen am Gerät. Nach Freigabe führt `bash tools/maintenance.sh integrate 123` den geprüften PR #123 zusammen und eröffnet einen eigenen PR für `develop`. Bei bereits erfolgtem Merge verwende `port 123`. Konflikte bleiben im angezeigten Arbeitsordner zur Prüfung.
- Halte die Versionsänderung getrennt. Erstelle auf Basis von `maintenance/1.8` einen Release-Branch und führe dort z. B. `python3 tools/patch_version.py prepare 1.8.3 "Deutscher Änderungstext" "English release notes"` aus. Prüfe den Diff und übernimm ihn per PR nach `maintenance/1.8`. Übertrage diesen Versions-PR nicht per Port.
- Solange 1.8 die aktuelle stabile Linie ist, übernimm den geprüften Wartungsstand über einen temporären Branch per Merge-PR nach `main`. Setze den annotierten Tag auf den übernommenen Wartungscommit oder den inhaltsgleichen Merge-Commit auf `main`. Der Tag startet den öffentlichen Build. Nach einem Wechsel der stabilen Linie muss der Freigabeweg für ältere Versionen separat geprüft werden.
- Die Windows- und Linux-Pakete erhalten eine gemeinsame SHA256SUMS.txt. Die Wartungslinie bekommt wöchentliche Dependabot-Patches. Sicherheitsmeldungen des Standardbranches separat auf Relevanz für 1.8.x prüfen.

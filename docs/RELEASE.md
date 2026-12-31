**Deutsch** · [English](RELEASE.en.md)

# Builds und Releases ab 1.3

Für 1.7 erzeugt der Windows-Job das Anwendungssymbol vor dem Go-Build mit `go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -ico web/studio.ico -o studio_windows_amd64.syso`. Linux lädt WebKitGTK erst zur Laufzeit.

## Testpakete

Öffne unter Actions den Lauf „Studio checks“ und lade nach erfolgreicher Prüfung die Artefakte `studio-windows` und `studio-linux` herunter. Entpacke zuerst das GitHub-Archiv und dann das enthaltene ZIP bzw. TAR.GZ. Die Aufbewahrungsfrist beträgt 14 Tage. Die Oberfläche zeigt bei Testbuilds `dev-<Commit>`.

Pull Requests, Pushes nach main und develop sowie manuelle Starts lösen die Tests aus. Neue Commits ersetzen laufende Prüfungen desselben Pull Requests. Der Windows-Job baut Studio auf Windows x64. Er übernimmt den Renderer 3.20.0 und seine Quellen aus `TrofeoStudio-1.2.0-Windows-x64.zip` des GitHub-Releases v1.2.0. Das Archiv und die EXE müssen die in `tools/ci_package.py` hinterlegten SHA-256-Werte haben. Bei Abweichungen die Herkunft prüfen. Die ursprüngliche Release-Datei muss verfügbar bleiben.

Linux verwendet Ubuntu 24.04, Rust 1.91.1, Cargo.lock und die Go-Version aus go.mod. Clippy, Rust-Tests, Go-Race-Tests und 40 PNG-Vorschauen ergänzen die Builds. Vor dem Taggen die [Hardwareprüfung](TESTING.md) durchführen.

## Veröffentlichung

**Ein Push eines passenden Tags veröffentlicht nach erfolgreichen Tests automatisch ein öffentliches Release.** Es gibt keinen zusätzlichen Freigabedialog. Tags nur für freigegebene Commits setzen. Die Workflow-Dateien müssen im getaggten Commit enthalten sein.

| Tagmuster | Erlaubter Commit | Ausgabe |
|---|---|---|
| vX.Y.Z-beta.N oder vX.Y.Z-rc.N | in develop enthalten | Pre-Release |
| vX.Y.Z | in main enthalten | Stable Release |

N beginnt bei 1. Vor dem Push Commit, Versionsnummer und Branch prüfen. Die Pipeline übernimmt die Version für die eingebettete Oberfläche und beide Paketnamen. Der Quellstand im Archiv entspricht dem Git-Commit vor der Versionsanpassung. Die Dateinamen der beiden Pakete und die Prüfsummen stehen in SHA256SUMS.txt. GitHub erzeugt die Release Notes. Die integrierte Berechtigung für Schreibzugriff wird nur dem Veröffentlichungsjob erteilt. Keine persönlichen Tokens hinterlegen.

Für main, develop und v*-Tags sind GitHub-Regeln für autorisierte Änderungen empfehlenswert. Die Dependabot-Konfiguration wird nach Aufnahme in den Standardbranch wirksam. Die Update-PRs zielen auf develop.

## Windows-Paket und Funktionsprüfung

Die x64-Ausgabe kombiniert den Dashboard-Editor mit dem USB-Treiber für das Thermalright Trofeo Vision 9.16. Der [Build von Trofeo Studio](../README.md#entwicklung) verwendet Go 1.25.4. Die Oberfläche und die Profilvorlagen sind in der Anwendung eingebettet.

| Bestandteil | Funktion |
|---|---|
| `TrofeoStudio.exe` | Profilverwaltung, Editor, Sensorabfrage und Protokollierung |
| `trofeo_lcd.exe` | Rendering und USB-Ausgabe mit trofeo-lcd-rs 3.20.0 |
| `SHA256SUMS.txt` | SHA-256-Prüfsummen der Paketdateien |
| `source/` | Quellarchive bzw. Quellverzeichnisse und Go-Lizenz |
| `LICENSE` und `THIRD_PARTY.md` | Lizenzbedingungen und Herkunft der Komponenten |

## Integritätsprüfung

Im entpackten Programmverzeichnis zeigt PowerShell die Prüfsummen der Paketdateien an.

```powershell
Get-FileHash -Algorithm SHA256 -Path .\TrofeoStudio.exe, .\trofeo_lcd.exe
Get-Content .\SHA256SUMS.txt
```

Die Werte müssen mit den Einträgen für die jeweiligen Dateinamen übereinstimmen. Die Studio-EXE ist nicht digital signiert. Eine Prüfsumme im selben Archiv ermöglicht die Erkennung von Übertragungs- oder Dateifehlern und ersetzt keine Signatur.

## Funktionsprüfung

**Prüfung → Alle prüfen** validiert die gespeicherten Varianten. **Alle rendern** benötigt den Windows-Renderer und funktioniert ohne USB-Verbindung. Für die visuelle Kontrolle eines einzelnen Profils steht **Trofeo-PNG** bereit.

[Änderungsprotokoll](../CHANGELOG.md) · [Prüfumfang](TESTING.md) · [Installation](../README.md#schnellstart)

## Atlas · 1.7.0

Die 40 PNG-Prüfungen betreffen 13 Atlas-Profile und sieben Classic-Vorlagen in beiden Ausrichtungen. Für Atlas müssen im Git-Stand unter `artwork/Atlas/<Name>/` jeweils `portrait.gif` und `landscape.gif` liegen. Der Paketbau kopiert die 26 Dateien nach `BG/Atlas`. Prüfe beide Archive mit den veröffentlichten SHA-256-Werten.

## 1.8 · [Installation](INSTALL.md)

Das CI-Artefakt `studio-setup` enthält das Windows-Setup (Inno Setup 6). Bei Releases zusätzlich zum ZIP und TAR.GZ die Setup-EXE in SHA256SUMS.txt prüfen. Das Linux-Archiv enthält `install.py`.

Windows- und Linux-Pakete prüfen auch bei Pull Requests beide GIF-Dateien pro Atlas-Motiv auf Vorhandensein, GIF-Kennung und Maße.

## 1.8 · Displaydienst

Die Installation enthält einen eigenen Displaydienst für das Trofeo Vision 9.16. Starte ihn unter **System → Native Displaysteuerung**. Beim Beenden von Studio bleiben das Display und die Sensorabfrage aktiv. Öffne Studio erneut und wähle **Displaydienst stoppen**, um die USB-Verbindung freizugeben.

Unter Windows registriert das Setup **TrofeoStudioDisplay** als manuell gestarteten Windows-Dienst unter LocalService. Unter Linux wird **trofeo-display.service** bei Bedarf in der systemd-Benutzersitzung angelegt. Prüfe den Status mit `Get-Service TrofeoStudioDisplay` bzw. `systemctl --user status trofeo-display.service`. Die Linux-Unit verschwindet nach dem Stopp. Der Dienst startet nach einem Neustart nicht automatisch. Die portable Ausgabe bleibt beim bisherigen Hintergrundprozess.

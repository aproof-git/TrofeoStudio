**Deutsch** · [English](README.en.md)

![Trofeo Studio](docs/branding/banner.svg)

# Trofeo Studio · Pulse

[![Release](https://img.shields.io/github/v/release/aproof-git/TrofeoStudio)](https://github.com/aproof-git/TrofeoStudio/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/aproof-git/TrofeoStudio/total)](https://github.com/aproof-git/TrofeoStudio/releases)
[![CI](https://github.com/aproof-git/TrofeoStudio/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/aproof-git/TrofeoStudio/actions/workflows/ci.yml)
[![Lizenz](https://img.shields.io/badge/Lizenz-GPL--3.0--or--later-blue)](LICENSE)
![Plattformen](https://img.shields.io/badge/platform-Windows%20x64%20%7C%20Linux%20x86__64-16766b)
![Vendor: Thermalright](https://img.shields.io/badge/vendor-Thermalright-7863ef)

**Trofeo Display** übernimmt die USB-Ausgabe für ein Thermalright Trofeo Vision 9.16 unter Windows und Linux. Studio und Displaydienst laufen unabhängig.

[**Aktuelle stabile Version**](https://github.com/aproof-git/TrofeoStudio/releases/latest) · [Changelog](CHANGELOG.md) · [GPL-3.0-or-later](LICENSE)

[Installation](docs/INSTALL.md) · [Display](docs/DISPLAY.md) · [Linux](docs/Linux.md) · [Desktop](docs/DESKTOP.md) · [Profile](docs/PROFILES.md) · [Editor](docs/EDITOR.md) · [Sensoren](docs/SENSORS.md) · [System](docs/SYSTEM.md) · [Roadmap](docs/ROADMAP.md) · [Build](docs/RELEASE.md) · [Tests](docs/TESTING.md)

## Wie läuft Trofeo Studio bei dir?

Danke für über 190 Downloads! Was klappt auf deinem Display schon gut? Wo musstest du zweimal hinschauen? Auch ein kurzer Erfahrungsbericht hilft uns.

[Feedback geben, Fehler melden oder eine Funktion vorschlagen](https://github.com/aproof-git/TrofeoStudio/issues/new/choose)

Bei Problemen helfen uns die Studio-Version, dein Betriebssystem, das Displaymodell und die Schritte zum Nachstellen. Geht es um ein Update, nenne bitte auch die bisherige Version und die Installationsart. Entferne persönliche Daten aus Screenshots und Protokollen, bevor du sie öffentlich teilst.

## Downloads und Systemanforderungen

Öffne **Assets** in der [aktuellen stabilen Version](https://github.com/aproof-git/TrofeoStudio/releases/latest). Am Ende des Dateinamens erkennst du das Paket für dein System. Die Downloadanzeige zählt die Downloads aller Releases zusammen.

| System | Datei endet auf | Voraussetzung |
|---|---|---|
| Windows x64 | `-Windows-x64-Setup.exe` | WebView2, Administratorrechte für das Setup |
| Windows x64, portabel | `-Windows-x64.zip` | WebView2, ZIP vollständig entpacken |
| Linux x86_64 | `-Linux-x86_64.tar.gz` | GTK 3, WebKitGTK 4.1, Python 3 für die Installation und USB-Zugriff |

Lade auch `SHA256SUMS.txt` aus demselben Release herunter. Lege Paket und Prüfsummendatei zusammen in einen leeren Ordner und öffne dort ein Terminal.

- **Windows** · Führe in PowerShell `Get-FileHash -Path .\TrofeoStudio-*-Windows-x64* -Algorithm SHA256` aus. Vergleiche den Hash mit dem Eintrag für genau diese Datei. Das Windows-Setup ist unsigniert.
- **Linux** · Führe `sha256sum -c --ignore-missing SHA256SUMS.txt` aus. Prüfe, dass neben deinem Archiv **OK** steht.

## Schnellstart

Sichere vor dem Update den Datenordner. Beende die bisherige LCD-Ausgabe und deaktiviere alte Autostart-Aufgaben für das Display. Schließe TRCC.

1. **Windows x64** · Starte das unsignierte Setup oder entpacke das portable ZIP vollständig. WebView2 wird benötigt.
2. **Linux x86_64** · Entpacke das Archiv und starte `python3 install.py --desktop` · [USB](docs/Linux.md)
3. Öffne **Einrichtung**, wähle deine Sensorquelle und prüfe die Zuordnung. Öffne eine Vorlage, wähle Hoch- oder Querformat und klicke auf **Auf LCD anwenden**. Mit **LCD-Dienst stoppen** gibst du die USB-Verbindung frei.

## Happy New 2027

Wähle **Vorlagen → Happy New 2027**. Über der nächtlichen Skyline leuchtet ein Feuerwerk. Die Animation wechselt mit der Ausrichtung. CPU- und GPU-Werte, Uhrzeit und RAM bleiben außerhalb des Schriftzugs. Speichere die Vorlage als eigenes Profil.

![Happy New 2027](docs/screenshots/pulse-2027.jpg)

## Vorlagen und Sensoren

13 Startprofile, das Silvester-Special und sieben Classic-Entwürfe stehen zur Auswahl. Die Classic-Vorlagen erscheinen erst nach dem Speichern in der Profilliste.

Die LCD-Ausgabe unterstützt die mitgelieferten GIF-Paare und einfache Layouts mit Text, Rechtecken, Balken und Ringen. Eigene Mediendateien, das Audiospektrum, Spiele- und Musikbildschirme sowie ältere Kachel-Layouts lassen sich in dieser Version nicht an das LCD senden. Vorhandene Entwürfe bleiben erhalten.

Unter Windows liefert LibreHardwareMonitor Daten über den lokalen Webserver. Linux verwendet hwmon. Die Praxistests erfolgten mit AMD Ryzen und NVIDIA GeForce. Verfügbare Messpunkte hängen von Hardware und Treiber ab. [Intel & Radeon](docs/ROADMAP.md#hardware)

[Atlas](docs/ATLAS.md) · [Community](CONTRIBUTING.md) · [Credits](THIRD_PARTY.md)

## Studio in Bildern

Die Aufnahmen zeigen Studio unter Linux im Offline-Modus mit simulierten Sensor- und Systemdaten. Im Offline-Modus speichert **Offline übernehmen** den Entwurf ohne USB-Ausgabe.

<details>
<summary>Profile und beide Ausrichtungen</summary>

![Meadow im Hochformat](docs/screenshots/atlas-de.png)

![Horizon mit der Profilansicht und der aufrechten Vorschau](docs/screenshots/overview.png)

![Meadow im Querformat](docs/screenshots/atlas-wide-de.png)

![Horizon mit breiter Vorschau über den Einstellungen](docs/screenshots/landscape.png)

</details>

<details>
<summary>Editor, Sensoren und Parameter</summary>

![Horizon im Editor mit Ebenen und Textformatierung](docs/screenshots/editor.png)

![Linux-Sensoren mit simulierten Temperaturen](docs/screenshots/sensors.png)

![Parameter nach Kategorien durchsuchen](docs/screenshots/parameters.png)

</details>

<details>
<summary>System und Prüfung</summary>

![Systemzustand und Autostart mit simulierten Daten](docs/screenshots/system-de.png)

![Profilprüfung und Autostartoptionen](docs/screenshots/checks.png)

</details>

## Vom Entwurf zum LCD

1. Wähle **Vorlagen** für eine persönliche Kopie. Atlas umfasst 13 Startprofile. **Happy New 2027** und sieben Classic-Entwürfe findest du in der Auswahl. Angepasste Altprofile bleiben erhalten.
2. Wechsle zwischen Hochformat (462 × 1920) und Querformat (1920 × 462). Jedes der 14 animierten Designs hat unter `BG/Atlas` einen Ordner mit `portrait.gif` und `landscape.gif`. Belasse beide Dateien zusammen.
3. Öffne **Editor → Element hinzufügen**. Ziehe die Ebene in der Vorschau an ihren Platz. Mit **Alt** setzt du sie ohne Einrasten. Prüfe beide Ausrichtungen separat.
4. **Speichern** sichert den Entwurf. **Pulse PNG** rendert die LCD-Ausgabe ohne USB. **Auf LCD anwenden** überträgt das Profil mit den unterstützten Ebenen. Unter **System** startest du dagegen eine Standardvorlage mit der aktuellen Sensorzuordnung.

Ist das Display kopfüber montiert? Aktiviere **Profil → Um 180° drehen** und klicke auf **Auf LCD anwenden**. Im Hoch- und Querformat drehen sich Hintergrund und Ebenen gemeinsam. **Pulse PNG** zeigt die gedrehte Ausgabe auch ohne USB. Live-Vorschau und Editor bleiben aufrecht.

Für die LCD-Ausgabe wähle `custom`, Skalierung `contain`, keinen Effekt, Versatz und Abdunklung null. Probiere bei Problemen zuerst eine unveränderte Vorlage. Eigene Medien bleiben im Editor verfügbar. Die routinemäßige Sicherung ersetzt keine separate Kopie deiner Medien.

<details>
<summary>Beispiel für zwei Textebenen</summary>

```text
text x=6 y=8 anchor=l size=4 w=42 font=smooth weight=medium color=#FFD68A text="CPU {cpu_temp}"
text x=94 y=8 anchor=r size=4 w=42 font=smooth weight=medium color=#62E9F7 text="GPU {gpu_temp}"
```

</details>

## Sensoren und Messprotokolle

Unter Windows starte LibreHardwareMonitor und aktiviere den lokalen Webserver. Prüfe die Adresse, zum Beispiel `http://127.0.0.1:8085`. Unter Linux wähle **Linux-Sensoren verwenden**. Prüfe vor dem Speichern als globaler Standard die realen Anschlüsse. Eine manuelle Profilzuordnung hat Vorrang.

**Sensoren OK** beschreibt die Verfügbarkeit der Kernwerte. Auch dann kann eine Temperatur zu hoch sein. **TEILWEISE** bedeutet, dass mindestens ein Kernwert fehlt. **0 RPM** kann bei stillstehenden Lüftern korrekt sein. **--** bedeutet, dass kein Messwert vorliegt.

Für einen Benchmark aktiviere die Sensorquelle und **Sensor-CSV** im Profil und wende es an. Warte die erste Messung ab, setze die Maxima zurück und lasse Studio während der Aufzeichnung laufen. Jedes erneute Anwenden beginnt eine neue Sitzung. Die mit Semikolon getrennten Dateien liegen unter `StudioData/Logs/`. Schalte die Aufzeichnung danach aus und wende das Profil erneut an.

<details>
<summary>Messpunkte in Studio und CSV, je nach Hardware</summary>

| Rolle | Bedeutung |
|---|---|
| CPU · CCD | CPU-Paket und Chiplet |
| GPU · HOT · VRAM | GPU-Kern, Hotspot und Speichertemperatur |
| DELTA | Hotspot minus GPU-Kern in Kelvin |
| DIMM1 · DIMM2 | Speichermodule |
| SSD1 · SSD2 | Laufwerke |
| RAD · REAR · TOP · PUMP | Radiator, Heck, oben und Pumpe in RPM |
| GPU1 · GPU2 | Grafikkartenlüfter |
| CPU_W · GPU_W | Leistung in Watt |
| CPU_MAX · CPU_MHZ | Heißester Kern und CPU-Takt |
| GPU_MHZ · GPU_MEM_MHZ · GPU_PPT_W | GPU-Takt, Speichertakt und PPT |
| CPU_LOAD · GPU_LOAD | Auslastung in Prozent |
| VRAM_USED · VRAM_TOTAL | Belegter und gesamter Grafikspeicher in MiB |
| BOARD · CHIPSET | Mainboard und Chipsatz |

</details>

## Updates, Autostart und Wiederherstellung

Vor dem Update die LCD-Ausgabe stoppen, Studio beenden und den vollständigen Datenordner kopieren. Sichere insbesondere `StudioData`, `BG`, `layouts` und `trofeo.conf`. Das Setup fragt vor dem Ersetzen einer erkannten Installation nach. Portable Kopien bleiben separat.

- **Windows installiert** · `%LOCALAPPDATA%\TrofeoStudio\Data` des ausführenden Kontos
- **Windows portabel** · Daten im entpackten Studio-Ordner
- **Linux** · `${XDG_DATA_HOME:-$HOME/.local/share}/trofeo-studio` oder der mit `--data-dir` gewählte Pfad

Richte den Studio-Autostart unter **System** aus dem endgültigen Installationsordner ein. Prüfe nach erneuter Anmeldung den Startpfad. Studio setzt die letzte Ausgabe fort. Ein manueller Stopp bleibt gespeichert. Für eine Wiederherstellung stoppe die Ausgabe und wähle einen Sicherungspunkt unter **System**.

## Fehlersuche

| Symptom | Erste Prüfung |
|---|---|
| Das Fenster bleibt leer | Prüfe WebView2 bzw. WebKitGTK. Starte Studio zur Diagnose mit `--browser`. |
| Das LCD bleibt leer | Schließe TRCC und andere Displayprogramme. Prüfe USB, die Linux-Geräteregel und den Dienst unter System. |
| Eine Vorlage fehlt oder bleibt dunkel | Prüfe beide GIF-Dateien und die Ausrichtung. Entpacke das vollständige Paket in einen neuen Ordner. |
| Die Lüfterwerte passen nicht | Vergleiche die Drehzahlen mit der Sensorquelle. Die Kanalnummern können sich zwischen Windows und Linux unterscheiden. |
| Die USB-Rate liegt unter 30 FPS | 24 und 30 FPS sind Zielwerte. Die USB-Rate zeigt übertragene Bilder pro Sekunde. Die Spiel-FPS werden in Pulse nicht an das LCD übergeben. |

## Entwicklung

### Tests und Dokumentation

Führe diese Prüfungen im Linux-Checkout aus. Der UI-Test benötigt Playwright und Chromium. Setze bei Bedarf `CHROME` auf die Browserdatei. Verwende `--screenshots` nur, wenn du die Bilder der Anleitung ersetzen möchtest.

```sh
go test -race -count=1 ./...
cargo test --locked --release --manifest-path display/Cargo.toml
python3 tools/ci_package.py test
bash linux/build.sh
python3 tools/browser_test.py dist/TrofeoStudio/trofeo-studio
```

[Build](docs/RELEASE.md) · [Tests](docs/TESTING.md) · [GitHub Issues](https://github.com/aproof-git/TrofeoStudio/issues) · [Community](CONTRIBUTING.md) · [Credits](THIRD_PARTY.md)

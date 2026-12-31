**Deutsch** · [English](README.en.md)

# Trofeo Studio 1.8.0-beta.2

Die Installation enthält einen eigenen Displaydienst für das Trofeo Vision 9.16. Starte ihn unter **System → Native Displaysteuerung**. Beim Beenden von Studio bleiben das Display und die Sensorabfrage aktiv. Öffne Studio erneut und wähle **Displaydienst stoppen**, um die USB-Verbindung freizugeben.

Die öffentliche Beta enthält Windows-Setup, Linux-Benutzerinstallation, Profilverwaltung, sieben Classic-Vorlagen und den visuellen Editor. Die direkte USB-Ausgabe für das Trofeo Vision 9.16 ist optional. Der bisherige Renderer bleibt Standard.

[Public Beta 2](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.8.0-beta.2) · [Native Displaysteuerung](docs/DISPLAY.md)

[Editor](docs/EDITOR.md) · Elemente visuell auswählen und direkt in der Vorschau bearbeiten. Alle bisherigen Werkzeuge findest du unter **Experte**.

Sichere vor dem Update den Datenordner. Die Windows-Beta ist nicht signiert.

[Profile verwalten](docs/PROFILES.md) · Profile suchen, umbenennen und archivieren. Nach einer Sicherung entfernt Studio unveränderte, inaktive Classic-Standardprofile. Angepasste und aktive Altprofile bleiben als persönliche Profile erhalten.

[Installation und Updates](docs/INSTALL.md) · Windows-Setup und Linux-Installation mit optionalem Desktop-Symbol. Die portablen Downloads unten beziehen sich auf 1.7.

[Desktop](docs/DESKTOP.md) · Bei aktiver LCD-Ausgabe schließt **Studio beenden** den Editor. Der Hintergrundprozess aktualisiert Sensoren und Display weiter. Ein erneuter Start öffnet den Editor. Zum vollständigen Beenden zuerst die LCD-Ausgabe stoppen, dann Studio beenden.

![Trofeo Studio — designed for Thermalright Trofeo Vision 9.16](docs/branding/banner.svg)

[![Release](https://img.shields.io/github/v/release/aproof-git/TrofeoStudio)](https://github.com/aproof-git/TrofeoStudio/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/aproof-git/TrofeoStudio/total)](https://github.com/aproof-git/TrofeoStudio/releases)
[![CI](https://github.com/aproof-git/TrofeoStudio/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/aproof-git/TrofeoStudio/actions/workflows/ci.yml)
[![Lizenz](https://img.shields.io/badge/Lizenz-GPL--3.0--or--later-blue)](LICENSE)
![Plattformen](https://img.shields.io/badge/platform-Windows%20x64%20%7C%20Linux%20x86__64-16766b)
![Vendor: Thermalright](https://img.shields.io/badge/vendor-Thermalright-7863ef)

**Gestalte dein Dashboard für das Thermalright Trofeo Vision 9.16 im Studio.** Platziere Temperaturen, Drehzahlen und Spiel-FPS im Hoch- oder Querformat. Speichere eigene Profile und übertrage das gewünschte Layout per USB auf das Display.

[Roadmap](docs/ROADMAP.md) · [Hardware-Teststand](docs/ROADMAP.md#hardware) · [Versionsgeschichte](docs/ROADMAP.md#versionsgeschichte)

**Atlas** · [Atlas und Update](docs/ATLAS.md)

Bei eigenen Layouts mit Spektrum-Ebene findest du **Profil → Leistung & Audio → Audiospektrum anzeigen**. Die Anzeige ist auch bei älteren Entwürfen zunächst aus. Die Einstellung gilt für beide Ausrichtungen des Profils. Wenn du im Editor eine Spektrum-Ebene hinzufügst, schaltet sich die Anzeige ein. Beim Ausblenden bleiben deine Ebenen erhalten. Erst beim Anwenden ändert sich das LCD. Der Musikbildschirm hat einen eigenen Schalter.

**Atlas · 13 Profile** – Mit dem vollständigen Grafikpaket lädt Studio die Profile und ihre animierten Hintergründe automatisch. Wähle links ein Profil und wechsle über der Vorschau die Ausrichtung. Das passende GIF wechselt mit. **Vorlagen** öffnet eine bearbeitbare Kopie. **Auf LCD anwenden** aktiviert sie.

Entpacke das gesamte Paket. Jeder Ordner unter `BG/Atlas` enthält `portrait.gif` (462 × 1920) und `landscape.gif` (1920 × 462). Nach einer Sicherung entfernt Studio unveränderte, inaktive Classic-Standardprofile. Angepasste und aktive Altprofile bleiben als persönliche Profile erhalten.

<details>
<summary><strong>Inhaltsverzeichnis</strong></summary>

- [Neu in 1.7](#neu-in-17)
- [Stabile Downloads · 1.7.0](#stabile-downloads--170)
- [Schnellstart](#schnellstart)
- [Kompatibilität](#kompatibilität)
- [Profile](#profile)
- [Hochformat und Querformat](#hochformat-und-querformat)
- [Updates und Datensicherung](#updates-und-datensicherung)
- [Editor](#editor)
- [Medien](#medien)
- [Sensoren](#sensoren)
- [Parameter](#parameter)
- [Messprotokolle](#messprotokolle)
- [Autostart](#autostart)
- [Fehlersuche](#fehlersuche)
- [Entwicklung](#entwicklung)
- [Herkunft und Lizenz](#herkunft-und-lizenz)

</details>

## Neu in 1.7

Das Desktop-Fenster merkt sich seine Position. Über das Tray-Menü öffnest du den Editor erneut oder wechselst zum Browser. Windows startet bei gültigem aktivem Profil den LCD-Renderer. Die Vorlagenauswahl bietet sieben Classic-Designs.

Studio entfernt die gestrichelten Zierlinien aus unveränderten Atlas-Layouts. Es prüft Hoch- und Querformat einzeln, auch bei Kopien. Eigene Layoutänderungen bleiben erhalten. Vor der Umstellung sichert Studio die Bibliothek unter `StudioData/Backup/*-pre-1.7.json`. Mit **Auf LCD anwenden** aktualisierst du das aktive Display.

13 animierte Profile für Windows und Linux. Das passende Motiv lädt automatisch im Hoch- und Querformat.

![Atlas · Hochformat](docs/screenshots/atlas-de.png)

### Einrichtung und System

**Windows x64 und Linux x86_64** · [Pakete und Prüfsummen](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.7.0)

[Einrichtung und System](docs/SYSTEM.md) · [Sensoren](docs/SENSORS.md) · [Linux](docs/Linux.md) · [Tests](docs/TESTING.md) · [Änderungen](CHANGELOG.md)

**System** prüft USB, Renderer, Profile, Medien und Sensoren. Hier kannst du den Autostart verwalten, die Profilbibliothek sichern und einen früheren Stand wiederherstellen.

![Systemzustand mit Beispieldaten](docs/screenshots/system-de.png)

**Einrichtung** startet bei einer neuen Profilbibliothek. Bei bestehenden Installationen öffnest du den Assistenten links. Wähle Studio- und LCD-Sprache, Ausrichtung, Sensoren und Vorlage. Prüfe die Momentaufnahme und ordne Lüfter nach der Verkabelung zu. Ohne Quelle wähle **Später einrichten**. Eine PNG-Vorschau benötigt den passenden Renderer. Autostart bleibt ohne Zustimmung unverändert. Studio sichert die Profilbibliothek und speichert ein neues Profil. Erst **Auf LCD anwenden** ändert das Display.

**trofeo_lcd.exe beenden** stoppt unter Windows den Renderer dieser Installation in derselben Sitzung. Bei älteren Instanzen kann eine zweite Bestätigung für erzwungenes Beenden erscheinen. Eine unterbrochene USB-Übertragung kann ein erneutes Verbinden erfordern. **LCD-Dienst stoppen** beendet unter Linux den von Studio gestarteten Renderer. Studio, der optionale Watt-Dienst und Autostart bleiben erhalten. Zum Neustart das Profil erneut anwenden.

### Sprache und Hardware

Wähle in der Kopfzeile **Deutsch** oder **English**. Studio merkt sich die Auswahl pro Datenordner nach der Einrichtung in `StudioData/profiles.json` und liest ältere Einstellungen aus `StudioData/language.txt`. Deine Entwürfe, die LCD-Sprache, Profilnamen, Sensor-IDs und Konfigurationsschlüssel bleiben erhalten.

Studio erweitert die Sensorverwaltung für Intel-CPUs und AMD Radeon. Die [Testanleitung](docs/SENSORS.md#intel-und-radeon-in-17) beschreibt die neuen Rollen und die GPU-Auswahl. Die verfügbaren Messwerte hängen von Hardware und Treiber ab.

## Stabile Downloads · 1.7.0

| System | Paket | Einstieg |
|---|---|---|
| Windows x64 | [ZIP herunterladen](https://github.com/aproof-git/TrofeoStudio/releases/download/v1.7.0/TrofeoStudio-1.7.0-Windows-x64.zip) | [Windows starten](#windows-starten) |
| Linux x86_64 | [TAR.GZ herunterladen](https://github.com/aproof-git/TrofeoStudio/releases/download/v1.7.0/TrofeoStudio-1.7.0-Linux-x86_64.tar.gz) | [Linux starten](#linux-starten) |

[SHA-256-Prüfsummen](https://github.com/aproof-git/TrofeoStudio/releases/download/v1.7.0/SHA256SUMS.txt) für 1.7.0. [Alle Releases](https://github.com/aproof-git/TrofeoStudio/releases) · [Änderungen](CHANGELOG.md) · [Sensoren einrichten](docs/SENSORS.md) · [Roadmap](docs/ROADMAP.md) · [Mitmachen](CONTRIBUTING.md) · [Builds und Releases](docs/RELEASE.md)

![Trofeo Studio mit der Profilauswahl links, den Einstellungen in der Mitte und der Hochformatvorschau von Horizon Pro rechts](docs/screenshots/overview.png)

*Horizon Pro in der Entwurfsansicht. Die Screenshots zeigen die Bedienoberfläche mit simulierten Messwerten.*

[Schnellstart](#schnellstart) · [Autostart](#autostart) · [Updates](#updates-und-datensicherung) · [Kompatibilität](#kompatibilität) · [Profile](#profile) · [Ausrichtung](#hochformat-und-querformat) · [Editor](#editor) · [Medien](#medien) · [Sensoren](#sensoren) · [Parameter](#parameter) · [Messprotokolle](#messprotokolle) · [Fehlersuche](#fehlersuche) · [Entwicklung](#entwicklung)

## Schnellstart

Wähle das Paket für dein Betriebssystem aus der Tabelle. Entpacke das vollständige Archiv an einem dauerhaften Ort. Studio und der zugehörige Renderer müssen im selben Ordner bleiben. Das Fenster nutzt unter Windows WebView2 und unter Linux WebKitGTK 4.1. Das LCD und zusätzliche Sensorquellen kannst du später einrichten.

### Windows starten

1. Entpacke das ZIP in einen beschreibbaren Ordner, in dem nur vertrauenswürdige Benutzer Dateien ändern dürfen. Prüfe vor dem Start die Herkunft des Pakets. Die EXE ist unsigniert.
2. Starte `TrofeoStudio.exe` neben `trofeo_lcd.exe` und bestätige die Windows-Abfrage für Administratorrechte.
3. Für zusätzliche Messwerte richte [LibreHardwareMonitor](#windows-mit-librehardwaremonitor) ein.

### Linux starten

Das x86_64-Paket benötigt glibc ab 2.39, libudev und libpulse. Öffne ein Terminal im Downloadordner. Die folgenden Befehle verwenden für die Erstinstallation den Pfad `~/.local/opt/TrofeoStudio`.

```bash
mkdir -p "$HOME/.local/opt"
tar -xzf TrofeoStudio-1.7.0-Linux-x86_64.tar.gz -C "$HOME/.local/opt"
cd "$HOME/.local/opt/TrofeoStudio"
sha256sum -c SHA256SUMS.txt
```

Wenn die Prüfsummen stimmen, starte Studio als normaler Benutzer mit `./trofeo-studio`. Die lokale Adresse steht auch im Terminal. Für die Ausgabe am Display richte einmalig den [USB-Zugriff über udev](docs/Linux.md#usb-ausgabe) ein. Für Messwerte ist [hwmon](#linux-mit-hwmon) voreingestellt.

### Das erste Dashboard anzeigen

1. Wähle **01 Duel** und die Ausrichtung deines Displays. **Trofeo-PNG** rendert eine Vorschau mit FPS-Feld und Temperaturanzeigen.
2. Schließe das LCD an. Beende andere Programme, die dasselbe Gerät ansteuern, auch einen Renderer aus einer älteren Installation.
3. Wähle **Auf LCD anwenden**. Studio prüft das Profil, sichert die Konfiguration und startet den Renderer bei Bedarf.

**Speichern** ändert nur den Entwurf. Das LCD zeigt bis zum erneuten Anwenden die aktive Fassung. Für den nächsten Desktop-Login kannst du den [Autostart](#autostart) einrichten.

## Kompatibilität

| Merkmal | Trofeo Vision 9.16 |
|---|---|
| Zielplattform | Windows 11 x64 oder Linux x86_64 mit System-WebView oder lokalem Browser |
| Zielgerät | Thermalright Trofeo Vision 9.16, USB-ID `0416:5408` |
| Auflösung | 1920 × 462 Pixel im Querformat, 462 × 1920 Pixel im Hochformat |
| Mitgelieferte Profile | 13 Atlas-Profile und sieben klassische Vorlagen mit je einem Layout für Hoch- und Querformat |
| Treiber | [haven80/trofeo-lcd-rs](https://github.com/haven80/trofeo-lcd-rs), mitgelieferter Build 3.20.0 |

Der Treiber unterstützt auch die Modelle Trofeo Vision 11.3 und 6.86. Ihre Auflösungen und Seitenverhältnisse unterscheiden sich vom 9.16. Die mitgelieferten Layouts und die Entwurfsvorschau sind auf das 9.16 abgestimmt. Bei anderen Panelgrößen können Anpassungen erforderlich sein.

### Funktionen und Hardware

| Funktion | Windows x64 | Linux x86_64 |
|---|---|---|
| Editor, 13 Atlas- und sieben klassische Vorlagen, Hoch- und Querformat | Ja | Ja |
| Sensorquelle für Studio | LibreHardwareMonitor (LHM) | hwmon oder lokales LHM |
| NVIDIA GeForce RTX 4080 SUPER | LHM | NVML, eingeschränkter Ersatz über nvidia-smi |
| CPU-Leistung im Ryzen-Testsystem | LHM, Messpunkt Package | RAPL, optionaler Watt-Dienst |
| Spiel-FPS | Windows-Renderer mit ETW | MangoHud oder externe FPS-Datei |
| Autostart | Aufgabenplanung | XDG |

Am Display getestet wurden AMD Ryzen und NVIDIA GeForce. Studio erkennt auch [Intel-CPUs und AMD Radeon](docs/SENSORS.md#intel-und-radeon-in-17), soweit die Sensorquelle Messwerte liefert. Die [Hardwareübersicht](docs/ROADMAP.md#hardware) zeigt den Teststand für Windows und Linux.

### Aufgaben der Komponenten

**Trofeo Studio** verwaltet Profile, stellt den Editor bereit und verarbeitet zusätzliche Sensorwerte. Die Oberfläche läuft auf `127.0.0.1` mit einem wechselnden lokalen Port. **trofeo-lcd-rs** erzeugt die Displaybilder, liest native Systemwerte aus und überträgt die Bilder per USB. Beide Pakete enthalten Studio und Renderer. Für den normalen Start brauchst du weder Python noch Node.js. Der optionale Linux-Watt-Dienst nutzt Python.

| Komponente | Verwendung |
|---|---|
| Linux · hwmon | Standardquelle für lokale Messwerte. |
| NVML / nvidia-smi | Zusätzliche NVIDIA-spezifische Messwerte. |
| Linux · [Watt-Dienst](docs/Linux.md#optionaler-watt-dienst) und [MangoHud](docs/Linux.md#steam-mit-mangohud) | CPU-Paketleistung bei fehlendem RAPL-Lesezugriff und Spiel-FPS. |
| Windows · [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor/releases) (LHM) | Zusätzliche Temperaturen und Drehzahlen, Studio-Livewerte, Maxima und Sensor-CSV. Empfohlen für Thermal und Horizon Pro. |
| Windows · [PawnIO](https://github.com/namazso/PawnIO) | Direkte Temperatur- und Leistungsmessung unterstützter AMD-Ryzen-Prozessoren durch den Treiber. Bei fehlenden CPU-Werten kann LHM als weitere Quelle dienen. |
| Grafikkartentreiber des Herstellers | GPU-Auslastung, Takt, Temperatur und Leistung. Welche Messwerte verfügbar sind, hängt von Modell und Treiber ab. |
| [FFmpeg](https://ffmpeg.org/download.html) | Videohintergründe. Der Renderer muss unter Windows `ffmpeg.exe` und unter Linux `ffmpeg` finden können. Für Bilder und animierte GIFs ist FFmpeg entbehrlich. |

Wetter und andere Onlinefunktionen des Treibers können auf externe Dienste zugreifen. In der Standardkonfiguration sind kein Wetterort und keine persönlichen Sensorzuordnungen hinterlegt. LHM und beide Protokolle sind deaktiviert.

## Profile

**Atlas** · Duel, Apex, Prism, Horizon, Glacier, Canopy, Ember, Ion, Meadow, Allstars, Aura, Raptor, Rooms

![Atlas · Querformat](docs/screenshots/atlas-wide-de.png)

[Atlas und Update](docs/ATLAS.md)

### Klassische Vorlagen

| Profil | Schwerpunkt |
|---|---|
| **Bildrate** | Großes FPS-Feld mit farbiger Skala |
| **Systemlast** | Uhrzeit, Systemlast und Datenträgeraktivität |
| **Spiel-Overlay** | Kompakte Spielstatistiken mit großer Fläche für eigene Motive |
| **Uhr & Netzwerk** | Uhrzeit, Datum, Netzwerk und Ressourcen über einem eigenen Hintergrund |
| **Kühlung** | 16 Kacheln für Temperaturen, Lüfter, Pumpe, Leistung und Bildrate |
| **Sensoren & Maxima** | Aktuelle Werte und Maxima für CPU, GPU, Kühlung, RAM und Laufwerke |
| **Temperatur & Takt** | Temperaturvergleich mit CPU- und GPU-Takt (GPU-Takt über die Sensorquelle) |

Nach einer Sicherung entfernt Studio unveränderte, inaktive Classic-Standardprofile. Angepasste und aktive Altprofile bleiben als persönliche Profile erhalten.

**Profil duplizieren** übernimmt Layout und Sensorzuordnung in einen neuen Entwurf. Die Protokollierung bleibt dabei ausgeschaltet. **Zurücksetzen** stellt bei einem mitgelieferten Profil beide Ausrichtungen im Entwurf wieder her. Eigene Profile lassen sich löschen, sobald ein anderes Profil aktiv ist.

## Hochformat und Querformat

![Horizon Pro mit vier Messbereichen im Querformat](docs/screenshots/landscape.png)

Die Auswahl über der Vorschau wechselt zwischen **Hochformat** (462 × 1920) und **Querformat** (1920 × 462). Für jede Ausrichtung speichert Studio das Layout, die Ebenen, die Kachelanordnung sowie Skalierung, Position und Versatz des Hintergrunds separat. Atlas speichert pro Ausrichtung eine eigene Mediendatei. Klassische Profile teilen sich den Hintergrund. Sensorzuordnung und Protokollierung gelten für beide Ausrichtungen.

Bei **Thermal** verteilen sich die 16 Kacheln im Querformat auf zwei Reihen. **Horizon Pro** zeigt CPU, GPU, Kühlung und Speichertemperaturen nebeneinander. Über **Trofeo-PNG** lässt sich die gewählte Ansicht vor der Übertragung mit dem Treiber prüfen. **Auf LCD anwenden** aktiviert die ausgewählte Ausrichtung. Bei umgekehrter Montage dreht `flip` die Ausgabe um 180°.

## Updates und Datensicherung

Beende Studio und den laufenden Renderer. Sichere den [Datenordner](#speicherorte-und-wiederherstellung) einschließlich der Medien. Entpacke die neue Version zunächst separat und behalte die Sicherung, bis du das Profil geprüft hast.

- **Windows** · Übernimm aus dem alten Programmordner die eigenen Daten einschließlich `StudioData`, `BG`, `layouts` und `trofeo.conf`. Verwende die beiden ausführbaren Dateien aus dem neuen Paket.
- **Linux** · Der Datenordner liegt standardmäßig außerhalb des Programmordners. Starte die neue Version im selben Benutzerkonto und verwende bei einem eigenen Datenpfad wieder dasselbe `--data-dir`. Behalte Studio und Renderer als zusammengehöriges Paar.

Prüfe Sensoren und Vorschau und wende dein Profil erneut an. Wenn sich der Programmpfad geändert hat, aktualisiere den [Autostart](#autostart). Beim Wechsel zwischen Betriebssystemen müssen lokale Medienpfade und Sensor-IDs geprüft werden.

### Frühere Windows-Profile aus Version 1.1.0

1. LCD-Ausgabe stoppen, Studio beenden und den Installationsordner sichern.
2. Bei unverändertem Renderer 3.20.0 genügt es, `TrofeoStudio.exe` im bisherigen Ordner zu ersetzen. Die Prüfsumme des Renderers steht unter [Entwicklung](#entwicklung).
3. Beim ersten Start legt Studio vor der Umstellung eine Kopie der bisherigen Profilbibliothek unter `StudioData/Backup/` an. Die mitgelieferten Profile erhalten die zweite Ansicht. Unveränderte Hochformatvorlagen, die bereits auf Querformat eingestellt waren, erhalten das neue Querformatlayout.
4. Bei eigenen Profilen dient das vorhandene Layout als Ausgangspunkt für die zweite Ansicht. Individuell bearbeitete Querformate bleiben erhalten. Positionen und Größen bei Bedarf im Editor anpassen.
5. Die gewünschte Ansicht prüfen und erneut auf das LCD anwenden. Bis dahin bleibt die bisherige Treiberkonfiguration aktiv.

## Editor

![Freier Layout-Editor mit Ebenenauswahl, Position, Größe und Textvariablen](docs/screenshots/editor.png)

### Ein Dashboard gestalten

1. **Neu** legt ein Profil mit Uhr und Temperaturen an. Alternativ ein vorhandenes Profil duplizieren.
2. Unter **Profil** die Ausrichtung festlegen. Unter **Editor → Experte** das freie Layout `custom` wählen. Über **Als Ebenen laden** lässt sich eine der 47 Vorlagen in der passenden Ausrichtung übernehmen. Die Auswahl ersetzt die Ebenen des Entwurfs nach Bestätigung.
3. Unter **Standard → ＋ Element hinzufügen** beispielsweise ein Textfeld, einen Balken oder ein Audiospektrum hinzufügen. Das Element in der Vorschau verschieben oder über die nummerierte Liste auswählen.
4. Position (`x`, `y`) und Größe (`w`, `h`) in Prozent einstellen. Der Anker legt fest, welcher Punkt des Elements an den Koordinaten liegt. `anchor=c` zentriert das Element, `anchor=l` und `anchor=r` richten es links oder rechts aus.
5. Das Ergebnis mit **Trofeo-PNG** prüfen. Für den Vergleich stehen die Zustände Standard, Wiedergabe, Musik und Gaming zur Verfügung.

Die Browseransicht erleichtert die Platzierung. Für Schriftgrößen, Effekte und feste Layouts liefert **Trofeo-PNG** die genauere Vorschau des Originalrenderers. Bewegung, Audioverhalten und USB-Ausgabe lassen sich abschließend am angeschlossenen LCD beurteilen.

<details>
<summary>Beispiel für ein freies Layout mit Temperaturen und Audiospektrum</summary>

Unter **Editor → Layout-Quelltext** den Block einfügen und **Ebenen aktualisieren** wählen. Das Beispiel verwendet native Treibervariablen und lässt die Mitte für ein eigenes Hintergrundmotiv frei.

```text
rect x=0 y=0 w=100 h=19 color=#061322 opacity=70
text x=5 y=4 anchor=l size=4 color=#66F2D1 text="CPU {cpu}"
text x=95 y=4 anchor=r size=4 color=#FF617A text="GPU {gpu}"
text x=5 y=10 anchor=l size=5 color=#FFFFFF text="{cpu_temp}"
text x=95 y=10 anchor=r size=5 color=#FFFFFF text="{gpu_temp}"
text x=5 y=15 anchor=l size=3 color=#FFFFFF text="{cpu_freq}"
text x=95 y=15 anchor=r size=3 color=#FFFFFF text="{gpu_power}"
spectrum x=5 y=85 w=90 h=8 style=mirror bars=48 sym=true color=#66F2D1 color2=#FF617A
text x=50 y=97 w=90 anchor=c size=3 color=#FFFFFF text="{song}"
```

Mit `music_screen=false` bleibt das Dashboard bei Musikwiedergabe aktiv. Die Spektrum-Ebene lässt sich separat einblenden. Ob `{song}` einen Titel anzeigt, hängt von den verfügbaren Medieninformationen des Players ab.

Freie Layouts unterstützen bis zu 200 Elemente. Spätere Zeilen werden über früheren Elementen gezeichnet. Der separate Kacheleditor für `tiles` unterstützt bis zu 16 Kacheln. In der Textdarstellung trennt ein Komma die Spalten und `|` die Zeilen.

</details>

## Medien

Die Profile starten mit einem dunklen Hintergrund. Für eigene Bilder und Animationen bieten **Mood Gaming** und **Mood Focus** besonders viel freie Fläche.

- **Medien → Importieren** kopiert eine Datei nach `BG/Studio/`. Die Originaldatei bleibt erhalten. Der Browserimport ist auf 256 MiB pro Datei begrenzt.
- Vorhandene Dateien können direkt unter `BG/` abgelegt werden. **Aktualisieren** liest die Galerie neu ein.
- **Zufälliges Mood-GIF** wählt bei jedem Klick ein Motiv aus `BG/Mood/`. Nach dem Anwenden bleibt die Auswahl im Profil gespeichert.
- Die Galerie zeigt GIFs als Standbilder. In der Vorschau wird das ausgewählte GIF animiert. Für Animationen das Feld **Hintergrund** verwenden. Eine `image`-Ebene eignet sich für statische Grafiken.

| Skalierung | Ergebnis |
|---|---|
| `original` | Behält die Originalgröße bei. Geeignet für Motive mit 462 × 1920 Pixeln im Hochformat. |
| `contain` | Zeigt das vollständige Motiv. Je nach Seitenverhältnis bleiben Ränder sichtbar. |
| `cover` | Füllt die Fläche vollständig und beschneidet überstehende Bildbereiche. |
| `stretch` | Passt Breite und Höhe unabhängig an. Das Motiv kann verzerrt wirken. |

Bei zu dunklen Motiven zuerst `background_dim` reduzieren. Im Profil Thermal zusätzlich `tiles_opacity` prüfen. Im freien Layout können große Rechtecke mit hoher Deckkraft den Hintergrund verdecken.

## Sensoren

Wähle unter **Sensoren → Sensoren zuordnen** für Radiator, Gehäuse, Pumpe und oberen Lüfter jeweils den passenden RPM-Messpunkt. Die Beschriftung auf dem LCD legst du im Editor fest.

### Linux mit hwmon

1. Öffne **Sensoren → Linux-Sensoren verwenden**. Prüfe, dass als Quelle `hwmon` eingetragen ist.
2. Öffne **Sensoren zuordnen · je Profil → Lokale Sensoren laden**. Vergleiche die Gerätepfade und aktuellen Werte. Bei Bedarf hilft die Ausgabe von `sensors` im Terminal.
3. Wähle bei NVIDIA für GPU1 und GPU2 die NVML-Drehzahlen, sofern verfügbar. Für CPU-Leistung und Spiel-FPS findest du die [Einrichtung unter Linux](docs/Linux.md#spiel-fps-und-cpu-leistung).

### Windows mit LibreHardwareMonitor

1. LibreHardwareMonitor als Administrator starten und **Options → Remote Web Server → Run** aktivieren. Der Standardport ist `8085`.
2. In Studio das gewünschte Profil auswählen und unter **Sensoren** **LHM aktiv** auf `true` setzen oder **Global · Ein** beibehalten.
3. Als Adresse `http://127.0.0.1:8085` ohne den Zusatz `/data.json` eintragen. Das voreingestellte Messintervall beträgt zwei Sekunden.
4. **Sensoren zuordnen · je Profil → Lokale Sensoren laden** öffnen. Die Vorschau funktioniert auch bei deaktiviertem Sensorabruf.

Für den Betrieb auf demselben PC genügt der lokale Zugriff. Eine Portweiterleitung ist nicht erforderlich. Die lokale Adresse in Studio begrenzt nur das Ziel der Abfrage. Die Erreichbarkeit des LHM-Webservers im Netzwerk hängt von dessen Einstellungen und der Firewall ab.

### Lüfter und Pumpe identifizieren

Die Nummerierung von Lüftern wie `Fan #1` (LHM) oder `fan1` (hwmon) hängt vom Mainboard und seiner Verkabelung ab. Die RPM-Werte der gewählten Quelle mit der Anzeige im UEFI oder in der Lüftersteuerung vergleichen. Für die Zuordnung einer Pumpe deren Drehzahlanzeige verwenden, ohne die Pumpe abzuschalten.

| Physischer Anschluss | Feld in Studio | Treiberparameter | Studio-Rolle |
|---|---|---|---|
| CPU- oder Radiatorlüfter | `RAD` | `lhm_cpu_fan` | `RAD` |
| Gehäuselüfter | `REAR` | `lhm_case_fan` | `REAR` |
| Pumpe einer Wasserkühlung | `PUMP` | `lhm_pump` | `PUMP` |
| Weiterer Gehäuselüfter | `TOP` | Nur in Studio verfügbar | `TOP` |

Prüfe bei Unsicherheit die Verkabelung und vergleiche die Drehzahlen mit den Angaben im BIOS.

### Globale Zuordnung und Ausnahmen

1. Im eingerichteten Profil unter **Sensoren** die Zuordnung prüfen und **Als globalen Standard speichern** wählen. Das speichert den Entwurf und übernimmt feste Messpunkte, deaktivierte Rollen und Lüfternamen für dieselbe Quelle. Automatische Rollen bleiben automatisch.
2. Andere Profile erben die Zuordnung. Eigene Messpunkte und Lüfternamen behalten Vorrang. Ein globaler Standard aktiviert die Sensoren bei allen Profilen dieser Quelle, auch bei bereits gespeicherten Standards. „Aus · nur dieses Profil“ setzt eine Ausnahme, „Global · Ein“ hebt sie auf. Intervall, Warnwerte und CSV bleiben pro Profil. Für LHM und hwmon gelten getrennte Standards.
3. Bei Bedarf einzelne Rollen im Zielprofil ändern. Die übrigen Zuordnungen bleiben erhalten.
4. **Auf LCD anwenden** aktualisiert das aktive Profil. **Globalen Standard entfernen** speichert den Entwurf und entfernt die Vorgabe dieser Quelle. Lokale Ausnahmen bleiben bestehen.

### Messpunkte je Profil auswählen

![Zuordnung von Messpunkten mit einer simulierten Pumpe im Offline-Test](docs/screenshots/sensors.png)

Die Auswahllisten filtern nach Einheit. Bei mehreren gleichnamigen Sensoren den vollständigen Gerätepfad prüfen. Für ein Laufwerk beispielsweise die aktuelle Temperatur auswählen. Ein ebenfalls in °C angegebener Warn- oder Grenzwert würde eine konstante Zahl liefern.

| Studio-Rolle | Messwert |
|---|---|
| `CPU`, `CCD` | CPU Package oder Core (Tctl/Tdie) und optional CCD1 (Tdie) |
| `GPU`, `HOT`, `VRAM` | Kerntemperatur, Hotspot und Speichertemperatur derselben Grafikkarte |
| `DELTA` | Automatisch berechnete Differenz zwischen Hotspot und GPU-Kerntemperatur in Kelvin |
| `DIMM1`, `DIMM2` | Temperaturen zweier Speichermodule, unabhängig von der Steckplatznummer |
| `SSD1`, `SSD2` | Aktuelle Temperatur des jeweiligen Laufwerks, etwa Composite Temperature. Automatische Zuordnung prüfen und bei Bedarf anhand des Gerätemodells korrigieren. |
| `RAD`, `REAR`, `TOP`, `PUMP` | Drehzahlen der ausgewählten Lüfter und der Pumpe in RPM |
| `GPU1`, `GPU2` | Drehzahlen der Grafikkartenlüfter |
| `CPU_W`, `GPU_W` | Leistungsaufnahme in Watt |
| `CPU_MAX`, `CPU_MHZ` | Heißester gemeldeter Kern in °C und höchster gemeldeter CPU-Takt in MHz |
| `GPU_MEM_MHZ`, `GPU_PPT_W` | Speichertakt in MHz und separat gemeldete GPU-PPT in Watt |
| `GPU_MHZ` | GPU-Takt in MHz, bei LHM beispielsweise GPU Core in der Gruppe Clocks |
| `CPU_LOAD`, `GPU_LOAD` | CPU- und GPU-Auslastung in Prozent |
| `VRAM_USED`, `VRAM_TOTAL` | Belegter und gesamter Grafikspeicher in MiB |
| `BOARD`, `CHIPSET` | Mainboard- und Chipsatztemperatur, sofern eindeutig identifiziert |

**Automatisch** verwendet die erkannten Messpunkte. Bei ähnlichen Bezeichnungen den Messpunkt explizit auswählen.

Nach der Zuordnung **Auf LCD anwenden** wählen und die Anzeige mit den Werten der gewählten Quelle vergleichen. Nach Hardwarewechseln oder umbenannten Sensoren die Messpunkte erneut laden.

### Status und Warnfarben

| Anzeige | Bedeutung |
|---|---|
| `AUS` | Der laufende Sensorabruf ist für das Profil deaktiviert. |
| `START` | Die erste Messung steht noch aus. |
| `OK` | Alle erwarteten Kernwerte sind verfügbar. |
| `TEILWEISE` | Der Abruf war erfolgreich, mindestens ein erwarteter Kernwert fehlt. |
| `LHM OFF` | Die Verbindung oder die Verarbeitung der Antwort ist fehlgeschlagen. |
| `--` | Für diese Rolle liegt kein aktueller Messwert vor. Eine gemessene Drehzahl von 0 RPM bleibt als 0 sichtbar. |

**„Sensoren OK“ bestätigt die Datenverfügbarkeit.** Temperaturen können trotzdem oberhalb einer Warnschwelle liegen. Studio prüft bis zu 16 Kernwerte aus den Bereichen Temperatur und Kühlung. Leistung, Takt und Auslastung sind für diesen Status optional. Wenn `HOT` oder `GPU` als **Nicht verbaut** markiert ist, entfällt auch die Prüfung von `DELTA`.

Unter **Warnwerte** lässt sich die Schwelle pro Rolle anpassen. Der Wert `0` deaktiviert die Warnfarbe. Die voreingestellten Schwellen sind Beispiele. Für die jeweilige Hardware gelten die Spezifikationen des Herstellers. Studio liest Drehzahlen aus und steuert weder Lüfter noch Pumpen.

<details>
<summary>Messwerte und Warnfarben im eigenen Layout verwenden</summary>

| Platzhalter | Datenquelle |
|---|---|
| `{cpu}`, `{gpu_temp}`, `{fps}`, `{cpu_freq}` | Native Variablen des Trofeo-Treibers |
| `@CPU@`, `@GPU@`, `@PUMP@`, `@SSD1@` | Aktueller Wert der zugeordneten Studio-Rolle |
| `@MAXCPU@`, `@MAXPUMP@` | Höchster Messwert seit Beginn der Messreihe |
| `@COLORCPU@` | Farbe entsprechend der CPU-Warnschwelle |
| `@STATUS@` | Verfügbarkeit der Kernwerte |

Beispiel für eine Zeile mit aktueller Temperatur, Maximum und dynamischer Warnfarbe

```text
text x=5 y=10 w=90 anchor=l size=4 color=@COLORCPU@ text="CPU @CPU@ C   MAX @MAXCPU@ C"
```

Für Platzhalter mit `@` muss Studio im Hintergrund laufen. Eine Pumpendrehzahl in RPM liefert keine Aussage über die Kühlmitteltemperatur. Dafür ist ein eigener Temperatursensor erforderlich.

</details>

## Parameter

![Suche nach Einstellungen für das Audiospektrum im Parameterkatalog](docs/screenshots/parameters.png)

Die Registerkarte **Parameter** enthält 389 Felder aus dem Schema von Trofeo 3.20.0. Die Suche berücksichtigt Schlüssel, Kategorien und Beschreibungen. Einige Hinweise sind auf Englisch. Ein `↻` kennzeichnet Einstellungen, die einen Treiberneustart erfordern.

| Bereich | Häufig verwendete Parameter |
|---|---|
| Montage | `panel`, `orientation`, `flip` |
| Wetter | `weather_city`, `weather_unit`, `weather_bar` |
| Hintergrund | `background_fit`, `background_position`, `background_dim`, `background_offset_x`, `background_offset_y` |
| Leistung | `performance_max_fps`, `performance_sensor_interval_ms`, `performance_spectrum_fps` |
| Automatischer Bildschirmwechsel | `music_screen`, `gaming_screen` |
| Bildratenerfassung | `fps_monitor` |

Im **Expertenmodus** sind die Konfigurationsschlüssel direkt bearbeitbar. Beispielsweise wechselt `layout = default:30, weather:5` zwischen 30 Sekunden Standardansicht und fünf Sekunden Wetteranzeige. Für selbst gestaltete Ebenen im Studio-Entwurf `layout = custom` verwenden. Studio erzeugt beim Anwenden den zugehörigen Dateinamen.

## Messprotokolle

| Protokoll | Inhalt | Aktivierung |
|---|---|---|
| Sensor-CSV | Zeitstempel, Status und 29 Messspalten (1.3.0 mit 25) in `StudioData/Logs/` | Sensorquelle aktivieren und **Sensor-CSV** einschalten |
| Performance-Log | Zeitaufwand der Bilddarstellung, beim ersten Display etwa einmal pro Minute in `trofeo-perf.txt` | `perf_log=true` setzen |

Beide Optionen gelten pro Profil und werden beim Anwenden wirksam. Die CSV-Dateien verwenden Semikolon als Feldtrenner, Dezimalkomma und Zeitstempel mit Zeitzone. Fehlende Messwerte bleiben leer.

**Eine Benchmark-Messung durchführen**

1. Horizon Pro auswählen, die Sensorzuordnung prüfen, Sensor-CSV aktivieren und das Profil anwenden.
2. Die erste vollständige Messung abwarten. Unmittelbar vor dem Benchmark **Aktive Maxima zurücksetzen** wählen. Damit beginnt eine neue Messreihe.
3. Studio während der Messung laufen lassen. Das Browserfenster kann geschlossen werden.
4. Nach dem Benchmark Sensor-CSV deaktivieren und das Profil erneut anwenden. Die abgeschlossene Messreihe liegt unter `StudioData/Logs/`.

Jedes erneute Anwenden beginnt eine neue Sitzung. Wenn weder dynamische Studio-Platzhalter noch die CSV-Aufzeichnung aktiv sind, sammelt Studio im Hintergrund keine Maxima. Protokolle bleiben bis zur manuellen Löschung erhalten. Für neue Sicherungspunkte gilt das Limit unter **System**.

## Autostart

In 1.7 findest du den Status und die Schaltflächen unter **System**. In 1.3.0 liegen die Schaltflächen unter **Prüfung**.

Wende das gewünschte Profil einmal mit **Auf LCD anwenden** an. Beim nächsten Anmelden soll die zuletzt angewendete Fassung erscheinen. Ein gespeicherter Entwurf allein genügt dafür nicht.

### Linux · Studio und LCD gemeinsam starten

1. Starte `./trofeo-studio` im normalen Betrieb ohne `--offline`. Bei einem eigenen Datenordner gib ihn wie gewohnt mit `--data-dir` an.
2. Öffne **System → Studio-Autostart einrichten** und bestätige. Studio legt im Benutzerkonto einen XDG-Autostarteintrag an. Die [Linux-Anleitung](docs/Linux.md#studio-bei-der-desktop-anmeldung-starten) beschreibt auch den Wechsel des Datenordners.
3. Melde dich vom grafischen Desktop ab und wieder an. Studio startet im Hintergrund ohne Browserfenster. Bei aktivem Profil und zugänglichem USB-Display startet Studio den Renderer selbst.
4. Zum Bearbeiten starte Studio mit demselben Datenordner erneut. Dadurch öffnet sich die laufende Sitzung.

Der Eintrag liegt normalerweise unter `~/.config/autostart/trofeo-studio.desktop`. Prüfe den tatsächlich hinterlegten Programm- und Datenpfad im Terminal.

```bash
grep '^Exec=' "${XDG_CONFIG_HOME:-$HOME/.config}/autostart/trofeo-studio.desktop"
```

Die Zeile enthält den Programmpfad, `--silent` und `--data-dir`. Nach einem Umzug richte den Autostart aus dem neuen Ordner erneut ein. **System → Studio-Autostart entfernen** löscht den Eintrag. Bei aktiver LCD-Ausgabe schließt **Studio beenden** den Editor. Der Hintergrundprozess aktualisiert Sensoren und Display weiter. Ein erneuter Start öffnet den Editor. Zum vollständigen Beenden zuerst die LCD-Ausgabe stoppen, dann Studio beenden.

Wenn das Display nach der Anmeldung dunkel bleibt, prüfe [USB-Rechte](docs/Linux.md#usb-ausgabe), aktives Profil und den Pfad in der Exec-Zeile. Schließe ein verspätet erkanntes Display an und wende das Profil erneut an. Bei Rendererfehlern hilft `StudioData/renderer.log` im Datenordner.

### Windows · Studio und LCD getrennt starten

Richte die benötigten Komponenten für die Windows-Anmeldung einzeln ein.

| Komponente | Einrichtung |
|---|---|
| LCD-Treiber | Die [Autostart-Anleitung des Originalprojekts](https://github.com/haven80/trofeo-lcd-rs/blob/main/docs/AUTOSTART.md) verwenden. Eine vorhandene Aufgabe `TrofeoLCD` muss auf die richtige `trofeo_lcd.exe` zeigen. |
| Studio | **System → Studio-Autostart einrichten** erstellt oder ersetzt nach Bestätigung die Aufgabe `TrofeoStudio`. Bei einem Upgrade wird eine bestehende Studio-Aufgabe unter ihrem bisherigen Namen weiterverwendet. Sie startet `TrofeoStudio.exe --silent` mit erhöhten Rechten und ohne Browserfenster. |
| LibreHardwareMonitor | Für LHM-Profile den Start separat einrichten und nach der Anmeldung den lokalen Webserver prüfen. |

Die Studio-Aufgabe allein startet den LCD-Treiber nicht. **Studio-Autostart entfernen** löscht ausschließlich die Studio-Aufgabe.

Bei aktiver LCD-Ausgabe schließt **Studio beenden** den Editor. Der Hintergrundprozess aktualisiert Sensoren und Display weiter. Ein erneuter Start öffnet den Editor. Zum vollständigen Beenden zuerst die LCD-Ausgabe stoppen, dann Studio beenden.

## Fehlersuche

**Warum fehlt ein Hintergrundeffekt?** Die Live-Vorschau kann Effekte auslassen. Auch ein Hintergrundbild kann den Effekt verdecken. Zum Eingrenzen das Bild im Entwurf entfernen und den Effekt auf dem LCD testen.

**Warum erscheinen Striche statt Messwerten?** Quelle und Aktivierung prüfen. Unter **Sensoren zuordnen** die lokalen Sensoren laden und den Gerätepfad kontrollieren. Weitere Hinweise zu [FPS, Drehzahl und Leistung](docs/SENSORS.md).

![Profilprüfung mit Ergebnissen für die Vorlagen und Optionen zum Autostart](docs/screenshots/checks.png)

**Prüfung → Alle prüfen** kontrolliert beide Ausrichtungen der gespeicherten Profile. **Alle rendern** erzeugt für jede Variante ein PNG mit dem mitgelieferten Renderer und prüft beim 9.16 die Bildabmessungen. Beide Prüfungen sind ohne USB-Verbindung möglich.

| Symptom | Prüfung |
|---|---|
| Studio meldet einen fehlenden oder inkompatiblen Treiber | Studio und Renderer aus demselben Paket verwenden. Unter Linux im Programmordner `sha256sum -c SHA256SUMS.txt` ausführen. Unter Windows die [Renderer-Prüfsumme](#entwicklung) prüfen. |
| Das LCD bleibt trotz erfolgreicher PNG-Vorschau dunkel | USB-Verbindung, ausgewähltes Panel und konkurrierende Programme prüfen. |
| Änderungen erscheinen nur im Editor | **Auf LCD anwenden** wählen. Bei mehreren Installationen den Pfad des laufenden Treibers prüfen. Unter Linux auch den verwendeten Datenordner prüfen. |
| Ein Lüfter zeigt einen unerwarteten Durchschnitt | Die Treiberzuordnung mit `--lhm-list` prüfen. Für Horizon Pro den einzelnen Messpunkt auswählen. |
| Ein GIF wirkt statisch | Die ausgewählte Vorschau und das LCD prüfen. Die Galerie verwendet Standbilder. |
| Die CPU-Last steigt bei Animationen | Quelldatei auf Panelgröße skalieren, Bildrate reduzieren und mit einem Standbild vergleichen. |
| Studio pausiert nach externer Änderung | Änderungen an `trofeo.conf` in den Entwurf übernehmen und das Profil erneut anwenden. |

<details>
<summary>LHM-Verbindung mit Windows PowerShell prüfen</summary>

Im Installationsordner ausführen

```powershell
Test-NetConnection 127.0.0.1 -Port 8085
$tree = Invoke-RestMethod -Uri "http://127.0.0.1:8085/data.json" -TimeoutSec 5
$tree.Children | Select-Object Text
.\trofeo_lcd.exe --lhm-list
```

`TcpTestSucceeded = True` bestätigt die TCP-Verbindung. Der zweite Befehl prüft die JSON-Antwort. Der letzte Befehl listet die vom Treiber erkannten Sensoren auf und zeigt die tatsächlich verwendete Zuordnung aus der aktiven `trofeo.conf`.

</details>

### Speicherorte und Wiederherstellung

Alle relativen Datenpfade in dieser Anleitung beziehen sich auf den jeweiligen Datenordner.

| System | Datenordner |
|---|---|
| Windows | Programmordner von `TrofeoStudio.exe` |
| Linux | `~/.local/share/trofeo-studio` oder bei absolutem `XDG_DATA_HOME` dessen Unterordner `trofeo-studio`. Ein explizites `--data-dir` hat Vorrang. |

| Pfad | Inhalt |
|---|---|
| `trofeo.conf` | Aktive Treiberkonfiguration |
| `layouts/xs-*.layout` | Generierte Layouts, die Studio beim Anwenden überschreiben kann |
| `StudioData/profiles.json` | Entwürfe, aktive Profilfassung und Sensorzuordnungen |
| `StudioData/Backup/` | Zusammengehörige Sicherungen von Konfiguration und Profilbibliothek |
| `StudioData/session` | Lokale Sitzungsadresse während der Laufzeit |
| `BG/` | Eigene Medien, separat zu sichern |

Nutze **System → Wiederherstellen** für [Sicherungen ab 1.5](docs/SYSTEM.md#profilbibliothek-wiederherstellen). Nur bei alten Dateipaaren ohne Versionsrahmen kannst du nach Beenden von Studio und Renderer die zugehörigen Originaldateien zurückkopieren.

**Datenschutz bei Supportanfragen**

Konfigurationen und Sicherungen können Standort, lokale Pfade und Zugangsdaten im Klartext enthalten. Für Fehlerberichte reichen in der Regel Programmversion, Profilname, Fehlermeldung und ein anonymisierter Ausschnitt. Die Sitzungsadresse und vollständige LHM-Daten sollten vertraulich bleiben.

## Entwicklung

Der Quellcode enthält das Go-Backend, die lokale Weboberfläche, das Einstellungsschema und die Layoutvorlagen. Go bettet diese Ressourcen beim Kompilieren in die jeweilige Studio-Anwendung ein. Für den Studio-Build sind keine externen Go-Module erforderlich.

### Linux-Build

Installiere die [Build-Abhängigkeiten](docs/Linux.md#aus-dem-quellcode-bauen). Starte im Repository-Stamm den Build und anschließend Studio.

```bash
bash linux/build.sh
./dist/TrofeoStudio/trofeo-studio
```

Das Skript baut den Rust-Renderer und das Go-Programm und prüft 13 Atlas-Profile und sieben Classic-Vorlagen in beiden Ausrichtungen ohne USB-Gerät.

### Windows-Build

Im Stammverzeichnis des Repositorys mit [Go 1.25.4](https://go.dev/dl/) und PowerShell ausführen

```powershell
$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
New-Item -ItemType Directory -Force -Path .\dist | Out-Null
go vet ./...
go test ./...
go build -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o .\dist\TrofeoStudio.exe .
```

Anschließend `trofeo_lcd.exe` aus dem Windows-Release nach `dist` kopieren. Das Quellarchiv enthält keine vorkompilierten Programme.

Die Windows-Ausgabe prüft den SHA-256-Wert des Renderers. Auch bei gleicher Versionsnummer können andere Builds einen abweichenden Hash haben. Der im aktuellen Quellcode (`driverHash` in `main.go`) hinterlegte Wert für **`trofeo_lcd.exe`** lautet

```text
8b9a3e93bd74926b9ff2e3f2ecb22e51be4930b39a295f4ff35414b8125cdf35
```

Vergleich mit PowerShell

```powershell
Get-FileHash .\dist\trofeo_lcd.exe -Algorithm SHA256
```

Die Prüfsumme identifiziert den ausgewählten Build. Sie ersetzt keine Signatur oder Herkunftsprüfung. Bei einem Rendererwechsel müssen Kompatibilität, Schema, Tests und der in `verifyDriver` hinterlegte Wert gemeinsam geprüft werden. Der separate Renderer lässt sich mit Rust und Cargo aus seinem Quellverzeichnis über `cargo build --locked --release --bin trofeo_lcd` erstellen.

### Tests und Dokumentation

Der [CI-Workflow](.github/workflows/ci.yml) testet Go auf Windows und Linux, prüft JavaScript, Rust und den Windows-Cross-Build und stellt beide Pakete als Artefakte bereit. Der Linux-Job baut den nativen Renderer und prüft die PNG-Ausgabe der 13 Atlas-Profile und sieben Classic-Vorlagen im Hoch- und Querformat. Windows-Prozessstart, UAC, Aufgabenplanung und USB-Ausgabe erfordern separate Tests auf dem Zielsystem. Der aktuelle Prüfumfang ist im [Prüfprotokoll](docs/TESTING.md) dokumentiert.

<details>
<summary>Lokale Tests und Screenshots unter Linux reproduzieren</summary>

```bash
go vet ./...
go test -race -count=1 -v ./...
node --check web/i18n.js
node --check web/app.js
node --check web/editor.js
node --check web/setup.js
node --check web/system.js
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o TrofeoStudio.exe .
```

Der optionale Browserlauf benötigt Python 3, Playwright und eine lokale Chromium-Installation. Er verwendet ein temporäres Verzeichnis mit Testmedien und simulierten Messpunkten.

```bash
python3 -m venv .venv
. .venv/bin/activate
python -m pip install playwright
go build -o /tmp/trofeo-studio-test .
CHROME=/usr/bin/chromium python tools/browser_test.py /tmp/trofeo-studio-test --screenshots
```

Ohne `--screenshots` bleiben die Bilder der Dokumentation unverändert. Für eine Aktualisierung des Schemas und der eingebetteten Vorlagen im Repo-Stamm `python -X utf8 tools/schema.py /pfad/zu/trofeo-lcd-rs` ausführen. Das Skript ersetzt `web/schema.json` und `templates/builtin.json`.

</details>

## Herkunft und Lizenz

Trofeo Studio ist ein unabhängiges Projekt auf Basis von [haven80/trofeo-lcd-rs](https://github.com/haven80/trofeo-lcd-rs). Der USB-Treiber, das Layoutformat, die freien Layoutvorlagen und das zugrunde liegende Einstellungsschema stammen aus diesem Projekt.

Studio steht unter [GPL-3.0-or-later](LICENSE). Angaben zu den übernommenen Komponenten und ihren Lizenzen enthält [THIRD_PARTY.md](THIRD_PARTY.md). Weitere Informationen enthalten die [Paketbeschreibung](docs/RELEASE.md) und der [Änderungsverlauf](CHANGELOG.md).

Trofeo Studio ist ein unabhängiges Open-Source-Projekt für das Thermalright Trofeo Vision 9.16. Es steht in keiner offiziellen Verbindung zu Thermalright und wird nicht vom Hersteller unterstützt oder gesponsert.

## Displaysteuerung in Testversionen von 1.8

[Native Displaysteuerung und USB-Tests](docs/DISPLAY.md) für das Trofeo Vision 9.16.

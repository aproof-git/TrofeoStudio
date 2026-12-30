# Trofeo Studio

[![Release](https://img.shields.io/github/v/release/aproof-git/TrofeoStudio)](https://github.com/aproof-git/TrofeoStudio/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/aproof-git/TrofeoStudio/total)](https://github.com/aproof-git/TrofeoStudio/releases)
[![CI](https://github.com/aproof-git/TrofeoStudio/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/aproof-git/TrofeoStudio/actions/workflows/ci.yml)
[![Lizenz](https://img.shields.io/badge/Lizenz-GPL--3.0--or--later-blue)](LICENSE)
![Plattformen](https://img.shields.io/badge/Windows_x64_%C2%B7_Linux_x86__64-1.3.0-16766b)

**Gestalte dein Dashboard für das Thermalright Trofeo Vision 9.16 im lokalen Browser.** Platziere Temperaturen, Drehzahlen und Spiel-FPS im Hoch- oder Querformat. Speichere eigene Profile und übertrage das gewünschte Layout per USB auf das Display.

### Downloads für 1.3.0

| System | Paket | Einstieg |
|---|---|---|
| Windows x64 | [ZIP herunterladen](https://github.com/aproof-git/TrofeoStudio/releases/download/v1.3.0/TrofeoStudio-1.3.0-Windows-x64.zip) | [Windows-Schnellstart](#schnellstart) |
| Linux x86_64 | [TAR.GZ herunterladen](https://github.com/aproof-git/TrofeoStudio/releases/download/v1.3.0/TrofeoStudio-1.3.0-Linux-x86_64.tar.gz) | [Installation und USB-Zugriff](docs/Linux.md) |

Die Paketlinks und [SHA-256-Prüfsummen](https://github.com/aproof-git/TrofeoStudio/releases/download/v1.3.0/SHA256SUMS.txt) sind ab Veröffentlichung verfügbar. [Alle Releases](https://github.com/aproof-git/TrofeoStudio/releases) · [Änderungen](CHANGELOG.md) · [Sensoren einrichten](docs/SENSORS.md) · [Roadmap](docs/ROADMAP.md) · [Mitmachen](CONTRIBUTING.md) · [Builds und Releases](docs/RELEASE.md)

![Trofeo Studio mit der Profilauswahl links, den Einstellungen in der Mitte und der Hochformatvorschau von Horizon Pro rechts](docs/screenshots/overview.png)

*Horizon Pro in der Entwurfsansicht. Die Screenshots zeigen die Bedienoberfläche mit simulierten Messwerten.*

[Schnellstart](#schnellstart) · [Kompatibilität](#kompatibilität) · [Profile](#profile) · [Ausrichtung](#hochformat-und-querformat) · [Editor](#editor) · [Medien](#medien) · [Sensoren](#sensoren) · [Parameter](#parameter) · [Messprotokolle](#messprotokolle) · [Autostart](#autostart) · [Fehlersuche](#fehlersuche) · [Entwicklung](#entwicklung)

## Schnellstart

**Linux x86_64 · 1.3.0** — Die [Linux-Anleitung](docs/Linux.md) beschreibt Installation, USB-Berechtigungen, Sensorzuordnung und Eigenbau. Studio startet über `./trofeo-studio` im Benutzerkonto. Der native Renderer benötigt glibc ab 2.39, libudev und libpulse.

**Windows x64 · 1.3.0** — Die folgenden Installationsschritte, Dateipfade, Hinweise zu LibreHardwareMonitor und zur Aufgabenplanung beziehen sich auf die Windows-Version. Der Editor und die Layouts stehen auf beiden Plattformen zur Verfügung.

Für den ersten Funktionstest reichen das Windows-Paket und ein aktueller Browser. Die PNG-Vorschau funktioniert auch ohne angeschlossenes Display. Zusätzliche Sensoren und eigene Hintergrunddateien lassen sich später einrichten.

1. Im Bereich **Releases** das Windows-Paket `TrofeoStudio-1.3.0-Windows-x64.zip` herunterladen. Die von GitHub erzeugten Archive **Source code** sind für den [Eigenbau](#entwicklung) vorgesehen.
2. Das vollständige Archiv in einen neuen, beschreibbaren Ordner entpacken. `TrofeoStudio.exe` und `trofeo_lcd.exe` müssen im selben Verzeichnis liegen.
3. `TrofeoStudio.exe` starten. Die Anwendung fordert Administratorrechte an und öffnet die Oberfläche im Standardbrowser des PCs.
4. **01 Duel** auswählen und **Trofeo-PNG** anklicken. Die gerenderte Vorschau sollte unter anderem das FPS-Feld und die beiden Temperaturanzeigen enthalten.
5. Das LCD anschließen. Thermalright TRCC und weitere Programme schließen, die denselben Bildschirm ansteuern. Bei einer vorhandenen Trofeo-Installation auch den Treiber aus dem anderen Installationsordner beenden.
6. **Auf LCD anwenden** wählen. Studio prüft das Profil mit dem Renderer, sichert die bisherige Konfiguration und startet den Treiber bei Bedarf. Ein bereits laufender Treiber liest die aktualisierte Konfiguration erneut ein.

**Speichern** aktualisiert den Entwurf in der Profilbibliothek. **Auf LCD anwenden** aktiviert ihn zusätzlich auf dem Display. Damit lässt sich eine zweite Ansicht vorbereiten, während das bisherige Dashboard weiterläuft.

> **Hinweis zur Installation**
>
> Die Studio-EXE ist nicht digital signiert. Vor dem Start die Herkunft des Pakets prüfen und einen Ordner wählen, in dem nur vertrauenswürdige Benutzer Dateien ändern können. Bei einem Wechsel von einer älteren Installation die vorhandenen Profile und Medien zuerst sichern. Eine bestehende `StudioData/profiles.json` hat Vorrang vor den mitgelieferten Profilen.

## Kompatibilität

| Merkmal | Stand der Version 1.3.0 |
|---|---|
| Zielplattform | Windows 11 x64 oder Linux x86_64 mit lokalem Webbrowser |
| Zielgerät | Thermalright Trofeo Vision 9.16, USB-ID `0416:5408` |
| Auflösung | 1920 × 462 Pixel im Querformat, 462 × 1920 Pixel im Hochformat |
| Mitgelieferte Profile | 10 Profile mit je einem Layout für Hoch- und Querformat |
| Treiber | [haven80/trofeo-lcd-rs](https://github.com/haven80/trofeo-lcd-rs), mitgelieferter Build 3.20.0 |

Der Treiber unterstützt auch die Modelle Trofeo Vision 11.3 und 6.86. Ihre Auflösungen und Seitenverhältnisse unterscheiden sich vom 9.16. Die mitgelieferten Layouts und die Entwurfsvorschau sind auf das 9.16 abgestimmt. Bei anderen Panelgrößen können Anpassungen erforderlich sein.

### Funktionen und Hardware

| Funktion | Windows x64 | Linux x86_64 |
|---|---|---|
| Editor, zehn Profile, Hoch- und Querformat | Ja | Ja |
| Sensorquelle für Studio | LibreHardwareMonitor (LHM) | hwmon oder lokales LHM |
| NVIDIA GeForce RTX 4080 SUPER | LHM | NVML, eingeschränkter Ersatz über nvidia-smi |
| CPU-Leistung im Ryzen-Testsystem | LHM, Messpunkt Package | RAPL, optionaler Watt-Dienst |
| Spiel-FPS | Windows-Renderer mit ETW | MangoHud oder externe FPS-Datei |
| Autostart | Aufgabenplanung | XDG |

Die Praxistests erfolgten mit AMD Ryzen und NVIDIA GeForce. Verfügbare Messpunkte hängen von Hardware und Treiber ab. Angaben zu Intel-CPUs und AMD-GPUs stehen in der [Roadmap](docs/ROADMAP.md).

### Aufgaben der Komponenten

**Trofeo Studio** verwaltet Profile, stellt den Editor bereit und verarbeitet zusätzliche Sensorwerte. Die Oberfläche läuft auf `127.0.0.1` mit einem wechselnden lokalen Port. **trofeo-lcd-rs** erzeugt die Displaybilder, liest native Systemwerte aus und überträgt die Bilder per USB. Das Windows-Paket enthält beide Programme. Für den Betrieb sind weder Python noch Node.js oder ein separat eingerichteter Webserver erforderlich.

| Optionale Komponente | Verwendung |
|---|---|
| [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor/releases) (LHM) | Zusätzliche Temperaturen und Drehzahlen, Studio-Livewerte, Maxima und Sensor-CSV. Empfohlen für Thermal und Horizon Pro. |
| [PawnIO](https://github.com/namazso/PawnIO) | Direkte Temperatur- und Leistungsmessung unterstützter AMD-Ryzen-Prozessoren durch den Treiber. Bei fehlenden CPU-Werten kann LHM als weitere Quelle dienen. |
| Grafikkartentreiber des Herstellers | GPU-Auslastung, Takt, Temperatur und Leistung. Welche Messwerte verfügbar sind, hängt von Modell und Treiber ab. |
| [FFmpeg](https://ffmpeg.org/download.html) | Videohintergründe. Der Treiber muss `ffmpeg.exe` finden können. Für Bilder und animierte GIFs ist FFmpeg entbehrlich. |

Wetter und andere Onlinefunktionen des Treibers können auf externe Dienste zugreifen. In der Standardkonfiguration sind kein Wetterort und keine persönlichen Sensorzuordnungen hinterlegt. LHM und beide Protokolle sind deaktiviert.

## Profile

| Profil | Schwerpunkt |
|---|---|
| **01 Duel** | Bildrate, CPU- und GPU-Temperatur sowie Auslastung im direkten Vergleich |
| **02 Apex** | Großes FPS-Feld mit farbiger Skala |
| **03 Prism** | Gaming-Messwerte und integriertes Audiospektrum |
| **04 Focus** | Uhrzeit, Systemlast und Datenträgeraktivität |
| **05 Original** | Neon-Layout mit CPU-Takt und GPU-Leistung |
| **06 Mood Gaming** | Kompakte Spielstatistiken mit großer Fläche für eigene Motive |
| **07 Mood Focus** | Uhrzeit, Datum, Netzwerk und Ressourcen über einem eigenen Hintergrund |
| **08 Thermal** | 16 Kacheln für Temperaturen, Lüfter, Pumpe, Leistung und Bildrate |
| **09 Horizon Pro** | Aktuelle Werte und Maxima für CPU, GPU, Kühlung, RAM und Laufwerke |
| **10 Neon** | Temperaturvergleich mit CPU- und GPU-Takt (GPU-Takt über LHM) |

**Profil duplizieren** übernimmt Layout und Sensorzuordnung in einen neuen Entwurf. Die Protokollierung bleibt dabei ausgeschaltet. **Zurücksetzen** stellt bei einem mitgelieferten Profil beide Ausrichtungen im Entwurf wieder her. Eigene Profile lassen sich löschen, sobald ein anderes Profil aktiv ist.

## Hochformat und Querformat

![Horizon Pro mit vier Messbereichen im Querformat](docs/screenshots/landscape.png)

Die Auswahl über der Vorschau wechselt zwischen **Hochformat** (462 × 1920) und **Querformat** (1920 × 462). Für jede Ausrichtung speichert Studio das Layout, die Ebenen, die Kachelanordnung sowie Skalierung, Position und Versatz des Hintergrunds separat. Beide Ansichten verwenden dieselbe Mediendatei, Sensorzuordnung und Protokollierung.

Bei **Thermal** verteilen sich die 16 Kacheln im Querformat auf zwei Reihen. **Horizon Pro** zeigt CPU, GPU, Kühlung und Speichertemperaturen nebeneinander. Über **Trofeo-PNG** lässt sich die gewählte Ansicht vor der Übertragung mit dem Treiber prüfen. **Auf LCD anwenden** aktiviert die ausgewählte Ausrichtung. Bei umgekehrter Montage dreht `flip` die Ausgabe um 180°.

### Aktualisierung von Version 1.1.0

1. Studio über **Studio beenden** schließen und den Installationsordner sichern.
2. Bei unverändertem Renderer 3.20.0 genügt es, `TrofeoStudio.exe` im bisherigen Ordner zu ersetzen. Die Prüfsumme des Renderers steht unter [Entwicklung](#entwicklung).
3. Beim ersten Start legt Studio vor der Umstellung eine Kopie der bisherigen Profilbibliothek unter `StudioData/Backup/` an. Die mitgelieferten Profile erhalten die zweite Ansicht. Unveränderte Hochformatvorlagen, die bereits auf Querformat eingestellt waren, erhalten das neue Querformatlayout.
4. Bei eigenen Profilen dient das vorhandene Layout als Ausgangspunkt für die zweite Ansicht. Individuell bearbeitete Querformate bleiben erhalten. Positionen und Größen bei Bedarf im Editor anpassen.
5. Die gewünschte Ansicht prüfen und erneut auf das LCD anwenden. Bis dahin bleibt die bisherige Treiberkonfiguration aktiv.

## Editor

![Freier Layout-Editor mit Ebenenauswahl, Position, Größe und Textvariablen](docs/screenshots/editor.png)

### Ein Dashboard gestalten

1. **Neu** legt ein Profil mit Uhr und Temperaturen an. Alternativ ein vorhandenes Profil duplizieren.
2. Unter **Profil** die Ausrichtung festlegen. Im **Editor** das freie Layout `custom` wählen. Über **Als Ebenen laden** lässt sich eine der 47 Vorlagen in der passenden Ausrichtung übernehmen. Die Auswahl ersetzt die Ebenen des Entwurfs nach Bestätigung.
3. Über **＋ Ebene** beispielsweise ein Textfeld, einen Balken oder ein Audiospektrum hinzufügen. Das Element in der Vorschau verschieben oder über die nummerierte Liste auswählen.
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

Mit `music_screen=false` bleibt das Spektrum bei der Musikwiedergabe im Dashboard sichtbar. Ob `{song}` einen Titel anzeigt, hängt von den verfügbaren Medieninformationen des Players ab.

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

**Thermal** und **Horizon Pro** verwenden unterschiedliche Datenwege. Für die Kacheln von Thermal wertet der Trofeo-Treiber die eingetragenen Lüfternamen aus. Für Horizon Pro und die Sensor-CSV liest Studio die gewählte Quelle. [Anleitung mit Beispielen für Windows und Linux](docs/SENSORS.md). Bei Verwendung beider Profile lohnt es sich, die Zuordnung für beide Ansichten zu überprüfen.

### LibreHardwareMonitor verbinden

1. LibreHardwareMonitor als Administrator starten und **Options → Remote Web Server → Run** aktivieren. Der Standardport ist `8085`.
2. In Studio das gewünschte Profil auswählen und unter **Sensoren** **LHM aktiv** auf `true` setzen oder **Global · Ein** beibehalten.
3. Als Adresse `http://127.0.0.1:8085` ohne den Zusatz `/data.json` eintragen. Das voreingestellte Messintervall beträgt zwei Sekunden.
4. **Sensoren zuordnen · je Profil → Lokale Sensoren laden** öffnen. Dieser Befehl lädt die Messpunkte für die Vorschau auch dann, wenn der laufende Abruf deaktiviert ist.

Für den Betrieb auf demselben PC genügt der lokale Zugriff. Eine Portweiterleitung ist nicht erforderlich. Die lokale Adresse in Studio begrenzt nur das Ziel der Abfrage. Die Erreichbarkeit des LHM-Webservers im Netzwerk hängt von dessen Einstellungen und der Firewall ab.

### Lüfter und Pumpe identifizieren

Die Nummerierung von `Fan #1`, `Fan #2` und weiteren Sensoren hängt vom Mainboard und seiner Verkabelung ab. Die RPM-Werte in LHM mit der Anzeige im UEFI oder in der Lüftersteuerung vergleichen. Für die Zuordnung einer Pumpe deren Drehzahlanzeige verwenden, ohne die Pumpe abzuschalten.

| Physischer Anschluss | Feld in Studio | Treiberparameter | Studio-Rolle |
|---|---|---|---|
| CPU- oder Radiatorlüfter | CPU / Radiator · Name | `lhm_cpu_fan` | `RAD` |
| Gehäuselüfter | Gehäuse · Name | `lhm_case_fan` | `REAR` |
| Pumpe einer Wasserkühlung | Pumpe · Name | `lhm_pump` | `PUMP` |
| Weiterer Gehäuselüfter | Oberer Lüfter · Name | Nur in Studio verfügbar | `TOP` |

Im Namensfeld den in LHM angezeigten Namen eintragen, beispielsweise `Fan #2`. Studio ergänzt die Anführungszeichen in der Treiberkonfiguration. Der Treiber kann Teilnamen auswerten und mehrere Gehäuselüfter mitteln. Für die Drehzahl eines einzelnen Lüfters empfiehlt sich die explizite Auswahl des Messpunkts in Studio.

### Globale Zuordnung und Ausnahmen

1. Im eingerichteten Profil unter **Sensoren** die Zuordnung prüfen und **Als globalen Standard speichern** wählen. Das speichert den Entwurf und übernimmt feste Messpunkte, deaktivierte Rollen und Lüfternamen für dieselbe Quelle. Automatische Rollen bleiben automatisch.
2. Andere Profile erben die Zuordnung. Eigene Messpunkte und Lüfternamen behalten Vorrang. Ein globaler Standard aktiviert die Sensoren bei allen Profilen dieser Quelle, auch bei bereits gespeicherten Standards. „Aus · nur dieses Profil“ setzt eine Ausnahme, „Global · Ein“ hebt sie auf. Intervall, Warnwerte und CSV bleiben pro Profil. Für LHM und hwmon gelten getrennte Standards.
3. Im Zielprofil bei Bedarf einzelne Rollen ändern. „Automatisch im Profil“ umgeht eine globale feste ID. Leere Namensfelder erben globale Lüfternamen. **Profil auf Standard zurücksetzen** entfernt lokale Zuordnungen und die Aktivierungsausnahme im Entwurf. Anschließend speichern.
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
| `SSD1`, `SSD2` | Aktuelle Temperatur des jeweiligen Laufwerks, etwa Composite Temperature. Beide Rollen manuell zuweisen. |
| `RAD`, `REAR`, `TOP`, `PUMP` | Drehzahlen der ausgewählten Lüfter und der Pumpe in RPM |
| `GPU1`, `GPU2` | Drehzahlen der Grafikkartenlüfter |
| `CPU_W`, `GPU_W` | Leistungsaufnahme in Watt |
| `GPU_MHZ` | GPU Core aus der Gruppe Clocks in MHz |
| `CPU_LOAD`, `GPU_LOAD` | CPU Total und GPU Core aus der Gruppe Load in Prozent |

**Automatisch** verwendet bekannte Sensornamen und die eingegebenen Lüfternamen. Bei mehreren Treffern bleibt das Feld leer. **Nicht verbaut** nimmt eine Rolle aus der Vollständigkeitsprüfung. Für eine explizite Zuordnung speichert Studio die Sensor-ID oder, falls diese fehlt, eine Kennung aus Gerätepfad und Einheit.

Nach der Zuordnung **Auf LCD anwenden** wählen und die Anzeige mit den aktuellen LHM-Werten vergleichen. Nach Hardwarewechseln oder umbenannten Sensoren die Messpunkte erneut laden.

### Status und Warnfarben

| Anzeige | Bedeutung |
|---|---|
| `AUS` | Der laufende LHM-Abruf ist für das Profil deaktiviert. |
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
| Sensor-CSV | Zeitstempel, Status und 21 Messspalten in `StudioData/Logs/` | **LHM aktiv** und **Sensor-CSV** einschalten |
| Performance-Log | Zeitaufwand der Bilddarstellung, beim ersten Display etwa einmal pro Minute in `trofeo-perf.txt` | `perf_log=true` setzen |

Beide Optionen gelten pro Profil und werden beim Anwenden wirksam. Die CSV-Dateien verwenden Semikolon als Feldtrenner, Dezimalkomma und Zeitstempel mit Zeitzone. Fehlende Messwerte bleiben leer.

**Eine Benchmark-Messung durchführen**

1. Horizon Pro auswählen, die Sensorzuordnung prüfen, Sensor-CSV aktivieren und das Profil anwenden.
2. Die erste vollständige Messung abwarten. Unmittelbar vor dem Benchmark **Aktive Maxima zurücksetzen** wählen. Damit beginnt eine neue Messreihe.
3. Studio während der Messung laufen lassen. Das Browserfenster kann geschlossen werden.
4. Nach dem Benchmark Sensor-CSV deaktivieren und das Profil erneut anwenden. Die abgeschlossene Messreihe liegt unter `StudioData/Logs/`.

Jedes erneute Anwenden beginnt eine neue Sitzung. Wenn weder dynamische Studio-Platzhalter noch die CSV-Aufzeichnung aktiv sind, sammelt Studio im Hintergrund keine Maxima. Protokolle und Sicherungen bleiben bis zur manuellen Löschung erhalten.

## Autostart

Für die automatische Wiederaufnahme eines Dashboards müssen die benötigten Komponenten bei der Windows-Anmeldung starten.

| Komponente | Einrichtung |
|---|---|
| LCD-Treiber | Die [Autostart-Anleitung des Originalprojekts](https://github.com/haven80/trofeo-lcd-rs/blob/main/docs/AUTOSTART.md) verwenden. Eine vorhandene Aufgabe `TrofeoLCD` muss auf die richtige `trofeo_lcd.exe` zeigen. |
| Studio | **Prüfung → Studio-Autostart einrichten** erstellt oder ersetzt nach Bestätigung die Aufgabe `TrofeoStudio`. Bei einem Upgrade wird eine bestehende Studio-Aufgabe unter ihrem bisherigen Namen weiterverwendet. Sie startet `TrofeoStudio.exe --silent` mit erhöhten Rechten und ohne Browserfenster. |
| LibreHardwareMonitor | Für LHM-Profile den Start separat einrichten und nach der Anmeldung den lokalen Webserver prüfen. |

Die Studio-Aufgabe allein startet den LCD-Treiber nicht. **Studio-Autostart entfernen** löscht ausschließlich die Studio-Aufgabe.

Das Schließen des Browsers lässt Studio weiterlaufen. Ein erneuter Start der EXE öffnet die Oberfläche wieder. **Studio beenden** stoppt die Aufzeichnung und setzt dynamische Messwerte auf Striche. Der Treiber kann die übrigen Elemente weiterhin anzeigen.

## Fehlersuche

**Warum fehlt ein Hintergrundeffekt?** In 1.3.0 kann die Live-Vorschau Effekte auslassen. Auch ein Hintergrundbild kann den Effekt verdecken. Zum Eingrenzen das Bild im Entwurf entfernen und den Effekt auf dem LCD testen.

**Warum erscheinen Striche statt Messwerten?** Quelle und Aktivierung prüfen. Unter **Sensoren zuordnen** die lokalen Sensoren laden und den Gerätepfad kontrollieren. Weitere Hinweise zu [FPS, Drehzahl und Leistung](docs/SENSORS.md).


![Profilprüfung mit Ergebnissen für die zehn Vorlagen und Optionen zum Autostart](docs/screenshots/checks.png)

**Prüfung → Alle prüfen** kontrolliert beide Ausrichtungen der gespeicherten Profile. **Alle rendern** erzeugt für jede Variante ein PNG mit dem Windows-Renderer und prüft beim 9.16 die Bildabmessungen. Beide Prüfungen sind ohne USB-Verbindung möglich.

| Symptom | Prüfung |
|---|---|
| Studio meldet einen fehlenden oder inkompatiblen Treiber | Beide EXEs aus demselben Windows-Paket verwenden und die [Prüfsumme](#entwicklung) vergleichen. |
| Das LCD bleibt trotz erfolgreicher PNG-Vorschau dunkel | USB-Verbindung, ausgewähltes Panel und konkurrierende Programme prüfen. |
| Änderungen erscheinen nur im Editor | **Auf LCD anwenden** wählen. Bei mehreren Installationen den Pfad des laufenden Treibers prüfen. Studio erkennt ihn am Prozessnamen. |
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

| Pfad | Inhalt |
|---|---|
| `trofeo.conf` | Aktive Treiberkonfiguration |
| `layouts/xs-*.layout` | Generierte Layouts, die Studio beim Anwenden überschreiben kann |
| `StudioData/profiles.json` | Entwürfe, aktive Profilfassung und Sensorzuordnungen |
| `StudioData/Backup/` | Zusammengehörige Sicherungen von Konfiguration und Profilbibliothek |
| `StudioData/session` | Lokale Sitzungsadresse während der Laufzeit |
| `BG/` | Eigene Medien, separat zu sichern |

Vor jedem Anwenden sichert Studio die Konfiguration und die Profilbibliothek mit demselben Zeitstempel. Zur Wiederherstellung Studio beenden und das gewünschte Dateipaar als `trofeo.conf` und `StudioData/profiles.json` zurückkopieren. Anschließend Studio starten und das Profil erneut anwenden.

**Datenschutz bei Supportanfragen**

Konfigurationen und Sicherungen können Standort, lokale Pfade und Zugangsdaten im Klartext enthalten. Für Fehlerberichte reichen in der Regel Programmversion, Profilname, Fehlermeldung und ein anonymisierter Ausschnitt. Die Sitzungsadresse und vollständige LHM-Daten sollten vertraulich bleiben.

## Entwicklung

Der Quellcode enthält das Go-Backend, die lokale Weboberfläche, das Einstellungsschema und die Layoutvorlagen. Go bettet diese Ressourcen beim Kompilieren in `TrofeoStudio.exe` ein. Für den Studio-Build sind keine externen Go-Module erforderlich.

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

Die Windows-Ausgabe prüft den SHA-256-Wert des Renderers. Auch bei gleicher Versionsnummer können andere Builds einen abweichenden Hash haben. Der für Version 1.3.0 hinterlegte Wert für **`trofeo_lcd.exe`** lautet

```text
8b9a3e93bd74926b9ff2e3f2ecb22e51be4930b39a295f4ff35414b8125cdf35
```

Vergleich mit PowerShell

```powershell
Get-FileHash .\dist\trofeo_lcd.exe -Algorithm SHA256
```

Die Prüfsumme identifiziert den ausgewählten Build. Sie ersetzt keine Signatur oder Herkunftsprüfung. Bei einem Rendererwechsel müssen Kompatibilität, Schema, Tests und der in `verifyDriver` hinterlegte Wert gemeinsam geprüft werden. Der separate Renderer lässt sich mit Rust und Cargo aus seinem Quellverzeichnis über `cargo build --locked --release --bin trofeo_lcd` erstellen.

### Tests und Dokumentation

Der [CI-Workflow](.github/workflows/ci.yml) testet Go auf Windows und Linux, prüft JavaScript, Rust und den Windows-Cross-Build und stellt beide Pakete als Artefakte bereit. Der Linux-Job baut den nativen Renderer und prüft die PNG-Ausgabe aller zehn Profile im Hoch- und Querformat. Windows-Prozessstart, UAC, Aufgabenplanung und USB-Ausgabe erfordern separate Tests auf dem Zielsystem. Der aktuelle Prüfumfang ist im [Prüfprotokoll](docs/TESTING.md) dokumentiert.

<details>
<summary>Lokale Tests und Screenshots unter Linux reproduzieren</summary>

```bash
go vet ./...
go test -race -count=1 -v ./...
node --check web/app.js
node --check web/editor.js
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

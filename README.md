**Deutsch** · [English](README.en.md)

![Trofeo Studio](docs/branding/banner.svg)

# Trofeo Studio 1.8.0 · Pulse

**Trofeo Display** übernimmt die USB-Ausgabe für ein Thermalright Trofeo Vision 9.16 unter Windows und Linux. Studio und Displaydienst laufen unabhängig.

[**Download 1.8.0 · Pulse**](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.8.0) · [Changelog](CHANGELOG.md) · [GPL-3.0-or-later](LICENSE)

[Installation](docs/INSTALL.md) · [Display](docs/DISPLAY.md) · [Linux](docs/Linux.md) · [Desktop](docs/DESKTOP.md) · [Profile](docs/PROFILES.md) · [Editor](docs/EDITOR.md) · [Sensoren](docs/SENSORS.md) · [System](docs/SYSTEM.md) · [Roadmap](docs/ROADMAP.md) · [Build](docs/RELEASE.md) · [Tests](docs/TESTING.md)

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

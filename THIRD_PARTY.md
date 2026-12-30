**Deutsch** · [English](THIRD_PARTY.en.md)

# Herkunft der Komponenten

## Desktop-Komponenten

Version 1.7 nutzt go-webview2, go-winloader und x/sys unter Windows, purego und D-Bus unter Linux sowie systray. Die Lizenztexte liegen in `docs/licenses/`. WebView2 und WebKitGTK werden vom System bereitgestellt.

Trofeo Studio wird unter GPL-3.0-or-later bereitgestellt. Der vollständige Lizenztext liegt in [LICENSE](LICENSE).

## Trofeo LCD 3.20.0

- Originalprojekt von haven80 und den Mitwirkenden von [trofeo-lcd-rs](https://github.com/haven80/trofeo-lcd-rs), laut Cargo.toml GPL-3.0-or-later.
- `templates/builtin.json` enthält die Texte der 94 Dateien aus `src/free_builtin` in einer gemeinsamen Datei. Die Layouttexte sind als editierbare Startpunkte eingebettet.
- `web/schema.json` bildet die Einstellungsspezifikation aus `src/schema.rs` und die Elementdefinitionen aus `src/free.rs` ab. Das Konvertierungsskript ist `tools/schema.py`.
- Die zehn Studio-Profile, der Sensoradapter und die lokale Bedienoberfläche sind die projektspezifischen Ergänzungen. Die Sensorzuordnungen sind je Profil konfigurierbar.
- Das Windows-Paket nutzt `trofeo_lcd.exe` als separates Programm. Seine Quellen und Build-Metadaten liegen im Release unter `source/trofeo-lcd-rs/`. Die Zuordnung zum Stand 3.20.0 stammt aus den gemeinsam bereitgestellten Dateien. Ein exakter Upstream-Commit und ein bitidentischer Nachbau der gelieferten Treiberdatei wurden nicht verifiziert.
- Die Schriftdateien Poppins und Montserrat gehören zum Renderer. Siehe die beigefügten Lizenztexte `assets/OFL.txt` und `assets/OFL-Montserrat.txt` seiner Quellen. Das enthaltene AMD-Modul unter `src/resources` stammt aus dem gelieferten Renderer-Quellbaum. Die jeweiligen Fremdkomponenten behalten ihre Lizenzbedingungen.

## Linux-Renderer

`linux/renderer` enthält den für Linux benötigten Teil des Quellstands 3.20.0 mit Schriftarten und Lizenztexten. Für Trofeo Studio 1.3.0-beta.1 wurden am 29.12.2026 die Windows-Komponenten und das separate Konfigurationsprogramm aus dem Build entfernt. Die Anpassungen in `src/main.rs` und `src/lhm.rs` ergänzen NVIDIA-Messwerte aus der lokalen Sensorbrücke und die optionale FPS-Datei. Abhängigkeiten und Versionen stehen in `Cargo.toml` und `Cargo.lock`. Das Linux-Paket enthält den Quellstand und Lizenzhinweise unter `source/`.

## Weitere Komponenten

Studio verwendet die Go-Standardbibliothek. Die Go-Lizenz liegt dem Windows-Paket unter `source/GO-LICENSE.txt` bei. [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor), [PawnIO](https://github.com/namazso/PawnIO) und [FFmpeg](https://ffmpeg.org/) werden separat bezogen. Studio liest LHM über dessen lokale HTTP-Schnittstelle. Es bindet keine LHM-Bibliothek ein.

## Atlas

Die GIFs in `BG/Atlas` sind Medien für die mitgelieferten Profile. Vor einer separaten Weitergabe sind die Rechte an den jeweiligen Motiven, Logos und Marken zu prüfen.

# Herkunft der Komponenten

Trofeo Studio X3D 1.1.0 wird unter GPL-3.0-or-later bereitgestellt. Der vollständige Lizenztext liegt in [LICENSE](LICENSE).

## Trofeo LCD 3.20.0

- Originalprojekt von haven80 und den Mitwirkenden von [trofeo-lcd-rs](https://github.com/haven80/trofeo-lcd-rs), laut Cargo.toml GPL-3.0-or-later.
- `templates/builtin.json` enthält die Texte der 94 Dateien aus `src/free_builtin` in einer gemeinsamen Datei. Die Layouttexte sind als editierbare Startpunkte eingebettet.
- `web/schema.json` bildet die Einstellungsspezifikation aus `src/schema.rs` und die Elementdefinitionen aus `src/free.rs` ab. Das Konvertierungsskript ist `tools/schema.py`.
- Die zehn Studio-Profile, der Sensoradapter und die lokale Bedienoberfläche sind die projektspezifischen Ergänzungen. Die öffentliche Ausgabe verwendet neutrale Labels, leere Medienordner und frei zuweisbare Messpunkte.
- Das Windows-Paket nutzt `trofeo_lcd.exe` als separates Programm. Seine Quellen und Build-Metadaten liegen im Release unter `source/trofeo-lcd-rs/`. Die Zuordnung zum Stand 3.20.0 stammt aus den gemeinsam bereitgestellten Dateien. Ein exakter Upstream-Commit und ein bitidentischer Nachbau der gelieferten Treiberdatei wurden nicht verifiziert.
- Die Schriftdateien Poppins und Montserrat gehören zum Renderer. Siehe die beigefügten Lizenztexte `assets/OFL.txt` und `assets/OFL-Montserrat.txt` seiner Quellen. Das enthaltene AMD-Modul unter `src/resources` stammt aus dem gelieferten Renderer-Quellbaum. Die jeweiligen Fremdkomponenten behalten ihre Lizenzbedingungen.

## Weitere Komponenten

Studio verwendet die Go-Standardbibliothek. Die Go-Lizenz liegt dem Windows-Paket unter `source/GO-LICENSE.txt` bei. [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor), [PawnIO](https://github.com/namazso/PawnIO) und [FFmpeg](https://ffmpeg.org/) werden separat bezogen. Studio liest LHM über dessen lokale HTTP-Schnittstelle. Es bindet keine LHM-Bibliothek ein.

Die Screenshots dokumentieren die Oberfläche mit synthetischen Testdaten. Eigene Hintergründe, Musik und Benutzerdaten sind kein Bestandteil der Veröffentlichung.

**Deutsch** · [English](DISPLAY.en.md)

# USB-Testbild für das Trofeo Vision 9.16

Das separate Testprogramm sendet ein einzelnes Bild direkt über USB. Es gehört weder zum Installer noch zum Autostart. Es ändert keine Profile, Treiberbindungen oder Dienste. Der normale Bildbetrieb bleibt bei `trofeo_lcd`.

Verwende das zum Betriebssystem passende PR-Artefakt `display-lab-windows` oder `display-lab-linux`. Alternativ im Ordner `display` mit Rust 1.91.1 und C-Compiler über `cargo build --release --locked` bauen. Das Programm liegt in `target/release`. Unter Linux nach dem Entpacken `chmod +x ./trofeo-display` ausführen und unten `./trofeo-display` verwenden.

1. `./trofeo-display.exe probe` listet USB-Kandidaten ohne Bild oder Protokollanfrage auf. Die Kennung allein bestätigt das Modell nicht.
2. Nur mit einem tatsächlich angeschlossenen **9.16** fortfahren. TRCC schließen und im Studio den LCD-Treiber bzw. LCD-Dienst stoppen. Während des Tests keine weitere Displaysteuerung starten.
3. `./trofeo-display.exe test trofeo-9.16 portrait` ausführen. Für Quermontage `landscape` wählen. Ein weißer Pfeil zeigt nach oben, ein weißer Rahmen umschließt das Bild. Mittig erscheinen sechs Balken von Türkis bis Grün. Eine USB-Antwort allein bestätigt die Anzeige nicht.
4. Auch bei Fehlern das bisherige Profil im Studio über **Auf LCD anwenden** wieder starten. Bei Zugriffsfehlern die Ausgabe sichern. Keine Treiber ersetzen.

Ohne USB erzeugt `./trofeo-display.exe preview portrait panel.jpg` eine neue JPEG-Datei im physischen Format 1920 × 462. Zur Kontrolle des Hochformats um 90° gegen den Uhrzeigersinn drehen.

Unterstützt werden als Kandidaten 0416:5408 und 0416:5409. Nur Modellbytes 1 bis 3 sind für den Bildversuch freigegeben. Bei anderen Antworten, mehreren Kandidaten oder unklaren Bulk-Endpunkten bleibt die Bildübertragung gesperrt. Die Prozessprüfung erkennt übliche Namen und ersetzt keine Koordination mit anderen Programmen.

Protokollreferenz ist [trofeo-lcd-rs von haven80](../linux/renderer/src/lib.rs) mit Verweis auf thermalright-trcc-linux. Der Prototyp verwendet rusb, libusb und jpeg-encoder. Die Versionen stehen in [Cargo.lock](../display/Cargo.lock).

## Live-Test am 9.16

Nach erfolgreichem Einzelbild bei weiterhin gestopptem Renderer `./trofeo-display.exe live trofeo-9.16 portrait` starten. Für Querformat `landscape` wählen. Das Programm startet maximal 300 Bilder in 30 Sekunden mit bis zu 10 Bildern pro Sekunde. Eine laufende Übertragung kann länger dauern. Bei USB-Fehlern endet der Test. Danach das Profil erneut auf das LCD anwenden.

Das Testprogramm fragt alle zwei Sekunden lokal `http://127.0.0.1:8085/data.json` ab. Pro Kategorie zählt der höchste erkannte Celsiuswert aus CPU Package bzw. Core (Tctl/Tdie) und GPU Core. Striche bedeuten fehlende oder veraltete Daten. Ohne LibreHardwareMonitor, etwa unter Linux, laufen Zähler und Fortschrittsbalken weiter. Studio-Zuordnungen und Linux-hwmon sind hier noch nicht eingebunden.

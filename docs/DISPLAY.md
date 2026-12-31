**Deutsch** · [English](DISPLAY.en.md)

# Native Displaysteuerung · Trofeo Vision 9.16

In Testversionen von 1.8 mit Displaymodul findest du unter **System → Native Displaysteuerung** die direkte USB-Ausgabe. Schließe TRCC und stoppe zuerst den bisherigen LCD-Treiber. Wähle eine der 13 Atlas-Vorlagen, Ausrichtung, Bildrate und JPEG-Farbabtastung. Starte die Ausgabe nur mit einem einzelnen angeschlossenen Trofeo Vision 9.16.

Die Ausgabe übernimmt beim Start die Sensorzuordnungen des ausgewählten Profils. Starte sie nach Änderungen erneut. Die Vorlage verwendet das mitgelieferte GIF und Layout. Eigene Editorebenen, Audio und Spiel-FPS sind in diesem Modus noch nicht enthalten. Fehlende Messwerte erscheinen als Striche. Die USB-Rate in der Kopfzeile zählt abgeschlossene Übertragungen. Das Feld für Spiel-FPS bleibt getrennt.

Beginne mit 24 FPS und JPEG Q75 bei 4:2:0. Zum Vergleich farbiger Schrift kannst du 4:2:2 wählen. 30 FPS ist ein experimenteller Zielwert. Unter Linux schaffte das getestete Gerät rund 24 Übertragungen pro Sekunde. Die physische Bildwiederholrate ist offen.

Die Installation enthält einen eigenen Displaydienst für das Trofeo Vision 9.16. Starte ihn unter **System → Native Displaysteuerung**. Beim Beenden von Studio bleiben das Display und die Sensorabfrage aktiv. Öffne Studio erneut und wähle **Displaydienst stoppen**, um die USB-Verbindung freizugeben.

Unter Windows registriert das Setup **TrofeoStudioDisplay** als manuell gestarteten Windows-Dienst unter LocalService. Unter Linux wird **trofeo-display.service** bei Bedarf in der systemd-Benutzersitzung angelegt. Prüfe den Status mit `Get-Service TrofeoStudioDisplay` bzw. `systemctl --user status trofeo-display.service`. Die Linux-Unit verschwindet nach dem Stopp. Der Dienst startet nach einem Neustart nicht automatisch. Die portable Ausgabe bleibt beim bisherigen Hintergrundprozess.

Beim Start setzt Studio die letzte native Ausgabe fort. Ein manueller Stopp bleibt erhalten. Unveränderte Atlas-Profile kannst du bei laufendem Dienst direkt auf das LCD anwenden. Studio wechselt die Ausgabe automatisch. Für Classic-Profile und eigene Layouts startet Studio trofeo_lcd erst nach Bestätigung. Deaktiviere einen separat eingerichteten Renderer-Autostart, damit das Gerät frei bleibt.

## Separater USB-Test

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

## Atlas auf dem LCD testen

Der separate Test liest die 13 mitgelieferten Atlas-Layouts in beiden Ausrichtungen aus dem Build. Der letzte Pfad verweist auf den Ordner mit den Original-GIFs. Öffne das Terminal im Repository und ersetze den Programmpfad bei Bedarf. Unter Linux entfällt die Endung `.exe`.

```sh
./trofeo-display.exe atlas-preview portrait Duel artwork/Atlas duel.jpg
./trofeo-display.exe atlas trofeo-9.16 portrait Duel artwork/Atlas
```

Der erste Aufruf erzeugt ein Standbild ohne USB-Zugriff. Vor dem zweiten Aufruf TRCC schließen und den bisherigen LCD-Treiber stoppen. Der Test läuft bis zu 30 Sekunden mit maximal 300 Bildern. Danach das Studio-Profil wieder anwenden. Für Querformat `landscape` wählen. Statt `Duel` ist jeder Ordnername aus [Atlas](../artwork/Atlas) möglich.

- Das FPS-Feld zeigt die Ausgaberate des Tests. Das Audiospektrum bleibt aus.
- Windows liest LibreHardwareMonitor auf 127.0.0.1:8085. Linux liest CPU, RAM und verfügbare Sensoren aus procfs und hwmon. GPU-Werte hängen vom Treiber ab. Fehlende Werte erscheinen als Striche und als leere Balken.
- Das Programm verwendet die Standardlayouts, Poppins Medium und die GIF-Dateien aus dem Repository. Persönliche Studio-Zuordnungen, Medien und Editoränderungen werden nicht geladen. Lüfteranschlüsse werden nicht geraten.
- Offline prüfen im Ordner `display` mit `cargo test --release --locked`. Für den zusätzlichen 30-Sekunden-Test mit simuliertem USB `cargo test --release --locked endurance -- --ignored --nocapture` ausführen.

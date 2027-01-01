**Deutsch** · [English](TESTING.en.md)

# Tests und Abnahme

## 1.7 · Abnahmekriterien für das Desktop-Fenster

Der Windows-CI-Job startet den paketierten Editor bei vorhandener WebView2-Laufzeit und prüft dessen Startmeldung. Die Screenshots zeigen Beispieldaten. Die USB-Ausgabe erfordert einen Test am Gerät.

| Szenario | Erwartung |
|---|---|
| Erster Start | Ein Fenster öffnet sich ohne zusätzlichen Browser-Tab. Die Einrichtung funktioniert auf Deutsch und Englisch. |
| Zweiter Start | Das bestehende Fenster erhält den Fokus. Es läuft nur eine Studio-Instanz. |
| Stiller Start | Der Autostart mit `--silent` öffnet weder Fenster noch Tab. |
| Browsermodus | Beide Oberflächen verwenden dieselben Profile, Medien und Sicherungen. |
| Update | Eine Kopie der 1.6-Bibliothek behält Sensorzuordnung, eigene Medien und beide Atlas-Ausrichtungen. |
| Bedienung | Tastaturfokus bleibt sichtbar. Bei 1280 × 720 und Skalierung bis 150 % sind Speichern und Anwenden erreichbar. |
| Beenden | Studio und LCD-Renderer lassen sich unabhängig voneinander beenden. |
| Externe Links | Dokumentationslinks öffnen sich im Standardbrowser. Die lokale Sitzungsadresse bleibt im Studio. |

## 1.6 · Atlas

Entpacke das Paket in einen neuen Ordner. Prüfe mit einem leeren Datenverzeichnis alle 13 Motive in beiden Ausrichtungen und beiden Sprachen. Wechsle zwischen Bild und eigenem Medium. Prüfe mit einer Kopie der alten Bibliothek die Sicherung und starte zweimal, um doppelte Profile zu erkennen. Vergleiche Vorschau, PNG und echtes LCD getrennt.

## 1.6 · Audiospektrum

In einer neuen Bibliothek startet Horizon ohne sichtbares Spektrum. Nach dem Einschalten, Drehen und Speichern bleibt die Einstellung beim erneuten Öffnen erhalten. Nach dem Ausblenden und Anwenden verschwinden die Balken aus der Ausgabe. Die Ebene bleibt im Editor erhalten. Vorschau, Renderer-PNG und physisches LCD getrennt vergleichen. Ein Standbild belegt weder Audioreaktion noch USB-Ausgabe.

## Abnahme für 1.5 · Windows und Linux

1. [Einrichtung](SYSTEM.md) in einem leeren Testordner überspringen, erneut öffnen und ein Profil anlegen. Beim Neustart müssen Sprache und Entwurf erhalten bleiben.
2. Unter **System** USB-Erkennung und Dienststatus getrennt prüfen. Sensorquelle deaktivieren und erneut prüfen.
3. Sichern, eine Zuordnung ändern, speichern, Renderer stoppen und wiederherstellen. Beide Ausrichtungen und die Rücksicherung prüfen.
4. Autostart einrichten, erneut anmelden und Startpfad prüfen. Autostart entfernen und die nächste Anmeldung testen.

### Sprachtest

Unter Windows und Linux auf Englisch wechseln, alle Reiter aufrufen, neu laden und die Sprache prüfen. Profil bearbeiten und zurück auf Deutsch wechseln. Entwurf, LCD-Sprache, Sensor-IDs und Konfigurationsschlüssel vergleichen.

## Prüfprotokoll · 1.3.0

### Automatisierte Tests

| Stand | Umfang | Ergebnis |
|---|---|---|
| [PR #6](https://github.com/aproof-git/TrofeoStudio/pull/6), Commit `c7a7ed3` | GitHub Actions für test, windows und linux | Alle drei Jobs erfolgreich |
| Lokaler 1.3.0-Build | Go-Tests mit Race Detector, statische Prüfung für Windows und Linux, JavaScript-Syntax | Bestanden |
| Lokaler Linux-Build | Zehn Profile als PNG mit 462 × 1920 und 1920 × 462 Pixeln | 20 von 20 bestanden |
| Browser mit Testdaten | Globale Aktivierung, lokale Ausnahme, Rücksetzen, Profilverwaltung und Layoutprüfung | Bestanden |

Die Ergebnisse beziehen sich auf den geprüften Funktionsstand vor dem Dokumentationsnachtrag. Den aktuellen CI-Status zeigt der Pull Request. Die PNG-Prüfung deckt weder Animationen noch die USB-Ausgabe ab.

### Praxistests während der Entwicklung

Auf dem Ryzen-System mit GeForce RTX 4080 SUPER wurden unter Windows mit LHM und unter CachyOS mit hwmon und NVIDIA-Treiber die Messwerte überprüft. Die GPU-Lüfter lieferten unter Last Drehzahlen. CPU-Leistung und Spiel-FPS wurden nach den Korrekturen unter Linux bestätigt. Unter Windows funktionierte die FPS-Anzeige beim erneuten Test. Die globale Aktivierung wurde im Windows-Testbuild geprüft.

### Wiederholbare Abnahme

1. Datenordner sichern. Testprofil mit globalem Standard speichern und ein zweites Profil aufrufen.
2. Eine lokale Ausnahme setzen, speichern, Studio neu starten und beide Profile vergleichen.
3. Auf dem LCD beide Ausrichtungen prüfen. Lüfter im Leerlauf und unter Last mit einer Referenz vergleichen.
4. USB-Rate während der Ausgabe prüfen. Die Live-Vorschau verwendet teilweise Beispieldaten.

## Prüfprotokoll · 1.3.0-beta.1

Linux x86_64 mit Go 1.25.4, Rust 1.91.1 und Chromium. Die lokalen Go-Tests mit Race Detector, der Editorlauf im Browser und die JavaScript-Syntaxprüfung waren erfolgreich. Die Tests für Lüfter und NVIDIA verwenden simulierte Eingaben. Der Prozesslebenszyklus wurde mit einem Ersatzprozess getestet.

`tools/linux_smoke.py` hat mit den Linux-Binärdateien alle zehn Profile in 462 × 1920 und 1920 × 462 als PNG ausgegeben. Der Test prüft außerdem den zweiten Programmstart, die Sensorabfrage, einen GIF-Pfad, unveränderte Konfiguration nach der Vorschau und das Beenden. Er prüft keine laufende Animation.

### Abnahme auf dem Zielgerät

- USB-Zugriff als normaler Desktop-Benutzer und Profilwechsel zwischen beiden Ausrichtungen prüfen.
- Temperatur, Pumpen- und Lüfterwerte mit Referenzmessungen vergleichen. CSV-Aufzeichnung prüfen.
- GIF-Schleife und Audioanalyse unter realer Last beobachten.
- Nach erneuter Anmeldung das letzte angewendete Profil und die aktualisierten Sensorwerte prüfen.

## Prüfprotokoll · 1.2.0

### Durchgeführte Prüfungen

| Prüfung | Umfang | Ergebnis |
|---|---|---|
| Go-Tests mit Race Detector | Zehn Tests unter Linux, Go 1.25.4 | Bestanden |
| Start ohne Laufzeitdateien | Leere Galerie, Basis-Konfiguration, Profile, keine persönlichen Bindungen | Bestanden |
| Vorlagen | Zehn Profile in beiden Ausrichtungen anwenden und neu laden. 94 freie Vorlagen mit der Studio-Validierung prüfen | Bestanden |
| Versionswechsel | Sicherung, Profilkennungen, Übernahme von Änderungen, erneuter Start | Bestanden |
| Vorschau | Abmessungen des PNG-Headers mit Testbildern, Textflächen der zehn Querformate im Browser mit Beispieldaten | Bestanden |
| LHM und Logging | Simulierter lokaler Webserver, CSV an/aus je Profil, Ausfall, Dezimalkomma, 0 RPM, korrekte Einheiten | Bestanden |
| Sensoren | Doppelte Namen, eindeutige ID, nicht verbaute Hardware und abgeleitete Differenz | Bestanden |
| Negative Tests | Ungültige Layouts, schädliche Pfade, ungültige Werte, abweichender Origin, veralteter Profilstand | Bestanden |
| Oberfläche | Chromium über Playwright mit lokalen Testdaten, GIF-Import, Mood-Auswahl, Sensorbindung, bearbeitete Ebene, Wechsel, Löschen | Bestanden |
| Build | Go vet für Linux und Windows, Syntaxprüfung der beiden JavaScript-Dateien und Cross-Build für Windows x64 | Bestanden |

Der Browserlauf verwendet eine isolierte Kopie des Testservers. Die Screenshots entstehen mit der Option `--screenshots`. Die Schritte für den Eigenbau stehen in der [README](../README.md#entwicklung).

## 1.8 · [Installation](INSTALL.md)

CI prüft Installation, erneute Installation und Entfernung. Auf echter Hardware zusätzlich ein Profil speichern, nach dem Update erneut laden und auf das LCD anwenden.

[Profile verwalten](PROFILES.md) · Ein Profil archivieren, neu starten und wiederherstellen. Bei einem Upgrade nur Atlas und persönliche Profile in der Liste erwarten. Unter Vorlagen sieben Classic-Optionen prüfen.

## Pulse

Die LCD-Ausgabe unterstützt die mitgelieferten GIF-Paare und einfache Layouts mit Text, Rechtecken, Balken und Ringen. Eigene Mediendateien, das Audiospektrum, Spiele- und Musikbildschirme sowie ältere Kachel-Layouts lassen sich in dieser Version nicht an das LCD senden. Vorhandene Entwürfe bleiben erhalten. [Display](DISPLAY.md)
## Pulse · Vorlagenprüfung

13 Startprofile, Happy New 2027 und sieben Classic-Entwürfe jeweils in beiden Ausrichtungen über Pulse PNG prüfen. Am Gerät zwischen zwei Profilen wechseln, Studio schließen, den Weiterbetrieb des installierten Dienstes prüfen und die Ausgabe nach dem erneuten Öffnen stoppen.

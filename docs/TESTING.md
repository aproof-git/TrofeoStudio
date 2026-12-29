# Prüfprotokoll · 1.2.0

## Durchgeführte Prüfungen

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

## Noch auf der Zielhardware zu prüfen

- [ ] Frisches Windows-Verzeichnis verwenden und UAC, Browserstart sowie erneutes Öffnen der Oberfläche testen.
- [ ] Unter **Prüfung → Alle rendern** beide Ausrichtungen der zehn Profile mit dem Windows-Renderer rendern. Textbreiten, Kacheln und Spektrum visuell kontrollieren.
- [ ] Auf dem USB-Panel zwischen Duel, Thermal und Horizon wechseln. GIF, Musik und Ausrichtung visuell prüfen.
- [ ] LHM-Messpunkte mit den tatsächlichen Anschlüssen und `--lhm-list` abgleichen. Eine gestoppte GPU darf 0 RPM melden.
- [ ] CSV aktivieren, mehrere Abfragen abwarten, LHM stoppen und Status prüfen. CSV abschalten, anwenden und prüfen, dass die Datei nicht mehr wächst.
- [ ] Mit eingerichteten Aufgaben ab- und anmelden. Einmaligen Prozessstart und das letzte aktive Profil überprüfen.

Der Prüfumfang umfasst Linux und Chromium. Die Windows-Ausführung, die tatsächliche USB-Ausgabe und die CPU-Last auf dem Zielsystem sind noch offen.

**Deutsch** · [English](ROADMAP.en.md)

# Roadmap

## 1.6 · Vorlagen und Editor

1. **16-01** Entwurf im Quellordner `design/1.6` prüfen. Bestehende Profile erhalten. Migration und Rückweg an Kopien testen. Das Beispiel enthält Platzhalterpfade und wird von Studio noch nicht geladen.
2. **16-02–04** Farbsystem, Farben je Element, durchsuchbare Sensorbindungen und visuelle Bearbeitung ergänzen. Eindeutige IDs und Positionen innerhalb der Zeichenfläche in beiden Ausrichtungen prüfen.
3. **16-05–07** Aurora, Tiles, Gaming, Benchmark, Focus, Reactor, Matrix, Cosmos, Liquid und Showcase gestalten. Je ein eigenes GIF mit geklärten Nutzungsrechten und ein Standbild vorsehen. FX01 und FX02, DE/EN, Leistung und LCD-Ausgabe unter Windows und Linux testen.
4. **Später** Rückgängig, Raster und Vorlagenaustausch ergänzen. Beim Import externe Pfade und ausführbaren Inhalt ablehnen.

## Windows und Linux · laufende Abnahme

| Ziel | Abnahmekriterium unter Windows und Linux |
|---|---|
| Intel-CPUs | Temperatur und Auslastung auf einem Intel-System mit Referenzwerten vergleichen. Paketleistung nur bei verfügbarer Quelle anzeigen. |
| AMD-Grafikkarten | Temperatur, Takt, Last, VRAM und verfügbare Lüfterwerte auf einer Radeon prüfen. Fehlende Kanäle bleiben erkennbar. |
| Automatische Zuordnung | CPU-Paketleistung, nicht fortlaufende DIMM-Plätze und mehrere NVMe-Laufwerke erkennen. Manuelle Auswahl respektieren. |
| Deutsch und Englisch | Studio-Sprache wechseln, Entwurf erhalten und Auswahl nach einem Neustart prüfen. Beide Anleitungen aktuell halten. |
| FX01 · Live-Vorschau | Ein gewählter Hintergrundeffekt bewegt sich in der Studio-Vorschau. Hoch- und Querformat mit der LCD-Ausgabe vergleichen. |
| FX02 · Hintergrundbild und Effekt | Bei aktivem Bild bleibt der Effekt sichtbar. Nach Profilwechsel und Neustart bleiben Bild, Effekt und Vordergrund erhalten. |

Berichte mit Betriebssystem, Treiberversion, Hardware und reproduzierbaren Schritten helfen bei der Prüfung. [Fehler melden](https://github.com/aproof-git/TrofeoStudio/issues/new/choose) · [Mitmachen](../CONTRIBUTING.md)

## 1.5 · Regressionstests

[Einrichtung und System](SYSTEM.md) auf beiden Plattformen abnehmen. Autostart nach erneuter Anmeldung, Wiederherstellung mit eigenen Profilen und getrennten Renderer-Stopp testen. FX01 und FX02 bleiben bis zum Bildvergleich offen.

## Weitere Planung

1.6 konzentriert sich auf Vorlagen und Medien. Ab 1.7 prüfen wir die direkte USB-Kommunikation unter Windows und Linux mit HID oder WinUSB beziehungsweise einer passenden Linux-Schnittstelle. Für 1.8 sind Rendering und Sensoren vorgesehen, für 1.9 eigenständiger Betrieb und Härtung. Ziel für 2.0 ist ein unabhängiger Betrieb nach Hardwaretests.

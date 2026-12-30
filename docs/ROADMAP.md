**Deutsch** · [English](ROADMAP.en.md)

# Ausblick auf 1.4.0

Diese Ziele sind geplant. Umfang und Termin hängen von den Tests auf beiden Plattformen ab.

| Ziel | Abnahmekriterium unter Windows und Linux |
|---|---|
| Intel-CPUs | Temperatur und Auslastung auf einem Intel-System mit Referenzwerten vergleichen. Paketleistung nur bei verfügbarer Quelle anzeigen. |
| AMD-Grafikkarten | Temperatur, Takt, Last, VRAM und verfügbare Lüfterwerte auf einer Radeon prüfen. Fehlende Kanäle bleiben erkennbar. |
| Automatische Zuordnung | CPU-Paketleistung, nicht fortlaufende DIMM-Plätze und mehrere NVMe-Laufwerke erkennen. Manuelle Auswahl respektieren. |
| Deutsch und Englisch | Studio-Sprache wechseln, Entwurf erhalten und Auswahl nach einem Neustart prüfen. Beide Anleitungen aktuell halten. |
| FX01 · Live-Vorschau | Ein gewählter Hintergrundeffekt bewegt sich in der Studio-Vorschau. Hoch- und Querformat mit der LCD-Ausgabe vergleichen. |
| FX02 · Hintergrundbild und Effekt | Bei aktivem Bild bleibt der Effekt sichtbar. Nach Profilwechsel und Neustart bleiben Bild, Effekt und Vordergrund erhalten. |

Berichte mit Betriebssystem, Treiberversion, Hardware und reproduzierbaren Schritten helfen bei der Prüfung. [Fehler melden](https://github.com/aproof-git/TrofeoStudio/issues/new/choose) · [Mitmachen](../CONTRIBUTING.md)

## 1.5 · Geplante Ersteinrichtung

Beim ersten Start Sprache, Display und Ausrichtung wählen. Ohne Display soll die Vorschau zugänglich bleiben. Unter Windows LHM und unter Linux hwmon prüfen. Sensoren vorschlagen und die Lüfterzuordnung bestätigen lassen. Ein Startprofil vor der Übernahme anzeigen und Autostart optional anbieten. Die Einrichtung lässt sich überspringen und später erneut öffnen. Bestehende Profile bleiben erhalten.

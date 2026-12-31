**Deutsch** · [English](ATLAS.en.md)

# Atlas · Desktop Edition 1.7.0

Studio entfernt die gestrichelten Zierlinien aus unveränderten Atlas-Layouts. Es prüft Hoch- und Querformat einzeln, auch bei Kopien. Eigene Layoutänderungen bleiben erhalten. Vor der Umstellung sichert Studio die Bibliothek unter `StudioData/Backup/*-pre-1.7.json`. Mit **Auf LCD anwenden** aktualisierst du das aktive Display.

## Ein Profil verwenden

Entpacke das [Paket für dein System](../README.md#stabile-downloads--170) vollständig in einen neuen Ordner. Starte Studio und wähle links ein Profil. Die 13 Atlas-Profile sind mit allen 26 GIFs im Download enthalten.

1. Wähle über der Vorschau **Hochformat** oder **Querformat**. Prüfe, ob das Motiv und die Messwerte zum Einbau des Panels passen.
2. Unter **Vorlagen → Klassische Vorlagen** findest du sieben bearbeitbare Alternativen. Bestehende Profile einschließlich Horizon Pro bleiben erhalten.
3. Prüfe die [Sensorzuordnung](SENSORS.md). Aktiviere bei Bedarf unter **Profil → Leistung & Audio** das Audiospektrum. Die Einstellung gilt für beide Ausrichtungen.
4. **Speichern** behält den Entwurf. Mit **Auf LCD anwenden** überträgst du ihn auf das Display.

![Studio mit Atlas im Hochformat](screenshots/atlas-de.png)

## Grafik und Ausrichtung

Jedes Motiv hat zwei eigene Dateien. Bei Duel lädt Studio im Hochformat `BG/Atlas/Duel/portrait.gif` (462 × 1920) und im Querformat `BG/Atlas/Duel/landscape.gif` (1920 × 462). Der automatische Wechsel gilt für das zugehörige Atlas-Paar. Ein selbst gewähltes Bild bleibt eine eigene Medienauswahl.

![Studio mit Atlas im Querformat](screenshots/atlas-wide-de.png)

## Von einer älteren Version wechseln

Beende Studio und Renderer. Sichere den vollständigen Datenordner einschließlich `BG`. Eine [Profilsicherung](SYSTEM.md) enthält keine Medien. Bei einem separaten Datenordner kopiert Studio fehlende Atlas-Dateien und lässt vorhandene Dateien unverändert.

Bei einer bisherigen Standardbibliothek mit Duel an erster Stelle stellt Studio die Atlas-Profile vor die bisherigen Einträge. Vor der Änderung legt es `StudioData/Backup/*-pre-1.6.json` an. Die klassischen Standardprofile erkennst du am Zusatz „· Classic“. Das Update überträgt keinen Entwurf aufs LCD.

**Nur klassische Profile sichtbar?** Prüfe zuerst, ob du das komplette Paket entpackt hast. Kontrolliere die beiden Dateien je Motiv im Datenordner, unter Linux auch die Großschreibung. Sichere eigene Dateien vor dem Ersetzen und starte Studio erneut. Eine unvollständige Sammlung kann dazu führen, dass eine neue Bibliothek mit klassischen Profilen startet.

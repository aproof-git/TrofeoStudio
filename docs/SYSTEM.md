**Deutsch** · [English](SYSTEM.en.md)

# System und Einrichtung in Trofeo Studio 1.8 Pulse

Bei aktiver LCD-Ausgabe schließt **Studio beenden** den Editor. Der Hintergrundprozess aktualisiert Sensoren und Display weiter. Ein erneuter Start öffnet den Editor. Zum vollständigen Beenden zuerst die LCD-Ausgabe stoppen, dann Studio beenden.

[Desktop-Modus](DESKTOP.md) · Ab 1.7 lässt das Schließen des Fensters Studio im Hintergrund weiterlaufen.

[Startseite](../README.md) · [Sensoren](SENSORS.md) · [Linux](Linux.md) · [Testanleitung](TESTING.md)

## Erstes Profil anlegen

![Erste Seite der Einrichtung auf Deutsch](screenshots/setup-de.png)

1. Öffne **Einrichtung** in der Seitenleiste. Bei einer neuen Bibliothek startet der Assistent von selbst. **Überspringen** lässt die bisherige Anzeige unverändert.
2. Wähle die Sprache für Studio und das LCD getrennt. Richte das Profil passend zur Montage aus.
3. Prüfe unter Windows die lokale LHM-Quelle und unter Linux hwmon. Ohne Messwerte kannst du die [Zuordnung](SENSORS.md) später nachholen. Vergleiche die Lüfterkanäle mit der Verkabelung.
4. Vergib einen Namen und prüfe das Startprofil. Aktiviere Autostart nur, wenn Studio bei der Anmeldung starten soll.
5. Schließe die Einrichtung ab. Prüfe den neuen Entwurf und wähle **Auf LCD anwenden**, sobald er die aktuelle Anzeige ersetzen soll.

## Systemzustand prüfen

![Systemzustand mit simulierten Messwerten](screenshots/system-de.png)

Die Abbildung zeigt Beispieldaten. Öffne **System** und wähle nach einer Änderung **Erneut prüfen**.

| Anzeige | Was du prüfen kannst |
|---|---|
| USB und Renderer | USB-Erkennung und laufender Prozess sind getrennte Signale. Modell und Ausrichtung stammen aus dem aktiven Profil. Kontrolliere die Bildausgabe am Panel. |
| Konfiguration und Medien | Prüfe externe Änderungen an `trofeo.conf`, beide Profilausrichtungen und fehlende Mediendateien. |
| Sensoren und Zuordnung | Die Abfrage nutzt den gewählten Entwurf. Zeit und Dauer beziehen sich auf die Abfrage. Das Alter einzelner Hardwarewerte kann unbekannt sein. Fehlende oder doppelte Rollen unter **Sensoren** kontrollieren. |
| USB-Rate | Bei laufender Ausgabe zeigt Studio die tatsächlich übertragenen Bilder pro Sekunde, sobald der Dienst Messwerte liefert. |

## Autostart verwalten

Unter **System → Studio-Autostart** prüft Studio den aktuellen Eintrag. Nach einem Umzug den Pfad kontrollieren und den Eintrag bei Bedarf ersetzen. Testinstallationen können denselben Eintrag verwenden. Änderungen im Offline-Modus sind gesperrt.

- **Windows** prüft die Aufgaben `TrofeoStudio` und `TrofeoStudioX3D`. Bei zwei Treffern beide in der Aufgabenplanung prüfen. Die LCD-Aufgabe bleibt unabhängig.
- **Linux** prüft den [XDG-Eintrag](Linux.md#daten-und-autostart) mit Programm- und Datenpfad. Der optionale Watt-Dienst bleibt unabhängig.

## Profilbibliothek wiederherstellen

1. Speichere offene Entwürfe. Wähle **System → Jetzt sichern**. Vor dem Anwenden, beim Abschluss der Einrichtung und vor dem Wiederherstellen sichert Studio den bisherigen Stand auch automatisch.
2. Stoppe den LCD-Renderer. Sichere externe Änderungen an `trofeo.conf` separat. Stelle fehlende Medien bereit.
3. Wähle unter **System** den Zeitpunkt und prüfe Profilanzahl und aktives Profil. **Wiederherstellen** ersetzt die gesamte Bibliothek einschließlich Zuordnungen und gespeicherter Einstellungen.
4. Studio prüft Prüfsumme, Format und Profile. Bei einem aktiven Profil erstellt es die LCD-Konfiguration neu. Ohne aktives Profil bleibt `trofeo.conf` unverändert. Prüfe das Ergebnis und wende dein Profil erneut an.
5. Für einen Rückweg wähle **Vor Wiederherstellung**. Nach einem Abbruch versucht Studio beim nächsten Start den vorherigen Stand wiederherzustellen. Bei einem Fehler den gesamten Datenordner samt `StudioData/restore.pending` erhalten.

**Aufbewahrung** gilt für 3 bis 50 Sicherungspunkte unter `StudioData/Backup/`, standardmäßig 15. Ein kleineres Limit kann ältere Punkte sofort löschen. Frühere Dateisicherungen bleiben erhalten. Die neuen JSON-Dateien enthalten einen Versionsrahmen und eignen sich nicht als direkter Ersatz für `profiles.json`.

**Vor einem Update** Studio und Renderer beenden und den vollständigen Datenordner separat kopieren. Medien, Logs, Autostart und Aufbewahrungslimit werden vom Wiederherstellungspunkt nicht zurückgesetzt. Die gleichnamige `.conf` ist eine separate Referenzkopie. Sichere Dateien vertraulich, da sie Zugangsdaten enthalten können.

## Atlas

[Atlas und Update](ATLAS.md) · Entpacke auch den Ordner `BG/Atlas`. Sichere vor Updates das gesamte Datenverzeichnis mit allen Medien.

[Profile verwalten](PROFILES.md) · Auch die Profilverwaltung nutzt die Sicherungen und die Aufbewahrungsgrenze im Systembereich.

## 1.8 · Displaydienst

Die Installation enthält einen eigenen Displaydienst für das Trofeo Vision 9.16. Starte ihn unter **System → Native Displaysteuerung**. Beim Beenden von Studio bleiben das Display und die Sensorabfrage aktiv. Öffne Studio erneut und wähle **Displaydienst stoppen**, um die USB-Verbindung freizugeben.

Unter Windows registriert das Setup **TrofeoStudioDisplay** als manuell gestarteten Windows-Dienst unter LocalService. Unter Linux wird **trofeo-display.service** bei Bedarf in der systemd-Benutzersitzung angelegt. Prüfe den Status mit `Get-Service TrofeoStudioDisplay` bzw. `systemctl --user status trofeo-display.service`. Die Linux-Unit verschwindet nach dem Stopp. Der Dienst startet nach einem Neustart nicht automatisch. Die portable Ausgabe bleibt beim bisherigen Hintergrundprozess.

## Pulse

**Trofeo Display** übernimmt die USB-Ausgabe für ein Thermalright Trofeo Vision 9.16 unter Windows und Linux. Studio und Displaydienst laufen unabhängig. [Display](DISPLAY.md)

Bei unveränderter Profilbibliothek und Konfiguration erzeugt ein erneuter Klick auf **Auf LCD anwenden** keinen weiteren Sicherungspunkt. **Jetzt sichern** bleibt verfügbar. Windows prüft laufende Prozesse, aktivierte Aufgaben im Stammordner der Aufgabenplanung und typische Installationsordner auf trofeo_lcd.exe. Alte Dateien und Aufgaben bleiben erhalten.

### Frühere LCD-Aufgabe unter Windows deaktivieren

Wenn Studio einen aktiven Autostart für `trofeo_lcd.exe` meldet, wähle **System → Aufgabenplanung öffnen**. Prüfe unter **Aufgabenplanungsbibliothek → Aktionen** den Programmpfad der Aufgabe. Deaktiviere nur die Aufgabe für `trofeo_lcd.exe`. Lass den Studio-Autostart unverändert. **Aufgabe erneut prüfen** aktualisiert den Hinweis. Ein bereits laufender Prozess muss separat beendet werden.

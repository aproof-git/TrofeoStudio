**Deutsch** · [English](DESKTOP.en.md)

# Trofeo Studio 1.8 Public Beta 2 · Desktop Edition

Starte `TrofeoStudio.exe` unter Windows oder `./trofeo-studio` unter Linux. Studio öffnet unter Windows und Linux ein eigenes Fenster. Beim Schließen läuft Studio weiter.  Bei aktiver LCD-Ausgabe schließt **Studio beenden** den Editor. Der Hintergrundprozess aktualisiert Sensoren und Display weiter. Ein erneuter Start öffnet den Editor. Zum vollständigen Beenden zuerst die LCD-Ausgabe stoppen, dann Studio beenden.

Unter Windows 11 folgt die Titelleiste des eingebetteten Fensters dem Windows-App-Modus. Windows steuert die Akzentfarbe der Titelleiste. Der Editor behält seine eigenen Farben.

## Vor dem ersten Start

Beende die bisherige Studio-Instanz und sichere Profile und Medien. Entpacke das Paket separat. Unter Windows gehören `TrofeoStudio.exe`, `trofeo_lcd.exe` und `BG` in denselben Ordner. Unter Linux kannst du ohne LCD und mit getrennter Bibliothek testen.

```bash
./trofeo-studio --offline --data-dir "$HOME/.local/share/trofeo-desktop-test"
```

| Funktion | Bedienung |
|---|---|
| Fenster öffnen | Studio erneut aus demselben Ordner mit demselben Datenverzeichnis starten. |
| Im Hintergrund weiterarbeiten | Fenster schließen oder minimieren. Mit verfügbarem Tray verschwindet es dort, andernfalls bleibt es minimiert. |
| Tray | Studio anzeigen, im Browser öffnen oder den Dialog zum Beenden aufrufen. |
| Browser verwenden | `TrofeoStudio.exe --browser` bzw. `./trofeo-studio --browser`. Änderungen vor dem Wechsel speichern und die andere Ansicht neu laden. |
| Ohne Fenster starten | `--silent` für den Autostart. Unter Linux gibt `--no-browser` die private Sitzungsadresse aus. Diese Adresse vertraulich behandeln. |
| Beenden | Bei aktiver LCD-Ausgabe schließt **Studio beenden** den Editor. Der Hintergrundprozess aktualisiert Sensoren und Display weiter. Ein erneuter Start öffnet den Editor. Zum vollständigen Beenden zuerst die LCD-Ausgabe stoppen, dann Studio beenden. |

## Wenn kein Fenster erscheint

Windows benötigt die Microsoft Edge WebView2 Runtime. Linux verwendet GTK 3 und WebKitGTK 4.1 (Debian und Ubuntu `libwebkit2gtk-4.1-0`, Arch und CachyOS `webkit2gtk-4.1`). Fehlt unter Linux die Laufzeit, versucht Studio den Standardbrowser. Ohne grafische Sitzung gibt Linux die lokale Adresse aus.

Das Tray benötigt unter Linux eine aktive StatusNotifier-Unterstützung. Fenstergröße und Position liegen in `StudioData/window.json`. Unter Wayland bestimmt der Compositor die Position. Zum Zurücksetzen nur diese Datei bei beendetem Studio umbenennen.

## Windows-Start prüfen
Beim Start setzt Studio die letzte native Ausgabe fort. Ein manueller Stopp bleibt erhalten. Unveränderte Atlas-Profile kannst du bei laufendem Dienst direkt auf das LCD anwenden. Studio wechselt die Ausgabe automatisch. Für Classic-Profile und eigene Layouts startet Studio trofeo_lcd erst nach Bestätigung. Deaktiviere einen separat eingerichteten Renderer-Autostart, damit das Gerät frei bleibt.

Bestätigt der Editor seinen Start nicht innerhalb von 20 Sekunden ab WebView2-Initialisierung, versucht Studio ein eigenes Edge-App-Fenster und bei fehlgeschlagenem Prozessstart den Standardbrowser. Um WebView2 zu umgehen, beende Studio vollständig und starte `TrofeoStudio.exe --app-window`. Mit `--browser` öffnest du den Browser direkt. Das Edge-App-Fenster verwendet ein eigenes Browserprofil. Beim Schließen läuft der lokale Server weiter. Wähle **Studio beenden** zum Beenden. Die Tray-Funktionen oben gelten für das eingebettete Fenster.

In `%LOCALAPPDATA%\TrofeoStudio\startup.log` findest du Meldungen zu Fenster, Navigation und Renderer. Ein laufender Prozess allein bestätigt keine USB-Ausgabe.

## 1.8 · Displaydienst

Die Installation enthält einen eigenen Displaydienst für das Trofeo Vision 9.16. Starte ihn unter **System → Native Displaysteuerung**. Beim Beenden von Studio bleiben das Display und die Sensorabfrage aktiv. Öffne Studio erneut und wähle **Displaydienst stoppen**, um die USB-Verbindung freizugeben.

Unter Windows registriert das Setup **TrofeoStudioDisplay** als manuell gestarteten Windows-Dienst unter LocalService. Unter Linux wird **trofeo-display.service** bei Bedarf in der systemd-Benutzersitzung angelegt. Prüfe den Status mit `Get-Service TrofeoStudioDisplay` bzw. `systemctl --user status trofeo-display.service`. Die Linux-Unit verschwindet nach dem Stopp. Der Dienst startet nach einem Neustart nicht automatisch. Die portable Ausgabe bleibt beim bisherigen Hintergrundprozess.

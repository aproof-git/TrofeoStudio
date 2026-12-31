**Deutsch** · [English](INSTALL.en.md)

# Installation ab 1.8.0-beta.1

Bei aktiver LCD-Ausgabe schließt **Studio beenden** den Editor. Der Hintergrundprozess aktualisiert Sensoren und Display weiter. Ein erneuter Start öffnet den Editor. Zum vollständigen Beenden zuerst die LCD-Ausgabe stoppen, dann Studio beenden.

Die Pakete aus dem Entwicklungszweig sind Testversionen. Die Downloads für 1.7 bleiben portabel. Vor einem Update den LCD-Treiber im Studio stoppen und **Studio beenden** wählen. Das Schließen des Fensters allein reicht nicht aus. Sichere deine Daten vor dem Wechsel.

## Windows x64

Öffne die Datei mit der Endung `-Windows-x64-Setup.exe`. Wähle die Sprache und bei Bedarf das Desktop-Symbol. Das Setup benötigt Administratorrechte, installiert unter `Program Files\Trofeo Studio` und erstellt einen Startmenüeintrag. Dieser Testbuild ist unsigniert. Die ZIP-Datei bleibt die portable Variante.

Die Installation verwendet `%LOCALAPPDATA%\TrofeoStudio\Data` des ausführenden Kontos. Für den Umzug vor dem ersten Start bei beendetem Studio die eigenen Ordner `StudioData`, `BG`, `layouts` und die Datei `trofeo.conf` aus der portablen Kopie in den leeren Datenordner kopieren, soweit vorhanden. Keine Programmdateien kopieren. Prüfe danach Medienpfade und Autostart. Ohne Übernahme startet eine neue Einrichtung.

Für Updates das neue Setup ausführen. Zum Entfernen zuerst den Autostart im Studio deaktivieren und dann **Windows-Einstellungen → Apps → Installierte Apps → Trofeo Studio** wählen. Die Nutzerdaten bleiben erhalten.

## Linux x86_64

Das TAR.GZ in ein separates Verzeichnis entpacken. Im entpackten Ordner neben `trofeo-studio` mit Python 3.8 oder neuer ohne sudo ausführen.

```sh
python3 install.py --desktop
```

Ohne `--desktop` genügt der Menüeintrag. Je nach Desktop musst du den Starter als vertrauenswürdig markieren. Das Programm liegt in `~/.local/opt/trofeo-studio`. Die Daten liegen standardmäßig in `~/.local/share/trofeo-studio` oder unter `$XDG_DATA_HOME/trofeo-studio`. Eigene Dateien gehören in den Datenordner. Beim Update werden Programmdateien ersetzt. Verwende dafür denselben Befehl aus dem neu entpackten Paket.

Zur Deinstallation den Autostart deaktivieren, Studio und Treiber beenden und folgenden Befehl ausführen.

```sh
python3 ~/.local/opt/trofeo-studio/install.py --uninstall
```

Die Daten, USB-Regeln und der optionale Leistungsdienst bleiben erhalten. Für den portablen Start und die USB-Einrichtung siehe [Linux](Linux.md).

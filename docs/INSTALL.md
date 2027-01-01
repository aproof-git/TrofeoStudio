**Deutsch** · [English](INSTALL.en.md)

# Installation ab 1.8.0

Beende vor einem Update die LCD-Ausgabe und Studio. Sichere deinen Datenordner. Die Installation erkennt eine verwaltete Vorversion und fragt, ob du sie ersetzen möchtest. Bei Ablehnung bleibt sie erhalten. Portable Ordner werden nicht automatisch entfernt.

Unter Windows registriert das Setup **TrofeoStudioDisplay** als manuell gestarteten Windows-Dienst unter LocalService. Unter Linux wird **trofeo-display.service** bei Bedarf in der systemd-Benutzersitzung angelegt. Prüfe den Status mit `Get-Service TrofeoStudioDisplay` bzw. `systemctl --user status trofeo-display.service`. Die Linux-Unit verschwindet nach dem Stopp. Der Dienst startet nach einem Neustart nicht automatisch. Die portable Ausgabe bleibt beim bisherigen Hintergrundprozess.

Windows startet nach Bestätigung die registrierte Deinstallation im Standardordner und bricht bei Fehlern ab. Für unbeaufsichtigte Updates ist `/REPLACEOLD=1` erforderlich. Wenn das neue Setup nach dem Entfernen fehlschlägt, installiere das bisherige Paket erneut. Unter Linux prüft das Installationsprogramm das neue Paket vor dem Austausch. Für bestätigte Updates ohne Rückfrage verwende `python3 install.py --replace`.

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

## Pulse

Sichere vor dem Update den Datenordner. Beende die bisherige LCD-Ausgabe und deaktiviere alte Autostart-Aufgaben für das Display. Schließe TRCC. [Display](DISPLAY.md)

[English](UPDATES.en.md)

# Updates für Pulse

Unter **System → Updates** startet die Prüfung erst per Klick. Studio fragt bei GitHub den gewählten Katalog und die zugehörige Signatur ab. Stabil ist vorausgewählt. Vorschau erlaubt auch Betas. Testbuilds mit `dev-` und der Offline-Modus deaktivieren die Onlineprüfung.

Studio prüft die Ed25519-Signatur mit dem eingebetteten öffentlichen Schlüssel. Bei einem neuen Angebot siehst du die Versionshinweise, den Paketnamen und die Größe. Der Download fragt den Katalog erneut ab und bricht bei Änderungen ab. Erst nach Größen- und SHA-256-Prüfung erhält die Datei ihren endgültigen Namen im Benutzer-Cache. Der angezeigte Pfad führt zum Paket. Der Download installiert nichts und stoppt die LCD-Ausgabe nicht. Die Katalogsignatur ist unabhängig von der Windows-Programmsignatur.

## Übergang von 1.8.0 bis 1.8.3

Lade aus dem stabilen Pulse-Release ab 1.8.4 den Helfer für dein System und `SHA256SUMS.txt` herunter. Vergleiche die Prüfsumme vor dem Start mit dem Eintrag für den Helfer.

- Windows x64 · `Get-FileHash .\pulse-update.exe -Algorithm SHA256` in PowerShell. Starte die lokale Datei mit `.\pulse-update.exe`.
- Linux x86_64 · `sha256sum pulse-update`. Nach dem Abgleich mit `chmod +x pulse-update` ausführbar machen.

Mit `--version` zeigt der Helfer Plattform und Build-Commit offline an. Die Katalogsignatur prüft die angebotenen Studio-Pakete. Sie signiert den Helfer selbst nicht. Solange der signierte Katalog fehlt, steht das Vollpaket im Release zur manuellen Installation bereit.

Das separate Downloadprogramm erwartet die installierte Version und die Installationsart. Beispiel für 1.8.2 unter Windows mit Setup oder portabler Installation und unter Linux:

```text
.\pulse-update.exe 1.8.2 windows
.\pulse-update.exe 1.8.2 portable
./pulse-update 1.8.2 linux
```

Wähle genau einen Aufruf und ersetze die Versionsnummer. Das Programm vertraut deiner Versionsangabe. Es lädt nach Bestätigung das neueste angebotene stabile Pulse-Vollpaket. Es führt keine Migration durch. Vor einer Installation Studio und die Ausgabe schließen und Daten sichern. [Installationsanleitung](INSTALL.md)

## Geführtes Update

Ohne Zusatz bleibt es beim Download. Für die Installation ergänze den Aufruf um `--install`. Stoppe die LCD-Ausgabe und schließe Studio vor der zweiten Bestätigung. Der Helfer setzt die Standard-Datenpfade voraus. Bei eigenem `--data-dir` den Downloadmodus verwenden und die Daten separat sichern.

- Windows mit Setup startet nach der Datensicherung den Setup-Assistenten mit der Windows-Rechteabfrage.
- Windows Portable braucht den vollständigen Pfad zum bisherigen Programmordner in `$env:PULSE_PORTABLE`. Starte den Helfer außerhalb dieses Ordners. Er übernimmt eigene Dateien und hält bei Namenskonflikten an.
- Linux mit `linux` verwendet die bestehende Benutzerinstallation und Python 3 ohne sudo. Mit `linux-portable` entsteht eine separate Kopie neben dem Datenordner. Starte die dort angezeigte Datei manuell. Bestehende Starter bleiben unverändert.

Der Helfer gibt den Sicherungspfad aus. Mit `pulse-update restore "Sicherungspfad"` kannst du eine eigene, unveränderte lokale Sicherung zurückspielen. Der ursprüngliche Zielordner muss existieren. Der bisherige Stand bleibt separat erhalten. Bei Windows Portable umfasst die Sicherung den ganzen Programmordner. Bei allen anderen Varianten enthält sie die lokalen Studio-Daten. Für ein Zurücksetzen der Programmversion verwende dort das vorherige Paket. Externe Medien und Systemdienste sind außerhalb der Datensicherung. Bewahre die Sicherungen privat auf.

## Katalog erstellen

Nur für die Veröffentlichung. Verwende den geprüften Release-Ordner mit den drei unveränderten Paketen und SHA256SUMS.txt. Die private Schlüsseldatei bleibt außerhalb des Repositorys. Bewahre eine verschlüsselte Sicherung und das Passwort getrennt auf.

```sh
python tools/update_catalog.py stable 1.8.4 /path/to/packages /path/to/updates --de "Versionshinweise" --en "Release notes"
```

Das Werkzeug schreibt nur lokale Dateien. Erst wenn die Release-Dateien öffentlich verfügbar und geprüft sind, das Paar `updates/stable.json` und `updates/stable.json.sig` gemeinsam im separaten Branch `update-channel` veröffentlichen. Für Beta-Versionen gilt entsprechend `preview`. Ohne veröffentlichten Katalog ist der Kanal inaktiv.

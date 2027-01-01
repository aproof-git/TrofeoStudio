[English](UPDATES.en.md)

# Updates für Pulse

Unter **System → Updates** startet die Prüfung erst per Klick. Studio fragt bei GitHub den gewählten Katalog und die zugehörige Signatur ab. Stabil ist vorausgewählt. Vorschau erlaubt auch Betas. Testbuilds mit `dev-` und der Offline-Modus deaktivieren die Onlineprüfung.

Studio prüft die Ed25519-Signatur mit dem eingebetteten öffentlichen Schlüssel. Bei einem neuen Angebot siehst du die Versionshinweise, den Paketnamen und die Größe. Der Download fragt den Katalog erneut ab und bricht bei Änderungen ab. Erst nach Größen- und SHA-256-Prüfung erhält die Datei ihren endgültigen Namen im Benutzer-Cache. Der angezeigte Pfad führt zum Paket. Der Download installiert nichts und stoppt die LCD-Ausgabe nicht. Die Katalogsignatur ist unabhängig von der Windows-Programmsignatur.

## Übergang von 1.8.0 bis 1.8.3

Das separate Downloadprogramm erwartet die installierte Version und die Installationsart. Beispiel für 1.8.2 unter Windows mit Setup oder portabler Installation und unter Linux:

```text
pulse-update.exe 1.8.2 windows
pulse-update.exe 1.8.2 portable
./pulse-update 1.8.2 linux
```

Wähle genau einen Aufruf und ersetze die Versionsnummer. Das Programm vertraut deiner Versionsangabe. Es lädt nach Bestätigung das neueste angebotene stabile Pulse-Vollpaket. Es führt keine Migration durch. Vor einer Installation Studio und die Ausgabe schließen und Daten sichern. [Installationsanleitung](INSTALL.md)

## Katalog erstellen

Nur für die Veröffentlichung. Verwende den geprüften Release-Ordner mit den drei unveränderten Paketen und SHA256SUMS.txt. Die private Schlüsseldatei bleibt außerhalb des Repositorys. Bewahre eine verschlüsselte Sicherung und das Passwort getrennt auf.

```sh
python tools/update_catalog.py stable 1.8.4 /path/to/packages /path/to/updates --de "Versionshinweise" --en "Release notes"
```

Das Werkzeug schreibt nur lokale Dateien. Erst wenn die Release-Dateien öffentlich verfügbar und geprüft sind, das Paar `updates/stable.json` und `updates/stable.json.sig` gemeinsam im separaten Branch `update-channel` veröffentlichen. Für Beta-Versionen gilt entsprechend `preview`. Ohne veröffentlichten Katalog ist der Kanal inaktiv.

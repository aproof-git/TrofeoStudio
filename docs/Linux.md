**Deutsch** · [English](Linux.en.md)

# Trofeo Studio für Linux · 1.8

Den Autostart verwaltest du unter [System](SYSTEM.md).

Trofeo Studio kombiniert einen lokalen Dashboard-Editor mit dem nativen USB-Renderer für das Thermalright Trofeo Vision 9.16. Zielplattform ist Linux x86_64 mit glibc ab 2.39. Die Version lässt sich mit `ldd --version` prüfen. Bei älteren Systembibliotheken empfiehlt sich ein lokaler Build. Ein Browser und die beiden Programme im Paket reichen für die Layoutvorschau. Für die LCD-Ausgabe benötigt der angemeldete Benutzer Zugriff auf das USB-Gerät.

## Start



```bash
sudo apt install libudev1 xdg-utils libwebkit2gtk-4.1-0
mkdir -p "$HOME/.local/opt"
tar -xzf TrofeoStudio-1.8.0-Linux-x86_64.tar.gz -C "$HOME/.local/opt"
cd "$HOME/.local/opt/TrofeoStudio"
sha256sum -c SHA256SUMS.txt
./trofeo-studio
```

[Desktop-Modus](DESKTOP.md) · Die Desktop Edition verwendet WebKitGTK 4.1. Mit `--browser` öffnest du den Browser. Mit `--no-browser` gibt Studio nur die private Sitzungsadresse aus. Ein zweiter Start mit demselben Datenverzeichnis aktiviert die laufende Sitzung.

## USB-Ausgabe

Die mitgelieferte Regel erteilt der aktiven lokalen Sitzung Zugriff auf unterstützte Geräte. Nur das Einrichten der Regel erfordert erhöhte Rechte. Studio selbst als normaler Benutzer starten.

```bash
sudo install -m 0644 70-trofeo-studio.rules /etc/udev/rules.d/
sudo udevadm control --reload-rules
sudo udevadm trigger --action=add --subsystem-match=usb --attr-match=idVendor=0416
```

Falls die Berechtigung erst nach einer erneuten Geräteerkennung greift, den Rechner neu starten. Die Regel berücksichtigt 0416:5408, 0416:5409 und 0416:5302. Andere Programme mit Zugriff auf dasselbe Display schließen. In Studio das Profil wählen, Ausrichtung und PNG-Vorschau prüfen, dann „Auf LCD anwenden“ wählen. Bei Fehlern den Reiter „Prüfung“ und `StudioData/renderer.log` im Datenordner prüfen.

## Daten und Autostart

Standardmäßig liegen `BG`, `layouts`, `StudioData` und `trofeo.conf` unter `${XDG_DATA_HOME:-$HOME/.local/share}/trofeo-studio`. Mit `--data-dir "/eigener/pfad"` lässt sich ein eigener Benutzerordner auswählen. `--offline` dient dem Bearbeiten ohne USB-Prozess. Zum Testen empfiehlt sich ein separater Datenordner. Die Binärdateien müssen zusammenbleiben, Studio prüft die Prüfsumme des zugehörigen Renderers.

Medien ins Verzeichnis `BG` kopieren und im Profil neu auswählen. Windows-Laufwerkspfade und Windows-Sensorzuordnungen sind systemspezifisch. Es gibt keinen automatischen Import von Windows-Profilen. Vor einem Update den Datenordner sichern.

### Studio bei der Desktop-Anmeldung starten

1. Starte Studio als normaler Benutzer aus dem endgültigen Installationsordner. Verwende für die Einrichtung den normalen Modus ohne `--offline`.
2. Wähle dein Profil und klicke auf **Auf LCD anwenden**. Kontrolliere die Ausgabe am Display.
3. Wähle **System → Studio-Autostart einrichten** und bestätige. Studio speichert den absoluten Programm- und Datenpfad im XDG-Eintrag.


Den Eintrag kannst du so prüfen.

```bash
cat "${XDG_CONFIG_HOME:-$HOME/.config}/autostart/trofeo-studio.desktop"
```

Die Zeile `Exec=` enthält `--silent` und `--data-dir`. Nach einem Wechsel des Programm- oder Datenordners den Autostart neu einrichten. Für eine andere Testinstallation überschreibt eine erneute Einrichtung denselben benutzerspezifischen Eintrag.

**System → Studio-Autostart entfernen** löscht den Eintrag für künftige Anmeldungen. Bei aktiver LCD-Ausgabe schließt **Studio beenden** den Editor. Der Hintergrundprozess aktualisiert Sensoren und Display weiter. Ein erneuter Start öffnet den Editor. Zum vollständigen Beenden zuerst die LCD-Ausgabe stoppen, dann Studio beenden.

## Messwerte



1. Im Reiter „Sensoren“ die Sensorliste abrufen. Mit `sensors` aus dem Paket `lm-sensors` oder dem UEFI vergleichen.
2. Radiator, Pumpe und Gehäuse über die beobachteten Drehzahlen zuordnen. Kanalnummern können sich zwischen Betriebssystemen unterscheiden.
3. Das Profil speichern und anwenden. Die Anzeige unter Last mit den Referenzwerten vergleichen. CSV-Protokollierung bei Bedarf pro Profil aktivieren.

Fehlende Chips oder Messkanäle erfordern Unterstützung durch den Kernel oder einen passenden Treiber. Eine Pumpendrehzahl liefert keine Kühlmitteltemperatur. Die Editoransicht verwendet Beispielwerte.

Für die FPS-Anzeige kann ein externes Programm die aktuelle Bildrate als einzelne Zahl in eine Datei schreiben. Studio vor dem Start mit `TROFEO_FPS_FILE="$XDG_RUNTIME_DIR/trofeo.fps" ./trofeo-studio` auf diese Datei verweisen. Werte älter als fünf Sekunden werden verworfen. Windows-ETW steht unter Linux nicht zur Verfügung. Die Erkennung des aktiven Fensters kann unter Wayland eingeschränkt sein.



[Build](RELEASE.md)

## Pulse

**Trofeo Display** übernimmt die USB-Ausgabe für ein Thermalright Trofeo Vision 9.16 unter Windows und Linux. Studio und Displaydienst laufen unabhängig. [Display](DISPLAY.md)

**Deutsch** · [English](Linux.en.md)

# Trofeo Studio für Linux · 1.8

Den Autostart verwaltest du unter [System](SYSTEM.md).

Trofeo Studio kombiniert einen lokalen Dashboard-Editor mit dem nativen USB-Renderer für das Thermalright Trofeo Vision 9.16. Zielplattform ist Linux x86_64 mit glibc ab 2.39. Die Version lässt sich mit `ldd --version` prüfen. Bei älteren Systembibliotheken empfiehlt sich ein lokaler Build. Ein Browser und die beiden Programme im Paket reichen für die Layoutvorschau. Für die LCD-Ausgabe benötigt der angemeldete Benutzer Zugriff auf das USB-Gerät.

## Start

Lege das [Linux-Archiv](https://github.com/aproof-git/TrofeoStudio/releases/latest) und die zugehörige Datei `SHA256SUMS.txt` in einen leeren Ordner. Öffne dort unter Debian oder Ubuntu eine Bash.

```bash
sudo apt install libudev1 xdg-utils libwebkit2gtk-4.1-0
(
  set -e
  mkdir -p "$HOME/.local/opt"
  archives=(./TrofeoStudio-*-Linux-x86_64.tar.gz)
  [ "${#archives[@]}" -eq 1 ] && [ -f "${archives[0]}" ] || { echo "Bitte genau ein Linux-Archiv in den Ordner legen."; exit 1; }
  grep -F " ${archives[0]#./}" SHA256SUMS.txt | sha256sum -c -
  tar -xzf "${archives[0]}" -C "$HOME/.local/opt"
  cd "$HOME/.local/opt/TrofeoStudio"
  sha256sum -c SHA256SUMS.txt
  ./trofeo-studio
)
```

[Desktop-Modus](DESKTOP.md) · Die Desktop Edition verwendet WebKitGTK 4.1. Mit `--browser` öffnest du den Browser. Mit `--no-browser` gibt Studio nur die private Sitzungsadresse aus. Ein zweiter Start mit demselben Datenverzeichnis aktiviert die laufende Sitzung.

## USB-Ausgabe

Die mitgelieferte Regel erteilt der aktiven lokalen Sitzung Zugriff auf unterstützte Geräte. Nur das Einrichten der Regel erfordert erhöhte Rechte. Studio selbst als normaler Benutzer starten.

```bash
sudo install -m 0644 70-trofeo-studio.rules /etc/udev/rules.d/
sudo udevadm control --reload-rules
sudo udevadm trigger --action=add --subsystem-match=usb --attr-match=idVendor=0416
```

Trenne das Gerät und verbinde es erneut, damit die Regel greift. Die Regel umfasst mehrere USB-Kennungen. Pulse unterstützt ein Trofeo Vision 9.16 mit 0416:5408. Schließe andere LCD-Programme, prüfe die Ausrichtung über Pulse PNG und wende das Profil an. Prüfe bei Problemen den Dienst unter System.

## Daten und Autostart

Der Datenordner liegt unter `${XDG_DATA_HOME:-$HOME/.local/share}/trofeo-studio`. Wähle mit `--data-dir` ein anderes Verzeichnis. Verwende für Tests `--offline` und einen leeren Ordner. Studio prüft den Hash von `trofeo-display`. Halte beide Programme zusammen und sichere das Datenverzeichnis vor Updates. Prüfe nach einem Systemwechsel Medien und Sensor-IDs.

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

[Build](RELEASE.md)

## Pulse

**Trofeo Display** übernimmt die USB-Ausgabe für ein Thermalright Trofeo Vision 9.16 unter Windows und Linux. Studio und Displaydienst laufen unabhängig. [Display](DISPLAY.md)
## Optionaler Watt-Dienst

Für CPU_W liest Studio zuerst den Energiezähler. Der optionale Dienst kann helfen, wenn `/sys/class/powercap/intel-rapl:0/energy_uj` existiert und für deinen Benutzer nicht lesbar ist. Er ist unabhängig vom Displaydienst. Prüfe die beiden Dateien im entpackten Linux-Paket, bevor du den Dienst systemweit installierst.

```sh
sudo install -D -m 0644 trofeo-power.py /usr/local/lib/trofeo-power.py
sudo install -m 0644 trofeo-power.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now trofeo-power.service
systemctl status trofeo-power.service
cat /run/trofeo-power/watts
```

Warte für die erste Messung einige Sekunden. Mit `sudo systemctl disable --now trofeo-power.service` beendest und deaktivierst du den Dienst.

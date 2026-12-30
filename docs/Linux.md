# Trofeo Studio für Linux · 1.3.0-beta.1

Die Beta kombiniert einen lokalen Dashboard-Editor mit dem nativen USB-Renderer für das Thermalright Trofeo Vision 9.16. Zielplattform ist Linux x86_64 mit glibc ab 2.39. Die Version lässt sich mit `ldd --version` prüfen. Bei älteren Systembibliotheken empfiehlt sich ein lokaler Build. Ein Browser und die beiden Programme im Paket reichen für die Layoutvorschau. Für die LCD-Ausgabe benötigt der angemeldete Benutzer Zugriff auf das USB-Gerät.

## Start

Unter Debian mit grafischem Desktop und systemd-logind die Laufzeitbibliotheken installieren. Die Audioanalyse nutzt einen PulseAudio-Server oder die PulseAudio-Schnittstelle von PipeWire. FFmpeg für Videos und playerctl für Medieninformationen sind optional.

```bash
sudo apt install libudev1 libpulse0 xdg-utils
mkdir -p "$HOME/.local/opt"
tar -xzf TrofeoStudio-1.3.0-beta.1-Linux-x86_64.tar.gz -C "$HOME/.local/opt"
cd "$HOME/.local/opt/TrofeoStudio"
sha256sum -c SHA256SUMS.txt
./trofeo-studio
```

Studio gibt die lokale Sitzungsadresse im Terminal aus. `--no-browser` unterdrückt das automatische Öffnen. Die Adresse ermöglicht Änderungen und sollte vertraulich bleiben. Ein zweiter Start mit demselben Datenordner öffnet die laufende Sitzung. Über „Studio beenden“ oder Strg+C werden Studio und sein Renderer beendet. Der Browser-Tab kann unabhängig davon geschlossen werden.

## USB-Ausgabe

Die mitgelieferte Regel erteilt der aktiven lokalen Sitzung Zugriff auf unterstützte Geräte. Nur das Einrichten der Regel erfordert erhöhte Rechte. Studio selbst als normaler Benutzer starten.

```bash
sudo install -m 0644 70-trofeo-studio.rules /etc/udev/rules.d/
sudo udevadm control --reload-rules
sudo udevadm trigger --action=add --subsystem-match=usb --attr-match=idVendor=0416
```

Falls die Berechtigung erst nach einer erneuten Geräteerkennung greift, den Rechner neu starten. Die Regel berücksichtigt 0416:5408, 0416:5409 und 0416:5302. Andere Programme mit Zugriff auf dasselbe Display schließen. In Studio das Profil wählen, Ausrichtung und PNG-Vorschau prüfen, dann „Auf LCD anwenden“ wählen. Bei Fehlern den Reiter „Prüfung“ und `StudioData/renderer.log` im Datenordner prüfen. Die Beta benötigt noch einen Funktionstest am physischen Display.

## Daten und Autostart

Standardmäßig liegen `BG`, `layouts`, `StudioData` und `trofeo.conf` unter `${XDG_DATA_HOME:-$HOME/.local/share}/trofeo-studio`. Mit `--data-dir "/eigener/pfad"` lässt sich ein eigener Benutzerordner auswählen. `--offline` dient dem Bearbeiten ohne USB-Prozess. Zum Testen empfiehlt sich ein separater Datenordner. Die Binärdateien müssen zusammenbleiben, Studio prüft die Prüfsumme des zugehörigen Renderers.

Medien ins Verzeichnis `BG` kopieren und im Profil neu auswählen. Windows-Laufwerkspfade und Windows-Sensorzuordnungen sind systemspezifisch. Es gibt keinen automatischen Import von Windows-Profilen. Vor einem Update den Datenordner sichern.

Der Autostart verwendet `$XDG_CONFIG_HOME/autostart/trofeo-studio.desktop` (üblicherweise unter `~/.config`) und startet Studio mit `--silent`. Bei angeschlossenem Display wird das zuletzt angewendete Profil wieder aufgenommen. Nach einem Umzug des Programmordners den Autostart erneut einrichten.

## Messwerte

Neue Linux-Profile nutzen `hwmon` als Sensorquelle. Studio liest verfügbare Messwerte aus `/sys/class/hwmon` und stellt sie dem Renderer über eine lokale, sitzungsgebundene Schnittstelle bereit. LibreHardwareMonitor ist dafür nicht erforderlich. Für NVIDIA-Grafikkarten nutzt Studio zusätzlich `nvidia-smi`, sofern der NVIDIA-Treiber aktiv und das Programm im Suchpfad verfügbar ist.

1. Im Reiter „Sensoren“ die Sensorliste abrufen. Mit `sensors` aus dem Paket `lm-sensors` oder dem UEFI vergleichen.
2. Radiator, Pumpe und Gehäuse über die beobachteten Drehzahlen zuordnen. Kanalnummern können sich zwischen Betriebssystemen unterscheiden.
3. Das Profil speichern und anwenden. Die Anzeige unter Last mit den Referenzwerten vergleichen. CSV-Protokollierung bei Bedarf pro Profil aktivieren.

Fehlende Chips oder Messkanäle erfordern Unterstützung durch den Kernel oder einen passenden Treiber. Eine Pumpendrehzahl liefert keine Kühlmitteltemperatur. Die Editoransicht verwendet Beispielwerte.

Für die FPS-Anzeige kann ein externes Programm die aktuelle Bildrate als einzelne Zahl in eine Datei schreiben. Studio vor dem Start mit `TROFEO_FPS_FILE="$XDG_RUNTIME_DIR/trofeo.fps" ./trofeo-studio` auf diese Datei verweisen. Werte älter als fünf Sekunden werden verworfen. Windows-ETW steht unter Linux nicht zur Verfügung. Die Erkennung des aktiven Fensters kann unter Wayland eingeschränkt sein.

## Aus dem Quellcode bauen

Benötigt werden Go 1.25.4, Rust/Cargo 1.91.1, ein C-Compiler, Python 3 und die Entwicklungspakete der Systembibliotheken. Im Wurzelverzeichnis des Quellbaums ausführen.

```bash
sudo apt install build-essential pkg-config libudev-dev libpulse-dev python3
bash linux/build.sh
./dist/TrofeoStudio/trofeo-studio
```

Das Skript baut zuerst den Renderer mit der festgelegten Cargo.lock, bindet dessen SHA-256-Wert in Studio ein und testet die 20 PNG-Vorschauen ohne USB. Beim ersten Build werden die Rust-Abhängigkeiten heruntergeladen.

## Sensorverwaltung ab Beta 2

Unter Sensoren → Sensoren zuordnen → Lokale Sensoren laden aktualisiert sich die Liste im Messintervall. Die Auswahl gilt für eigene Layouts und CSV. Die integrierten Renderer-Kacheln verwenden ihre eigenen Filter. In der NVIDIA-Einzelanzeige erscheint die höhere RPM der ersten beiden verfügbaren Kanäle. Für getrennte Werte in eigenen Layouts dienen `@GPU1@` und `@GPU2@`. Alte Zuweisungen auf Mainboard-Kanäle bei GPU1/2 auf Automatisch stellen. Die Linux-Ausgabe lädt NVML optional über libnvidia-ml.so.1. Ohne NVML dient nvidia-smi als Ersatz. Prozentwerte werden nie als RPM ausgegeben. VRAM_USED und VRAM_TOTAL sind MiB, VRAM bleibt die Speichertemperatur. BOARD und CHIPSET können manuell zugewiesen werden. Aus der Diagnose exportierte Sensornamen vor dem Teilen prüfen.

## Optionaler Watt-Dienst

Nur falls der Zugriff auf package-0 fehlt. Der separate Systemdienst benötigt Python 3 und liest als root den Energiezähler. Alle lokalen Benutzer können den sekündlichen Watt-Mittelwert lesen. Der Rohzähler behält seine Berechtigungen. Die Dateien vor der Installation prüfen. Studio läuft weiter ohne sudo. Im entpackten Linux-Paket ausführen.

```bash
sudo install -D -m 0644 trofeo-power.py /usr/local/lib/trofeo-power.py
sudo install -m 0644 trofeo-power.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now trofeo-power.service
```

Nach einigen Sekunden mit `cat /run/trofeo-power/watts` prüfen. Bei einem Fehler `systemctl status trofeo-power.service` aufrufen. Zur Entfernung nur die zuvor installierten Dateien löschen.

```bash
sudo systemctl disable --now trofeo-power.service
sudo rm /etc/systemd/system/trofeo-power.service /usr/local/lib/trofeo-power.py
sudo systemctl daemon-reload
```

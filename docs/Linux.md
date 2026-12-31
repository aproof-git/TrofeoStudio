**Deutsch** · [English](Linux.en.md)

# Trofeo Studio für Linux · 1.7

Den Autostart verwaltest du unter [System](SYSTEM.md).

Trofeo Studio kombiniert einen lokalen Dashboard-Editor mit dem nativen USB-Renderer für das Thermalright Trofeo Vision 9.16. Zielplattform ist Linux x86_64 mit glibc ab 2.39. Die Version lässt sich mit `ldd --version` prüfen. Bei älteren Systembibliotheken empfiehlt sich ein lokaler Build. Ein Browser und die beiden Programme im Paket reichen für die Layoutvorschau. Für die LCD-Ausgabe benötigt der angemeldete Benutzer Zugriff auf das USB-Gerät.

## Start

Unter Debian mit grafischem Desktop und systemd-logind die Laufzeitbibliotheken installieren. Die Audioanalyse nutzt einen PulseAudio-Server oder die PulseAudio-Schnittstelle von PipeWire. FFmpeg für Videos und playerctl für Medieninformationen sind optional.

```bash
sudo apt install libudev1 libpulse0 xdg-utils libwebkit2gtk-4.1-0
mkdir -p "$HOME/.local/opt"
tar -xzf TrofeoStudio-1.7.0-Linux-x86_64.tar.gz -C "$HOME/.local/opt"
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
4. Melde dich vom Desktop ab und wieder an. Studio startet ohne Browser. Bei aktivem Profil und zugänglichem Display startet es auch den Renderer. Eine separate Autostartdatei für `trofeo_lcd` ist dafür nicht nötig.

Den Eintrag kannst du so prüfen.

```bash
cat "${XDG_CONFIG_HOME:-$HOME/.config}/autostart/trofeo-studio.desktop"
```

Die Zeile `Exec=` enthält `--silent` und `--data-dir`. Nach einem Wechsel des Programm- oder Datenordners den Autostart neu einrichten. Für eine andere Testinstallation überschreibt eine erneute Einrichtung denselben benutzerspezifischen Eintrag.

**System → Studio-Autostart entfernen** löscht den Eintrag für künftige Anmeldungen. Bei aktiver LCD-Ausgabe schließt **Studio beenden** den Editor. Der Hintergrundprozess aktualisiert Sensoren und Display weiter. Ein erneuter Start öffnet den Editor. Zum vollständigen Beenden zuerst die LCD-Ausgabe stoppen, dann Studio beenden.

## Messwerte

Neue Linux-Profile nutzen `hwmon` als Sensorquelle. Studio liest verfügbare Messwerte aus `/sys/class/hwmon` und stellt sie dem Renderer über eine lokale, sitzungsgebundene Schnittstelle bereit. LibreHardwareMonitor ist dafür nicht erforderlich. Für NVIDIA-Grafikkarten nutzt Studio zuerst NVML und bei Bedarf `nvidia-smi`, sofern der NVIDIA-Treiber aktiv und das Programm im Suchpfad verfügbar ist.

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

## Sensorverwaltung und globale Zuordnung

Mit „Als globalen Standard speichern“ übernehmen alle Profile derselben Quelle die Sensorzuordnungen und Lüfternamen. Lokale Ausnahmen bleiben erhalten. „Aus · nur dieses Profil“ deaktiviert die Sensoren für das gewählte Profil. Das LCD übernimmt den neuen Stand nach „Auf LCD anwenden“.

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

## Spiel-FPS und CPU-Leistung

CPU-Leistung wird direkt aus dem lesbaren Energiezähler berechnet. Bei fehlendem Zugriff verwendet der Renderer einen aktuellen Wert des optionalen Watt-Dienstes, danach die Sensorbrücke. Ein unlesbarer Zähler ergibt keine künstliche Null. Der Dienst muss bei einem Update nicht neu installiert werden.

Für die Spiel-FPS braucht Studio eine Quelle im Spiel. Im Profil FPS-Monitor aktivieren, ein Layout mit FPS wählen (z. B. Duel), auf das LCD anwenden und Studio gestartet lassen. Die Bildrate des LCD ist eine separate Einstellung. Die Browser-Vorschau enthält Beispieldaten.

### Steam mit MangoHud

1. MangoHud passend zur Steam-Installation einrichten. Für ein natives Steam unter CachyOS kann man mit `command -v mangohud` den Launcher prüfen. Bei Flatpak muss MangoHud in der Sandbox verfügbar sein und diese muss den Ausgabeordner erreichen können.
2. Unter **Sensoren → Spiele-FPS unter Linux** die Startoption kopieren. Studio legt im normalen logind-Betrieb den Ordner `$XDG_RUNTIME_DIR/trofeo-fps` an.
3. In Steam unter Eigenschaften des Spiels die Startoption einsetzen. Bestehende Optionen sichern und nur einmal `%command%` verwenden. Das Spiel neu starten. Die Option aktiviert die lokale MangoHud-Protokollierung mit 500 ms Intervall und zeigt im Spiel nur die FPS an. Zum Ausblenden das Overlay erst nach Beginn der Aufzeichnung umschalten.
4. Zum Testen im entpackten Programmordner während des Spiels `./trofeo_lcd --studio-metrics` ausführen. Die Ausgabe prüft Dienst und FPS-Quelle unabhängig vom USB-Gerät. Die FPS erscheinen nach der ersten vollständigen Datenzeile. Nach fünf Sekunden ohne Aktualisierung verwirft der Renderer den Wert.

MangoHud schreibt auch Systeminformationen in die CSV-Dateien. Die Dateien wachsen während des Spielens im Laufzeitverzeichnis. Nach Spielende kann man eigene Protokolle dort entfernen. Zum Abschalten die hinzugefügte Steam-Option wieder entfernen. Bei mehreren Spielen gewinnt die frischeste gültige Datei. Bei Spielen, die keine Overlays erlauben, keine Overlay-Startoption verwenden.

### Externe Quelle

Ein explizites `TROFEO_FPS_FILE` hat Vorrang. Andernfalls prüft der Renderer zuerst `$XDG_RUNTIME_DIR/trofeo.fps` auf eine einzelne frische Zahl und danach den MangoHud-Ordner. Die technische Diagnose gibt ausschließlich die Werte der externen FPS-Quelle und des Watt-Dienstes aus.

## Atlas

[Atlas und Update](ATLAS.md) · Entpacke auch den Ordner `BG/Atlas`. Sichere vor Updates das gesamte Datenverzeichnis mit allen Medien.

## 1.8 · Displaydienst

Die Installation enthält einen eigenen Displaydienst für das Trofeo Vision 9.16. Starte ihn unter **System → Native Displaysteuerung**. Beim Beenden von Studio bleiben das Display und die Sensorabfrage aktiv. Öffne Studio erneut und wähle **Displaydienst stoppen**, um die USB-Verbindung freizugeben.

Unter Windows registriert das Setup **TrofeoStudioDisplay** als manuell gestarteten Windows-Dienst unter LocalService. Unter Linux wird **trofeo-display.service** bei Bedarf in der systemd-Benutzersitzung angelegt. Prüfe den Status mit `Get-Service TrofeoStudioDisplay` bzw. `systemctl --user status trofeo-display.service`. Die Linux-Unit verschwindet nach dem Stopp. Der Dienst startet nach einem Neustart nicht automatisch. Die portable Ausgabe bleibt beim bisherigen Hintergrundprozess.

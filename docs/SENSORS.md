**Deutsch** · [English](SENSORS.en.md)

# Sensoren einmal einrichten

[Startseite](../README.md) · [Linux und USB](Linux.md) · [Prüfprotokoll](TESTING.md)

## Vom ersten Profil zum globalen Standard

1. **Horizon Pro · Classic → Sensoren** öffnen. Unter Windows in LibreHardwareMonitor den Remote Web Server starten und in Studio `http://127.0.0.1:8085` eintragen. Unter Linux **Linux-Sensoren verwenden** wählen.
2. **Sensoren zuordnen · je Profil → Lokale Sensoren laden** öffnen. Gerät, Einheit und Live-Wert vergleichen. Die laufende Anzeige bei Lastwechsel prüfen.
3. Wähle unter **Sensoren → Sensoren zuordnen** für Radiator, Gehäuse, Pumpe und oberen Lüfter jeweils den passenden RPM-Messpunkt. Die Beschriftung auf dem LCD legst du im Editor fest.
4. **Als globalen Standard speichern** speichert auch die übrigen Änderungen am Entwurf. Alle Profile mit derselben Quelladresse erben die Zuordnung und Aktivierung. Eigene Zuweisungen bleiben erhalten.
5. In einem zweiten Profil **Global · Ein** prüfen. Für ein Profil ohne Messwerte **Aus · nur dieses Profil** wählen und die Sensor-CSV deaktivieren. **Speichern** aktualisiert den Entwurf. **Auf LCD anwenden** aktualisiert die Ausgabe.

![Horizon Pro mit globaler Sensoraktivierung im Linux-Offline-Test und simulierten Werten](screenshots/global.png)

## Was passiert bei Änderungen?

| Aktion | Ergebnis |
|---|---|
| Einen Messpunkt im Profil wählen | Die lokale Auswahl hat Vorrang. Andere Profile behalten ihre Zuordnung. |
| Automatisch im Profil | Die automatische Erkennung ersetzt die feste globale Sensor-ID für diese Rolle. Lüfternamen können weiter greifen. |
| Nicht verbaut | Die Rolle ist deaktiviert und entfällt bei der Prüfung der Kernwerte. |
| Profil auf Standard zurücksetzen | Entfernt die lokalen Zuweisungen, Lüfternamen und die Aktivierungsausnahme im Entwurf. Danach speichern. |
| Globalen Standard entfernen | Speichert den Entwurf und entfernt die gemeinsame Vorgabe für diese Quelle. Lokale Einstellungen bleiben bestehen. |

Intervall, CSV und Warnwerte sind profilspezifisch. Der Standard gilt im jeweiligen Studio-Datenordner. Gerätekennungen von LHM und hwmon unterscheiden sich.

## Messpunkte am Beispiel eines Ryzen-PCs mit GeForce

| Rolle | Windows mit LHM | Linux |
|---|---|---|
| CPU / CCD | Core (Tctl/Tdie), CCD1 (Tdie) | k10temp, Tctl und Tccd1 |
| CPU_W | Package im CPU-Zweig, Einheit W | RAPL oder [optionaler Watt-Dienst](Linux.md) |
| DIMM1 / DIMM2 | Tatsächlich belegte Plätze, z. B. DIMM #1 und #3 | Zwei unterschiedliche spd5118-Geräte |
| SSD1 / SSD2 | Composite Temperature pro Laufwerk | Composite pro NVMe-Gerät |
| GPU1 / GPU2 | GPU Fan 1 und 2 | NVML, sofern der Treiber RPM liefert |
| VRAM | GPU Memory Junction in °C | Nur bei verfügbarer Speichertemperatur |
| VRAM_USED / VRAM_TOTAL | Belegter und gesamter Speicher in MiB | NVIDIA-Telemetrie in MiB |

Bei Lüftern die Verkabelung prüfen. Auf dem Testgerät waren Fan #1 der Radiator, #2 das Heck, #3 der obere Lüfter und #6 die Pumpe. Diese Nummern sind keine allgemeine Belegung. Unbenannte Board-Temperaturen erst nach Identifikation zuordnen.

## Häufige Fragen

**Ist 0 RPM ein Fehler?** Bei stillstehenden GPU-Lüftern kann 0 korrekt sein. Zwei Striche bedeuten einen fehlenden Messwert. Bei Last prüfen, ob die Drehzahl ansteigt.

**Warum meldet Studio OK, obwohl BOARD fehlt?** Der Status berücksichtigt die aktiven Kernwerte für Temperaturen und Kühlung. Zusätzliche Messpunkte wie BOARD und CHIPSET sind optional.

**Warum fehlen Spiel-FPS?** Ein Layout mit `{fps}` wählen und den FPS-Monitor einschalten. Unter Windows den Renderer nach einer Änderung neu starten und das Spiel im Vordergrund lassen. Unter Linux die [MangoHud-Anleitung](Linux.md) befolgen. Die Vorschau zeigt Beispieldaten.

**Was hilft bei einer Fehlermeldung?** Quelle, Profil, Betriebssystem und Studio-Version festhalten. Nach dem Laden der Sensoren **Diagnose exportieren** wählen. Vor dem Teilen die Sensornamen auf persönliche Angaben prüfen.

## Intel und Radeon in 1.8

Verfügbar in Studio, freie Layouts und CSV. Die integrierten Renderer-Kacheln verwenden eigene Datenquellen.

- **Windows** · In LibreHardwareMonitor die Messpunkte der Intel-CPU und Radeon prüfen. Studio erkennt CPU Package, P- und E-Kerne, GPU Core, Hot Spot, Speicher und Lüfter, soweit die Quelle diese Werte bereitstellt. Bei Intel die AMD-Rolle CCD auf **Nicht verbaut** setzen.
- **Linux** · Unter **Sensoren** die Quelle hwmon auswählen. Für Intel die Werte von coretemp prüfen. CPU-Takte stammen aus cpufreq. Radeon nutzt amdgpu und die vom Treiber bereitgestellten DRM-Werte. Die Paketleistung der CPU benötigt weiterhin einen lesbaren Energiezähler oder den optionalen Dienst.
- **Mehrere GPUs** · Bei mehreren erkannten GPU-IDs unter GPU die Kerntemperatur der gewünschten Karte auswählen. Die Automatik beschränkt die weiteren Rollen auf diese Karte. Vorhandene feste Zuordnungen haben Vorrang. Bei erkennbar unterschiedlichen Karten für GPU und HOT bleibt DELTA leer.

Zur Abnahme unter Last Kerntemperaturen, Takt, Speicher, Drehzahlen und Leistung mit der jeweiligen Quelle vergleichen. CPU_MAX ist der heißeste aktuell gemeldete Kern, kein Sitzungsmaximum. GPU_PPT_W zeigt nur einen ausdrücklich gemeldeten PPT-Wert. Fehlende Messwerte bleiben leer. Die vier neuen CSV-Spalten stehen am Ende der bisherigen Spaltenfolge.

Bei der automatischen Zuordnung zählt die Reihenfolge der erkannten DIMM-Temperaturen, auch bei Lücken wie #1 und #3. Für SSDs berücksichtigt Studio unter LHM „Composite Temperature“ und unter Linux den ersten NVMe-Temperaturkanal. Feste Zuordnungen haben Vorrang. Prüfe bei mehreren Laufwerken die Gerätekennung. Lüfterkanäle am Mainboard bitte anhand der Verkabelung zuordnen.

## Atlas

Prüfe bei einer neuen Vorlage die globalen Zuordnungen und mögliche Ausnahmen im Profil. Beim Drehen bleiben die Sensorzuordnungen erhalten. [Atlas und Update](ATLAS.md)

## Pulse

**Trofeo Display** übernimmt die USB-Ausgabe für ein Thermalright Trofeo Vision 9.16 unter Windows und Linux. Studio und Displaydienst laufen unabhängig. [Display](DISPLAY.md)

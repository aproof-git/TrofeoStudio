**Deutsch** · [English](ROADMAP.en.md) · [Zurück zum Studio](../README.md)

# Trofeo Studio · Roadmap

**[1.7 herunterladen](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.7.0)** · [Entwicklung](#entwicklung) · [Hardware](#hardware) · [Versionsgeschichte](#versionsgeschichte)

Mit der Desktop Edition 1.7 läuft Studio in einem eigenen Fenster. Der separate Renderer `trofeo_lcd` erzeugt das Bild und sendet es per USB an das Trofeo Vision 9.16. Bis 2.0 soll Studio diese Aufgaben schrittweise übernehmen.

## Entwicklung

### 1.8 Public Beta 1 · Installation und Bedienung

| Stand | Was sich für dich ändert |
|---|---|
| **Getestet** | Windows-Setup und Linux-Installation mit optionalem Desktop-Symbol. Installation und Autostart wurden auf beiden Systemen erprobt. Die portablen Pakete bleiben verfügbar. |
| **Getestet** | Persönliche Profile lassen sich umbenennen, archivieren und wiederherstellen. Sieben Classic-Designs stehen als Vorlagen bereit. Die Migration sichert die Bibliothek und behält angepasste und aktive Profile. |
| **In Entwicklung** | Im Standardeditor wählst du Elemente visuell aus und bearbeitest sie in der Vorschau. Der Expertenmodus behält die genauen Layout-Einstellungen. |
| **Geplant** | Windows-Anwendung und Installer signieren. Die direkte USB-Ausgabe unter Windows und Linux erproben, während der bisherige Renderer verfügbar bleibt. |

Die öffentliche Beta enthält Windows-Setup, Linux-Benutzerinstallation, Profilverwaltung, sieben Classic-Vorlagen und den visuellen Editor. Die direkte USB-Ausgabe für das Trofeo Vision 9.16 ist optional. Der bisherige Renderer bleibt Standard. [Native Displaysteuerung](DISPLAY.md)

### 1.9 bis 2.0 · Direkte Displayausgabe

**1.9 · Bildaufbau und Sensoren**

Studio soll Layouts mit aktuellen Messwerten rendern und über die neue USB-Anbindung ausgeben. Beide Ausrichtungen müssen auf dem Display geprüft werden.

**2.0 · Eigenständiger Betrieb**

Der separate Renderer soll erst entfallen, wenn die direkte Ausgabe auf dem Trofeo Vision 9.16 unter Windows und Linux im Praxistest zuverlässig funktioniert. Die Versionsziele können sich ändern.

## Hardware

**Welche Geräte wurden praktisch geprüft?** Die bisherigen Tests am Display liefen mit AMD Ryzen und NVIDIA GeForce. Seit 1.5 enthält Studio auch Sensorzuordnungen für Intel-CPUs und Radeon-Grafikkarten. Für diese Kombinationen steht die Bestätigung an echter Hardware noch aus.

| Komponente | Windows | Linux | Teststand |
|---|---|---|---|
| AMD Ryzen | LibreHardwareMonitor, je nach Modell auch PawnIO im Renderer | hwmon | Praktisch getestet |
| NVIDIA GeForce | LibreHardwareMonitor | NVML oder nvidia-smi | Praktisch getestet |
| Intel Core | LibreHardwareMonitor für CPU-Paket und verfügbare P-/E-Kerne | coretemp und cpufreq | Implementiert |
| AMD Radeon | LibreHardwareMonitor für GPU, Hotspot, Speicher und Lüfter | amdgpu über hwmon und DRM | Implementiert |

Welche Werte erscheinen, hängt von Modell, Treiber und Sensorquelle ab. Bei mehreren GPUs müssen Temperatur und Hotspot von derselben Karte stammen, damit das Delta aussagekräftig ist.

[**Intel und Radeon einrichten**](SENSORS.md#intel-und-radeon-in-17) · [Testanleitung](TESTING.md) · [Hardware-Ergebnis melden](https://github.com/aproof-git/TrofeoStudio/issues/new/choose)

## Versionsgeschichte

| Version | Meilenstein |
|---|---|
| [1.1.0](https://github.com/aproof-git/TrofeoStudio/tree/v1.1.0) | **Windows** · Die frühe Profilbibliothek bildet die Grundlage für die späteren Hoch- und Querformatansichten. |
| [1.2.0](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.2.0) | **Querformat** · Eigene Layouts für 462 × 1920 und 1920 × 462 Pixel. Der Produktname Trofeo Studio wird einheitlich verwendet. |
| [1.3.0](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.3.0) | **Linux** · Native Displayausgabe unter Linux, gemeinsame Sensorzuordnung, Live-Werte und automatische Builds für beide Systeme. |
| [1.4 · Entwicklungsphase](https://github.com/aproof-git/TrofeoStudio/pull/15) | **Hardware** · Die Arbeiten an Intel- und Radeon-Sensoren flossen in die Veröffentlichung 1.5 ein. |
| [1.5.0](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.5.0) | **Einrichtung** · Deutsch und Englisch, Einrichtungsassistent, Systemprüfung, Sicherungen und Wiederherstellung. |
| [1.6.0](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.6.0) | **Atlas Edition** · 13 Profile mit 26 animierten Hintergründen. Das Motiv folgt der Ausrichtung. Das Audiospektrum ist optional. |
| [1.7.0](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.7.0) | **Desktop Edition** · Eigenes Fenster, Tray-Menü, Wiederherstellung der Fensterposition und optionaler Browserstart. |

[Alle Änderungen](../CHANGELOG.md) · [Releases](https://github.com/aproof-git/TrofeoStudio/releases) · [Mitmachen](../CONTRIBUTING.md)

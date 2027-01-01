**Deutsch** · [English](ROADMAP.en.md) · [Zurück zum Studio](../README.md)

# Trofeo Studio · Roadmap

## 1.8 · Pulse

**Trofeo Display** übernimmt die USB-Ausgabe für ein Thermalright Trofeo Vision 9.16 unter Windows und Linux. Studio und Displaydienst laufen unabhängig.

Installation, Profilverwaltung, visueller Editor, sieben Classic-Vorlagen und Happy New 2027. [Display](DISPLAY.md)

## 1.9 · Nexus → 2.0

Der Schwerpunkt liegt auf weiteren Medienformaten, der Darstellung zusätzlicher Editorelemente und Tests mit weiteren Hardwarekonfigurationen. Für diese Funktionen steht noch kein Veröffentlichungstermin fest.

## Hardware

**Welche Geräte wurden praktisch geprüft?** Die bisherigen Tests am Display liefen mit AMD Ryzen und NVIDIA GeForce. Seit 1.5 enthält Studio auch Sensorzuordnungen für Intel-CPUs und Radeon-Grafikkarten. Für diese Kombinationen steht die Bestätigung an echter Hardware noch aus.

| Komponente | Windows | Linux | Teststand |
|---|---|---|---|
| AMD Ryzen | LibreHardwareMonitor | hwmon | Praktisch getestet |
| NVIDIA GeForce | LibreHardwareMonitor | NVML oder nvidia-smi | Praktisch getestet |
| Intel Core | LibreHardwareMonitor für CPU-Paket und verfügbare P-/E-Kerne | coretemp und cpufreq | Implementiert |
| AMD Radeon | LibreHardwareMonitor für GPU, Hotspot, Speicher und Lüfter | amdgpu über hwmon und DRM | Implementiert |

Welche Werte erscheinen, hängt von Modell, Treiber und Sensorquelle ab. Bei mehreren GPUs müssen Temperatur und Hotspot von derselben Karte stammen, damit das Delta aussagekräftig ist.

[**Intel und Radeon einrichten**](SENSORS.md#intel-und-radeon-in-18) · [Testanleitung](TESTING.md) · [Hardware-Ergebnis melden](https://github.com/aproof-git/TrofeoStudio/issues/new/choose)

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
| [1.8.0](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.8.0) | **Pulse** · Trofeo Display · Happy New 2027 |
| [1.8.1](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.8.1) | Windows überträgt lange Layouts. Identische automatische Sicherungen werden zusammengefasst. |
| [1.8.2](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.8.2) | 180°-Drehung für LCD und Pulse PNG bei aufrechter Bearbeitung. |

[Alle Änderungen](../CHANGELOG.md) · [Releases](https://github.com/aproof-git/TrofeoStudio/releases) · [Mitmachen](../CONTRIBUTING.md)

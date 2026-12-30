# Trofeo Studio 1.3.0-beta.2

- Gemeinsame Sensorzuordnung mit Live-Werten, technischen Details, Mehrfachbelegung und JSON-Diagnose.
- Linux mit optionaler NVML-Abfrage für zwei Lüfterkanäle, CPU-Last und Package-Leistung. Der optionale Watt-Dienst ist in docs/Linux.md beschrieben.
- Neue CSV- und Layoutfelder VRAM_USED, VRAM_TOTAL, BOARD und CHIPSET. Manuelle Zuordnungen bleiben erhalten.

# Trofeo Studio 1.3.0-beta.1

- Linux x86_64 mit nativem Renderer, USB-Berechtigungen über udev und Autostart über XDG.
- Eigene Datenablage pro Benutzer und Linux-Sensorquellen über hwmon und optional nvidia-smi.
- Optionale FPS-Datei für Linux und Vorschautest für beide Ausrichtungen aller zehn Profile.
- Die Windows-Version 1.2.0 bleibt unverändert.

# Trofeo Studio 1.2.0

## Querformat für das Trofeo Vision 9.16

Alle zehn Profile enthalten eigene Layouts für 1920 × 462 und 462 × 1920 Pixel. Damit entfällt die bisherige Übernahme der Hochformatpositionen in die Querformatansicht ([Issue #1](https://github.com/aproof-git/TrofeoStudio/issues/1)).

- Im Querformat nutzt die Vorschau die Fläche über dem Editor.
- Ebenen, Kachelanordnung und Hintergrundposition lassen sich für jede Ausrichtung getrennt speichern. Medien, Sensorbindungen und Protokollierung bleiben gemeinsam konfiguriert.
- Thermal ordnet die 16 Kacheln in zwei Reihen an. Horizon Pro gruppiert Temperaturen, Maxima und Drehzahlen in vier Bereichen.
- Die Sammelprüfung berücksichtigt beide Ausrichtungen. Beim Rendern prüft Studio die PNG-Abmessungen für das 9.16.
- Anwendung, Profile und Dokumentation verwenden den einheitlichen Produktnamen **Trofeo Studio**. Profil 10 heißt **Neon**.

## Update

Beim ersten Start sichert Studio die Profilbibliothek aus Version 1.1.0 und ergänzt die zweite Ansicht. Eigene Layouts lassen sich anschließend für die neue Ausrichtung anpassen. Zur Aktivierung das gewünschte Profil erneut auf das LCD anwenden.

## Plattform und Tests

Windows x64 mit trofeo-lcd-rs 3.20.0. Die Studio-EXE ist nicht digital signiert. Die automatisierten Tests decken die Profilverwaltung, die Migration und die Browseransicht ab. Die Prüfung mit Windows-Renderer und physischem Display steht noch aus.

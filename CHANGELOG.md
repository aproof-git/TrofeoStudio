**Deutsch** · [English](CHANGELOG.en.md)

## 1.8.3 · Pulse

Standardringe, GPU-Hotspot und CPU-Takt in MHz werden korrekt verarbeitet. Layouts unterstützen Schriftgrößen bis 80 und bis zu 200 Zeilen bei maximal 9000 Byte. Eigene Beschriftungen bleiben erhalten. Die Duell-Vorlagen erhalten die korrigierte Schreibweise. Bei Canopy bleiben Angaben zur Deckkraft außerhalb der Uhrzeit. Classic zeigt zu jedem Layout die passenden Messwerte an. Atlas-Hintergründe sind in allen sieben Classic-Vorlagen sichtbar.

## 1.8.2 · Pulse

Die 180°-Drehung gilt für LCD und Pulse PNG im Hoch- und Querformat. Live-Vorschau und Editor bleiben aufrecht. Verschieben und Skalieren funktionieren wie gewohnt.

## 1.8.1 · Pulse

Windows überträgt lange Layouts beim Anwenden vollständig in kurzen Dienstargumenten. Identische Wiederholungen erzeugen keine zusätzlichen automatischen Sicherungen. Setup und Systembereich erkennen den alten Windows-Treiber trofeo_lcd.exe.

## 1.8.0 · Pulse · 2027-01-01

**Trofeo Display** übernimmt die USB-Ausgabe für ein Thermalright Trofeo Vision 9.16 unter Windows und Linux. Studio und Displaydienst laufen unabhängig.

Wähle **Vorlagen → Happy New 2027**. Über der nächtlichen Skyline leuchtet ein Feuerwerk. Die Animation wechselt mit der Ausrichtung. CPU- und GPU-Werte, Uhrzeit und RAM bleiben außerhalb des Schriftzugs. Speichere die Vorlage als eigenes Profil.

Die LCD-Ausgabe unterstützt die mitgelieferten GIF-Paare und einfache Layouts mit Text, Rechtecken, Balken und Ringen. Eigene Mediendateien, das Audiospektrum, Spiele- und Musikbildschirme sowie ältere Kachel-Layouts lassen sich in dieser Version nicht an das LCD senden. Vorhandene Entwürfe bleiben erhalten.

# Änderungsverlauf

## 1.8.0-beta.2

Die Installation enthält einen eigenen Displaydienst für das Trofeo Vision 9.16. Starte ihn unter **System → Native Displaysteuerung**. Beim Beenden von Studio bleiben das Display und die Sensorabfrage aktiv. Öffne Studio erneut und wähle **Displaydienst stoppen**, um die USB-Verbindung freizugeben.

Beende vor einem Update die LCD-Ausgabe und Studio. Sichere deinen Datenordner. Die Installation erkennt eine verwaltete Vorversion und fragt, ob du sie ersetzen möchtest. Bei Ablehnung bleibt sie erhalten. Portable Ordner werden nicht automatisch entfernt.

## 1.8.0-beta.1

Die öffentliche Beta enthält Windows-Setup, Linux-Benutzerinstallation, Profilverwaltung, sieben Classic-Vorlagen und den visuellen Editor. Die direkte USB-Ausgabe für das Trofeo Vision 9.16 ist optional. Der bisherige Renderer bleibt Standard.

Bei aktiver LCD-Ausgabe schließt **Studio beenden** den Editor. Der Hintergrundprozess aktualisiert Sensoren und Display weiter. Ein erneuter Start öffnet den Editor. Zum vollständigen Beenden zuerst die LCD-Ausgabe stoppen, dann Studio beenden.

Wähle unter **Sensoren → Sensoren zuordnen** für Radiator, Gehäuse, Pumpe und oberen Lüfter jeweils den passenden RPM-Messpunkt. Die Beschriftung auf dem LCD legst du im Editor fest.

[Editor](docs/EDITOR.md) · Elemente visuell auswählen und direkt in der Vorschau bearbeiten. Alle bisherigen Werkzeuge findest du unter **Experte**.

[Profile verwalten](docs/PROFILES.md) · Profile suchen, umbenennen und archivieren. Nach einer Sicherung entfernt Studio unveränderte, inaktive Classic-Standardprofile. Angepasste und aktive Altprofile bleiben als persönliche Profile erhalten.

[Installation und Updates](docs/INSTALL.md) · Windows-Setup und Linux-Installation mit optionalem Desktop-Symbol.

## Trofeo Studio 1.7.0 · Desktop Edition

- [Desktop-Modus](docs/DESKTOP.md) für Windows und Linux mit optionalem Browserstart, Fensterwiederherstellung und Tray-Menü.
- Windows prüft die Bereitschaft des Editors, bietet einen Edge-App-Modus und startet den Renderer bei gültigem aktivem Profil. Sieben Classic-Vorlagen stehen zur Wahl. Vorhandene Bibliotheken bleiben erhalten.
- Studio entfernt die gestrichelten Zierlinien aus unveränderten Atlas-Layouts. Es prüft Hoch- und Querformat einzeln, auch bei Kopien. Eigene Layoutänderungen bleiben erhalten. Vor der Umstellung sichert Studio die Bibliothek unter `StudioData/Backup/*-pre-1.7.json`. Mit **Auf LCD anwenden** aktualisierst du das aktive Display.

## Trofeo Studio 1.6.0 · Atlas Edition

- Atlas ergänzt 13 editierbare Vorlagen mit eigenen Hoch- und Querformaten. Das vollständige Grafikpaket lädt automatisch und wechselt das GIF mit der Ausrichtung.
- Vorlagenschema mit zweisprachigem Aurora-Beispiel. Vor der automatischen Erweiterung sichert Studio die bisherige Bibliothek.
- Spektrum-Ebenen lassen sich pro Profil einblenden. Beim Ausblenden bleiben beide Layouts erhalten.
- Die Kopfzeile passt sich schmalen Fenstern an. Der Tastaturfokus ist deutlicher erkennbar und Schalter verwenden die gewählte Sprache.

## Trofeo Studio 1.5.0

- [Einrichtung und System](docs/SYSTEM.md) führen zum ersten Profil und prüfen USB, Renderer, Medien, Sensoren und Autostart. Der LCD-Renderer lässt sich separat stoppen.
- Versionierte Sicherungen mit einstellbarem Limit und Rücksicherung. Medien separat sichern.
- Studio und Anleitungen auf Deutsch und Englisch. Erweiterte Intel- und Radeon-Messwerte je nach Quelle, automatische DIMM- und NVMe-Zuordnung und gerundetes GPU-Delta in der Vorschau.

## Trofeo Studio 1.3.0

- Windows x64 und Linux x86_64 erhalten gemeinsame Profile, Sensorverwaltung und automatisierte Release-Pakete.
- Linux unterstützt den nativen USB-Renderer, hwmon, NVIDIA über NVML, optionale CPU-Paketleistung über RAPL und Spiel-FPS über MangoHud.
- Ein globaler Standard aktiviert die Sensoren und übernimmt Zuordnungen sowie Lüfternamen für alle Profile derselben Quelle. Eigene Zuordnungen und lokale Ausnahmen bleiben möglich.
- Die Sensorauswahl zeigt aktuelle Werte und Mehrfachbelegungen. Die Übersicht rundet Messwerte und Maxima auf höchstens zwei Nachkommastellen.
- Beim Update den Datenordner sichern. Vorhandene Zuordnungen bleiben erhalten. Für die LCD-Ausgabe das gewünschte Profil erneut anwenden.

Bekannte Einschränkungen betreffen Hintergrundeffekte in der Live-Vorschau und die Kombination aus Hintergrundbild und Effekt. Je nach Sensorbezeichnung ist eine manuelle Zuordnung erforderlich.

## Trofeo Studio 1.3.0-beta.2

- Gemeinsame Sensorzuordnung mit Live-Werten, technischen Details, Mehrfachbelegung und JSON-Diagnose.
- Linux mit optionaler NVML-Abfrage für zwei Lüfterkanäle, CPU-Last und Package-Leistung. Der optionale Watt-Dienst ist in docs/Linux.md beschrieben.
- Neue CSV- und Layoutfelder VRAM_USED, VRAM_TOTAL, BOARD und CHIPSET. Manuelle Zuordnungen bleiben erhalten.

## Trofeo Studio 1.3.0-beta.1

- Linux x86_64 mit nativem Renderer, USB-Berechtigungen über udev und Autostart über XDG.
- Eigene Datenablage pro Benutzer und Linux-Sensorquellen über hwmon und optional nvidia-smi.
- Optionale FPS-Datei für Linux und Vorschautest für beide Ausrichtungen aller zehn Profile.
- Die Windows-Version 1.2.0 bleibt unverändert.

## Trofeo Studio 1.2.0

### Querformat für das Trofeo Vision 9.16

Alle zehn Profile enthalten eigene Layouts für 1920 × 462 und 462 × 1920 Pixel. Damit entfällt die bisherige Übernahme der Hochformatpositionen in die Querformatansicht ([Issue #1](https://github.com/aproof-git/TrofeoStudio/issues/1)).

- Im Querformat nutzt die Vorschau die Fläche über dem Editor.
- Ebenen, Kachelanordnung und Hintergrundposition lassen sich für jede Ausrichtung getrennt speichern. Medien, Sensorbindungen und Protokollierung bleiben gemeinsam konfiguriert.
- Thermal ordnet die 16 Kacheln in zwei Reihen an. Horizon Pro gruppiert Temperaturen, Maxima und Drehzahlen in vier Bereichen.
- Die Sammelprüfung berücksichtigt beide Ausrichtungen. Beim Rendern prüft Studio die PNG-Abmessungen für das 9.16.
- Anwendung, Profile und Dokumentation verwenden den einheitlichen Produktnamen **Trofeo Studio**. Profil 10 heißt **Neon**.

### Update

Beim ersten Start sichert Studio die Profilbibliothek aus Version 1.1.0 und ergänzt die zweite Ansicht. Eigene Layouts lassen sich anschließend für die neue Ausrichtung anpassen. Zur Aktivierung das gewünschte Profil erneut auf das LCD anwenden.

### Plattform und Tests

Windows x64 mit trofeo-lcd-rs 3.20.0. Die Studio-EXE ist nicht digital signiert. Die automatisierten Tests decken die Profilverwaltung, die Migration und die Browseransicht ab. Die Prüfung mit Windows-Renderer und physischem Display steht noch aus.

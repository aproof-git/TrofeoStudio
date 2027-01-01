**Deutsch** · [English](DISPLAY.en.md)

# Trofeo Display · Pulse

**Trofeo Display** übernimmt die USB-Ausgabe für ein Thermalright Trofeo Vision 9.16 unter Windows und Linux. Studio und Displaydienst laufen unabhängig.

Sichere vor dem Update den Datenordner. Beende die bisherige LCD-Ausgabe und deaktiviere alte Autostart-Aufgaben für das Display. Schließe TRCC.

## USB · 0416:5408

Öffne **Einrichtung**, wähle deine Sensorquelle und prüfe die Zuordnung. Öffne eine Vorlage, wähle Hoch- oder Querformat und klicke auf **Auf LCD anwenden**. Mit **LCD-Dienst stoppen** gibst du die USB-Verbindung frei.

Unter **System** startet die gewählte Standardvorlage mit der aktuellen Sensorzuordnung. Für eigene Ebenen verwende **Auf LCD anwenden**. Die Auswahl 24 oder 30 FPS ist ein Zielwert. Der angezeigte USB-Durchsatz misst die übertragenen Bilder pro Sekunde, nicht die Bildwiederholfrequenz des Panels.

Die LCD-Ausgabe unterstützt die mitgelieferten GIF-Paare und einfache Layouts mit Text, Rechtecken, Balken und Ringen. Eigene Mediendateien, das Audiospektrum, Spiele- und Musikbildschirme sowie ältere Kachel-Layouts lassen sich in dieser Version nicht an das LCD senden. Vorhandene Entwürfe bleiben erhalten.

Verwende 462 × 1920 oder 1920 × 462, Skalierung contain, keine Effekte, Versatz und Abdunklung null. **Profil → Um 180° drehen** dreht das gesamte Bild einschließlich GIF und Sensoren im Hoch- und Querformat. Mit **Auf LCD anwenden** übernehmen. Pulse PNG prüft das Layout ohne USB. Ein fehlender Messwert erscheint als Strich. Bei einem Konflikt prüfe andere LCD-Programme, Kabel und USB-Rechte. Eine zweite Ausgabe startet nicht automatisch.

Studio setzt beim nächsten Start die letzte Ausgabe fort. Ein manueller Stopp bleibt gespeichert. Bei portabler Nutzung kann Studio dafür im Hintergrund bleiben.

[Installation](INSTALL.md) · [Linux](Linux.md)

Die 180°-Drehung gilt für LCD und Pulse PNG im Hoch- und Querformat. Live-Vorschau und Editor bleiben aufrecht. Verschieben und Skalieren funktionieren wie gewohnt.

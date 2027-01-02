**Deutsch** · [English](DISPLAY.en.md)

# Trofeo Display · Pulse

**Trofeo Display** übernimmt die USB-Ausgabe für ein Thermalright Trofeo Vision 9.16 unter Windows und Linux. Studio und Displaydienst laufen unabhängig.

Sichere vor dem Update den Datenordner. Beende die bisherige LCD-Ausgabe und deaktiviere alte Autostart-Aufgaben für das Display. Schließe TRCC.

## USB · 0416:5408

Öffne **Einrichtung**, wähle deine Sensorquelle und prüfe die Zuordnung. Öffne eine Vorlage, wähle Hoch- oder Querformat und klicke auf **Auf LCD anwenden**. Mit **LCD-Dienst stoppen** gibst du die USB-Verbindung frei.

Unter **System** startet die gewählte Standardvorlage mit der aktuellen Sensorzuordnung. Für eigene Ebenen verwende **Auf LCD anwenden**. Die Auswahl 24 oder 30 FPS ist ein Zielwert. Der angezeigte USB-Durchsatz misst die übertragenen Bilder pro Sekunde, nicht die Bildwiederholfrequenz des Panels.

Die LCD-Ausgabe unterstützt die mitgelieferten GIF-Paare und einfache Layouts mit Text, Rechtecken, Balken und Ringen. Das Audiospektrum, Spiele- und Musikbildschirme sowie ältere Kachel-Layouts lassen sich in dieser Version nicht an das LCD senden. Vorhandene Entwürfe bleiben erhalten.

Verwende 462 × 1920 oder 1920 × 462, Skalierung contain, keine Effekte, Versatz und Abdunklung null.

Ist das Display kopfüber montiert? Aktiviere **Profil → Um 180° drehen** und klicke auf **Auf LCD anwenden**. Im Hoch- und Querformat drehen sich Hintergrund und Ebenen gemeinsam. **Pulse PNG** zeigt die gedrehte Ausgabe auch ohne USB. Live-Vorschau und Editor bleiben aufrecht. Verschieben und Skalieren funktionieren wie gewohnt.

Ein fehlender Messwert erscheint als Strich. Bei einem Konflikt prüfe andere LCD-Programme, Kabel und USB-Rechte. Eine zweite Ausgabe startet nicht automatisch.

Studio setzt beim nächsten Start die letzte Ausgabe fort. Ein manueller Stopp bleibt gespeichert. Bei portabler Nutzung kann Studio dafür im Hintergrund bleiben.

[Installation](INSTALL.md) · [Linux](Linux.md)

## Laufende Ausgabe aktualisieren

Unter **System → Native Displaysteuerung** ist bei laufender Ausgabe **Aktuelle Ausgabe** ausgewählt. **Ausgabe aktualisieren** übernimmt Bildrate und JPEG-Farbunterabtastung. Das LCD behält Layout, Hintergrund, Ausrichtung, Drehung und Sensorzuordnung auch dann, wenn im Editor ein anderes Profil geöffnet ist.

Wähle eine Vorlage ausdrücklich aus, um zur Standardansicht dieser Vorlage zu wechseln. Um ein bearbeitetes Profil oder eine andere Profilausrichtung zu übertragen, verwende **Auf LCD anwenden**.

## Hintergrund ohne Anzeigen

Wähle im Profil ein Bild oder GIF und aktiviere **Nur Hintergrund**.
Mit **Auf LCD anwenden** blendest du die Ebenen auf dem Display aus.
Im Editor kannst du sie weiter bearbeiten. Schalte die Option aus und wende
das Profil erneut an, um die Anzeigen zurückzuholen.

Die Abdunklung wirkt auf das GIF. Text und Messwerte behalten ihre Helligkeit.
Ohne GIF kannst du eine Hintergrundfarbe wählen. Bildrate und JPEG-Einstellungen
änderst du unter **System** für die laufende Ausgabe.

## Eigene Medien

Ziehe eine Datei unter **Medien** in das Ablagefeld oder wähle **Importieren**. Wähle Einpassen oder Ausfüllen und verschiebe das Bild in der Vorschau. Klicke auf **Auf LCD anwenden**. GIFs laufen in einer Schleife. Beim Import wandelt Studio statische WebP-Dateien in PNG um. Ältere WebP-Dateien bitte für die LCD-Ausgabe erneut importieren.

GIFs dürfen bis zu 4.194.304 Pixel enthalten, PNG und JPEG bis zu 16.777.216 Pixel. Die maximale Seitenlänge beträgt 8192 Pixel, die Dateigröße höchstens 64 MiB. Lass die importierte Kopie für Neustarts in der Bibliothek. Der Renderer erhält das Bild beim Start einmalig über die lokale Loopback-Verbindung. Der installierte Dienst kann nach dem Schließen von Studio weiterspielen.

**Parameter** zeigt native Display- und Sensoreinstellungen. Im Editor stehen Text, Rechteck, Balken und Ring zur Verfügung. Ältere Felder bleiben in gespeicherten Profilen erhalten. Animiertes WebP und Videos werden nicht unterstützt.

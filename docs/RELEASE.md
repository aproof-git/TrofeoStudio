# Releaseplanung für 1.3

Die Linux-Beta wird mit `bash linux/build.sh` gebaut. Vor der stabilen Freigabe steht der Hardwaretest aus dem [Prüfprotokoll](TESTING.md) an.

Für 1.3 ist eine Automatisierung über Versions-Tags geplant. Der Workflow soll Windows und Linux aus demselben Commit bauen, Tests ausführen, Pakete mit Quellcode, Lizenzhinweisen und SHA-256-Prüfsummen erzeugen und einen Release-Entwurf anlegen. Die Veröffentlichung erfolgt nach Prüfung der Pakete. Der aktuelle CI-Workflow hat nur Lesezugriff und veröffentlicht keine Releases.

# Trofeo Studio 1.2.0 für Windows

## System und Komponenten

Die x64-Ausgabe kombiniert den Dashboard-Editor mit dem USB-Treiber für das Thermalright Trofeo Vision 9.16. Der [Build von Trofeo Studio](../README.md#entwicklung) verwendet Go 1.25.4. Die Oberfläche und die Profilvorlagen sind in der Anwendung eingebettet.

| Bestandteil | Funktion |
|---|---|
| `TrofeoStudio.exe` | Profilverwaltung, Editor, Sensorabfrage und Protokollierung |
| `trofeo_lcd.exe` | Rendering und USB-Ausgabe mit trofeo-lcd-rs 3.20.0 |
| `SHA256SUMS.txt` | SHA-256-Prüfsummen beider Programme |
| `source/` | Quellarchive bzw. Quellverzeichnisse und Go-Lizenz |
| `LICENSE` und `THIRD_PARTY.md` | Lizenzbedingungen und Herkunft der Komponenten |

## Integritätsprüfung

Im entpackten Programmverzeichnis zeigt PowerShell die Prüfsummen beider Programme an.

```powershell
Get-FileHash -Algorithm SHA256 -Path .\TrofeoStudio.exe, .\trofeo_lcd.exe
Get-Content .\SHA256SUMS.txt
```

Die Werte müssen mit den Einträgen für die jeweiligen Dateinamen übereinstimmen. Die Studio-EXE ist nicht digital signiert. Eine Prüfsumme im selben Archiv ermöglicht die Erkennung von Übertragungs- oder Dateifehlern und ersetzt keine Signatur.

## Funktionsprüfung

**Prüfung → Alle prüfen** validiert die gespeicherten Varianten. **Alle rendern** benötigt den Windows-Renderer und funktioniert ohne USB-Verbindung. Für die visuelle Kontrolle eines einzelnen Profils steht **Trofeo-PNG** bereit.

[Änderungen in 1.2.0](../CHANGELOG.md) · [Prüfumfang](TESTING.md) · [Installation](../README.md#schnellstart)

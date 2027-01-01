#ifndef StudioVersion
  #error Missing StudioVersion
#endif

[Setup]
AppId=aproof-git.TrofeoStudio
AppName=Trofeo Studio
AppVersion={#StudioVersion}
AppPublisher=aproof-git
AppPublisherURL=https://github.com/aproof-git/TrofeoStudio
DefaultDirName={autopf}\Trofeo Studio
DisableDirPage=yes
DisableProgramGroupPage=yes
PrivilegesRequired=admin
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
WizardStyle=modern
SetupIconFile=..\web\studio.ico
UninstallDisplayIcon={app}\TrofeoStudio.exe
OutputDir=..\dist
OutputBaseFilename=TrofeoStudio-{#StudioVersion}-Windows-x64-Setup
Compression=zip
SolidCompression=no
CloseApplications=no
RestartApplications=no
AppMutex=Local\TrofeoStudioX3D
ChangesAssociations=no

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"
Name: "german"; MessagesFile: "compiler:Languages\German.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"

[Files]
Source: "..\dist\TrofeoStudio\TrofeoStudio.exe"; DestName: "LegacyProbe.exe"; Flags: dontcopy
Source: "..\dist\TrofeoStudio\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs
Source: "studio-installed.flag"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{commonprograms}\Trofeo Studio"; Filename: "{app}\TrofeoStudio.exe"; WorkingDir: "{app}"
Name: "{commondesktop}\Trofeo Studio"; Filename: "{app}\TrofeoStudio.exe"; WorkingDir: "{app}"; Tasks: desktopicon

[CustomMessages]
german.LegacyRunning=trofeo_lcd.exe ist aktiv. Bitte zuerst beenden und die Installation erneut versuchen.
english.LegacyRunning=trofeo_lcd.exe is running. Close it before retrying setup.
german.LegacyTask=Aktive Aufgabe für trofeo_lcd.exe gefunden. Bitte in der Aufgabenplanung deaktivieren.
english.LegacyTask=Enabled trofeo_lcd.exe task found. Disable it in Task Scheduler.
german.LegacyFile=Alte trofeo_lcd.exe gefunden. Die Datei bleibt erhalten.
english.LegacyFile=Old trofeo_lcd.exe found. The file will be kept.
german.LegacyUnknown=Prüfung auf trofeo_lcd.exe unvollständig. Task-Manager und Aufgabenplanung prüfen.
english.LegacyUnknown=Incomplete check for trofeo_lcd.exe. Check Task Manager and Task Scheduler.
german.KeepOld=Vorhandene Version bleibt installiert. Setup abbrechen.
english.KeepOld=Existing version retained. Cancel Setup.
german.ReplaceOld=Trofeo Studio %1 ist installiert. Alte Programmversion zuerst entfernen und {#StudioVersion} installieren? Profile und Medien im Benutzerdatenordner bleiben erhalten. Bei Nein wird die Installation abgebrochen.
english.ReplaceOld=Trofeo Studio %1 is installed. Remove the old application first and install {#StudioVersion}? Profiles and media in your user data folder will be kept. No cancels setup.
german.RemoveFailed=Alte Installation konnte nicht sicher entfernt werden. Studio und LCD-Ausgabe schließen und die alte Version über Windows deinstallieren.
english.RemoveFailed=Could not safely remove the previous version. Close Studio and LCD output and uninstall the previous version in Windows.
german.ServiceFailed=Displaydienst konnte nicht registriert werden. Installation prüfen.
english.ServiceFailed=Display service registration failed. Check the installation.

[Code]
const
  OldKey = 'Software\Microsoft\Windows\CurrentVersion\Uninstall\aproof-git.TrofeoStudio_is1';

function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  Version, Command, Root, Notice: String;
  Code, I: Integer;
begin
  Result := CustomMessage('RemoveFailed');
  Root := ExpandConstant('{autopf64}\Trofeo Studio');
  if CompareText(ExpandConstant('{app}'), Root) <> 0 then Exit;
  ExtractTemporaryFile('LegacyProbe.exe');
  if not Exec(ExpandConstant('{tmp}\LegacyProbe.exe'), '--probe-legacy', ExpandConstant('{tmp}'),
      SW_HIDE, ewWaitUntilTerminated, Code) then Code := 40;
  if (Code < 32) or (Code > 47) then Code := 40;
  if (Code and 1) <> 0 then begin
    Result := CustomMessage('LegacyRunning');
    Exit;
  end;
  Notice := '';
  if (Code and 2) <> 0 then Notice := Notice + CustomMessage('LegacyTask') + #13#10;
  if (Code and 4) <> 0 then Notice := Notice + CustomMessage('LegacyFile') + #13#10;
  if (Code and 8) <> 0 then Notice := Notice + CustomMessage('LegacyUnknown');
  if Notice <> '' then begin
    Log(Notice);
    if not WizardSilent then MsgBox(Notice, mbInformation, MB_OK);
  end;
  if not RegKeyExists(HKLM64, OldKey) then begin
    if not FileExists(Root + '\TrofeoStudio.exe') then Result := '';
    Exit;
  end;
  if not RegQueryStringValue(HKLM64, OldKey, 'DisplayVersion', Version) then Exit;
  if not RegQueryStringValue(HKLM64, OldKey, 'UninstallString', Command) then Exit;
  Command := RemoveQuotes(Command);
  if CompareText(Command, Root + '\unins000.exe') <> 0 then Exit;
  if not FileExists(Root + '\studio-installed.flag') then Exit;
  if WizardSilent then begin
    if ExpandConstant('{param:REPLACEOLD|0}') <> '1' then Exit;
  end else if MsgBox(FmtMessage(CustomMessage('ReplaceOld'), [Version]),
      mbConfirmation, MB_YESNO or MB_DEFBUTTON2) <> IDYES then begin
    Result := CustomMessage('KeepOld');
    Exit;
  end;
  if not Exec(Command, '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART', ExpandConstant('{tmp}'),
      SW_HIDE, ewWaitUntilTerminated, Code) then Exit;
  if Code <> 0 then Exit;
  for I := 1 to 100 do begin
    if not RegKeyExists(HKLM64, OldKey) and not FileExists(Command)
        and not FileExists(Root + '\TrofeoStudio.exe') then begin
      Result := '';
      Exit;
    end;
    Sleep(100);
  end;
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  Code: Integer;
begin
  if CurStep = ssPostInstall then begin
    if not Exec(ExpandConstant('{app}\TrofeoStudio.exe'), '--install-display-service',
        ExpandConstant('{app}'), SW_HIDE, ewWaitUntilTerminated, Code) then
      RaiseException(CustomMessage('ServiceFailed'));
    if Code <> 0 then RaiseException(CustomMessage('ServiceFailed'));
  end;
end;


procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  Code: Integer;
  ProgramFile: String;
begin
  if CurUninstallStep = usUninstall then begin
    ProgramFile := ExpandConstant('{app}\TrofeoStudio.exe');
    if FileExists(ProgramFile) then begin
      if not Exec(ProgramFile, '--remove-display-service', ExpandConstant('{app}'),
          SW_HIDE, ewWaitUntilTerminated, Code) then
        RaiseException(CustomMessage('RemoveFailed'));
      if Code <> 0 then RaiseException(CustomMessage('RemoveFailed'));
    end;
  end;
end;

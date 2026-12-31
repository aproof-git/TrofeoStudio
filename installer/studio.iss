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
Source: "..\dist\TrofeoStudio\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs
Source: "studio-installed.flag"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{commonprograms}\Trofeo Studio"; Filename: "{app}\TrofeoStudio.exe"; WorkingDir: "{app}"
Name: "{commondesktop}\Trofeo Studio"; Filename: "{app}\TrofeoStudio.exe"; WorkingDir: "{app}"; Tasks: desktopicon

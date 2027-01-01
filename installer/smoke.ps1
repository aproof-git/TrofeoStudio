# Only for disposable CI machines. Never replace an existing installation.
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true') { throw 'CI only' }
$root = Join-Path $env:ProgramFiles 'Trofeo Studio'
$menu = Join-Path ([Environment]::GetFolderPath('CommonPrograms')) 'Trofeo Studio.lnk'
$icon = Join-Path ([Environment]::GetFolderPath('CommonDesktopDirectory')) 'Trofeo Studio.lnk'
foreach ($file in @($root,$menu,$icon)) {
    if (Test-Path -LiteralPath $file) { throw "Already exists: $file" }
}
$setup = (Get-Item 'dist\*-Windows-x64-Setup.exe').FullName
function Invoke-SetupCheck([string]$File, [string]$Arguments) {
    $process = Start-Process -FilePath $File -ArgumentList $Arguments -Wait -PassThru
    if ($process.ExitCode -ne 0) { throw "Failed: $File ($($process.ExitCode))" }
}
$opts = '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP- /TASKS=desktopicon'
foreach ($pass in 1,2) {
    if ($pass -eq 2) {
        $refused = Start-Process -FilePath $setup -ArgumentList $opts -Wait -PassThru
        if ($refused.ExitCode -eq 0 -or !(Test-Path "$root\TrofeoStudio.exe")) { throw 'Replacement without consent' }
        $opts += ' /REPLACEOLD=1'
    }
    Invoke-SetupCheck $setup $opts
    $svc = Get-CimInstance Win32_Service -Filter "Name='TrofeoStudioDisplay'"
    if (!$svc -or $svc.StartMode -ne 'Manual' -or $svc.StartName -ne 'NT AUTHORITY\LocalService' -or $svc.State -ne 'Stopped') { throw 'Incorrect display service' }
    foreach ($path in @($menu,$icon,"$root\studio-installed.flag","$root\trofeo-display.exe","$root\TrofeoStudio.exe")) {
        if (!(Test-Path -LiteralPath $path)) { throw "Missing $path" }
    }
    Invoke-SetupCheck "$root\TrofeoStudio.exe" '--startup-check'
}
Invoke-SetupCheck "$root\unins000.exe" '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART'
if (Get-Service TrofeoStudioDisplay -ErrorAction SilentlyContinue) { throw 'Display service still present' }
foreach ($path in @($menu,$icon,"$root\TrofeoStudio.exe" ,"$root\trofeo-display.exe")) {
    if (Test-Path -LiteralPath $path) { throw "Not removed: $path" }
}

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
    Invoke-SetupCheck $setup $opts
    foreach ($path in @($menu,$icon,"$root\studio-installed.flag","$root\trofeo_lcd.exe","$root\TrofeoStudio.exe")) {
        if (!(Test-Path -LiteralPath $path)) { throw "Missing $path" }
    }
    Invoke-SetupCheck "$root\TrofeoStudio.exe" '--startup-check'
}
Invoke-SetupCheck "$root\unins000.exe" '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART'
foreach ($path in @($menu,$icon,"$root\TrofeoStudio.exe","$root\trofeo_lcd.exe")) {
    if (Test-Path -LiteralPath $path) { throw "Not removed: $path" }
}

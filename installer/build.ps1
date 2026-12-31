$ErrorActionPreference = 'Stop'
Set-Location (Split-Path -Parent $PSScriptRoot)
$compiler = Join-Path ${env:ProgramFiles(x86)} 'Inno Setup 6\ISCC.exe'
if (!(Test-Path -LiteralPath $compiler)) {
    choco install innosetup --yes --no-progress --version=6.4.0
    if ($LASTEXITCODE -ne 0) { throw 'Inno Setup installation failed' }
}
$line = Get-Content -LiteralPath 'dist\TrofeoStudio\BUILD.txt' -TotalCount 1
if ($line -notmatch '^Trofeo Studio ([a-z0-9.-]+)$') { throw 'Unexpected build version' }
$version = $Matches[1]
& $compiler "/DStudioVersion=$version" 'installer\studio.iss'
if ($LASTEXITCODE -ne 0) { throw 'Setup build failed' }

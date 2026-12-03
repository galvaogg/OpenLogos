#requires -Version 5.1
[CmdletBinding()]
param(
    [ValidatePattern('^\d+\.\d+\.\d+(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$')]
    [string] $Version,
    [switch] $Install
)

$ErrorActionPreference = 'Stop'
$repo = Split-Path -Parent $PSScriptRoot
if (-not $Version) {
    $Version = (Get-Content -LiteralPath (Join-Path $repo 'VERSION') -Raw).Trim()
    if ($Version -notmatch '^\d+\.\d+\.\d+(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$') {
        throw 'Use uma versao como 0.3.0 no arquivo VERSION.'
    }
}

$packageDir = Join-Path $repo "dist/windows-x64/$Version"
$package = Join-Path $packageDir 'OpenLogos.exe'
[void] [IO.Directory]::CreateDirectory($packageDir)
$stagedBuild = Join-Path $packageDir ([guid]::NewGuid().ToString('N') + '.tmp')

Push-Location -LiteralPath $repo
try {
    $target = go env GOOS GOARCH
    if ($LASTEXITCODE -ne 0 -or ($target -join '/') -ne 'windows/amd64') {
        throw 'Configure o Go para windows/amd64 antes de compilar.'
    }
    go build -trimpath -ldflags "-H=windowsgui -s -w -X main.appVersion=$Version" -o $stagedBuild ./cmd/openlogos
    if ($LASTEXITCODE -ne 0) { throw 'Falha ao compilar o OpenLogos.' }
    if (Test-Path -LiteralPath $package) {
        if ((Get-FileHash -LiteralPath $stagedBuild).Hash -ne (Get-FileHash -LiteralPath $package).Hash) {
            throw "A versao $Version ja tem outro build. Incremente VERSION ou informe -Version."
        }
    } else {
        [IO.File]::Move($stagedBuild, $package)
    }
    $pdfModule = go list -m -f '{{.Dir}}' codeberg.org/go-pdf/fpdf
    if ($LASTEXITCODE -ne 0 -or -not $pdfModule) { throw 'Nao foi possivel localizar a licenca do gerador PDF.' }
    Copy-Item -LiteralPath (Join-Path $pdfModule 'LICENSE') -Destination (Join-Path $packageDir 'LICENSE-fpdf.txt') -Force
    Copy-Item -LiteralPath (Join-Path $repo 'internal/study/fonts/LICENSE-DejaVu.txt') -Destination $packageDir -Force
} finally {
    if ([IO.File]::Exists($stagedBuild)) { [IO.File]::Delete($stagedBuild) }
    Pop-Location
}

Write-Output "Pacote: $package"
if (-not $Install) { return }

if (Get-Process | Where-Object ProcessName -Match '^OpenLogos(?:-.*)?$') {
    throw 'Saia do OpenLogos pelo menu do icone na bandeja antes de instalar.'
}

$installDir = Join-Path $env:LOCALAPPDATA 'Programs/OpenLogos'
$installed = Join-Path $installDir 'OpenLogos.exe'
[void] [IO.Directory]::CreateDirectory($installDir)
foreach ($notice in @('LICENSE-fpdf.txt', 'LICENSE-DejaVu.txt')) {
    Copy-Item -LiteralPath (Join-Path $packageDir $notice) -Destination $installDir -Force
}
$stagedInstall = Join-Path $installDir ([guid]::NewGuid().ToString('N') + '.tmp')
try {
    [IO.File]::Copy($package, $stagedInstall)
    if ([IO.File]::Exists($installed)) {
        [IO.File]::Replace($stagedInstall, $installed, [NullString]::Value)
    } else {
        [IO.File]::Move($stagedInstall, $installed)
    }
} finally {
    if ([IO.File]::Exists($stagedInstall)) { [IO.File]::Delete($stagedInstall) }
}

$programs = [Environment]::GetFolderPath('Programs')
$shell = New-Object -ComObject WScript.Shell
$shortcut = $shell.CreateShortcut((Join-Path $programs 'OpenLogos.lnk'))
$shortcut.TargetPath = $installed
$shortcut.WorkingDirectory = $installDir
$shortcut.IconLocation = "$installed,0"
$shortcut.Description = "OpenLogos $Version"
$shortcut.Save()
Write-Output "Instalado: $installed"

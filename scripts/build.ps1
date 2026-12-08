$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
New-Item -ItemType Directory -Force dist | Out-Null
if (Test-Path 'cmd/layar/resource_windows_amd64.syso') {
    Write-Host 'Using embedded Windows icon and DPI manifest.'
}
go build -trimpath -ldflags '-s -w -H=windowsgui' -o dist/scrcpy-gui.exe ./cmd/layar
if ($LASTEXITCODE -ne 0) { throw 'Build failed.' }
Write-Host 'Built dist/scrcpy-gui.exe'

$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)
$env:GOTOOLCHAIN='local'; $env:GOPROXY='off'; $env:GOSUMDB='off'; $env:CGO_ENABLED='0'
if ((go env GOVERSION) -ne 'go1.26.11') { throw 'Evidence build requires exactly Go 1.26.11 (experimental only)' }
$env:GOOS='windows'; $env:GOARCH='amd64'
New-Item -ItemType Directory -Force bin/windows-amd64 | Out-Null
go build -trimpath -buildvcs=false -o bin/windows-amd64/keyforge.exe ./cmd/keyforge
if ($LASTEXITCODE -ne 0) { throw 'Go build failed' }

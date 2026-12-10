#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0
[[ $(go env GOVERSION) == go1.26.11 ]] || { echo 'Evidence build requires exactly Go 1.26.11; experimental only.' >&2; exit 1; }
mkdir -p bin/{linux-amd64,windows-amd64}
GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false -o bin/linux-amd64/keyforge ./cmd/keyforge
GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -o bin/windows-amd64/keyforge.exe ./cmd/keyforge

#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0
D=$(mktemp -d); trap 'rm -rf "$D"' EXIT
for os in linux windows; do
  name=keyforge; [[ $os == windows ]] && name=keyforge.exe
  GOOS=$os GOARCH=amd64 go build -trimpath -buildvcs=false -o "$D/$name" ./cmd/keyforge
  cmp "bin/$os-amd64/$name" "$D/$name"
  echo "$os amd64 identical on repeat build"
done

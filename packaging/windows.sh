#!/bin/sh
set -e
cd "$(dirname "$0")/.."
mkdir -p dist
export GOMAXPROCS=${GOMAXPROCS:-2} GOOS=windows CGO_ENABLED=0
for GOARCH in amd64 arm64 386;do
export GOARCH
go vet -p 2 ./...
go build -p 2 -trimpath -buildvcs=false -ldflags="-H windowsgui -s -w" -o dist/MiuStep-$GOARCH.exe ./cmd/miustep
makensis -WX -V2 -DARCH="$GOARCH" packaging/windows.nsi
done

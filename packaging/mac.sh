#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
image="dist/MiuStep-mac-${MIUSTEP_ARCH:-universal}.dmg"
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
./build-mac.sh
ditto --norsrc --noextattr dist/MiuStep.app "$stage/MiuStep.app"
ln -s /Applications "$stage/Applications"
cp LICENSE NOTICE "$stage/"
codesign --verify --strict "$stage/MiuStep.app"
hdiutil create -ov -volname MiuStep -srcfolder "$stage" -format UDZO "$image"
hdiutil verify "$image"

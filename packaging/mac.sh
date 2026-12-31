#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
image="dist/MiuStep-mac-${MIUSTEP_ARCH:-universal}.dmg"
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
if [ -n "${MIUSTEP_DEVELOPER_ID:-}${MIUSTEP_NOTARY_PROFILE:-}" ]; then
 : "${MIUSTEP_DEVELOPER_ID:?Set the Developer ID Application identity}"
 : "${MIUSTEP_NOTARY_PROFILE:?Set the notarytool keychain profile}"
fi
./build-mac.sh
ditto --norsrc --noextattr dist/MiuStep.app "$stage/MiuStep.app"
ln -s /Applications "$stage/Applications"
cp LICENSE NOTICE "$stage/"
codesign --verify --strict "$stage/MiuStep.app"
hdiutil create -ov -volname MiuStep -srcfolder "$stage" -format UDZO "$image"
if [ -n "${MIUSTEP_NOTARY_PROFILE:-}" ]; then
 codesign --force --timestamp --sign "$MIUSTEP_DEVELOPER_ID" "$image"
 xcrun notarytool submit "$image" --keychain-profile "$MIUSTEP_NOTARY_PROFILE" --wait
 xcrun stapler staple "$image"
 xcrun stapler validate "$image"
 spctl -a -t open --context context:primary-signature "$image"
fi
hdiutil verify "$image"

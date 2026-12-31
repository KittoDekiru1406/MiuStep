#!/bin/sh
set -eu
cd "$(dirname "$0")"
export GOMAXPROCS=${GOMAXPROCS:-2}
# cgo otherwise inherits the build host SDK as the deployment target.
# Go 1.27 supports Ventura and later. Keep both slices and Launch Services in sync.
export MACOSX_DEPLOYMENT_TARGET=13.0
# Make the target part of Go's cgo cache key, including runtime/cgo.
minflag="-mmacosx-version-min=$MACOSX_DEPLOYMENT_TARGET"
export CGO_CFLAGS="${CGO_CFLAGS:--O2 -g} $minflag"
export CGO_LDFLAGS="${CGO_LDFLAGS:--O2 -g} $minflag"
output=dist
target=${MIUSTEP_ARCH:-universal}
case "$target" in
  universal) set -- arm64 amd64 ;;
  arm64|amd64) set -- "$target" ;;
  *) echo "Choose universal, arm64 or amd64" >&2; exit 2 ;;
esac
mkdir -p "$output" dist
work=$(mktemp -d "$output/.build.XXXXXX")
trap 'rm -rf "$work"' EXIT
APP="$work/MiuStep.app/Contents"
mkdir -p "$APP/MacOS" "$APP/Resources" "$work/MiuStep.iconset"
MIU_ICON=1 go test -p 2 -count=1 -run '^TestIcon$' ./internal/animation
for i in 16 32 128 256 512; do
 sips -z "$i" "$i" dist/icon.png --out "$work/MiuStep.iconset/icon_${i}x${i}.png" >/dev/null
 sips -z "$((i*2))" "$((i*2))" dist/icon.png --out "$work/MiuStep.iconset/icon_${i}x${i}@2x.png" >/dev/null
done
iconutil -c icns "$work/MiuStep.iconset" -o "$APP/Resources/MiuStep.icns"
for arch do
 CGO_ENABLED=1 GOARCH="$arch" go build -p 2 -buildvcs=false -trimpath -ldflags="-s -w" -o "$work/miustep-mac-$arch" ./cmd/miustep
done
if [ "$target" = universal ]; then
 lipo -create "$work/miustep-mac-arm64" "$work/miustep-mac-amd64" -output "$APP/MacOS/MiuStep"
 lipo "$APP/MacOS/MiuStep" -verify_arch arm64 x86_64
else
 install -m 755 "$work/miustep-mac-$target" "$APP/MacOS/MiuStep"
fi
for arch do
 slice="$arch"
 if [ "$arch" = amd64 ]; then slice=x86_64; fi
 minimum=$(otool -arch "$slice" -l "$APP/MacOS/MiuStep" | awk '$1=="minos"{print $2}')
 case "$minimum" in
   "$MACOSX_DEPLOYMENT_TARGET"|"$MACOSX_DEPLOYMENT_TARGET.0") ;;
   *) echo "Unexpected minimum macOS version for $arch ($minimum)" >&2; exit 1 ;;
 esac
done
cat > "$APP/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>MiuStep</string>
<key>CFBundleIdentifier</key><string>local.miustep.desktop</string>
<key>CFBundleExecutable</key><string>MiuStep</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleIconFile</key><string>MiuStep</string>
<key>CFBundleShortVersionString</key><string>0.13.0</string>
<key>CFBundleVersion</key><string>16</string>
<key>LSMinimumSystemVersion</key><string>${MACOSX_DEPLOYMENT_TARGET}</string>
<key>LSUIElement</key><true/>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
PLIST
plutil -lint "$APP/Info.plist"
cp LICENSE NOTICE "$APP/Resources/"
if [ -n "${MIUSTEP_DEVELOPER_ID:-}" ]; then
 case "$MIUSTEP_DEVELOPER_ID" in
   "Developer ID Application: "*) ;;
   *) echo "Choose a Developer ID Application identity" >&2; exit 2 ;;
 esac
 codesign --force --options runtime --timestamp --sign "$MIUSTEP_DEVELOPER_ID" "$work/MiuStep.app"
else
 codesign --force --sign - "$work/MiuStep.app"
fi
codesign --verify --strict "$work/MiuStep.app"
# Keep the previous build intact until the fresh bundle passes verification.
dest="$output/MiuStep.app"
if [ -e "$dest" ] || [ -L "$dest" ]; then
  if [ -L "$dest" ] || [ ! -f "$dest/Contents/MacOS/MiuStep" ]; then
    echo "Unexpected output at $dest" >&2
    exit 1
  fi
  mv "$dest" "$work/previous.app"
fi
if ! mv "$work/MiuStep.app" "$dest"; then
  if [ -d "$work/previous.app" ]; then
    mv "$work/previous.app" "$dest" || { trap - EXIT; echo "Previous build in $work" >&2; }
  fi
  exit 1
fi

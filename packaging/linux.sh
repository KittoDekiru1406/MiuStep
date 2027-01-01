#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export GOMAXPROCS=${GOMAXPROCS:-2}
arch=${1:-$(dpkg --print-architecture)}
case "$arch" in amd64|arm64) ;; *) exit 2 ;; esac
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
mkdir -p dist "$stage/DEBIAN" "$stage/usr/bin" "$stage/usr/share/applications" "$stage/usr/share/doc/miustep" "$stage/usr/share/icons/hicolor/1024x1024/apps"
MIU_ICON=1 go test -p 2 -count=1 -run '^TestIcon$' ./internal/animation
if [ "$arch" != "$(dpkg --print-architecture)" ]; then
 export CC="${CROSS_CC:?set CROSS_CC for target}"
fi
CGO_ENABLED=1 GOARCH="$arch" go build -p 2 -trimpath -buildvcs=false -ldflags="-s -w" -o "$stage/usr/bin/miustep" ./cmd/miustep
install -m644 dist/icon.png "$stage/usr/share/icons/hicolor/1024x1024/apps/miustep.png"
cp LICENSE "$stage/usr/share/doc/miustep/copyright"
cp NOTICE "$stage/usr/share/doc/miustep/"
cat > "$stage/DEBIAN/control" <<META
Package: miustep
Version: 0.14.0
Architecture: $arch
Maintainer: MiuStep contributors <contributors@miustep.invalid>
Depends: libc6 (>= 2.34), libx11-6, libxext6, libxrender1, libxfixes3, libxi6, xdg-utils, alsa-utils
Recommends: libnotify-bin
Section: utils
Priority: optional
Description: Animated pointer companions for composited X11 desktops
META
cat > "$stage/usr/share/applications/miustep.desktop" <<'DESKTOP'
[Desktop Entry]
Type=Application
Name=MiuStep
Comment=Show Miu or reopen settings
Exec=/usr/bin/miustep
Icon=miustep
Terminal=false
Categories=Utility;
DESKTOP
chmod 755 "$stage" "$stage/DEBIAN"
DPKG_DEB_THREADS_MAX=2 dpkg-deb --root-owner-group --build "$stage" "dist/MiuStep-linux-$arch.deb"

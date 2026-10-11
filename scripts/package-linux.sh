#!/bin/bash
set -e

VERSION="${1:-1.0.0}"
VERSION="${VERSION#v}"
APP_NAME="synchronizer"
FRIENDLY_NAME="File Synchronizer"
BIN_DIR="build/bin"
DIST_DIR="build/dist"
ARCH="amd64"

mkdir -p "$DIST_DIR"

# Ensure binary exists
if [ ! -f "$BIN_DIR/$APP_NAME" ]; then
    echo "Binary not found. Run 'task build' first."
    exit 1
fi

echo "==> Downloading nFPM for packaging..."
if [ ! -f "scripts/nfpm" ]; then
    curl -sL https://github.com/goreleaser/nfpm/releases/download/v2.35.3/nfpm_2.35.3_Linux_x86_64.tar.gz | tar -xz -C scripts nfpm
fi

echo "==> Creating nfpm.yaml..."
cat <<EOF > build/nfpm.yaml
name: "$APP_NAME"
arch: "$ARCH"
platform: "linux"
version: "$VERSION"
section: "default"
priority: "extra"
maintainer: "File Synchronizer Team <team@example.com>"
description: "A cross-platform file synchronization tool."
vendor: "File Synchronizer"
license: "MIT"
contents:
  - src: "../$BIN_DIR/$APP_NAME"
    dst: "/usr/bin/$APP_NAME"
  - src: "../build/appicon.png"
    dst: "/usr/share/icons/hicolor/512x512/apps/$APP_NAME.png"
  - src: "./$APP_NAME.desktop"
    dst: "/usr/share/applications/$APP_NAME.desktop"
depends:
  - libwebkit2gtk-4.1-0 | libwebkit2gtk-4.0-37
  - libgtk-3-0
overrides:
  rpm:
    depends:
      - webkit2gtk3
      - gtk3
EOF

cat <<EOF > build/$APP_NAME.desktop
[Desktop Entry]
Name=$FRIENDLY_NAME
Exec=$APP_NAME
Icon=$APP_NAME
Type=Application
Categories=Utility;System;
EOF

echo "==> Building .deb and .rpm packages..."
cd build
../scripts/nfpm package --packager deb --target dist/
../scripts/nfpm package --packager rpm --target dist/
cd ..
echo "✅ .deb and .rpm packages created in $DIST_DIR"

echo "==> Building .AppImage..."
APPDIR="build/AppDir"
mkdir -p "$APPDIR/usr/bin"
mkdir -p "$APPDIR/usr/share/applications"
mkdir -p "$APPDIR/usr/share/icons/hicolor/512x512/apps"

cp "$BIN_DIR/$APP_NAME" "$APPDIR/usr/bin/$APP_NAME"
cp "build/appicon.png" "$APPDIR/usr/share/icons/hicolor/512x512/apps/$APP_NAME.png"
cp "build/appicon.png" "$APPDIR/$APP_NAME.png"

# Create .desktop file
cat <<EOF > "$APPDIR/$APP_NAME.desktop"
[Desktop Entry]
Name=$FRIENDLY_NAME
Exec=$APP_NAME
Icon=$APP_NAME
Type=Application
Categories=Utility;System;
EOF

# Create AppRun
cat <<EOF > "$APPDIR/AppRun"
#!/bin/sh
HERE="\$(dirname "\$(readlink -f "\${0}")")"
export PATH="\${HERE}/usr/bin:\${PATH}"
export WEBKIT_DISABLE_DMABUF_RENDERER="\${WEBKIT_DISABLE_DMABUF_RENDERER:-1}"
exec "\${HERE}/usr/bin/$APP_NAME" "\$@"
EOF
chmod +x "$APPDIR/AppRun"

# Download appimagetool if not exists
if [ ! -f "scripts/appimagetool-x86_64.AppImage" ]; then
    echo "Downloading appimagetool..."
    curl -L -o scripts/appimagetool-x86_64.AppImage https://github.com/AppImage/AppImageKit/releases/download/continuous/appimagetool-x86_64.AppImage
    chmod +x scripts/appimagetool-x86_64.AppImage
fi

# Run appimagetool. AppImage requires FUSE or --appimage-extract-and-run
ARCH=x86_64 ./scripts/appimagetool-x86_64.AppImage --appimage-extract-and-run "$APPDIR" "$DIST_DIR/${APP_NAME}-${VERSION}-x86_64.AppImage"
rm -rf "$APPDIR"
echo "✅ .AppImage created at $DIST_DIR/${APP_NAME}-${VERSION}-x86_64.AppImage"

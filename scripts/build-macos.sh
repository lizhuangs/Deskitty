#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

version="${1:?Usage: build-macos.sh MAJOR.MINOR.PATCH}"
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "Invalid application version: $version" >&2
  exit 1
fi

arch="$(go env GOARCH)"
if [[ "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" != "darwin/$arch" ]]; then
  echo "Build this package on a native macOS runner for $arch." >&2
  exit 1
fi

stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
image_dir="$stage/image"
bundle="$image_dir/Deskitty.app"
mkdir -p "$bundle/Contents/MacOS" dist
CGO_ENABLED=1 go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$bundle/Contents/MacOS/Deskitty" .
cat > "$bundle/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "https://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleExecutable</key><string>Deskitty</string>
  <key>CFBundleIdentifier</key><string>com.github.lizhuangs.deskitty</string>
  <key>CFBundleName</key><string>Deskitty</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>$version</string>
  <key>CFBundleVersion</key><string>$version</string>
  <key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
EOF
plutil -lint "$bundle/Contents/Info.plist"
codesign --force --sign - "$bundle"
codesign --verify --strict "$bundle"
[[ "$("$bundle/Contents/MacOS/Deskitty" -version)" == "Deskitty $version" ]]
ln -s /Applications "$image_dir/Applications"
dmg="dist/Deskitty-macos-$arch.dmg"
hdiutil create -ov -format UDZO -fs HFS+ -volname Deskitty -srcfolder "$image_dir" "$dmg"
hdiutil verify "$dmg"

mountpoint="$stage/mounted"
mkdir "$mountpoint"
(
  hdiutil attach -readonly -nobrowse -mountpoint "$mountpoint" "$dmg"
  trap 'hdiutil detach "$mountpoint"' EXIT
  [[ "$(readlink "$mountpoint/Applications")" == /Applications ]]
  codesign --verify --strict "$mountpoint/Deskitty.app"
  [[ "$("$mountpoint/Deskitty.app/Contents/MacOS/Deskitty" -version)" == "Deskitty $version" ]]
)

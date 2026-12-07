#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

version="$(bash scripts/release-version.sh "${1:-}")"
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
resources="$bundle/Contents/Resources"
iconset="$stage/Deskitty.iconset"
mkdir -p "$bundle/Contents/MacOS" "$resources" "$iconset" dist
for size in 16 32 128 256 512; do
  for scale in 1 2; do
    pixels=$((size * scale))
    suffix=""
    if [[ "$scale" == 2 ]]; then suffix="@2x"; fi
    sips -z "$pixels" "$pixels" assets/brand/02.png \
      --out "$iconset/icon_${size}x${size}${suffix}.png" >/dev/null
  done
done
iconutil -c icns "$iconset" -o "$resources/Deskitty.icns"
CGO_ENABLED=1 go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$bundle/Contents/MacOS/Deskitty" .
cat > "$bundle/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "https://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleExecutable</key><string>Deskitty</string>
  <key>CFBundleIdentifier</key><string>com.github.lizhuangs.deskitty</string>
  <key>CFBundleIconFile</key><string>Deskitty.icns</string>
  <key>CFBundleName</key><string>Deskitty</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>$version</string>
  <key>CFBundleVersion</key><string>$version</string>
  <key>NSDesktopFolderUsageDescription</key><string>Deskitty updates the icons of its existing Desktop aliases to match your selected logo.</string>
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
  installed="$mountpoint/Deskitty.app/Contents"
  icon="$(plutil -extract CFBundleIconFile raw "$installed/Info.plist")"
  iconutil -c iconset "$installed/Resources/$icon" -o "$stage/verified.iconset"
  test -s "$stage/verified.iconset/icon_512x512@2x.png"
  codesign --verify --strict "$mountpoint/Deskitty.app"
  [[ "$("$mountpoint/Deskitty.app/Contents/MacOS/Deskitty" -version)" == "Deskitty $version" ]]
)

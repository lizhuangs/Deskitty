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
bundle="$stage/Deskitty.app"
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
ditto -c -k --keepParent "$bundle" "dist/Deskitty-macos-$arch.zip"

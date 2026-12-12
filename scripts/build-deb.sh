#!/usr/bin/env bash
set -euo pipefail
umask 022
cd "$(dirname "$0")/.."
version="$(bash scripts/release-version.sh "${1:-}")"
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+([+~.-][a-zA-Z0-9.+~-]+)?$ ]]; then
  echo "Invalid Debian version: $version" >&2
  exit 1
fi
go_bin="${GO_BIN:-go}"
if ! command -v "$go_bin" >/dev/null && [[ -x /soft/dev/go/bin/go ]]; then
  go_bin=/soft/dev/go/bin/go
fi
if [[ "$("$go_bin" env GOHOSTOS)/$("$go_bin" env GOHOSTARCH)" != linux/amd64 ]]; then
  echo "Build this package on Linux amd64." >&2
  exit 1
fi
export GO_BIN="$go_bin"
./scripts/go-linux.sh version
export GOFLAGS="${GOFLAGS:-} -modfile=$PWD/.build/linux.mod"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
root="$stage/root"
export CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOWORK=off
"$go_bin" test ./...
install -d "$root/usr/bin" "$root/usr/share/applications" \
  "$root/usr/share/pixmaps" "$root/usr/share/doc/deskitty" "$root/DEBIAN" dist
"$go_bin" build -trimpath -ldflags "-s -w -X main.version=$version" -o "$root/usr/bin/deskitty" .
chmod 0755 "$root/usr/bin/deskitty"
install -m644 packaging/deskitty.desktop "$root/usr/share/applications/"
python3 scripts/deb-icon.py > "$root/usr/share/pixmaps/deskitty-wallpaper-manager.png"
install -m644 docs/development/linux-usage.md "$root/usr/share/doc/deskitty/README.md"
install -m644 packaging/copyright "$root/usr/share/doc/deskitty/copyright"
mapfile -t modules < <("$go_bin" list -deps -f '{{if .Module}}{{.Module.Path}}{{end}}' . | sed '/^$/d' | sort -u)
"$go_bin" list -m -json "${modules[@]}" > "$stage/modules.json"
python3 scripts/package-licenses.py "$stage/modules.json" "$root/usr/share/doc/deskitty"
install -m644 "$("$go_bin" env GOROOT)/LICENSE" "$root/usr/share/doc/deskitty/licenses/Go-LICENSE"
size="$(du -sk "$root/usr" | cut -f1)"
cat > "$root/DEBIAN/control" <<EOF
Package: deskitty
Version: $version
Section: graphics
Priority: optional
Architecture: amd64
Maintainer: Deskitty Maintainers <noreply@localhost>
Installed-Size: $size
Depends: gtk-update-icon-cache, libc6, libxcb1, libxcb-cursor0, libxcb-randr0, libxcb-render0, libxcb-shape0, libxcb-xfixes0, libxcb-xinput0, libxcb-sync1, libpango-1.0-0, libpangocairo-1.0-0, libpangoft2-1.0-0, libfontconfig1, libcairo2, libglib2.0-0, libglib2.0-bin, libvulkan1, ffmpeg, systemd, xdg-desktop-portal, xdg-desktop-portal-dde
Recommends: mesa-vulkan-drivers
Description: Local and online wallpaper gallery for Deepin X11
 Browse local and online media, keep favorites, and set static or
 animated wallpapers on the primary display of Deepin 25 X11.
EOF
{
  echo "Deskitty $version"
  echo "Version tag: v$version"
  echo "Source: $(git rev-parse HEAD)"
  echo "Tracked changes: $(git status --porcelain --untracked-files=no | wc -l)"
  "$go_bin" version
  "$go_bin" list -m github.com/vivaui/viva
  sed -n '/^replace github.com\/vivaui\/viva =>/p' go.mod
  echo "Linux event fairness patch: scripts/go-linux.sh"
  cat /etc/os-release
} > "$root/usr/share/doc/deskitty/build-info.txt"
dpkg-deb --root-owner-group --build "$root" "dist/deskitty_${version}_amd64.deb"
cp "$root/usr/share/doc/deskitty/build-info.txt" "dist/deskitty_${version}_build-info.txt"
(cd dist && sha256sum "deskitty_${version}_amd64.deb" > "deskitty_${version}_amd64.deb.sha256")
echo "Package: $PWD/dist/deskitty_${version}_amd64.deb"

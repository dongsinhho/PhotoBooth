#!/usr/bin/env bash
set -euo pipefail
usage() { echo "Usage: $0 --version MAJOR.MINOR.PATCH --binary PATH --output-dir DIR"; }
version=""; binary=""; output_dir=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --version) [[ $# -ge 2 ]] || exit 2; version="$2"; shift 2 ;;
    --binary) [[ $# -ge 2 ]] || exit 2; binary="$2"; shift 2 ;;
    --output-dir) [[ $# -ge 2 ]] || exit 2; output_dir="$2"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) usage >&2; exit 2 ;;
  esac
done
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+([+~.-][0-9A-Za-z.+~:-]+)?$ ]] || { echo "Invalid Debian package version: $version" >&2; exit 2; }
[[ -n "$binary" && -f "$binary" && -x "$binary" ]] || { echo "A built executable is required." >&2; exit 2; }
[[ -n "$output_dir" ]] || { echo "Output directory is required." >&2; exit 2; }
command -v dpkg-deb >/dev/null
command -v dpkg-shlibdeps >/dev/null
command -v file >/dev/null
command -v go >/dev/null
binary="$(realpath "$binary")"
output_dir="$(mkdir -p "$output_dir" && realpath "$output_dir")"
repo_root="$(cd "$(dirname "$0")/../../.." && pwd)"
package_root="$(mktemp -d)"
cleanup() { rm -rf "$package_root"; }
trap cleanup EXIT
arch="$(dpkg --print-architecture)"
[[ "$arch" == "amd64" ]] || { echo "Only amd64 packages are supported; got $arch." >&2; exit 2; }
file "$binary" | grep -q 'ELF 64-bit.*x86-64' || { echo "Binary is not Linux amd64 ELF." >&2; exit 1; }
mkdir -p "$package_root/DEBIAN" "$package_root/usr/lib/photobooth" "$package_root/usr/bin" "$package_root/usr/share/applications" "$package_root/usr/share/icons/hicolor/256x256/apps" "$package_root/usr/share/doc/photobooth"
install -m 0755 "$binary" "$package_root/usr/lib/photobooth/PhotoBooth"
(cd "$repo_root" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o "$package_root/usr/lib/photobooth/lan-firewall-helper" ./apps/lan-firewall-helper)
chmod 0755 "$package_root/usr/lib/photobooth/lan-firewall-helper"
install -m 0755 "$repo_root/tools/release/linux/photobooth-launcher.sh" "$package_root/usr/bin/photobooth"
install -m 0755 "$repo_root/tools/release/linux/photobooth-autostart.sh" "$package_root/usr/bin/photobooth-autostart"
install -m 0755 "$repo_root/tools/release/linux/set-photobooth-autostart.sh" "$package_root/usr/lib/photobooth/set-photobooth-autostart.sh"
install -m 0644 "$repo_root/apps/desktop-player/build/appicon.png" "$package_root/usr/share/icons/hicolor/256x256/apps/photobooth.png"
install -m 0644 "$repo_root/LICENSE" "$package_root/usr/share/doc/photobooth/copyright"
install -m 0644 "$repo_root/THIRD_PARTY_NOTICES.md" "$package_root/usr/share/doc/photobooth/THIRD_PARTY_NOTICES.md"
install -m 0644 "$repo_root/third_party/licenses/THIRD_PARTY_LICENSES_LINUX.txt" "$package_root/usr/share/doc/photobooth/THIRD_PARTY_LICENSES.txt"
install -m 0644 "$repo_root/docs/QUICKSTART_LINUX.md" "$package_root/usr/share/doc/photobooth/README.md"
cat > "$package_root/usr/share/applications/photobooth.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Version=1.0
Name=PhotoBooth
Comment=Offline-first photo booth
Exec=/usr/bin/photobooth
TryExec=/usr/bin/photobooth
Icon=photobooth
Terminal=false
Categories=Graphics;Photography;
StartupNotify=true
EOF
# dpkg-shlibdeps requires Debian source metadata under debian/control.
mkdir -p "$package_root/debian"
cat > "$package_root/debian/control" <<'EOF'
Source: photobooth
Section: graphics
Priority: optional
Maintainer: PhotoBooth contributors
Standards-Version: 4.6.2

Package: photobooth
Architecture: any
Description: PhotoBooth desktop application
EOF
depends_output="$(cd "$package_root" && dpkg-shlibdeps -O -e"$package_root/usr/lib/photobooth/PhotoBooth")"
depends="$(printf '%s\n' "$depends_output" | sed -n 's/^shlibs:Depends=//p')"
[[ -n "$depends" ]] || { echo "Could not derive shared-library package dependencies." >&2; exit 1; }
rm -rf "$package_root/debian"
cat > "$package_root/DEBIAN/control" <<EOF
Package: photobooth
Version: $version
Section: graphics
Priority: optional
Architecture: amd64
Maintainer: PhotoBooth contributors
Depends: $depends
Description: Offline-first photo booth application
 Touch-first PhotoBooth desktop application using Wails and the shared Go
 workflow core. Starts in fullscreen Customer Mode. Operator settings,
 station configuration, frames and photos remain in the current user's
 local data directory and are not removed when the package is uninstalled.
EOF
cat > "$package_root/DEBIAN/postinst" <<'EOF'
#!/bin/sh
set -e
if command -v update-desktop-database >/dev/null 2>&1; then update-desktop-database -q /usr/share/applications || true; fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then gtk-update-icon-cache -q -t -f /usr/share/icons/hicolor || true; fi
exit 0
EOF
cat > "$package_root/DEBIAN/postrm" <<'EOF'
#!/bin/sh
set -e
if command -v update-desktop-database >/dev/null 2>&1; then update-desktop-database -q /usr/share/applications || true; fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then gtk-update-icon-cache -q -t -f /usr/share/icons/hicolor || true; fi
# Per-user XDG autostart entries and ~/.cache/PhotoBooth are never removed by dpkg.
exit 0
EOF
chmod 0755 "$package_root/DEBIAN/postinst" "$package_root/DEBIAN/postrm"
deb="$output_dir/photobooth_"$version"_"$arch".deb"
[[ ! -e "$deb" ]] || { echo "Refusing to overwrite $deb" >&2; exit 1; }
dpkg-deb --root-owner-group --build "$package_root" "$deb"
# Keep the sidecar relocatable: consumers verify it from the downloaded package directory.
(cd "$output_dir" && sha256sum "$(basename "$deb")" > "$(basename "$deb").sha256")
echo "DEB_PATH=$deb"
echo "DEB_SHA256=$(sha256sum "$deb" | awk '{print $1}')"
echo "DEB_DEPENDS=$depends"

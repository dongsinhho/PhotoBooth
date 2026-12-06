#!/usr/bin/env bash
set -euo pipefail
script_dir="$(cd -- "$(dirname -- "$0")" && pwd)"
repo_root="$(cd "$script_dir/../../.." && pwd)"
temp_root="$(mktemp -d)"
cleanup() { rm -rf "$temp_root"; }
trap cleanup EXIT
binary="$repo_root/apps/desktop-player/build/bin/PhotoBooth"
output="$temp_root/packages"
"$script_dir/build-photobooth-deb.sh" --version 0.0.1 --binary "$binary" --output-dir "$output"
deb="$output/photobooth_0.0.1_amd64.deb"
[[ -s "$deb" && -s "$deb.sha256" ]]
(cd "$output" && sha256sum -c "$(basename "$deb").sha256")
dpkg-deb --info "$deb"
dpkg-deb --contents "$deb" | grep -F '/usr/lib/photobooth/PhotoBooth'
dpkg-deb --contents "$deb" | grep -F '/usr/bin/photobooth'
dpkg-deb --contents "$deb" | grep -F '/usr/share/applications/photobooth.desktop'
dpkg-deb --contents "$deb" | grep -F '/usr/share/doc/photobooth/THIRD_PARTY_LICENSES.txt'
echo PHOTOBOOTH_DEB_PACKAGE_SMOKE=PASS

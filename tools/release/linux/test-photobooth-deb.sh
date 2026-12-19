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
expected_checksum="$(sha256sum "$deb" | awk '{print $1}')"
expected_checksum_line="$expected_checksum  $(basename "$deb")"
[[ "$(cat "$deb.sha256")" == "$expected_checksum_line" ]] || {
  echo "Package checksum sidecar must contain a relative filename." >&2
  exit 1
}
# Verify the checksum still works after copying the package to a different directory.
relocated_output="$temp_root/relocated"
mkdir -p "$relocated_output"
cp "$deb" "$deb.sha256" "$relocated_output/"
(cd "$relocated_output" && sha256sum -c "$(basename "$deb").sha256")
dpkg-deb --info "$deb"
dpkg-deb --contents "$deb" | grep -F '/usr/lib/photobooth/PhotoBooth'
dpkg-deb --contents "$deb" | grep -F '/usr/lib/photobooth/lan-firewall-helper'
dpkg-deb --contents "$deb" | grep -F '/usr/bin/photobooth'
dpkg-deb --contents "$deb" | grep -F '/usr/share/applications/photobooth.desktop'
dpkg-deb --contents "$deb" | grep -F '/usr/share/doc/photobooth/THIRD_PARTY_LICENSES.txt'
echo PHOTOBOOTH_DEB_PACKAGE_SMOKE=PASS

# PhotoBooth Ubuntu 24.04 package

The production desktop UI is Wails v2.17.1. The initial Linux distribution target is Ubuntu 24.04 LTS amd64, using GTK3 and WebKit2GTK 4.1.

## Build a Debian package

Build the Wails application first, from the repository root:

\`\`\`bash
cd apps/desktop-player
npm ci
npm run build
wails build -clean -platform linux/amd64 -tags webkit2_41 -o PhotoBooth
cd ../../..
\`\`\`

Then create the .deb:

\`\`\`bash
./tools/release/linux/build-photobooth-deb.sh \\
  --version 0.1.0 \\
  --binary ./apps/desktop-player/build/bin/PhotoBooth \\
  --output-dir ./artifacts/linux
\`\`\`

The packager requires the repository's Go toolchain and builds a static `lan-firewall-helper` alongside the supplied Wails binary. It derives ELF shared-library dependencies using dpkg-shlibdeps on the Ubuntu 24.04 build runner. It installs the executable and root-owned helper under /usr/lib/photobooth, a desktop launcher under /usr/bin, a GNOME/XDG desktop entry, the application icon and license/quickstart documents. The package does not create a system service, run the GUI as root, replace the desktop shell or write to any user's home directory.

Optional LAN delivery requires active default-deny UFW, iptables, `pkexec` and a working polkit authentication agent. These are not required for local-only capture. LAN firewall operations can request administrator authorization; missing or denied authorization leaves LAN disabled. Real Ubuntu desktop authorization and hardware acceptance remain pending.

Install:

\`\`\`bash
sudo apt install ./artifacts/linux/photobooth_0.1.0_amd64.deb
\`\`\`

Launch from the desktop app grid or run \`photobooth\` as the logged-in operator. PhotoBooth starts fullscreen in Customer Mode. Operator authentication is required to access settings or exit.

Enable automatic startup after the current user's desktop login (optional):

\`\`\`bash
photobooth-autostart enable
\`\`\`

Disable it:

\`\`\`bash
photobooth-autostart disable
\`\`\`

Both commands must run as the logged-in operator, without sudo. They create/remove only the PhotoBooth-owned XDG autostart entry for that user. The package does not silently enable auto-start for every account.

## Data and uninstall

The application stores station settings, frames, sessions and photos under the logged-in user's \`~/.cache/PhotoBooth\` by default (or the explicitly supplied \`PHOTOBOOTH_DATA_DIR\`). Package upgrades replace only application files. Removing the Debian package does not delete user data or user-owned autostart entries; disable autostart separately before uninstall if desired.

## Validation limits

A successful .deb build/metadata smoke is not native Ubuntu hardware acceptance. The target machine still needs real GUI login, fullscreen, touchscreen, Logitech B525 V4L2 preview/capture, unplug/replug recovery, printer and low-RAM acceptance on Ubuntu 24.04 / 4 GiB.

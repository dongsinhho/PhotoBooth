# PhotoBooth on Ubuntu 24.04 LTS

PhotoBooth's production desktop UI is Wails v2.17.1. The first Linux target is Ubuntu 24.04 LTS amd64 with a graphical desktop session.

## Install

Download the photobooth_<version>_amd64.deb artifact and its .sha256 sidecar from the same trusted build. Verify the checksum before installation:

~~~bash
sha256sum -c photobooth_<version>_amd64.deb.sha256
sudo apt install ./photobooth_<version>_amd64.deb
~~~

APT installs the GTK3, WebKit2GTK 4.1 and GLib runtime dependencies declared by the package. Do not install or run the GUI as root.

Launch PhotoBooth from the desktop application grid or run:

~~~bash
photobooth
~~~

The app starts in fullscreen Customer Mode. Every launch returns to Customer Mode. On the first Operator access, tap the PB mark five times within 2.5 seconds and create an 8-digit station PIN twice. Later Operator access requires that PIN.

## Start automatically after desktop login (optional)

Run as the logged-in booth operator, without sudo:

~~~bash
photobooth-autostart enable
~~~

Disable the PhotoBooth-owned startup entry:

~~~bash
photobooth-autostart disable
~~~

This creates/removes only the current user's XDG autostart entry. The package does not enable startup for other accounts, create a root/system service, or replace the desktop shell.

## Data, updates and removal

By default, the app stores station configuration, operator credentials, installed frames, sessions and photos under ~/.cache/PhotoBooth (or the path configured through PHOTOBOOTH_DATA_DIR). The Debian package does not own or remove this user data.

Install a newer package with sudo apt install ./photobooth_<new-version>_amd64.deb. The package replaces application files while preserving user data. There is no silent/background updater; installation is operator-approved.

Remove the application with sudo apt remove photobooth. This leaves the user's data directory and autostart entry intact. Run photobooth-autostart disable before removal if startup should be disabled. Do not use apt purge as a data-removal mechanism; photos and settings are user data and must be reviewed separately.

## Kiosk boundary and acceptance status

PhotoBooth provides application-level fullscreen Customer Mode and authenticated Operator exit. This package does not configure GNOME kiosk session policy, Ubuntu shell replacement, automatic OS login, or OS-level Assigned Access. The booth operator logs into the interactive desktop account first.

The .deb is built for Ubuntu 24.04 LTS amd64. A successful package build does not prove native camera/printer compatibility. Native Ubuntu 24.04 acceptance still requires Logitech B525 V4L2 preview/capture, unplug/replug recovery, touchscreen, physical printer, 4 GiB RAM performance and sustained kiosk operation on the target PC. Ubuntu 26.04 WSL2 is development evidence only.

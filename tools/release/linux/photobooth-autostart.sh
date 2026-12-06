#!/bin/sh
set -eu
helper=/usr/lib/photobooth/set-photobooth-autostart.sh
if [ "$(id -u)" -eq 0 ]; then
  echo "Run this command as the logged-in booth operator, without sudo." >&2
  exit 1
fi
action="${1:-enable}"
case "$action" in
  enable) exec "$helper" install /usr/lib/photobooth/PhotoBooth ;;
  disable) exec "$helper" remove ;;
  *) echo "Usage: photobooth-autostart [enable|disable]" >&2; exit 2 ;;
esac

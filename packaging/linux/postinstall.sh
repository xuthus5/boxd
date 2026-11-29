#!/bin/sh
set -eu

if command -v setcap >/dev/null 2>&1; then
  if ! setcap cap_net_raw+ep /usr/bin/boxd-desktop; then
    echo "warning: could not grant CAP_NET_RAW to /usr/bin/boxd-desktop" >&2
  fi
else
  echo "warning: setcap is unavailable; install libcap2-bin or libcap to enable ICMP features" >&2
fi

if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database /usr/share/applications >/dev/null 2>&1 || true
fi

if command -v gtk-update-icon-cache >/dev/null 2>&1; then
  gtk-update-icon-cache -q /usr/share/icons/hicolor >/dev/null 2>&1 || true
fi

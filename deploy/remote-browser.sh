#!/bin/sh
set -eu
# VNC password is limited by the legacy RFB protocol. SSH tunneling is mandatory.
GRAMRIFT_VNC_PASSWORD="${GRAMRIFT_VNC_PASSWORD:-}"
if [ "${#GRAMRIFT_VNC_PASSWORD}" -lt 8 ]; then
 echo "Set an independent random VNC password (at least 8 characters)." >&2
 exit 1
fi
umask 077
work="$(mktemp -d)"
export XAUTHORITY="$work/Xauthority"
touch "$XAUTHORITY"
xauth add "$DISPLAY" . "$(mcookie)"
x11vnc -storepasswd "$GRAMRIFT_VNC_PASSWORD" "$work/passwd" >/dev/null
unset GRAMRIFT_VNC_PASSWORD
pids=""
cleanup(){ trap - EXIT INT TERM; for p in $pids; do kill "$p" 2>/dev/null || true; done; for p in $pids; do wait "$p" 2>/dev/null || true; done; rm -rf "$work"; }
trap cleanup EXIT INT TERM
Xvfb "$DISPLAY" -screen 0 1365x900x24 -nolisten tcp -auth "$XAUTHORITY" &
pids="$!"
i=0
until xdpyinfo -display "$DISPLAY" >/dev/null 2>&1; do
 i=$((i+1)); [ "$i" -lt 50 ] || exit 1; sleep .2
done
x11vnc -display "$DISPLAY" -auth "$XAUTHORITY" -localhost -listen 127.0.0.1 -rfbport 18746 -rfbauth "$work/passwd" -forever -shared -noxdamage &
pids="$pids $!"
websockify --web=/usr/share/novnc/ 127.0.0.1:18745 127.0.0.1:18746 &
pids="$pids $!"
gramrift &
gateway="$!"
pids="$pids $gateway"
# Stop the whole container if an essential process exits.
while :; do
 for p in $pids; do kill -0 "$p" 2>/dev/null || exit 1; done
 sleep 2
done

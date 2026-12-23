#!/bin/sh
set -eu
# VNC password is limited by the legacy RFB protocol. Linux host-network deployments should use SSH tunneling; the Windows bridge Compose publishes noVNC only on host loopback.
GRAMRIFT_VNC_PASSWORD="${GRAMRIFT_VNC_PASSWORD:-}"
GRAMRIFT_ALLOW_PASSWORDLESS_VNC="${GRAMRIFT_ALLOW_PASSWORDLESS_VNC:-}"
GRAMRIFT_REMOTE_BROWSER_BIND="${GRAMRIFT_REMOTE_BROWSER_BIND:-127.0.0.1}"
case "$GRAMRIFT_REMOTE_BROWSER_BIND" in
 127.0.0.1|0.0.0.0) ;;
 *) echo "GRAMRIFT_REMOTE_BROWSER_BIND must be 127.0.0.1 or 0.0.0.0." >&2; exit 1 ;;
esac
umask 077
work="$(mktemp -d)"
display_num="${DISPLAY#:}"
# A restarted container keeps /tmp; drop stale X server artifacts from a previous run.
rm -f "/tmp/.X${display_num}-lock" "/tmp/.X11-unix/X${display_num}"
export XAUTHORITY="$work/Xauthority"
touch "$XAUTHORITY"
xauth add "$DISPLAY" . "$(mcookie)"
vnc_auth=""
if [ -n "$GRAMRIFT_VNC_PASSWORD" ]; then
if [ "${#GRAMRIFT_VNC_PASSWORD}" -lt 8 ]; then
echo "Set an independent random VNC password (at least 8 characters), or leave it empty only for loopback-only Windows Compose." >&2
exit 1
fi
x11vnc -storepasswd "$GRAMRIFT_VNC_PASSWORD" "$work/passwd" >/dev/null
vnc_auth="-rfbauth $work/passwd"
unset GRAMRIFT_VNC_PASSWORD
else
if [ "$GRAMRIFT_ALLOW_PASSWORDLESS_VNC" != "true" ]; then
echo "Set an independent random VNC password (at least 8 characters)." >&2
exit 1
fi
echo "VNC authentication disabled for loopback-only local deployment." >&2
vnc_auth="-nopw"
fi
pids=""
cleanup(){ trap - EXIT INT TERM; for p in $pids; do kill "$p" 2>/dev/null || true; done; for p in $pids; do wait "$p" 2>/dev/null || true; done; rm -f "/tmp/.X${display_num}-lock" "/tmp/.X11-unix/X${display_num}"; rm -rf "$work"; }
trap cleanup EXIT INT TERM
Xvfb "$DISPLAY" -screen 0 1365x900x24 -nolisten tcp -auth "$XAUTHORITY" &
pids="$!"
i=0
until xdpyinfo -display "$DISPLAY" >/dev/null 2>&1; do
 i=$((i+1)); [ "$i" -lt 50 ] || exit 1; sleep .2
done
x11vnc -display "$DISPLAY" -auth "$XAUTHORITY" -localhost -listen 127.0.0.1 -rfbport 18746 $vnc_auth -forever -shared -noxdamage &
pids="$pids $!"
websockify --web=/usr/share/novnc/ "$GRAMRIFT_REMOTE_BROWSER_BIND:18745" 127.0.0.1:18746 &
pids="$pids $!"
gramrift &
gateway="$!"
pids="$pids $gateway"
# Stop the whole container if an essential process exits.
while :; do
 for p in $pids; do kill -0 "$p" 2>/dev/null || exit 1; done
 sleep 2
done

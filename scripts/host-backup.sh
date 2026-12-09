#!/usr/bin/env bash
# Run from the repository on a Linux Docker host. Requires tar, gpg, Docker Compose.
set -euo pipefail
umask 077
mode=${1:-}
compose=${GRAMRIFT_COMPOSE:-compose.remote.yaml}
case "$compose" in compose.yaml|compose.remote.yaml) ;; *) echo "Invalid GRAMRIFT_COMPOSE" >&2; exit 1;; esac
if [[ "$mode" == backup ]]; then
  [[ $# == 2 ]] || { echo "Usage: $0 backup /private/path/backup.tar.gpg"; exit 2; }
  dest="$(realpath -m "$2")"; root="$(realpath .)"
  [[ "$dest" != "$root/data" && "$dest" != "$root/data/"* && ! -e "$dest" ]] || { echo "Choose a new output outside data/"; exit 2; }
  [[ -d data && ! -L data && -f "$compose" ]] || { echo "Run from GramRift repository"; exit 2; }
  tmp="$(mktemp --tmpdir="$(dirname "$dest")" .gramrift-backup.XXXXXXXX)"
  running="$(docker compose -f "$compose" ps -q --status running gramrift)"
  cleanup(){ rm -f -- "$tmp"; if [[ -n "$running" ]]; then docker compose -f "$compose" start gramrift || echo "Restart gateway manually" >&2; fi; }
  trap cleanup EXIT
  docker compose -f "$compose" stop gramrift
  # Interactive GPG passphrase; never include it in argv, .env, logs or backups.
  tar -C "$root" -cf - data | gpg --symmetric --cipher-algo AES256 --output - --yes > "$tmp"
  test -s "$tmp"
  # Link fails rather than overwriting if the requested output appeared meanwhile.
  ln -- "$tmp" "$dest"
  echo "Encrypted data backup created: $dest"
elif [[ "$mode" == prepare-restore ]]; then
  [[ $# == 3 ]] || { echo "Usage: $0 prepare-restore trusted.tar.gpg /private/new-directory"; exit 2; }
  source="$(realpath "$2")"; dest="$(realpath -m "$3")"; root="$(realpath .)"
  [[ "$dest" != "$root/data" && "$dest" != "$root/data/"* && ! -e "$dest" ]] || { echo "Restore only into a NEW separate directory"; exit 2; }
  mkdir -m 700 -- "$dest"
  work="$(mktemp -d)"; trap 'rm -rf -- "$work"' EXIT
  # Verify GPG decryption/integrity before extracting; only use YOUR OWN trusted backups.
  gpg --output "$work/archive.tar" --decrypt "$source"
  tar -tf "$work/archive.tar" > "$work/list"
  if grep -Ev '^data(/|$)' "$work/list" >/dev/null || grep -E '(^|/)\.\.(/|$)' "$work/list" >/dev/null; then echo "Unexpected archive member"; exit 1; fi
  tar -xf "$work/archive.tar" -C "$dest" --no-same-owner --no-same-permissions
  echo "Prepared: $dest/data. No active data replaced. Stop the service before manually switching directories."
else
  echo "Modes: backup | prepare-restore"; exit 2
fi

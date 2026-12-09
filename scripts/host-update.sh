#!/usr/bin/env bash
# Explicit, digest-pinned deployment on a Linux Docker host. Never called by the UI.
set -euo pipefail
umask 077
compose=${GRAMRIFT_COMPOSE:-compose.remote.yaml}
case "$compose" in
 compose.yaml) package=gramrift;;
 compose.remote.yaml) package=gramrift-browser;;
 *) echo "Invalid GRAMRIFT_COMPOSE" >&2; exit 2;;
esac
image=${1:-}
[[ "$image" =~ ^ghcr\.io/valentinohrynt/$package@sha256:[0-9a-f]{64}$ ]] || { echo "Supply the approved GHCR image digest for $package"; exit 2; }
[[ ${2:-} == --confirmed-backup ]] || { echo "Create a full encrypted offline backup first; confirm with --confirmed-backup"; exit 2; }
[[ -f "$compose" ]] || { echo "Run from repository"; exit 2; }
override=compose.image.local.yaml
# Serialize host-side update invocations.
exec 9>.gramrift-update.lock
flock -n 9 || { echo "Another update is running"; exit 1; }
dc(){ if [[ -f "$override" ]]; then docker compose -f "$compose" -f "$override" "$@"; else docker compose -f "$compose" "$@"; fi; }
old="$(dc ps -q gramrift)"
[[ -n "$old" ]] || { echo "Start the current gateway first"; exit 1; }
old_image="$(docker inspect --format '{{.Image}}' "$old")"
rollback="gramrift-local-rollback:$(date +%s)"
docker image tag "$old_image" "$rollback"
docker pull "$image"
set_image(){
  local temp
  temp="$(mktemp .gramrift-image.XXXXXXXX)"
  printf 'services:\n  gramrift:\n    image: "%s"\n    pull_policy: never\n' "$1" > "$temp"
  mv -f -- "$temp" "$override"
}
healthy(){
  for ((i=0;i<30;i++)); do
    if curl -fsS --max-time 3 http://127.0.0.1:18743/health >/dev/null; then return 0; fi
    sleep 2
  done
  return 1
}
set_image "$image"
if dc up -d --no-build --force-recreate gramrift && healthy; then
  echo "New image passed process health probe. Verify Instagram session and messaging separately."
else
  echo "Startup failed; restoring previous image (not reverting data)." >&2
  set_image "$rollback"
  if ! dc up -d --no-build --force-recreate gramrift || ! healthy; then
    echo "Image rollback failed. Use your encrypted pre-update backup for offline recovery." >&2
  fi
  exit 1
fi

#!/usr/bin/env bash
# Linux equivalent of the PowerShell observational test. Uses only the local API.
set -euo pipefail
umask 077
hours=${1:-24}
case "$hours" in 24|48|72) ;; *) echo "Duration must be 24, 48 or 72 hours"; exit 2;; esac
interval=${GRAMRIFT_CHECK_INTERVAL:-30}
[[ "$interval" =~ ^[0-9]{1,3}$ ]] && (( 10#$interval >= 15 && 10#$interval <= 300 )) || { echo "Interval must be 15–300 seconds"; exit 2; }
interval=$((10#$interval))
profile=${GRAMRIFT_PROFILE:-default}
[[ "$profile" == default || "$profile" =~ ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$ ]] || { echo "Invalid profile"; exit 2; }
port=${GRAMRIFT_PORT:-18743}
[[ "$port" =~ ^[0-9]{1,5}$ ]] && (( 10#$port > 0 && 10#$port <= 65535 )) || { echo "Invalid port"; exit 2; }
command -v jq >/dev/null || { echo "Install jq on the VPS"; exit 2; }
report=${2:-gramrift-live-check-$(date -u +%Y%m%dT%H%M%SZ).jsonl}
(set -o noclobber; : > "$report") || { echo "Choose a new output file"; exit 2; }
work="$(mktemp -d)"; trap 'rm -rf -- "$work"' EXIT
read -r -p "Local GramRift Basic Auth username: " username
read -r -s -p "Local GramRift Basic Auth password: " password; echo
# Avoid passing secrets as curl command arguments.
{ printf 'Authorization: Basic '; printf '%s:%s' "$username" "$password" | base64 -w0; printf '\nX-GramRift-Profile: %s\n' "$profile"; } > "$work/headers"
unset username password
get(){ curl -fsS --max-time 15 --header "@$work/headers" "http://127.0.0.1:$port$1"; }
start="$(date +%s)"; end=$((start+hours*3600))
initial="$(get /app/status)"
[[ "$(jq -r '.state' <<<"$initial")" == CONNECTED ]] || { echo "Connect the authorized test account first"; exit 1; }
expected="$(jq -r '.account_id' <<<"$initial")"
[[ -n "$expected" && "$expected" != null ]] || { echo "No connected account ID"; exit 1; }
jq -cn --arg utc "$(date -u +%FT%TZ)" --argjson hours "$hours" --argjson interval "$interval" '{kind:"start",utc:$utc,hours:$hours,interval_seconds:$interval,note:"Observational samples only; manual integration acceptance required"}' >> "$report"
samples=0; connected=0; errors=0
while (( $(date +%s) < end )); do
  samples=$((samples+1))
  if status="$(get /app/status)" && diag="$(get /app/diagnostics)" && [[ "$(jq -r '.account_id' <<<"$status")" == "$expected" ]]; then
    state="$(jq -r '.state' <<<"$status")"
    if [[ "$state" == CONNECTED ]]; then connected=$((connected+1)); fi
    # Whitelist scalar health metadata; do not log raw account ID, messages or secrets.
    jq -cn --arg utc "$(date -u +%FT%TZ)" --arg state "$state" --argjson d "$diag" '{kind:"sample",utc:$utc,state:$state,transport:$d.transport,cursor:$d.cursor,reconnects:$d.reconnects,deltas:$d.deltas,unhandled:$d.unhandled_deltas,recovery_result:$d.recovery_result}' >> "$report"
  else
    errors=$((errors+1))
    jq -cn --arg utc "$(date -u +%FT%TZ)" '{kind:"sample_error",utc:$utc,note:"Request failed or account changed"}' >> "$report"
  fi
  sleep "$interval"
done
jq -cn --arg utc "$(date -u +%FT%TZ)" --argjson samples "$samples" --argjson connected "$connected" --argjson errors "$errors" '{kind:"end",utc:$utc,samples:$samples,connected_samples:$connected,request_errors:$errors,acceptance:"manual_review_required"}' >> "$report"
echo "Observation saved to $report. Review controlled test messages and webhook logs separately."

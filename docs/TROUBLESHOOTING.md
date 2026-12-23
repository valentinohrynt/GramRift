# Troubleshooting

[Back to README](../README.md)

## Gateway startup and connection

| Symptom | Checks |
| --- | --- |
| Cannot open dashboard | Check process/container, listener address, local port and SSH tunnel; query `/health`. A healthy process does not prove Instagram is connected. |
| Port already in use | Stop the other process or choose an unused loopback port in Settings; restart. Persisted settings override initial APP_PORT. |
| HTTP 401 | Check Basic Auth or scoped Bearer token. Default credentials are local development only. |
| HTTP 403 | Check role, profile header, request origin, permitted host and API-key scope. Do not bypass origin/host checks. |
| HTTP 409 | Check current connection state, archived profile, active session operation or idempotency payload. |
| Login or expired session | Use interactive browser login; finish verification manually. Check Overview for state and metadata. |
| Login works on phone/local but fails on VPS (`HTTP 429` or generic credential error) | Instagram risk-scores web login; some VPS/datacenter IPs are rate-limited or rejected even with valid credentials. Local/residential networks normally work. Stop retrying on the flagged IP, wait for cooldown or use a clean IP, configure `GRAMRIFT_PROXY` with a trusted residential/ISP HTTP(S) proxy, or use the official Instagram messaging API. |
| Rate limited / protocol incompatible | Stop affected automation and investigate. Do not repeatedly retry or switch identity to bypass restrictions. |
| Remote browser unavailable | Check remote Compose variant, loopback SSH forwarding, Chromium startup and the separate VNC password. Do not publish VNC or disable Chromium sandbox. |

Native Windows: check the PowerShell process output. Windows Docker Desktop bridge deployment (separate from Linux host-network Compose):

~~~powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-status.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-logs.ps1 -Tail 100
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-restart.ps1
~~~

See [Windows Docker Desktop deployment](WINDOWS-DOCKER.md). Do not use host networking on Windows, do not publish port 18746, and do not expose ports beyond `127.0.0.1:18743` and `127.0.0.1:18745`.

Linux remote container:

~~~bash
sudo docker compose -f compose.remote.yaml ps
sudo docker compose -f compose.remote.yaml logs --tail=100 gramrift
curl -fsS http://127.0.0.1:18743/health
curl -u admin http://127.0.0.1:18743/app/status
curl -u admin http://127.0.0.1:18743/app/diagnostics
~~~

For the gateway-only container substitute `compose.yaml`. These commands do not send messages.

## Text retries, media and unknown send outcomes

Text sends to an existing conversation and `POST /api/v1/messages/text` accept an optional `Idempotency-Key`. The key is scoped to the profile and Instagram account, and GramRift records the attempt in SQLite before submitting it upstream.

- `202` means an attempt with that key is still in progress. Wait and reuse the same key and payload.
- `409` means the key was already used with different conversation/message/reply content, or a new send cannot start because the session is unavailable.
- `502` with `outcome_unknown: true` means the result is unknown. Inspect Instagram before doing anything else. GramRift retains the reservation and will not submit a second upstream attempt for that key; an exact outgoing echo from the same account, conversation and client context may confirm it.
- `503` means the local send journal could not be read or updated. Repeat with the same key after checking local storage health.
- To inspect an existing attempt without sending again, call `GET /send/message/status?account_id=YOUR_ACCOUNT_ID` with the same `Idempotency-Key` and a send/chatbot key or administrator credentials. `200 state=acknowledged` includes `message_id`; `state=unknown` means unconfirmed; `404` means that account has no recorded key; `409` means the requested account does not match the profile.
- Acknowledgement is not delivery or read confirmation. After a restart, unresolved `sending` rows become `unknown`; only an exact matching outgoing echo can acknowledge one.

GramRift distinguishes media preparation, attachment upload and DM send stages. Error 1357031 means Instagram rejected an upload; it does not prove the file format caused the rejection. PNG, JPEG and WebP are normalized to JPEG (quality 90, white transparency background, 2048-pixel maximum edge, 32 megapixels input limit). The upload limit is 24 MiB. GIF, video and audio retain original bytes; voice notes use M4A. Native media captions are unsupported—attach and text are sent as separate messages in the dashboard.

- Preparation failure: inspect file type, corruption and size.
- Upload failure with `outcome_unknown:false`: no DM send was attempted.
- Send failure or timeout with unknown outcome: inspect actual Instagram history before attempting another send.
- Normalized JPEG and MP4 audio use the observed Instagram raw web attachment service (`rupload.instagram.com`); other media retain the Mercury path. The raw route does not follow upload redirects or automatically fall back after rejection.
- Repeated upstream rejection: stop and collect sanitized stage/error information. Do not retry blindly or share session cookies/token-bearing URLs.

## Inbox and realtime

Inbox paging and history use different identifiers. Keep IDs as strings and use the fields specified in the [API reference](API.md#identifiers). Search operates on loaded pages plus bounded extra fetches; it is not global Instagram search. Primary/General folders are not supported. The recovery option checks at most five recent conversations, 20 messages each, over ten minutes. It is not a complete history sync.

Seen badges depend on exact observed IDs. Typing and edit/reaction coverage depends on transport and payload schema. Presence is not derived from gateway state or recent activity. Check event journal and unhandled delta counts, then compare actual Instagram state. Auto-read and auto-typing are opt-in; server auto-read pauses after its first error until reconnect.

## Webhooks

1. Confirm receiver URL, selected profile, event filters and outgoing setting. Quick setup needs only a saved URL; GramRift generates a signing secret automatically when one is missing.
2. Test the saved webhook from Webhooks, Settings or Accounts. Use the matching stored secret under Advanced webhook settings when the receiver verifies HMAC.
3. Verify the signature over the unmodified HTTP body and return a 2xx only after durable acceptance.
4. Inspect Events for individual delivery outcomes and `/app/diagnostics` `webhook_queue` for selected-account `pending`, `dead` and `oldest_pending_at`. Growing pending counts with a stable old timestamp indicate that receiver is slow or unreachable.
5. Destinations deliver independently with one in-flight request per URL. A slow receiver should not delay a healthy receiver for the same event; compare per-destination timestamps and attempts.
6. Retry dead deliveries for configured destinations only when appropriate. Retry and at-least-once delivery may duplicate an event, so receiver deduplication is essential.

Receiver failures do not imply that Instagram messaging failed. Filtered events remain journaled. Adding a destination does not replay old events to it. Removing a destination stops assigning it pending work, and queued rows for destinations no longer configured are skipped rather than redirected. Clearing all URLs pauses delivery.

## Repair Center and Autopilot

Open **More → Repair Center** for guided checks and optional maintenance. A saved check, an activated read contract or a green process health check is not proof that Instagram accepts every operation. Supported read-only fixes require validation and can be rolled back; Autopilot never sends messages or performs social mutations. Authentication, rate-limit or resource stops require investigation, not repeated retries. See [Repair Center](REPAIR-GUIDE.md), [Protocol maintenance](PROTOCOL.md), [Autopilot](AUTOPILOT.md) and the pending [Autopilot live acceptance](AUTOPILOT-LIVE-ACCEPTANCE.md) ledger.

Shared Autopilot updates require `GRAMRIFT_AUTOPILOT_GITHUB_TOKEN`, GitHub consent and network access to the repository. Without them, local maintenance features remain usable. A reviewed shared entry is still validated locally before activation; it does not distribute executable code.

## Backup, updates and reporting

Use Operations for SQLite snapshots and isolated history import. Full restore including sessions requires a trusted encrypted offline backup and host-side staging. Preserve the original directory. Restore of old session state may fail upstream and pending deliveries may replay after full restore; consult [host maintenance](HOST-MAINTENANCE.md).

This repository has no hosted CI, release, container-publishing or Pages deployment workflow. Run the local checks in [README](../README.md#development) for the exact commit, and build from source or Compose for current behavior. Historical CI results and preview images do not establish live compatibility. Run the [live acceptance checklist](LIVE-ACCEPTANCE.md) before production use. When reporting a bug, include version/commit, OS, deployment variant, transport, sanitized error stage, and reproduction steps. Never attach cookies, passwords, private message payloads, raw session files or signing keys.

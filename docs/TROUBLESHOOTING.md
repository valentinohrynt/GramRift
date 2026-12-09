# Troubleshooting

[Back to README](../README.md)

## Gateway startup and connection

| Symptom | Checks |
| --- | --- |
| Cannot open dashboard | Check process/container, listener address, local port and SSH tunnel; query `/health`. A healthy process does not prove Instagram is connected. |
| Port already in use | Stop the other process or choose an unused loopback port in Settings; restart. Persisted settings override initial APP_PORT. |
| HTTP 401 | Check Basic Auth or scoped Bearer token. Default credentials are local development only. |
| HTTP 403 | Check role, profile header, request origin and permitted host. Do not bypass origin/host checks. |
| HTTP 409 | Check current connection state, archived profile and active session operation. |
| Login or expired session | Use interactive browser login; finish verification manually. Check Overview for state and metadata. |
| Rate limited / protocol incompatible | Stop affected automation and investigate. Do not repeatedly retry or switch identity to bypass restrictions. |
| Remote browser unavailable | Check remote Compose variant, loopback SSH forwarding, Chromium startup and the separate VNC password. Do not publish VNC or disable Chromium sandbox. |

Native Windows: check the PowerShell process output. Linux remote container:

~~~bash
sudo docker compose -f compose.remote.yaml ps
sudo docker compose -f compose.remote.yaml logs --tail=100 gramrift
curl -fsS http://127.0.0.1:18743/health
curl -u admin http://127.0.0.1:18743/app/status
curl -u admin http://127.0.0.1:18743/app/diagnostics
~~~

For the gateway-only container substitute `compose.yaml`. These commands do not send messages.

## Media rejection or unknown send outcome

GramRift distinguishes preparation, attachment upload and send stages. Error 1357031 means Instagram rejected the upload; it does not prove the file format caused the rejection. PNG, JPEG and WebP are normalized to JPEG (quality 90, white transparency background, 2048-pixel maximum edge, 32 megapixels input limit). The upload limit is 24 MiB. GIF, video and audio retain original bytes; voice notes use M4A. Captions are unsupported.

- Preparation failure: inspect file type, corruption and size.
- Upload failure with `outcome_unknown:false`: no DM send was attempted.
- Send failure or timeout with unknown outcome: inspect actual Instagram history before attempting another send.
- Repeated upstream rejection: stop and collect sanitized stage/error information. Do not retry blindly.

## Inbox and realtime

Inbox paging and history use different identifiers. Keep IDs as strings and use the fields specified in the [API reference](API.md#identifiers). Search operates on loaded pages plus bounded extra fetches; it is not global Instagram search. Primary/General folders are not supported. The recovery option checks at most five recent conversations, 20 messages each, over ten minutes. It is not a complete history sync.

Seen badges depend on exact observed IDs. Typing and edit/reaction coverage depends on transport and payload schema. Presence is not derived from gateway state or recent activity. Check event journal and unhandled delta counts, then compare actual Instagram state. Auto-read and auto-typing are opt-in; server auto-read pauses after its first error until reconnect.

## Webhooks

1. Confirm receiver URL, selected profile, event filters and outgoing setting.
2. Test the saved webhook from Settings/Accounts.
3. Verify the signature over the unmodified HTTP body and return a 2xx only after durable acceptance.
4. Inspect Events for individual delivery outcomes; retry dead deliveries for configured destinations if appropriate.
5. Deduplicate using the stable event ID. At-least-once delivery can repeat events.

Receiver failures do not imply that Instagram messaging failed. Filtered events remain journaled. Adding a destination does not replay old events to it.

## Backup and updates

Use Operations for SQLite snapshots and isolated history import. Full restore including sessions requires a trusted encrypted offline backup and host-side staging. Preserve the original directory. Restore of old session state may fail upstream and pending deliveries may replay after full restore; consult [host maintenance](HOST-MAINTENANCE.md).

CI and preview releases do not establish live compatibility. Run the [live acceptance checklist](LIVE-ACCEPTANCE.md) before production use. When reporting a bug, include version/commit, OS, deployment variant, transport, sanitized error stage, and reproduction steps. Never attach cookies, passwords, private message payloads, raw session files or signing keys.

Username resolution now tries the observed authenticated web profile JSON endpoint first, with an exact username and numeric ID check. A schema-only failure can fall back to the legacy HTML/GraphQL lookup. Authentication and rate-limit failures stop immediately. Upload now refreshes page tokens on explicit media sends, checks required page metadata, and constructs quoted multipart attachment fields with MIME-derived ASCII filenames. The Mercury service remains the upstream dependency: error 1357031 is not confirmed resolved until a controlled live upload succeeds.

Recipient lookup can fall back from a missing web-profile endpoint (HTTP 404) or incompatible response to the verified HTML/GraphQL profile lookup. Explicit recipient mismatch, authentication rejection, and rate limiting stop immediately. A recipient must be re-resolved after changing the username. The upload request now includes fresh authenticated page metadata and an explicitly encoded multipart attachment; successful fixture tests alone cannot establish that Instagram has stopped rejecting code 1357031. Verify image and M4A delivery on an authorized test account before declaring the incident resolved.

### Raw web media upload

After the reproduced Mercury 1357031 failure on both image and recorded M4A, normalized JPEG and MP4 audio now use the observed Instagram raw web attachment service at `rupload.instagram.com`. Photos and audio use distinct media namespaces; voice clips set the web voice type. Other media retain the legacy Mercury path. The gateway uses only its existing authorized web session, does not follow upload redirects, and does not automatically fall back after rejection. It sends the attachment mutation only after an explicit positive media ID. A `raw web upload` error identifies the new path; live compatibility still requires testing. If the new route rejects the attachment, check whether sending the same ordinary media through the official Instagram web client works. Do not share session cookies or raw token-bearing request URLs.

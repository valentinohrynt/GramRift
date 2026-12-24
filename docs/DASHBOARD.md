# GramRift dashboard guide

GramRift is a self-hosted, experimental Instagram Direct Messaging gateway. The dashboard manages authorized accounts and integrations; it is not an autonomous chatbot. The interface uses a compact top navigation with a **More** chooser, a fixed light workspace, white cards and right-side detail panels on desktop. On mobile, navigation wraps and detail panels fill the viewport. Scrollbars and form controls use the shared slim, theme-aware application style.

[Quick start](../README.md#quick-start) · [API reference](API.md) · [Configuration](CONFIGURATION.md) · [Troubleshooting](TROUBLESHOOTING.md)

## Getting started and navigation

1. Start the Go gateway or Docker container as described in the README.
2. Open http://127.0.0.1:18743 and authenticate with the configured administrator Basic Auth credentials. The default admin/admin is for local development only; change it before allowing remote access.
3. In Overview, click Connect Instagram and complete login and any verification in Chrome yourself. Remote-browser deployments provide an Open remote browser link; keep noVNC private and use an SSH tunnel.
4. Wait until the connection badge reads CONNECTED. A healthy HTTP process does not imply Instagram is connected.
5. Select the active account from the account selector in the top bar. Inbox, events, diagnostics and per-account settings use that profile. Switching profiles reloads the dashboard.
6. Use Search conversations above the workspace; Enter opens Inbox and performs a bounded inbox search. Docs opens the configured documentation link; repository Markdown is authoritative if a previously deployed site lags.

Primary navigation: **Overview, Inbox, Stories, Notes, Publisher, Settings** and **More**. **More** is grouped into **Instagram** (Feed, Reels, Comments, Instagram notifications, Profiles, Saved, Stickers, Activity) and **Gateway & administration** (Accounts, Webhooks, Media, Events, API, Operations, Doctor, Repair Center, Meta adapter). Some advanced tabs are also reachable from contextual shortcuts inside these pages.

No dashboard action should be used against accounts or conversations you are not authorized to access. Live Instagram compatibility is experimental; review the [live acceptance checklist](LIVE-ACCEPTANCE.md).

## Overview

### Summary and analytics

| Widget | Interpretation |
| --- | --- |
| Connection status | Current selected Instagram session state, not historical uptime. |
| Loaded conversations | Conversations loaded into the current inbox, not the account-wide count. |
| Recent events | Latest journal entries, at most 100. |
| Journal activity | Hourly event counts from those loaded records over the preceding 24 hours. |
| Delivery status | Recent journal-event outcomes: delivered, pending, failed or other. Not a per-destination historical total. |
| Message trend | Hourly sent and received message events from the loaded journal. Empty buckets mean no matching loaded records, not proof of no activity. |
| Recent conversations | Select a conversation to open Inbox. |
| Webhook activity | Recent delivery outcomes; View events opens the journal. |

Refresh updates the dashboard; New message opens recipient lookup. KPI arrow buttons open the associated page. For historical per-destination totals, use Operations rather than the limited overview charts.

### Connection and session management

| Control | Behavior |
| --- | --- |
| Connect Instagram | Starts interactive browser login. Complete 2FA and verification yourself; there is no automatic login deadline. |
| Open remote browser | Available for configured remote-browser deployments; use a private tunnel. |
| Reconnect | Starts with the saved session if possible. |
| Disconnect / cancel | Stops the active connection or cancels login; does not delete saved session. |
| Session details | Displays saved session metadata. No raw cookies are exposed. |
| Validate session | Checks the current authenticated session upstream. |
| Remove local session | Removes locally saved credentials/browser profile after disconnection. Re-login required. |

The account ID, saved status, authentication time, recorded cookie expiry and last validation time are informational. A future cookie expiry is not a guarantee of a usable session.

### Webhook and REST API shortcuts

Configure webhook opens the dedicated Webhooks page for the selected account. Test webhook sends a test to saved destinations. Swagger UI opens the local interactive API documentation. Release and live-test links provide deployment and acceptance context; old release artifacts do not track current `main` automatically.

### Protocol health and automatic maintenance

Refresh displays transport, profile version, state, cursor, observed and unhandled delta counts, reconnects, last-ready and last-delta timestamps. Unknown event types are not necessarily failures; an idle inbox is not evidence of failure.

Messaging transport offers DGW (default), Iris/MQTT (experimental) and DGW with Iris fallback. Disconnect before changing transport. Do not use fallback to bypass restrictions. Save transport applies the selection. Server-wide auto-read is experimental, marks fresh incoming messages only with known identifiers, and pauses on an error. Auto recovery checks up to five recent conversations, twenty messages each, within ten minutes following interruption; recovered events may be delivered to webhooks, but no DMs are sent. Save each setting explicitly.

The disconnected-only **Advanced protocol registry** remains available for verified document IDs. Load registry, inspect identifiers, Save registry only with verified protocol evidence, or Reset defaults; disconnect first. Guided checks, validated read overrides and Autopilot live on the separate **Repair Center** screen described below. See [protocol maintenance](PROTOCOL.md).

## Inbox

### Conversation list and history

- Messages displays the selected account's loaded inbox; All and Unread filter the list.
- Search conversations filters and performs bounded pagination where available; it is not exhaustive account-wide search.
- Refresh inbox reloads conversation data. Load older conversations fetches another page when available.
- Select a conversation to display message history; Back returns to the list on a small screen.
- Load older messages retrieves additional history when supported. Search messages searches currently loaded messages.
- Refresh thread reloads the selected conversation. Live sync applies supported journal events in real time; it cannot guarantee gap-free delivery.
- Requests opens pending message requests; approve or decline explicitly. Availability depends on the web session; requests are not auto-approved.

### Compose and send

Type in the composer and press Send. Reply selects a referenced message; cancel the reply to remove it. Emoji opens the picker. Attachment opens the supported file selector; the attachment bar displays the filename and provides Remove attachment. Supported media includes image, GIF, video, audio and M4A voice notes, subject to Instagram and local upload limits. Record uses browser microphone permission; stop recording before sending. The Voice note option is for supported M4A media. Attachment and accompanying text may be sent separately because captions are not supported. If the attachment succeeds but text fails, the unsent text is retained. Inspect Instagram before retrying an ambiguous outcome.

New message: enter the exact Instagram username, Find recipient, verify the returned account, enter the message and Send message. Changing the username invalidates the recipient confirmation. The recipient must be accessible and authorized; there is no private-account bypass.

### Conversation and message actions

| Action | Purpose / limitation |
| --- | --- |
| React | Apply a supported reaction to a message. |
| Edit text | Edit an eligible outgoing message. |
| Unsend | Remove an eligible message; verify target before applying. |
| Forward text / attachment | Select an authorized destination; media requires a known attachment identifier. |
| Share item | Share a known accessible story or cutout sticker identifier; no native sticker catalog. |
| Share (Iris) | Experimental accessible Instagram post/reel sharing when available. |
| Typing (Iris) | Experimental typing activity, not online presence. |
| Activity status | On-demand selected-thread presence snapshot for a one-to-one conversation; no tracking history or offline inference. |
| Seen | Refresh available exact-ID read receipts. |
| Read | Explicitly mark eligible conversation read. |
| Mute | Mute or unmute a supported conversation. |
| Check sync | Compare recent messages with the event journal; inspect the sync report. |
| Media & links | View media and links in currently loaded history only; remote links may expire. |
| Chat preferences | Browser-local visible-chat auto-read and optional experimental Iris auto-typing. |
| Voice call / Video call / Close call browser | Experimental native browser handoff on the GramRift host. It opens Instagram's call UI; it is not in-dashboard WebRTC, incoming calling or verified call-state tracking. |

Group + creates an eligible group. Group management allows rename, add/remove participant, promote/demote, nickname and nickname permissions (Everyone, People I follow, Only me), subject to permissions and the correct identifiers. No unsupported action is guaranteed by the UI.

Chat preferences do not change Instagram privacy settings. Visible-chat auto-read is distinct from server-wide auto-read. Automatic typing is disabled by default and stops for the page after upstream failure. There is no native mark-unread mutation or background last-active tracking.

## Stories, Notes and other Instagram views

Stories opens the tray and lets you load a username or profile link, inspect own Story viewers, see embedded comments when supplied and perform supported Story actions. Story replies use the experimental captured web GraphQL mutation when available; public Story comment posts still use a native browser handoff and report submitted/unverified rather than delivery. Live Like/Unlike read back state; readback errors are not success. See [API](API.md) for exact compatibility limits.

Notes shows the visible Notes tray and allows explicitly confirmed create/delete actions on supported accounts. Notes can be visible to the selected audience, so use test content. Saved shows observed collections/posts and plus/minus membership controls where supported. Stickers searches the native tray and can send a known sticker. Comments holds comment and web-commerce tools. Instagram notifications shows observed notifications and may mark them read. Profiles resolves exact usernames and accessible profiles. Activity provides the selected one-to-one conversation snapshot. All are experimental and require authorized accounts.

## Accounts

Accounts lists independent Instagram profiles. Add account creates a named local profile. Open account selects it; use Overview to connect. Each additional profile has its own session, journal database, API keys and webhook settings. Do not connect the same Instagram account to multiple profiles.

For additional profiles, Account settings includes label, automatic reconnect (startup and after a FAILED connection), webhook destinations, automatic signing, advanced event selection/secret and outgoing-event inclusion. Save account settings commits changes. The dedicated Webhooks page offers the same delivery configuration directly, with optional values under **Advanced webhook settings**.

Archive requires an appropriate inactive additional profile; its session and journal are retained. Restore reopens an archived profile. Delete permanently is available only for archived additional profiles and requires the exact profile ID as confirmation. It removes local profile data; back up first. The default profile is the storage anchor and cannot be deleted in this way.

## Webhooks

Select the account at the top, then open Webhooks directly. Configured means at least one destination is saved, not that every receiver is healthy. No scoped integration API key is needed to receive webhook events.

1. Paste the receiver URL and click **Save webhook**. HTTPS is required for remote receivers; loopback HTTP is also accepted. Optional additional URLs can be added one per line, up to eight total; clear all URLs to pause delivery.
2. GramRift generates and stores a signing secret automatically when one is needed. Existing secrets and event selections are retained. No manual secret entry is required for basic setup.
3. For a receiver that verifies HMAC, open **Advanced webhook settings** to generate, enter or explicitly reveal the matching signing secret. Never disable receiver verification or publish the secret.
4. Event subscriptions remain under **Advanced webhook settings**. Select at least one event; Select all selects all supported classes. Include outgoing messages enables applicable outgoing events.
5. **Save & test** commits changes without a gateway restart. Test saved webhook sends a test to configured destinations and shows each result. Delivery history opens Events. Reload discards unsaved edits.

| Subscription | Filter value |
| --- | --- |
| Incoming messages | message |
| Deleted messages | message.deleted |
| Stream resnapshot | stream.resnapshot |
| Reactions | message.reaction |
| Edited messages | message.edited |
| Typing | chat.typing |
| Read receipts | message.read |
| Unread updates | message.unread |
| Comment events | comment.received |

Delivery is durable and at least once: verify HMAC using the documented signing contract and deduplicate at the receiver. Up to eight destinations deliver independently with at most one in-flight request per URL, so a slow receiver does not block a healthy one. Each destination keeps its own attempt history. Pending deliveries are not redirected to a new URL; removing a destination skips its queued unsent work rather than sending it elsewhere. Use the [webhook/API reference](API.md) for exact headers, event schema and receiver integration. Never assume delivery just because the gateway recorded an event.

## Events

The journal displays recent events, timestamp and delivery state. Expand destination details to inspect delivery state and attempts per receiver. Raw event journal shows the underlying records and can contain private message data: do not paste it into a public issue. Retry is offered for failed/dead deliveries where permitted. Retry may cause duplicate delivery; receiver deduplication is essential. Use Operations for aggregated statistics over longer periods and `/app/diagnostics` `webhook_queue` for pending/dead counts and oldest pending time.

## API Explorer

Select an endpoint, fill the required path, query and header parameters plus the JSON body where applicable, then Execute request. Required fields and header parameters such as `Idempotency-Key` are sent as declared by the embedded OpenAPI contract. Inspect status and response. This is a real authenticated request, not a mock; write operations may send messages or modify configuration. Use a controlled account and confirm recipient IDs before executing mutations. OpenAPI JSON and Swagger UI provide the detailed local contract.

Authentication: administrator Basic Auth, or scoped Bearer keys for integration endpoints. Set X-GramRift-Profile for the intended account; restricted credentials enforce their assigned profile. Preserve all Instagram identifiers as strings; thread ID, FBID, thread key, message ID and Iris item ID are not interchangeable. See [API](API.md) for endpoint details, identifiers, retry semantics and examples.

## Settings

Gateway & server: choose a loopback host, port (1024–65535) and dashboard availability. Host, port and UI changes take effect after restart. Disabling the UI requires REST API or local recovery to re-enable it.

Dashboard & API authentication: Current users lists configured administrator names. Enter new username:password pairs, comma-separated, only when changing credentials; leave blank otherwise. Reauthenticate after a credential change. Use a strong unique password.

Instagram connection: optional Chrome executable path applies to next login; automatic reconnect uses saved sessions at startup and after a FAILED connection. Existing sessions are not disconnected by browser-path changes.

Default account webhook: paste destination URLs and save; signing is automatic. Event selection, secret and outgoing options are under **Advanced webhook settings**. The top-level Webhooks page is the recommended dedicated entry point. Save settings commits changes; Discard changes reloads persisted values. Persisted settings override bootstrap environment variables; see [configuration](CONFIGURATION.md). The dashboard uses a fixed reference theme; no theme switch or color picker is supported.

## Operations

### Server metrics and monitoring

Server metrics reports available OS/architecture, CPU count, memory, uptime, process/runtime and storage counters. Platform-specific metrics may be unavailable; Go heap is not total system RAM. Storage size is cached and can be partial. Refresh reloads the panels.

Session monitoring: choose validation interval (0 disables; otherwise 15–1440 minutes) and audit retention (1–168 hours), then Save monitoring. Checks use an existing authenticated session, not automatic login or bypass of restrictions. Connection alerts show observed state changes and failures. Open **Alerts** next to the conversation search, click the active-alert banner, or select View alert history under Operations. Filter Active, Resolved / closed, or All. Each incident shows category, severity, account, observation time, fixed explanation, recommended checks, and allowlisted technical metadata. A connected state closes stale connection alerts, but scheduled validation failures require successful validation. Superseded or restarted observations are closed with an explicit reason, not marked as verified recovery. History is retained locally according to audit retention (up to 500 records), starting with this version; the minute-based monitor may miss brief transitions. Exact upstream payloads are not retained. Analyze with Doctor pre-fills incident context for the selected account; an OpenRouter request still requires BYOK configuration and explicit consent.

Webhook statistics: select 24 hours, 7 days, 30 days or 90 days. Counts are selected-account aggregates; webhook delivery counts are per destination.

### Database backup and restore

Download database creates a consistent SQLite snapshot of the selected profile. It includes private messages, delivery history and may include cached private media, but not session keys/cookies. Store securely. Restore into separate archived profile imports a valid database history into a new archive, maximum 64 MiB; it does not overwrite active profiles, restore sessions/cursors, or resume old pending deliveries.

### Maintenance

External connection alerts: set a separate signed alert webhook URL, optional new secret, reveal current secret explicitly, and Send test. Scheduled database backup: set 0 to disable or 6–168 hours, retain 1–14 snapshots per profile. Create snapshot now runs an on-demand private snapshot (up to 256 MiB). Save maintenance settings commits both configurations. Download listed snapshots securely.

### Hosting & updates

Enter a public HTTPS hostname and Generate deployment instructions for the supported proxy deployment. The dashboard does not modify DNS, install TLS, control Docker, execute arbitrary shell commands or expose a Docker socket. Follow [host maintenance](HOST-MAINTENANCE.md) for encrypted full backup, restoration, current source builds or digest-pinned update and rollback. Existing GHCR previews are historical if not published by your own verified pipeline.

### Dashboard users, integration API keys and audit log

Create a restricted dashboard account with a profile and role (viewer or operator). Copy the generated password once and store it securely. Viewer has read-oriented access; operator can perform permitted messaging actions. Neither is an administrator or allowed to configure Doctor/webhooks. Revoke unused accounts. The administrator Basic Auth remains separately configured.

Create a profile-bound integration API key. The dashboard scope selector offers **Read only**, **Read + send**, **Social management**, and **Comment DM only (write)**. Read permits baseline reads; send additionally permits existing-chat and single-recipient DMs, username lookup and send-status lookup. Social additionally permits explicit social mutations and publisher controls. Comment is limited to the observed web-commerce comment-DM write route and does not permit general DM sends. `POST /app/keys` also accepts the unified `chatbot` scope, which combines send and comment-DM write permissions while excluding social mutations and administration. Copy the token once; it is stored as a hash. Use `Authorization: Bearer` with permitted endpoints and revoke unused tokens immediately.

Audit log contains bounded operation category, profile, status and timestamps; it is not a raw traffic log or proof that every requested mutation succeeded. Retention is configurable under Session monitoring.

## Repair Center

Open **More → Repair Center** as an administrator. It combines guided checks, protocol health and optional automatic maintenance without exposing raw technical details by default.

- **Autopilot** has simplified **Turn on Autopilot**, **Check now**, **Refresh** and summary controls. Turning it on enables monitoring, supported read-only repair and limited own-profile browser checks for the selected account. **Advanced settings** holds pause/resume, individual read-repair/Doctor/capture switches, thresholds, sweep/capture/retention/cooldown/canary fields, pending-job cancellation and rollback. **Enable shared updates** is separate and requires the configured GitHub credential and consent. Failure to configure shared updates does not disable local maintenance. See [Autopilot](AUTOPILOT.md).
- **Live protocol health** lists applied fixes, issues to review and possible read-only fixes in feature language. Technical counters and validation detail are collapsed. A fix is applied only after its real read validation passes and can be undone with rollback.
- **Feature check** shows the 26 guided flows. Select the feature, follow the steps in the opened Instagram window and finish the check. The description does not restrict recorded traffic to only that activity. Use test content and consenting recipients; sending, deletion and other writes are never replayed by automatic repair. See [Repair Center guide](REPAIR-GUIDE.md).
- **Validated protocol updates** shows applied fixes and pending candidates. Choose **Check & apply** only for a candidate you want validated; optional owned-post target or saved publication receipt helps post validation. Rollback restores the prior validated read contract or compiled default.

Technical coverage, operation policy, fixture attestations, incidents, repair jobs and audit stay available under collapsed sections for developers. A saved check, green health counter or accepted read contract is not proof that every live operation works.

## Doctor

Doctor is optional, administrator-only and read-only with respect to gateway actions. Run diagnostics checks the selected profile's connection state, saved-session metadata, database connectivity, recent webhook counts, available resource metrics and the latest observed in-process media failure. It is not a full integrity check or live media upload test. Expand Diagnostic evidence to inspect the metadata.

For AI analysis:

1. Obtain your own OpenRouter key. Enable AI analysis, enter the key and choose openrouter/free or a model ending in :free. Refresh free models loads the public catalog.
2. Set the local request limit (1–1000 per rolling 24 hours; default 50). A separate ten-per-minute local cap applies. Local counters reset on restart; provider limits still apply.
3. Save settings, then Test key to verify account access. It does not guarantee model availability.
4. Ask Doctor an optional troubleshooting question, consent to send diagnostic metadata and question, then Analyze with AI. Consent is required for each request.
5. Review the plain-text analysis as suggestions, not confirmed actions. Remove key disables AI and removes the configured credential.

Keys are encrypted in local storage; protect the data directory and its encryption key together. Do not put credentials, private DM text or personal information in questions. The system does not automatically send DM contents to OpenRouter, send replies, run commands, perform paid fallback, or change gateway configuration. AI/provider errors do not stop the gateway. See [Doctor reference](DOCTOR.md).

## Troubleshooting and safe updates

- HTTP 401: verify Basic Auth or token. HTTP 403: verify role, profile, API-key scope and permitted host. HTTP 409: check connection, active session operation or idempotency payload.
- HTTP 202 on an idempotent text send: the recorded attempt is still in progress; reuse the same key and payload. A 502/timeout may be unknown—inspect Instagram and local status rather than sending again.
- Media rejection: inspect the reported stage/code and actual Instagram conversation before retrying. Do not infer success or failure solely from an ambiguous response.
- Rate limited, expired or protocol incompatible: stop affected automation, inspect status and complete authorized login if necessary. Do not repeatedly retry or bypass restrictions.
- Webhook delivery failure: test saved destinations, check receiver response/signature, inspect Events and queue diagnostics, and retry only with deduplication.
- AI errors: check configured key, free model, consent, provider availability and local quota.
- Preserve the private data directory during source updates. Stop the running process before pulling and restarting. There is no hosted CI or automatic image release in this checkout; build the current checkout locally and never publish data, cookies, secrets or raw journals.

Read [Troubleshooting](TROUBLESHOOTING.md), [Host maintenance](HOST-MAINTENANCE.md) and [Live acceptance](LIVE-ACCEPTANCE.md) before production use.

## Incoming media

Open **Media** directly from the More chooser, select the Instagram account, configure auto-download, media types, maximum file size, per-profile cache quota and retention, then Save media settings. Auto-download is off by default. Authorized integrations can request allowed attachments on demand. Clear media cache removes cached binaries, not message metadata or existing backups. See [API reference](API.md#incoming-media-and-normalized-message-context-schema-v2) for payloads, replies, links, lookup and authenticated download. No AI is run by the media gateway.

## Social workspace (development preview)

Use the top-level Stories, Notes and Publisher entries or the Instagram/Instagram-administration actions under **More**. The views cover Stories, Feed, Reels, Publisher, Comments, Instagram notifications, Profiles, Saved, Stickers, Activity, Notes and optional Meta adapter. Load manually; use an exact username, numeric IDs or a supported permalink as appropriate. Inbox shared-content buttons resolve journaled shares. Configure a professional Meta token for official publishing, or use the experimental web-session publisher from the connected account. See [API reference](API.md#social-workspace-development-preview) for limits and setup.

### Compact navigation and alerts

Stories loads the available tray automatically with username cards. Feed/Reels accepts a username or content permalink. Profile results provide direct post/story shortcuts. Native shares select a loaded DM conversation. Meta settings are optional; personal publishing is a manual Instagram browser handoff. Alert filters are compact with Active, Resolved and All states; error/warning severity remains independently colored. The **Activity** tab is local dashboard notification history; **Connection incidents** is a separate admin-only tab in the same Alerts panel. History stays in this browser and is not a server audit log.

### Shared media playback

Closing a shared-content dialog (Close, Escape, chat/page change, or page navigation) pauses audio/video, releases their sources and discards stale pending responses. Opening another shared item starts fresh. Social media players pause other Social/shared players when playback begins; switching views stops discarded players. Refresh does not persist playback. Browser fixtures test synthetic audio playback and verify that detached players are paused and released after both Close and Escape.

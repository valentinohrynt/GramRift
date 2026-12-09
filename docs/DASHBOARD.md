# GramRift dashboard guide

GramRift is a self-hosted, experimental Instagram Direct Messaging gateway. The dashboard manages authorized accounts and integrations; it is not an autonomous chatbot. All ten primary pages are in the black top navigation. The interface has a fixed light theme, with a compact gray workspace, white cards, and right-side detail panels on desktop. On mobile, navigation wraps and detail panels fill the viewport.

[Quick start](../README.md#quick-start) · [API reference](API.md) · [Configuration](CONFIGURATION.md) · [Troubleshooting](TROUBLESHOOTING.md)

## Getting started and navigation

1. Start the Go gateway or Docker container as described in the README.
2. Open http://127.0.0.1:18743 and authenticate with the configured administrator Basic Auth credentials. The default admin/admin is for local development only; change it before allowing remote access.
3. In Overview, click Connect Instagram and complete login and any verification in Chrome yourself. Remote-browser deployments provide an Open remote browser link; keep noVNC private and use an SSH tunnel.
4. Wait until the connection badge reads CONNECTED. A healthy HTTP process does not imply Instagram is connected.
5. Select the active account from the account selector in the top bar. Inbox, events, diagnostics and per-account webhook settings use that profile. Switching profiles reloads the dashboard.
6. Use Search conversations above the workspace; Enter opens Inbox and performs a bounded inbox search. Docs opens the published guide.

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
| Open remote browser | Available for configured remote-browser deployments; use private tunnel. |
| Reconnect | Starts with the saved session if possible. |
| Disconnect / cancel | Stops the active connection or cancels login; does not delete saved session. |
| Session details | Displays saved session metadata. No raw cookies are exposed. |
| Validate session | Checks the current authenticated session upstream. |
| Remove local session | Removes locally saved credentials/browser profile after disconnection. Re-login required. |

The account ID, saved status, authentication time, recorded cookie expiry and last validation time are informational. A future cookie expiry is not a guarantee of a usable session.

### Webhook and REST API shortcuts

Configure webhook opens the dedicated Webhooks page for the selected account. Test webhook sends a test to saved destinations. Swagger UI opens the local interactive API documentation. The release and live-test links provide deployment and acceptance context.

### Protocol health

Refresh displays transport, profile version, state, cursor, observed and unhandled delta counts, reconnects, last-ready and last-delta timestamps. Unknown event types are not necessarily failures; an idle inbox is not evidence of failure.

Messaging transport offers DGW (default), Iris/MQTT (experimental) and DGW with Iris fallback. Disconnect before changing transport. Do not use fallback to bypass restrictions. Save transport applies the selection. Server-wide auto-read is experimental, marks fresh incoming messages only with known identifiers, and pauses on an error. Auto recovery checks up to five recent conversations, twenty messages each, within ten minutes following interruption; recovered events may be delivered to webhooks, but no DMs are sent. Save each setting explicitly.

Advanced protocol registry: Load registry, inspect document identifiers, Save registry only with verified protocol evidence, or Reset defaults. Disconnect first. See [protocol maintenance](PROTOCOL.md).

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
| Seen | Refresh available exact-ID read receipts. |
| Read | Explicitly mark eligible conversation read. |
| Mute | Mute or unmute a supported conversation. |
| Check sync | Compare recent messages with the event journal; inspect the sync report. |
| Media & links | View media and links in currently loaded history only; remote links may expire. |
| Chat preferences | Browser-local visible-chat auto-read and optional experimental Iris auto-typing. |

Group + creates an eligible group. Group management allows rename, add/remove participant, promote/demote, nickname and nickname permissions (Everyone, People I follow, Only me), subject to permissions and the correct identifiers. No unsupported action is guaranteed by the UI.

Chat preferences do not change Instagram privacy settings. Visible-chat auto-read is distinct from server-wide auto-read. Automatic typing is disabled by default and stops for the page after upstream failure. There is no native mark-unread mutation or last-active/presence support.

## Accounts

Accounts lists independent Instagram profiles. Add account creates a named local profile. Open account selects it; use Overview to connect. Each additional profile has its own session, journal database and webhook settings. Do not connect the same Instagram account to multiple profiles.

For additional profiles, Account settings includes label, reconnect on startup, webhook URLs, signing secret, event selection and outgoing-event inclusion. Save account settings commits changes. The dedicated Webhooks page offers the same delivery configuration directly.

Archive requires an appropriate inactive additional profile; its session and journal are retained. Restore reopens an archived profile. Delete permanently is available only for archived additional profiles and requires the exact profile ID as confirmation. It removes local profile data; back up first. The default profile is the storage anchor and cannot be deleted in this way.

## Webhooks

Select the account at the top, then open Webhooks directly. Configured means at least one destination is saved, not that every receiver is healthy.

1. Enter up to eight destination URLs, one per line. HTTPS or loopback HTTP only. Clearing all URLs disables delivery.
2. Leave New signing secret blank to retain the saved secret. Generate secret creates a random value; Show saved secret is an explicit admin operation. Store the same secret at the receiver and never publish it.
3. Select at least one event; Select all selects all supported event classes. Include outgoing messages enables applicable outgoing events.
4. Save webhook; changes take effect immediately without a gateway restart. Pending deliveries are not redirected to a new URL.
5. Test saved webhook sends a test to the saved destinations and displays each result. Save new URLs before testing.
6. Delivery history opens Events. Reload discards unsaved edits and fetches current configuration.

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

Delivery is at least once: verify HMAC using the documented signing contract and deduplicate at the receiver. Each destination has its own delivery status and retry history. Use the [webhook/API reference](API.md) for exact headers, event schema and receiver integration. Never assume delivery just because the gateway recorded an event.

For default-profile settings the same configuration is also exposed in Settings; for additional profiles it is exposed in Accounts. The dedicated page is the recommended entry point.

## Events

The journal displays recent events, timestamp and delivery state. Expand destination details to inspect delivery state and attempts per receiver. Raw event journal shows the underlying records and can contain private message data: do not paste it into a public issue. Retry is offered for failed/dead deliveries where permitted. Retry may cause duplicate delivery; receiver deduplication is essential. Use Operations for aggregated statistics over longer periods.

## API Explorer

Select an endpoint, fill the displayed path/query parameters and JSON body where applicable, then Execute request. Inspect status and response. This is a real authenticated request, not a mock; write operations may send messages or modify configuration. Use a controlled account and confirm recipient IDs before executing mutations. OpenAPI JSON and Swagger UI provide the detailed local contract.

Authentication: administrator Basic Auth, or scoped Bearer keys for integration endpoints. Set X-GramRift-Profile for the intended account; restricted credentials enforce their assigned profile. Preserve all Instagram identifiers as strings; thread ID, FBID, thread key, message ID and Iris item ID are not interchangeable. See [API](API.md) for endpoint details, identifiers and examples.

## Settings

Gateway & server: choose a loopback host, port (1024–65535) and dashboard availability. Host, port and UI changes take effect after restart. Disabling the UI requires REST API or local recovery to re-enable it.

Dashboard & API authentication: Current users lists configured administrator names. Enter new username:password pairs, comma-separated, only when changing credentials; leave blank otherwise. Reauthenticate after a credential change. Use a strong unique password.

Instagram connection: optional Chrome executable path applies to next login; reconnect on startup uses saved sessions. Existing sessions are not disconnected by browser-path changes.

Default account webhook: the same URL, signing, subscription, outgoing and test controls remain available for compatibility. Prefer the top-level Webhooks page. Save settings commits changes; Discard changes reloads persisted values. Persisted settings override bootstrap environment variables; see [configuration](CONFIGURATION.md). The dashboard uses a fixed reference theme; no theme switch or color picker is supported.

## Operations

### Server metrics and monitoring

Server metrics reports available OS/architecture, CPU count, memory, uptime, process/runtime and storage counters. Platform-specific metrics may be unavailable; Go heap is not total system RAM. Storage size is cached and can be partial. Refresh reloads the panels.

Session monitoring: choose validation interval (0 disables; otherwise 15–1440 minutes) and audit retention (1–168 hours), then Save monitoring. Checks use an existing authenticated session, not automatic login or bypass of restrictions. Connection alerts show observed state changes and failures. Open **Alerts** next to the conversation search, click the active-alert banner, or select View alert history under Operations. Filter Active, Resolved / closed, or All. Each incident shows category, severity, account, observation time, fixed explanation, recommended checks, and allowlisted technical metadata. A connected state closes stale connection alerts, but scheduled validation failures require successful validation. Superseded or restarted observations are closed with an explicit reason, not marked as verified recovery. History is retained locally according to audit retention (up to 500 records), starting with this version; the minute-based monitor may miss brief transitions. Exact upstream payloads are not retained. Analyze with Doctor pre-fills incident context for the selected account; an OpenRouter request still requires BYOK configuration and explicit consent.

Webhook statistics: select 24 hours, 7 days, 30 days or 90 days. Counts are selected-account aggregates; webhook delivery counts are per destination.

### Database backup and restore

Download database creates a consistent SQLite snapshot of the selected profile. It includes private messages and delivery history, but not session keys/cookies. Store securely. Restore into separate archived profile imports a valid database history into a new archive, maximum 64 MiB; it does not overwrite active profiles, restore sessions/cursors, or resume old pending deliveries.

### Maintenance

External connection alerts: set a separate signed alert webhook URL, optional new secret, reveal current secret explicitly, and Send test. Scheduled database backup: set 0 to disable or 6–168 hours, retain 1–14 snapshots per profile. Create snapshot now runs an on-demand private snapshot (up to 256 MiB). Save maintenance settings commits both configurations. Download listed snapshots securely.

### Hosting & updates

Enter a public HTTPS hostname and Generate deployment instructions for the supported proxy deployment. The dashboard does not modify DNS, install TLS, control Docker, execute arbitrary shell commands or expose a Docker socket. Follow [host maintenance](HOST-MAINTENANCE.md) for encrypted full backup, restoration, digest-pinned update and rollback.

### Dashboard users, integration API keys and audit log

Create a restricted dashboard account with a profile and role (viewer or operator). Copy the generated password once and store it securely. Viewer has read-oriented access; operator can perform permitted messaging actions. Neither is an administrator or allowed to configure Doctor/webhooks. Revoke unused accounts. The administrator Basic Auth remains separately configured.

Create a profile-bound integration API key with Read or Read + Send scope. Copy the generated token once; it is not shown again. Use Authorization: Bearer with permitted endpoints; these tokens cannot administer settings or sessions. Revoke compromised tokens immediately.

Audit log contains bounded operation category, profile, status and timestamps; it is not a raw traffic log or proof that every requested mutation succeeded. Retention is configurable under Session monitoring.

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

- HTTP 401: verify Basic Auth or token. HTTP 403: verify role, profile and permitted host. HTTP 409: check connection or active session operation.
- Media rejection: inspect the reported stage/code and actual Instagram conversation before retrying. Do not infer success or failure solely from an ambiguous response.
- Rate limited, expired or protocol incompatible: stop affected automation, inspect status and complete authorized login if necessary. Do not repeatedly retry or bypass restrictions.
- Webhook delivery failure: test saved destinations, check receiver response/signature, inspect Events and retry only with deduplication.
- AI errors: check configured key, free model, consent, provider availability and local quota.
- Preserve the private data directory during source updates. Stop the running process before pulling and restarting. Never publish data, cookies, secrets or raw journals.

Read [Troubleshooting](TROUBLESHOOTING.md), [Host maintenance](HOST-MAINTENANCE.md) and [Live acceptance](LIVE-ACCEPTANCE.md) before production use.

## Incoming media

Open **Media** directly from the top navigation, select the Instagram account, configure auto-download, media types, maximum file size, per-profile cache quota and retention, then Save media settings. Auto-download is off by default. Authorized integrations can request allowed attachments on demand. Clear media cache removes cached binaries, not message metadata or existing backups. See [API reference](API.md#incoming-media-and-normalized-message-context-schema-v2) for payloads, replies, links, lookup and authenticated download. No AI is run by the media gateway.

## Social workspace (development preview)

Open Social from the top navigation. Tabs cover Stories, Feed, Reels, Publisher, Comments, Notifications, Profiles and Meta settings. Load manually; use exact username, numeric IDs or supported permalink as appropriate. Inbox shared-content buttons resolve journaled shares. Configure a professional Meta token for publishing, then create a draft or approve and queue a scheduled job. See [API reference](API.md#social-workspace-development-preview) for limits and setup.

### Compact Social and alerts

Stories loads the available tray automatically, with username cards. Feed/Reels accepts a username or content permalink. Profile results have direct post/story shortcuts. Native shares select a loaded DM conversation. Meta settings are optional; the personal publisher opens Instagram for manual creation. Alert filters are compact with green Active, blue Resolved and neutral All; error/warning severity remains independently colored.

### Shared media playback

Closing a shared-content dialog (Close, Escape, chat/page change, or page navigation) pauses audio/video, releases their sources and discards stale pending responses. Opening another shared item starts fresh. Social media players pause other Social/shared players when playback begins; switching Social tabs stops discarded players. Refresh does not persist playback. The responsive suite tests actual synthetic audio playback and verifies that detached players are paused and released after both Close and Escape.

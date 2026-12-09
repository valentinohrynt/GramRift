# REST API (experimental)

Base URL: http://127.0.0.1:18743. All routes except /health use HTTP Basic Authentication with APP_BASIC_AUTH (local default admin:admin). The dashboard uses the same credentials. Existing /api/v1 paths remain aliases; old Bearer authentication is removed.

| Method | Path | Behavior |
|---|---|---|
| GET | /app/status | Connection state |
| GET | /app/info | Gateway and webhook configuration summary |
| POST | /app/login | Launch browser, return 202 while waiting |
| POST | /app/reconnect | Reconnect saved session |
| POST | /app/disconnect | Disconnect or cancel login |
| GET | /chats | First inbox page |
| GET | /chat/{key}/messages | Thread detail, using Instagram thread key |
| POST | /send/message | Send text to an existing Instagram thread FBID |
| GET | /app/events | Recent events and delivery states |
| POST | /app/webhook/test | Send a synthetic test event |
| GET | /app/settings | Read settings without credentials or secret |
| PUT | /app/settings | Validate and persist full settings object; blank secret/auth preserve existing values |
| POST | /app/settings/webhook-secret | Explicit authenticated reveal of current signing secret |

Example (PowerShell):

    curl.exe -u admin:admin http://127.0.0.1:18743/app/status

Send JSON to /send/message: {"chat_id":"THREAD_FBID","message":"Hello","reply_to_message_id":""}. Legacy thread_fbid/text fields are also accepted. Instagram identifiers are not WhatsApp JIDs or phone numbers. A 502 on send may mean an ambiguous outcome: inspect the thread before retrying. Inbox and thread detail remain experimental raw responses. Only one account and one webhook destination are supported.

## Webhook

Use dashboard Settings to configure the HTTPS or local HTTP webhook endpoint. Before the first UI save, .env can also seed INSTAGRAM_WEBHOOK. Optional INSTAGRAM_WEBHOOK_SECRET must contain at least 32 characters. If unset when enabling webhook, a random key is generated and persisted locally. UI settings override initial environment values. Legacy GRAMRIFT_WEBHOOK_URL / GRAMRIFT_WEBHOOK_SECRET variables remain accepted.

INSTAGRAM_WEBHOOK_EVENTS controls message, message.deleted and stream.resnapshot. INSTAGRAM_WEBHOOK_INCLUDE_OUTGOING defaults to false. A synthetic webhook.test event is sent only by the explicit test action.

Public payload example:

    {"event":"message","device_id":"123","session_id":"default","event_id":"123:message.received:456","payload":{"id":"456","chat_id":"789","from":"321","is_from_me":false,"body":"Hello","timestamp":"2026-12-08T12:00:00Z"}}

Verify X-Hub-Signature-256 = "sha256=" + hex(HMAC-SHA256(secret, exact HTTP body)). X-GramRift-Event-ID is the stable delivery ID for deduplication. A successful 2xx acknowledges delivery. Durable at-least-once retries, up to 10 attempts, with dead-letter status. Filtered events remain journaled but are not delivered. Changing a webhook URL does not forward existing events to the new destination. Existing custom signature/envelope consumers must migrate to this format. Settings changes affect future deliveries; an in-flight request may finish. Server host/port/UI changes require restart. For PUT /app/settings use host, port, basic_auth, ui_enabled, chrome, auto_reconnect, webhook_url, webhook_secret, webhook_events (array), include_outgoing. Auth/secret are write-only unless the explicit webhook secret reveal endpoint is called.

No guarantee of protocol completeness; recovery after a resnapshot may have gaps. No E2EE support. Not a drop-in WhatsApp API replacement.

## Development endpoints (experimental)

- GET /app/session: non-secret session metadata.
- POST /app/session/validate: validate connected session with a read-only inbox request.
- DELETE /app/session: remove local session and Chromium profile after disconnect; does not revoke the server session.
- GET /chats/page?mailbox_id=...&cursor=...: older inbox entries.
- GET /chat/{fbid}/history?cursor=...: older messages.
- POST /app/events/{id}/retry: requeue a dead delivery for the current account and matching destination.

Pagination needs live testing; the underlying protocol is not a stable API.

- POST /send/media: multipart file (up to 24 MiB), thread_fbid, optional voice=true for M4A and reply_to_message_id. Captions are not supported; send separately. Experimental.
- POST /chat/read: JSON chat_id and message_id.
- POST /chat/mute: JSON thread_fbid and seconds (-1, 0, 28800 or 86400).

GET /openapi.json serves the embedded OpenAPI specification. The dashboard includes a local API Explorer (not Swagger UI). GET /ws/events upgrades to an authenticated WebSocket; optional `after` is a decimal journal cursor, and omitted means start at the latest event. Messages contain a string cursor and internal journal event. Reconnect with the last cursor to replay; clients must deduplicate. Account changes close the stream. WebSocket event delivery is limited to events that reached the journal.

### Account profiles

GET /app/profiles lists local profiles. POST /app/profiles with {"label":"Shop"} creates an independent profile. Select it with X-GramRift-Profile (default omitted), then use the same login, chat, send and event endpoints. For WebSocket clients use ?profile=ID or the header. Each additional profile has its own database, browser profile, session key and webhook settings. GET/PUT /app/profile/settings manages label, webhook_url, webhook_secret, webhook_events, include_outgoing and auto_reconnect for a non-default profile. POST /app/profile/webhook-secret explicitly reveals its signing secret. Global gateway settings and default webhook remain in /app/settings. All profiles are administered by the same Basic Auth users. No profile deletion or account-level authorization yet. Do not connect the same Instagram account to multiple profiles.

### Multiple webhook destinations

The webhook_url setting accepts comma- or newline-separated URLs (up to eight distinct URLs per profile). Each event snapshots the destinations when first inserted; the delivery queue has one row per event and URL. Existing single-target deliveries migrate without losing retry status. GET /app/events includes per-destination status in delivery.destinations. Retry requeues failed deliveries for currently configured URLs only. POST /app/webhook/test returns individual destination results plus aggregate status. Each profile uses one signing secret for its destinations.

GET /app/diagnostics returns metadata-only DGW health telemetry for the selected profile. Counters reset when starting a session. Unhandled deltas may represent unrelated events; this is an observation metric, not proof of incompatibility. The microphone recorder uses the existing multipart /send/media endpoint with voice=true and M4A audio.

GET/PUT /app/transport selects dgw, iris or auto for the selected profile. Change while disconnected. POST /chat/iris-action accepts chat_id plus action typing (active boolean), reaction (known Iris item_id and emoji; empty removes), or share (numeric media_id and is_clip). Only available with Iris subscribed. No automatic mutation retries. The fallback channel can receive partial data and cursor transitions may create gaps or duplicates; validate against the Instagram inbox.

GET /chat/{key}/reconcile?minutes=30 performs a read-only comparison of the latest 20 history entries against message event IDs for the selected account. It returns checked, observed, uncomparable and not_observed. No events are generated, no cursor changes, and different transport IDs or old history can create false positives. GET /app/deployment reports whether the optional loopback-only remote viewer was configured.

POST /chat/message-action accepts action edit, unsend or reaction, chat_id, message_id (GraphQL mid), text or emoji. POST /send/forward-text accepts source_chat_id, destination_chat_id, text and is_from_me. POST /chat/group-action supports create (recipient_ids containing messaging FBIDs), rename (thread_id/title), add/remove (thread_id/user_id). These are experimental observed web schemas; no automatic mutation retries. Non-null responses without an explicit confirmation are labelled response_received and verification_required.

GET /chats/requests?cursor=... reads pending inbox using the current web session; POST /chat/request/approve with thread_id accepts a single request only after explicit action. These web endpoints are experimental. GET /chat/{thread}/receipts returns the upstream last_seen_at item IDs per participant. UI marks only exact matching message IDs; no inference about earlier messages or realtime receipt event delivery. Unsupported endpoints fail rather than retry with a different device identity.

POST /chat/request/decline hides one pending request. POST /send/native-share accepts thread_id, kind (story or sticker), media_id (numeric story/cutout ID). POST /send/forward-media accepts source_chat_id, destination_chat_id (FBIDs), attachment_id, is_from_me. Experimental and only for known attachment IDs; no server-side URL download.

DELETE /app/profiles/{id} with confirmation equal to the exact archived profile UUID permanently deletes that additional profile's local data. Group action now supports promote/demote (thread_id, long_id, user_id messaging FBID), nickname (long_id, user_id, title), nickname-permission (long_id, permission). Group authorization is enforced upstream; admin mutation checks live membership. /swagger/ serves locally vendored official Swagger UI.

Optional webhook event filters: message.reaction, message.edited, chat.typing, message.read. DGW recognizes observed create/delete reaction and mark-read deltas; Iris recognizes individual reactions, exact item text replacement, last-seen and activity-indicator patches. Not every transport provides every event. Events carry source and thread_fbid; only explicitly supplied identifiers are included. Unknown schemas are not fabricated. Live testing required.

GET/PUT /app/recovery controls opt-in bounded history recovery. Recovered message events have source=history_recovery and recovered=true. The journal deduplicates exact message/item aliases within an account. Diagnostic metadata reports the most recent attempt; counts are candidates inserted or raced with realtime observations, not proof of total recovery.

PNG, JPEG and WebP inputs to /send/media are decoded and re-encoded as JPEG before attachment upload. Maximum 32 megapixels decoded; longest edge 2048px. GIFs and audio/video are not converted. No automatic retry on upstream rejection.

Server operations: GET/PUT /app/operations (health_minutes 0 or 15–1440, log_hours 1–168), GET /app/audit, GET /app/statistics?days=7 (1–90), GET /app/backup/database (private SQLite snapshot), GET/POST /app/keys (label, profile, scope read or send), DELETE /app/keys/{id}. All administration endpoints require Basic Auth. Integration keys use Authorization: Bearer gr_...; keys cannot access administration, change profile, or invoke session operations. Retain the token at creation; it is not returned later.

GET /app/alerts lists current in-memory connection/validation alerts for active profiles. POST /app/backup/import takes multipart file and label and restores journal history into a new archived profile, never overwriting an existing database. Pending deliveries are skipped; no session or cursor is imported. Admin Basic Auth required.

GET/PUT /app/maintenance controls alert_url, alert_secret, backup_hours, keep. POST /app/maintenance/alert-secret reveals the configured secret; POST /app/maintenance/test-alert sends session.alert with state TEST. GET/POST /app/maintenance/backups lists or creates snapshots for the selected profile; GET /app/maintenance/backups/{name} downloads one. Admin Basic Auth required.

GET /app/access reports dashboard role. GET/POST /app/operators and DELETE /app/operators/{name} manage restricted Basic Auth users (admin only). Roles viewer and operator are bound to one profile; the server enforces the allowlist independently of frontend visibility. Generated password is returned once.

GET /app/hosting reports configured public URL, local listen address and remote browser availability (admin only). Public HTTPS is startup-only via APP_PUBLIC_URL; the exact host and loopback proxy peer are checked and administrator passwords must be at least 16 characters.

The UI consumes existing message.read/message.reaction/message.edited/chat.typing journal events. Automatic read uses /chat/read on visible open conversations with a known mid ID; automatic typing uses /chat/iris-action only when Iris is ready and the user opts in. These are browser-local preferences, not server-wide automation or Instagram privacy toggles.

GET/PUT /app/auto-read (admin, selected profile) controls opt-in server auto-read. Payload {"enabled":true}. The optional `message.unread` webhook reports an observed mark-unread delta, not a read receipt or a native mark-unread mutation.

# REST API and webhook reference (experimental)

[Back to README](../README.md) · [Configuration](CONFIGURATION.md)

Base URL: `http://127.0.0.1:18743`. Interactive reference: `/swagger/` (vendored Swagger UI); specification: `/openapi.json`. Existing `/api/v1` routes remain aliases for the original core operations.

## Authentication

`GET /health` is unauthenticated (process health only). Administrator routes use HTTP Basic Auth configured by `APP_BASIC_AUTH`. Restricted Basic Auth dashboard users are scoped to one profile and role. Integration keys created in Operations use `Authorization: Bearer gr_...` and are profile-bound. The dashboard scope selector offers `read`, `send`, `social` and `comment`; `POST /app/keys` also accepts the unified `chatbot` scope.

| Scope | Additional authority |
| --- | --- |
| `read` | Baseline read endpoints: chats/history, status, events/event feed and metadata. It cannot send. |
| `send` | Adds existing-chat text/media, idempotent retry journal, `GET /send/message/status`, exact username lookup, explicit single-recipient text through `/send/new`, read receipts and typing. Existing send keys gained the username/new-DM/status permissions without changing profile binding. |
| `social` | Adds explicit social actions and publisher-job control plus consent-gated comment-to-DM write routes. It is not a general DM send key. |
| `comment` | Adds only the write route for sending an ordinary DM to an observed commenter who explicitly requested contact. It cannot read general chats or send other DMs. |
| `chatbot` | Combines the DM and comment-DM write capabilities (`send_text`, `send_new`, `send_media`, `typing`, `read_receipts`, `comment_dm`) and exact username lookup, without social mutations or administration. |

No API key can administer sessions, settings or accounts. Use HTTPS or a private SSH tunnel outside the host.

Select the account with `X-GramRift-Profile: PROFILE_UUID`. Omit it for the default account; scoped credentials enforce their own profile. WebSocket clients can also select the profile through the documented query parameter. Keep all credentials server-side.

## Identifiers

| Field | Meaning |
| --- | --- |
| thread_id | Long Instagram conversation ID, used by text send and many chat actions |
| thread_fbid | Numeric messaging FBID, used by media send and history pagination |
| thread_key | Thread detail lookup key; not a substitute for thread_id |
| message_id | GraphQL message ID (often mid.*) |
| item_id | Iris/direct item ID, may differ from message_id |
| recipient_id | Confirmed user ID returned by username lookup |
| attachment_id | Known attachment FBID, required for media forwarding |

Preserve IDs as strings, including large numeric IDs. Inspect actual inbox responses; the dashboard uses long thread_id for text when present, falling back to FBID, and thread_key for detail. Never guess IDs or substitute a username/phone number.

Live Instagram web message IDs often contain `$` (for example `mid.$cAEAY...`). Legacy consumers such as Karat validate message IDs against `^[A-Za-z0-9_:.\-]{1,191}$`, while ChiChi accepts printable ASCII up to 191 characters and requires quoting only for `mid.*` IDs. To stay compatible with both without changing upstream behavior, webhook message payloads and message-returning send/status APIs expose a stable reversible public alias `mid.grt1.<base64url(upstream-id)>` only when the upstream ID does not satisfy that legacy character set. Already-compatible IDs (such as `mid.123` and test fixtures) are unchanged. The alias is opaque to clients and remains within 191 characters for upstream IDs up to 135 bytes; GramRift stores and submits the original upstream ID internally. All inbound message-ID inputs (`reply_to_message_id`, `/chat/read` `message_id`, `/chat/message-action` `message_id`, `/messages/{id}`, `/social/shared/{id}`) accept either the public alias or the original ID. Both Karat's regex and ChiChi's `mid.*` quote rule accept the alias; replies and quoted replies are translated back before reaching Instagram. Non-message identifiers (attachments, comments, media, threads, recipients) are not transformed.

## Core endpoints

| Method | Path | Behavior |
| --- | --- | --- |
| GET | /health | Process liveness |
| GET | /app/status | Connection state |
| GET | /app/info | Gateway and webhook summary |
| POST | /app/login | Launch interactive browser, return 202 |
| POST | /app/reconnect | Reconnect saved session |
| POST | /app/disconnect | Disconnect or cancel login |
| GET | /chats | First inbox page |
| GET | /chat/{key}/messages | Thread detail |
| POST | /send/message | Send text to existing conversation |
| GET | /app/events | Recent events and delivery states |
| POST | /app/webhook/test | Synthetic test event |
| GET | /app/settings | Settings without credentials/secret |
| PUT | /app/settings | Validate and persist full settings |
| POST | /app/settings/webhook-secret | Explicit reveal of current signing secret |

~~~bash
curl -u admin http://127.0.0.1:18743/app/status
curl -u admin http://127.0.0.1:18743/chats
curl -u admin http://127.0.0.1:18743/send/message \
  -H 'Content-Type: application/json' \
  -d '{"chat_id":"YOUR_THREAD_ID","message":"Hello","reply_to_message_id":""}'
~~~

Legacy thread_fbid/text fields are accepted for text send. Text is limited to 10,000 bytes. Use GET /user/{username} to resolve a recipient before POST /send/new with username, recipient_id and message. A 502 or timeout can indicate an ambiguous outcome; inspect Instagram before retrying. 400 means invalid input, 401 authentication failure, 403 denied access, 409 state conflict; 5xx indicates gateway or upstream failure. Do not infer delivery from HTTP acknowledgement alone.

### Retrying a text send

Select the account in **Operations**, create a **Read + Send** key, and set `GRAMRIFT_API_KEY` in your integration. List conversations with `GET /chats` using that key. Use the conversation's long `thread_id` as `chat_id` when available. The key automatically selects its profile.

~~~bash
curl http://127.0.0.1:18743/send/message \
  -H "Authorization: Bearer $GRAMRIFT_API_KEY" \
  -H 'Idempotency-Key: order-4827-reply' \
  -H 'Content-Type: application/json' \
  -d '{"chat_id":"YOUR_THREAD_ID","message":"Your order is ready."}'
~~~

The optional `Idempotency-Key` header works on `POST /send/message` and `POST /api/v1/messages/text`. Persist a unique key per intended send before the first request. Use 8–128 ASCII letters, digits, periods, underscores, tildes, or hyphens. Retry with the same key, conversation, message, and reply ID.

| HTTP status | Meaning |
| --- | --- |
| 200 | Instagram acknowledged the send, or GramRift matched an outgoing event with the same account, conversation and client context. A replay returns the recorded acknowledgement. |
| 202 | A request with this key is still sending. Check again with the same key and payload. |
| 409 | The key was used with a different payload, or the session is unavailable for a new send. |
| 502 with `outcome_unknown: true` | The send may have reached Instagram. Check the inbox. GramRift retains the key and suppresses another submission, including after a restart. |
| 503 | The journal was unavailable. Repeat the request with the same key. |

Requests without the header retain the existing behavior. The key is scoped to the profile and Instagram account. Acknowledgement is separate from delivery and read receipts.

To check an existing attempt without initiating a send, call `GET /send/message/status?account_id=YOUR_ACCOUNT_ID` with the same `Idempotency-Key` and a send/chatbot-scoped key or administrator credentials for that profile. The response is `200` with `state: "acknowledged"` and `message_id` when confirmed, `202` with `state: "sending"` during the request, or `200` with `state: "unknown"` when unconfirmed. A key absent from the journal returns `404`, and an account mismatch returns `409`. The lookup only reads the local journal, including when the session has a saved identity and is disconnected.

### Media

~~~bash
curl -u admin http://127.0.0.1:18743/send/media \
  -F 'thread_fbid=YOUR_THREAD_FBID' \
  -F 'file=@photo.jpg'
~~~

Optional multipart fields: voice=true (M4A), reply_to_message_id. No captions. File limit 24 MiB, still images normalized to JPEG (see below). Inspect error stage and outcome_unknown before any retry.

`POST /send/media` optionally accepts the same `Idempotency-Key` format as text send. When supplied, GramRift journals the media attempt per profile and Instagram account before upload/send. A matching replay returns the recorded response; a concurrent attempt returns `202` with `state: "sending"`; a different media/thread/reply/voice payload with the same key returns `409`. An upstream send failure with a possibly submitted mutation returns `502` with `outcome_unknown: true` and is retained as `state: "unknown"` across restarts, so replay never resubmits it. A known pre-send upload/preparation failure returns `outcome_unknown: false` and releases the key for an explicit retry. Requests without the header retain the previous stateless behavior.

To inspect a media attempt without sending, call `GET /send/media/status?account_id=YOUR_ACCOUNT_ID` with the same `Idempotency-Key` and a send/chatbot-scoped key or administrator credentials. It returns `200` with `state: "acknowledged"` and `message_id`, `202` with `state: "sending"`, `200` with `state: "unknown"`, `404` when absent, or `409` for an account mismatch. The journal stores only hashes, state, thread and bounded response metadata.

## Webhooks

**Quick setup:** Open Webhooks, select the connected account, paste the receiver URL, and click Save webhook. The signing secret is created automatically when needed; existing secrets and event selections are retained. Test saved webhook is optional. No scoped API key is needed to receive webhook events. REST API clients may use Basic Auth or optional scoped keys. If the receiver verifies HMAC, configure it with the matching secret available under Advanced webhook settings; never disable verification on a public receiver just to simplify setup.

| Event | Meaning |
| --- | --- |
| `message` | Incoming message; outgoing if enabled |
| `message.deleted` | Observed message deletion |
| `message.reaction` | Observed reaction creation/removal |
| `message.edited` | Observed text edit (supported Iris patches) |
| `chat.typing` | Observed typing activity, not online presence |
| `message.read` | Observed read receipt; identifiers may be absent |
| `message.unread` | Observed DGW mark-unread delta |
| `stream.resnapshot` | Possible stream gap / cursor reset |
| `comment.received` | New comment observed by the bounded web watcher or optional Meta callback |
| `webhook.test` | Explicit synthetic test |
| `session.alert` | Separate operations webhook for connection failures/test |


Use dashboard Settings or the dedicated Webhooks page to configure the HTTPS or local HTTP endpoint. Before the first UI save, .env can also seed INSTAGRAM_WEBHOOK. Optional INSTAGRAM_WEBHOOK_SECRET must contain at least 32 characters. If unset when enabling webhook, a random key is generated and persisted locally. UI settings override initial environment values. Legacy GRAMRIFT_WEBHOOK_URL / GRAMRIFT_WEBHOOK_SECRET variables remain accepted.

INSTAGRAM_WEBHOOK_EVENTS selects comma-separated filters: message, message.deleted, stream.resnapshot, message.reaction, message.edited, chat.typing, message.read, message.unread, comment.received. When the value is unset, the runtime default is message, message.deleted, stream.resnapshot and comment.received; an explicitly configured list is honored as written. INSTAGRAM_WEBHOOK_INCLUDE_OUTGOING defaults to false. A synthetic webhook.test event is sent only by the explicit test action.

Public payload example:

    {"event":"message","device_id":"123","session_id":"default","event_id":"123:message.received:456","payload":{"id":"456","chat_id":"789","from":"321","is_from_me":false,"body":"Hello","timestamp":"2026-12-08T12:00:00Z"}}

Verify X-Hub-Signature-256 = "sha256=" + hex(HMAC-SHA256(secret, exact HTTP body)). X-GramRift-Event-ID is the stable delivery ID for deduplication. A successful 2xx acknowledges delivery. Durable at-least-once retries, up to 10 attempts, with dead-letter status. Filtered events remain journaled but are not delivered. Changing a webhook URL does not forward existing events to the new destination. Existing custom signature/envelope consumers must migrate to this format. Settings changes affect future deliveries; an in-flight request may finish. Server host/port/UI changes require restart. For PUT /app/settings use host, port, basic_auth, ui_enabled, chrome, auto_reconnect, webhook_url, webhook_secret, webhook_events (array), include_outgoing. Auth/secret are write-only unless the explicit webhook secret reveal endpoint is called.

Normal messaging envelopes currently emit session_id as "default"; use device_id (Instagram account ID), the receiver configuration, and event_id to identify the source. The separate session.alert envelope uses the local profile ID. Do not assume session_id uniquely identifies messaging profiles. X-GramRift-Timestamp is the delivery attempt Unix timestamp.

No guarantee of protocol completeness; recovery after a resnapshot may have gaps. No E2EE support. Not a drop-in WhatsApp API replacement.

## Sessions, conversations and actions (experimental)

- GET /app/session: non-secret session metadata.
- POST /app/session/validate: validate connected session with a read-only inbox request.
- DELETE /app/session: remove local session and Chromium profile after disconnect; does not revoke the server session.
- GET /chats/page?mailbox_id=...&cursor=...: older inbox entries.
- GET /chat/{fbid}/history?cursor=...: older messages.
- POST /app/events/{id}/retry: requeue a dead delivery for the current account and matching destination.

Pagination needs live testing; the underlying protocol is not a stable API.

- POST /send/media: multipart file (up to 24 MiB), thread_fbid, optional voice=true for M4A, reply_to_message_id and Idempotency-Key. Captions are not supported; send separately. Use GET /send/media/status to inspect a journaled attempt. Experimental.
- POST /chat/read: JSON chat_id and message_id. Rejects a thread confirmed as a group conversation with 409.
- POST /chat/typing: JSON chat_id and active boolean. Requires the Iris transport to be connected; otherwise returns 503 with capability "typing" and available=false instead of a false acknowledgement. Rejects confirmed group threads with 409.
- POST /chat/mute: JSON thread_fbid and seconds (-1, 0, 28800 or 86400).

Text, media, read and typing operations reject a thread that has been explicitly observed as a group conversation with `409`. Unknown or unobserved thread types remain subject to the ordinary upstream guards for compatibility; GramRift never guesses a thread type.

GET /openapi.json serves the embedded OpenAPI specification. The dashboard includes a local API Explorer and official Swagger UI at /swagger/. GET /ws/events upgrades to an authenticated WebSocket; optional `after` is a decimal journal cursor, and omitted means start at the latest event. Messages contain a string cursor and internal journal event. Reconnect with the last cursor to replay; clients must deduplicate. Account changes close the stream. WebSocket event delivery is limited to events that reached the journal.

### Account profiles

GET /app/profiles lists local profiles. POST /app/profiles with {"label":"Shop"} creates an independent profile. Select it with X-GramRift-Profile (default omitted), then use the same login, chat, send and event endpoints. For WebSocket clients use ?profile=ID or the header. Each additional profile has its own database, browser profile, session key and webhook settings. GET/PUT /app/profile/settings manages label, webhook_url, webhook_secret, webhook_events, include_outgoing and auto_reconnect for a non-default profile. POST /app/profile/webhook-secret explicitly reveals its signing secret. Global gateway settings and default webhook remain in /app/settings. Administrator accounts manage all profiles; restricted viewer/operator logins and API keys are bound to a single profile. Archive/restore and permanent deletion of additional archived profiles are supported. Do not connect the same Instagram account to multiple profiles.

### Multiple webhook destinations

The webhook_url setting accepts comma- or newline-separated URLs (up to eight distinct URLs per profile). Each event snapshots the destinations when first inserted; the delivery queue has one row per event and URL. Existing single-target deliveries migrate without losing retry status. GET /app/events includes per-destination status in delivery.destinations. Retry requeues failed deliveries for currently configured URLs only. POST /app/webhook/test returns individual destination results plus aggregate status. Each profile uses one signing secret for its destinations.

Destinations run independently with at most one in-flight delivery per URL and up to eight parallel destinations per profile. This preserves the existing retry schedule and signature. Delivery can occur at different times on different receivers. Due rows for destinations removed from configuration are skipped when delivery is active; clearing all URLs pauses delivery and retains pending work.

GET /app/diagnostics returns metadata-only health telemetry for the selected profile. `saved_session` reports local session storage, `session_validated` reports a successful inbox check in the current session, `dm_api_ready` reports whether the existing DM routes are available, and `stream_connected` reports the current realtime connection. `last_inbox_validation` is the time of the latest session-validation inbox check. `webhook_queue` reports pending and dead deliveries for the selected account and, when pending work exists, `oldest_pending_at`. Counters reset when starting a session. Unhandled deltas may represent unrelated events; this is an observation metric, not proof of incompatibility. The microphone recorder uses the existing multipart /send/media endpoint with voice=true and M4A audio.

GET/PUT /app/transport selects dgw, iris or auto for the selected profile. Change while disconnected. POST /chat/iris-action accepts chat_id plus action typing (active boolean), reaction (known Iris item_id and emoji; empty removes), or share (numeric media_id and is_clip). Only available with Iris subscribed. No automatic mutation retries. The fallback channel can receive partial data and cursor transitions may create gaps or duplicates; validate against the Instagram inbox.

GET /chat/{key}/reconcile?minutes=30 performs a read-only comparison of the latest 20 history entries against message event IDs for the selected account. It returns checked, observed, uncomparable and not_observed. No events are generated, no cursor changes, and different transport IDs or old history can create false positives. GET /app/deployment reports whether the optional loopback-only remote viewer was configured.

POST /chat/message-action accepts action edit, unsend or reaction, chat_id, message_id (GraphQL mid), text or emoji. POST /send/forward-text accepts source_chat_id, destination_chat_id, text and is_from_me. POST /chat/group-action supports create (recipient_ids containing messaging FBIDs), rename (thread_id/title), add/remove (thread_id/user_id). These are experimental observed web schemas; no automatic mutation retries. Non-null responses without an explicit confirmation are labelled response_received and verification_required.

GET /chats/requests?cursor=... reads pending inbox using the current web session; POST /chat/request/approve with thread_id accepts a single request only after explicit action. These web endpoints are experimental. GET /chat/{thread}/receipts returns the upstream last_seen_at item IDs per participant. UI marks only exact matching message IDs. Realtime observed receipt events also update Seen badges when identifiers match; no inference about earlier messages. Unsupported endpoints fail rather than retry with a different device identity.

POST /chat/request/decline hides one pending request. POST /send/native-share accepts thread_id, kind (story or sticker), media_id (numeric story/cutout ID). POST /send/forward-media accepts source_chat_id, destination_chat_id (FBIDs), attachment_id, is_from_me. Experimental and only for known attachment IDs; no server-side URL download.

DELETE /app/profiles/{id} with confirmation equal to the exact archived profile UUID permanently deletes that additional profile's local data. Group action now supports promote/demote (thread_id, long_id, user_id messaging FBID), nickname (long_id, user_id, title), nickname-permission (long_id, permission). Group authorization is enforced upstream; admin mutation checks live membership. /swagger/ serves locally vendored official Swagger UI.

Optional webhook event filters: message.reaction, message.edited, chat.typing, message.read, message.unread. DGW recognizes observed create/delete reaction and mark-read deltas; Iris recognizes individual reactions, exact item text replacement, last-seen and activity-indicator patches. Not every transport provides every event. Events carry source and thread_fbid; only explicitly supplied identifiers are included. Unknown schemas are not fabricated. Live testing required.

GET/PUT /app/recovery controls opt-in bounded history recovery. Recovered message events have source=history_recovery and recovered=true. The journal deduplicates exact message/item aliases within an account. Diagnostic metadata reports the most recent attempt; counts are candidates inserted or raced with realtime observations, not proof of total recovery.

PNG, JPEG and WebP inputs to /send/media are decoded and re-encoded as JPEG before attachment upload. Maximum 32 megapixels decoded; longest edge 2048px. GIFs and audio/video are not converted. No automatic retry on upstream rejection.

Server operations: GET/PUT /app/operations (health_minutes 0 or 15–1440, log_hours 1–168), GET /app/audit (bounded metadata, checkpointed periodically), GET /app/statistics?days=7 (1–90), GET /app/backup/database (private SQLite snapshot), GET/POST /app/keys (label, profile, scope read, send, social, comment or chatbot), DELETE /app/keys/{id}. All administration endpoints require Basic Auth. Integration keys use Authorization: Bearer gr_...; keys cannot access administration, change profile, or invoke session operations. Retain the token at creation; it is not returned later.

GET /app/alerts lists current in-memory connection/validation alerts for active profiles. POST /app/backup/import takes multipart file and label and restores journal history into a new archived profile, never overwriting an existing database. Pending deliveries are skipped; no session or cursor is imported. Admin Basic Auth required.

GET/PUT /app/maintenance controls alert_url, alert_secret, backup_hours, keep. POST /app/maintenance/alert-secret reveals the configured secret; POST /app/maintenance/test-alert sends session.alert with state TEST. GET/POST /app/maintenance/backups lists or creates snapshots for the selected profile; GET /app/maintenance/backups/{name} downloads one. Admin Basic Auth required.

GET /app/access reports dashboard role. GET/POST /app/operators and DELETE /app/operators/{name} manage restricted Basic Auth users (admin only). Roles viewer and operator are bound to one profile; the server enforces the allowlist independently of frontend visibility. Generated password is returned once.

GET /app/hosting reports configured public URL, local listen address and remote browser availability (admin only). Public HTTPS is startup-only via APP_PUBLIC_URL; the exact host and loopback proxy peer are checked and administrator passwords must be at least 16 characters.

The UI consumes existing message.read/message.reaction/message.edited/chat.typing journal events. Automatic read uses /chat/read on visible open conversations with a known mid ID; automatic typing uses /chat/iris-action only when Iris is ready and the user opts in. These are browser-local preferences, not server-wide automation or Instagram privacy toggles.

GET/PUT /app/auto-read (admin, selected profile) controls opt-in server auto-read. Payload {"enabled":true}. The optional `message.unread` webhook reports an observed mark-unread delta, not a read receipt or a native mark-unread mutation.

### Webhook verification example (Node.js)

Verify the raw body before parsing JSON. The example is a verification helper, not a complete receiver; enforce a body limit, durable idempotency and authenticated transport in your application.

~~~js
import { createHmac, timingSafeEqual } from 'node:crypto';

export function verifyGramRift(rawBody, header, secret) {
  if (!/^sha256=[a-f0-9]{64}$/.test(header ?? '')) return false;
  const expected = createHmac('sha256', secret).update(rawBody).digest();
  const supplied = Buffer.from(header.slice(7), 'hex');
  return supplied.length === expected.length &&
    timingSafeEqual(supplied, expected);
}
~~~

Use `X-GramRift-Event-ID` as the durable deduplication key for normal deliveries. Validate the signature before trusting the event ID or body. Do not log credentials or message contents unnecessarily.

Recipient lookup uses the authenticated web profile endpoint and verifies the exact username and numeric ID. The legacy HTML/GraphQL lookup is a schema-error fallback only. Sending a new DM re-resolves the recipient; mismatched confirmation stops before sending. HTTP 429 indicates an upstream lookup rate limit. Media attachment requests use fresh page tokens and MIME-derived ASCII filenames; no automated replay of rejected uploads or ambiguous sends is performed.

Normalized JPEG and MP4 audio use the Instagram raw web upload route before the existing attachment mutation. The public `/send/media` contract is unchanged. No automatic second upload or send is attempted on failure. This route remains experimental until live verification.

GET `/app/event-feed` is an authenticated, profile-scoped local journal cursor feed. With no `after` parameter it returns the current cursor and no historical events. `?after=CURSOR` returns up to 100 ordered `{cursor,event}` entries with `account_id`, final cursor and `reset` (true if the requested cursor is ahead of the journal). Cursors are strings. The dashboard polls this local endpoint about once per second and reconciles visible inbox/history periodically, without sending new Instagram requests for each poll. WebSocket remains available for integrations. The composer supports attachment plus accompanying text in one action: two separate acknowledged sends, not a native media caption. If text fails after attachment acknowledgement, the attachment is cleared to prevent duplicate uploads.


## Incoming media and normalized message context (schema v2)

New DGW, Iris and supported history-recovery message events add fields to the existing signed webhook. Schema v2 adds top-level platform=instagram and profile_id (actual local profile ID); legacy session_id remains default for compatibility. Legacy fields and signature/deduplication contract remain unchanged. Previously recorded events are not retroactively enriched. All message IDs remain strings. Message event payloads (`message`, `message.deleted`, `message.edited`, `message.reaction`, `message.read`) use the reversible public message-ID alias described under Identifiers when needed for Karat/ChiChi compatibility, including `payload.id`, `payload.message_id` and `payload.reply_to.message_id`; `event_id` and internal journal storage retain the upstream form. Receivers can pass the alias back in API message-id fields without translation.

~~~json
{
  "event": "message",
  "device_id": "123",
  "session_id": "default",
  "profile_id": "default",
  "platform": "instagram",
  "event_id": "123:message.received:mid.123",
  "payload": {
    "schema_version": 2,
    "platform": "instagram",
    "message_id": "mid.123",
    "chat_id": "789",
    "sender_id": "321",
    "is_from_me": false,
    "type": "image",
    "body": "",
    "attachments": [{
      "id": "<64-hex-character attachment ID>",
      "type": "image",
      "source_url": "<observed Instagram CDN URL>",
      "download_url": "/media/<attachment ID>"
    }],
    "reply_to": null,
    "links": []
  }
}
~~~

The type may be text, image, audio (including voice notes), video, gif, sticker, link, share, reel, story, ephemeral or unknown. Attachments are extracted from recognized upstream containers; MIME and dimensions are included only if upstream supplies them. Media access remains subject to upstream availability. Recognized view-once, vanishing or ephemeral payloads are not downloaded. Unsupported schemas and missing fields are not fabricated. Shared Instagram content provides observed metadata only, not arbitrary post/reel/story scraping. Text links are extracted but never automatically opened. Link preview/share data appears in the optional share object.

reply_to includes the explicitly observed reference ID and, when available, embedded quoted text/media or matching journal context from the same account and conversation. available=false means context is missing; use the lookup API if possible. Exact media, reply and share schema coverage requires live acceptance.

New DGW, Iris and recovery message events also enrich thread metadata from confirmed observed inbox or thread-detail responses when available: `thread_id` (the long conversation ID), `thread_key`, `is_group` (only when explicitly known from upstream metadata) and `thread_type` (`dm`, `group` or `unknown`). Live DGW deltas sometimes omit `thread_id`; observing the thread supplies it without guessing. When metadata is unavailable, `thread_type` is `unknown` and `is_group` is omitted rather than fabricated. Previously recorded events are not retroactively changed. Webhook receivers that already ignore `is_group: true` (such as Karat and ChiChi) accept these additive fields.

### Media and message API

Use an administrator Basic Auth credential or account-scoped Bearer read/send key. Select the profile with X-GramRift-Profile. Resolve relative download_url against your configured gateway base URL, not against the webhook receiver. Do not send the gateway key to CDN URLs. Treat source_url and all message content as private.

- GET /media/{id}: cached bytes or bounded on-demand download of a journaled/explicitly looked-up attachment. 404 when the attachment is not known to the selected account; 409 for unavailable, expired, disabled, busy, oversized or quota-limited media. The response Content-Type is based on validated bytes. No arbitrary URL parameter, redirects, credentials or private network destinations.
- GET /media/{id}/status: check metadata and cache state without making a CDN request. attempted_or_cleared does not distinguish a failed attempt from cache deletion; explicit download reports the current error.
- GET /messages/{id}: lookup by observed message ID or item ID, account scoped. If absent, optionally provide ?thread_key=KNOWN_KEY to search up to the latest 20 upstream entries in that thread, without emitting a new webhook. A successful history lookup indexes its observed attachments. No exhaustive history search or guessing of identifiers.
- GET /app/media/settings and PUT /app/media/settings: admin only, selected profile. Fields: auto_download (default false), types (image/audio/video/gif/sticker), max_mb (1–50, default 25), quota_mb (up to 2048, default 512, at least max_mb), retention_days (0–90, default 7; zero means no time limit).
- DELETE /app/media/cache: admin only; clears binary cache, retains journal metadata. Clearing cache does not erase private message URLs in the journal.

Automatic download is opt-in and asynchronous. Webhook delivery does not wait for cache population. It attempts each eligible incoming reference once, with bounded concurrency, and pauses on CDN rate limits. On-demand access uses the same type, size, quota and retention limits even if auto-download is disabled. Media is deduplicated by content hash per account within the profile database. Retention removes cached bytes, not journal metadata; SQLite allocation and existing backups may retain data. Database snapshots now may contain private binary media and require secure storage. The cache is not a substitute for access control or retention at the external chatbot.

GramRift does not transcribe, interpret, execute links, or auto-reply. External AI integrations must separately handle explicit consent, safe link processing, model context and idempotent responses.


## Social workspace (development preview)

Social reads use the existing authenticated web session, without alternate device identities or bypassing account permissions. All web routes are experimental and require live acceptance. Optional Meta Instagram Login uses a separate professional-account token, with required publishing/comment permissions and app approval where applicable. Full public Story comment enumeration, Explore, Live, native in-gateway WebRTC calls and automatic consumer-account publishing through Meta remain unavailable. The later dated implementation notes in this section supersede earlier "unsupported" statements when a newer native web route, browser fallback or reviewed contract is documented; the embedded OpenAPI specification and [Autopilot operation inventory](AUTOPILOT.md) are the current route references.

- GET /social/capabilities: current web state and Meta configuration.
- GET /social/web/{kind}?id=...&cursor=...: stories (tray), user-stories (numeric account ID), feed, profile (exact username), user-feed (numeric ID), media (media ID or Instagram post/reel permalink), comments (same), viewers (confirmed own story only), notifications. Returns normalized items/users/user/cursor, not raw upstream credentials. Empty results may mean unsupported schema. Observed attachments are indexed for /media/{id}.
- GET /social/shared/{id}: resolve journaled DM share by observed media ID/permalink, only if accessible to selected account.
- POST /social/web/action: explicit `confirm:true` social action. The supported actions include like/unlike/save/unsave/comment, Story like/unlike/story-reply, native Story reply through the captured web mutation, and explicit note/collection/sticker/publish routes described in the sections below and OpenAPI. Experimental, no automatic replay.
- GET/PUT /app/social/settings: admin only, selected profile. PUT accepts enabled, version (default v27.0, configurable), user_id, token (blank retains), remove_token. Token verified against /me and encrypted locally. When a web account is known, configuration verifies the Meta username against the connected web account ID; identifier namespaces differ.
- GET /social/meta/{kind}: account, media, stories, comments?id=MEDIA_ID; supports cursor.
- POST /social/meta/comment: {"id":"COMMENT_ID","action":"reply","text":"Thanks","confirm":true}. Actions reply/hide/unhide/delete, subject to Meta authorization.

### Publisher
POST /social/publisher/jobs: {"kind":"image","caption":"Example","assets":[{"type":"image","url":"https://your-storage.example/photo.jpg"}],"confirm":false}. Kinds image, reel (one video), story (one image/video), carousel (2–10 images/videos). Meta must be able to fetch the HTTPS URLs; GramRift does not host or fetch arbitrary publishing URLs. Optional scheduled_at is RFC3339, up to 30 days ahead. confirm=false saves draft; true approves job. GET /social/publisher/jobs lists jobs; POST /social/publisher/jobs/{id}/action {"action":"approve","confirm":true} approves draft, or cancel/delete where allowed. Persistent queue creates containers, checks status and publishes. Interrupted or unconfirmed mutations become unknown and are never auto-replayed. Scheduler requires running gateway; no exact-time guarantee. Check Meta publishing limitations: https://developers.facebook.com/docs/graph-api/reference/shadow-ig-user/media/.

Existing integration keys allow compatible social reads; a separate social scope grants explicit social mutations and publishing job control but not general DM send or admin settings. Social UI is admin-only. No AI executes in GramRift. Keep tokens, media URLs and private content secure.

### Signed Meta comment callback

Configure optional app_secret and verify_token together through Social → Meta settings. The app must have the required permissions, public HTTPS callback and subscribed account. Register /meta/webhook/PROFILE_ID at Meta, then enable comment.received in Webhooks. GET verifies the challenge; POST verifies the HMAC-SHA256 signature over the exact bounded body, validates entry.id against the configured professional ID and requires the linked web account. Matching comment changes are journaled and forwarded using the existing signed event delivery queue; normalized payload hashes deduplicate replay. No polling or automatic comment reply. Secrets are write-only and encrypted. Remove callback credentials using the dashboard or remove_webhook=true.

### Resolving older shared messages

GET /social/shared/{id} accepts optional thread_key, thread_fbid and cursor (the cursor used to load the selected message's history page). If the local event lacks resolvable media metadata, GramRift checks the selected thread and up to three bounded history pages. No inbox-wide scan, no historical webhook replay, and no bypass of Instagram access restrictions. XMA metadata can supply an explicit Instagram permalink or media ID. A response with source=message_preview contains only observed preview metadata, not a verified playable Reel. The Inbox automatically supplies the selected thread and page cursor.

### Personal-account Social workspace

Story tray loads when opening Stories. Search accepts @username or a profile link for profile/user stories/user feed, and post or Reel links for media/comments. Errors expose sanitized categories (ACCESS_REJECTED, RATE_LIMITED, PROTOCOL_INCOMPATIBLE, UPSTREAM_HTTP_n), without tokens or upstream bodies. Native post/Reel/carousel share uses the existing /send/native-share route and requires an acknowledged item ID; it remains experimental on web sessions. No automatic retries. Public Story comments and native comment cards are not implemented. Personal publishing uses a manual Instagram browser handoff unless the experimental connected-web publisher described below is explicitly used. Meta is optional for reads and DM sharing; scheduled automatic publishing through the official adapter requires the configured professional account.

### Story selection on web sessions

Selecting a Story account uses the authenticated web GraphQL Story query PolarisStoriesV3ReelPageStandaloneQuery, with the current observed document ID (October 2026). The old REST route returned HTTP 500 in live reports. This read-only query shares the existing web session; it does not alter DM query transport. Upstream query IDs may expire. On error the dashboard retains the tray and offers the selected user's Instagram Story link. The response is restricted to the requested reel/owner; an absent reel means no visible active story, while upstream errors remain explicit. No alternate identity or access-denial retry. Shared-preview cards show a separate external link, not a playable media claim. Live compatibility remains experimental.

### Social protocol compatibility audit — 2026-12-09

Read-only social queries are maintained separately from the DM profile. The October 25 report in [gallery-dl #9829](https://github.com/mikf/gallery-dl/issues/9829) describes the standalone Story query and changed response schema; the implementation rejects mismatched owners rather than returning another account's stories. The same report and [#9905](https://github.com/mikf/gallery-dl/issues/9905) describe changing Relay variables for profile feeds. These are not a verified replacement for every feed or mutation endpoint. The single-post/Reel resolver now uses the authenticated PolarisPostRootQuery (observed document 27128499623469141, per [Instaloader #2706](https://github.com/instaloader/instaloader/pull/2706) and [current implementation](https://github.com/instaloader/instaloader/blob/master/instaloader/structures.py)), instead of the retired media info REST path reported in [Instagram-Downloader #38](https://github.com/hoaianle/Instagram-Downloader/issues/38). The returned media PK, shortcode and requested owner suffix must match before media is indexed. No automatic fallback on rejection; no unauthenticated or alternate identity request. GraphQL HTTP 200 errors are classified into fixed diagnostic categories without exposing response bodies. The protocol remains experimental: [Instaloader #2738](https://github.com/instaloader/instaloader/issues/2738) reports intermittent errors even for the newer query. Profile feed, comments, notification and write endpoints remain subject to live validation. No DM document IDs or mutation behavior are changed.

### Story interaction verification

Story cards expose observed has_liked when supplied and use a combined media/owner ID only when both components match. Like/unlike performs one explicit mutation and one read-only verification via the same Story query, returning verified only when the matching item's has_liked equals the requested state. Missing or conflicting state is not success. Reply acknowledgement is not delivery verification. The comments dialog shows only observed embedded story_comments, when provided; full public Story comment retrieval remains unsupported through the direct gateway query and requires Instagram's native UI. No feed comment endpoint is substituted for a Story comment.

### Session navigation and Story interaction updates

The dashboard remembers the last allowed page and Social tab in sessionStorage, scoped to local profile and access role. A selected social read is restored only when the account ID matches. Only whitelisted read paths and bounded IDs/search inputs are persisted; no content, credentials or write action is replayed. Inbox restores the last selected thread if it appears in the loaded inbox. Story like/unlike now uses the observed send_story_like/unsend_story_like route names (see https://gist.github.com/dwisiswant0/b2d3f768cebe30d279e641ab9ad1042b and InstagramApiSharp constants); this is experimental and requires live verification. Reply requests include the observed reel attribution parameters, and require an explicit returned item ID for acknowledgement. No automatic write retry; missing acknowledgement is not success. Public Story comment read/write through direct endpoints remains limited except for embedded observed metadata, explicit browser action or the later Story reply implementation.

### 2026-12-09 Story mutation audit and DM direction reconciliation

The mobile Story like endpoints and REST reel_share reply endpoint returned HTTP 404 in live use. The Story like experiment now uses the web GraphQL media-like/unlike mutation referenced by [igrapiweb StoriesMixin](https://github.com/ashsawtech/igrapiweb/blob/main/igrapiweb/handlers/stories.py) and [FeedMixin](https://github.com/ashsawtech/igrapiweb/blob/main/igrapiweb/handlers/feed.py), with reel_feed_timeline context. An accessible active Story is verified before mutation, and only readback of has_liked confirms success. This reference is not proof of native Story like support; no automatic fallback or mutation replay. Native Story reply was explicitly unavailable at that checkpoint; the captured web mutation documented later now provides its experimental direct path. Ordinary DM send/quote must not be misrepresented as a native Story reply. See [aerogram changelog](https://github.com/charindithjaindu/aerogram/blob/main/CHANGELOG.md) for removed web REST DM endpoints and [instagrapi](https://github.com/subzeroid/instagrapi) for mobile-only references. DM message direction is merged independently of content richness, prioritizing local send acknowledgement and explicit upstream ownership over sparse/incomplete snapshots. No sender direction is inferred from text matching.

## Commerce integration (comment-to-DM and shared product)

For professional accounts, configure the optional Instagram Login Meta adapter with the required comment and messaging permissions, signed comment callback, and enable comment.received in Webhooks. See Meta's Instagram messaging Private Replies documentation. The webhook contains professional_id, comment_id, media_id, parent_id, sender_id (Meta-scoped, NOT a web user ID), username, text, context_url and private_reply_url. New callbacks deduplicate by professional ID + comment ID; historical observations without professional_id are deliberately not eligible. GET context_url returns the observed comment, post caption/permalink/media attachments (when accessible), observed parent comment when available, and private reply state. Partial data is explicitly marked; never assume that missing media means no product.

ChiChi or another authorized consumer verifies the webhook HMAC, deduplicates event_id, identifies the product and determines an appropriate response to customer interest. POST private_reply_url with {"text":"Thanks for asking about this product!","confirm":true} using the profile-scoped social key. Meta private replies target recipient.comment_id, not a scraped username. The gateway checks signed observation, account identity, comment timestamp (less than seven days), and one durable attempt per comment. Live comments are excluded. Acknowledged means Meta returned message_id, not proof of delivery/read. Unknown or interrupted attempts are not automatically repeated. Further messaging must follow Meta's permitted conversation window and user response; no bulk unsolicited DMs. Existing read/send keys cannot invoke private reply. Meta is optional for ordinary web DMs and shared content, but necessary for this verified official comment-to-DM route. No native personal-account comment-to-DM route is claimed.

For a customer who shares a product post/Reel in DM, process the message webhook (share, links, attachments, reply_to). GET /social/shared/{message_id} resolves the post where accessible, including a single distinct Instagram post/Reel permalink in plain text. Add quoted=true to resolve observed reply_to context. Multiple distinct links must be handled separately, not guessed. Download registered attachments via /media/{id}. If source=message_preview, do not infer missing caption or images. The gateway does not generate AI replies or automatically send from a webhook; the external chatbot invokes the API explicitly. Configure separate send and social keys for least privilege, or a unified `chatbot` key when the channel also needs observed comment DMs.

Message webhooks now include `payload.shared_context_url` when an observed shared post or supported link is available, and `payload.reply_to.shared_context_url` for a quoted shared product. These are relative to the same gateway and profile; do not fetch arbitrary URLs with gateway credentials. A preview attachment is indexed for authenticated download when available. If the full post cannot be resolved, the response still explicitly reports `source=message_preview`.

## Web-only commerce (experimental; no Meta Graph API)

Open Social → Comments → Comment-to-DM (web account). Enable watching, enter up to five own post/Reel links, set 120–3600 seconds per post, and Save / resume. Enable `comment.received` in Webhooks. GramRift verifies ownership using the connected web account and reads up to the latest two bounded comment pages per check (at most 200 comments per check, deduplicated by observed comment ID). Only comments created after watch configuration are observed; older comments are not replayed. This is bounded polling, NOT a real-time Instagram callback or complete comment history. Transient upstream errors enter a short bounded `retry:<category>` backoff (at most two retries); authentication failures, rate limits, or three consecutive failures set `paused:<category>` and disable the watcher for manual inspection and resume. No alternate identity, rate-limit bypass or automatic write retry. No Graph API token is required.

A web `comment.received` event contains `source=experimental_web`, `comment_id`, `media_id`, `sender_id`, `username`, `text`, `comment_created_at`, `post` (observed normalized snapshot), `context_url` and `dm_url`. GET `/social/web-commerce/comments/{id}` returns the observed snapshot and durable send state. POST `/social/web-commerce/comments/{id}/dm` with `{"text":"Thanks for asking me to DM you about this product.","confirm":true,"customer_requested_dm":true}` using a social- or comment-scope key (or unified chatbot key). Invoke only for an observed commenter who explicitly requests contact, not every commenter. The gateway uses existing SendNew, which confirms username and expected numeric ID. One durable attempt per comment, no retry after an ambiguous outcome. This is a normal DM, not native private reply or quoted-comment card. Customer privacy settings and Instagram restrictions still apply. External chatbot determines content; no AI or automatic send from the watcher. Reference: https://github.com/ashsawtech/igrapiweb/blob/main/igrapiweb/handlers/feed.py (web comments). Shared DM context/media routes remain available without Meta. Native personal publishing, Story reply, public Story comments and native comment sharing remain unverified through old endpoints; later sections document newer experimental paths.

### Web post actions

Web post like/unlike/save/unsave and comment now use the observed Polaris GraphQL mutations referenced by igrapiweb FeedMixin instead of the old web REST mutation paths. The post must first resolve through the authenticated post reader. Like/save is only verified when matching readback contains the requested state; a missing or conflicting field returns unverified. Comment creation requires an acknowledged comment ID. No automatic mutation retries. Live compatibility remains experimental. Configure only one comment-event source per profile; web watcher and Meta callback settings are mutually exclusive to avoid duplicate automation.

### Story identity regression fix

A Story item can contain a partial user object with numeric ID but no username. The parser now inherits missing owner fields only from the confirmed matching reel; conflicting explicit owner IDs are rejected. The username is not required for the experimental like mutation when numeric story and owner IDs have already been confirmed by the Story reader. The referer falls back to the Instagram root, not a different account or endpoint. No ordinary DM is silently substituted for a native Story reply. No automatic write retry occurs.

### Batch Story reads (December 2026)

`GET /social/web/user-stories-batch?id=123,456` accepts 1–25 distinct numeric Instagram owner IDs, with the same authenticated web session and profile scope as individual Story reads. No cursor is supported. Example response: `{"source":"experimental_web","owners":[{"owner_id":"123","items":[]},{"owner_id":"456","items":[]}]}`. Groups preserve request order; empty items mean no visible active items in the returned response. Returned media are indexed through the existing profile-scoped media resolver. Duplicate IDs, malformed IDs, unexpected owners and ambiguous reel ownership are rejected. No automatic request replay, mobile API or alternate identity is used. The single-owner reader retains its established profile, with a single read-only fallback only for explicitly classified required-variable/field incompatibility; it does not retry auth, rate, generic rejection or network errors. The modern query contract references [instagrapi's web Story reader](https://github.com/subzeroid/instagrapi/blob/master/instagrapi/mixins/story.py) and [GraphQL transport](https://github.com/subzeroid/instagrapi/blob/master/instagrapi/mixins/graphql.py). Live compatibility is unverified.

### Native web photo publishing, saved collections, and sticker tray

These experimental routes use the existing connected web account, without requiring a Meta Developer token. Publish, deletion and sticker mutations require the social scope or administrator authorization. Do not automatically retry ambiguous mutations.

| Method | Route | Purpose |
| --- | --- | --- |
| GET | /social/web/saved-collections | Observed saved collection list |
| GET | /social/web/saved-posts?id=all&cursor=... | One page of saved media; alternatively use an observed collection ID |
| GET | /social/web/story-comments?id=MEDIA_OWNER | Embedded comments on an accessible active Story; complete=false |
| GET | /social/web/stickers?id=SEARCH | First-party sticker packs and optional search (max 100 characters) |
| POST | /social/web/sticker-send | Send a known native sticker to a selected thread IGID |
| POST | /social/web/publish-photo | Multipart immediate or scheduled web Feed, Story, Reel, carousel or Story-video publish |
| GET | /social/web/publish-pending | Inspect unresolved publish for the connected account |
| POST | /social/web/publish-resolve | Explicitly resolve pending state after manually checking Instagram |

Sticker send JSON: `{"thread_id":"123","pack_id":"PACK","sticker_id":"STICKER","reply_to_message_id":"","confirm":true}`. The exact sticker and pack must occur in the current account's unfiltered native tray. Response acknowledgement requires a message ID; it is not a delivery receipt. No automatic retry or conversion to an image.

Photo publish multipart fields: `request_id` (unique 8–80 ASCII alphanumeric/underscore/hyphen characters), `account_id` (must equal connected account), `kind=feed|story|story-video|reel|carousel`, `caption` (up to 2200 code points where supported), repeated `file` entries for carousel or one `file` for other kinds, optional `cover` for Reel, optional `scheduled_at`, `confirm=true`, `experimental=true`. The account-scoped pending journal is written before the operation; a successful acknowledgement stores a receipt and retires that request ID. Any ambiguous configure result blocks subsequent publication for that same operation until explicitly resolved. Resolution JSON: `{"request_id":"REQUEST","account_id":"ACCOUNT","confirm":true,"checked_instagram":true}`. Resolution never republishes and does not certify the remote outcome. The existing optional official publisher remains separate.

Persistent message alias bridging records newly observed exact item/message IDs when a duplicate event arrives. Existing journal and webhook envelopes are not rewritten or re-emitted. Aliases are isolated by account. Ambiguous collisions do not merge previously distinct event roots; this does not guarantee deduplication for events without overlapping IDs.

Earlier revisions listed several features as unsupported; later sections below supersede those older status notes for native Story reply, public Story browser actions, Notes, selected-thread presence, mixed-media carousel, sticker tray, collection membership, scheduled web publishing, experimental owned-media deletion and local browser call mode. Full public Story comment enumeration, native gateway WebRTC voice/video media and unattended mutation retries remain unavailable.

### Expanded web publishing and collection management

`POST /social/web/publish-photo` also supports `kind=carousel` with 2–10 ordered media files (repeat `file`), `kind=story-video` with one MP4 in `file` (no cover), `kind=reel` with one MP4 plus separate cover image, and mixed photo/video carousels. Combined input limit: 24 MiB. Story/Reel video and carousel video rules are enforced locally; this does not guarantee codec or upstream acceptance. Story captions are not supported. No local FFmpeg dependency. Video and cover use the fixed first-party upload host with the existing session, no alternate identity or automatic retry. All formats share the pending publication journal; uncertain configure outcomes require inspection. These paths are experimental until tested live.

`POST /social/web/collection-action` requires social scope and explicit confirmation. Create: `{"action":"create","name":"Inspiration","account_id":"123","confirm":true}`. Delete: `{"action":"delete","collection_id":"456","account_id":"123","confirm":true}`. Membership add/remove is described below. Only observed custom collections can be deleted, never automatic collections. Acknowledgement is not deletion verification. Do not retry after an unknown result. Reference: [opencli browser collection adapters](https://github.com/jackwener/opencli/tree/main/clis/instagram). Publisher reference: [Instagram AI Plugin contracts](https://github.com/proyecto26/instagram-ai-plugin/blob/main/skills/instagram/references/endpoints.md).

Realtime journal deduplication additionally uses observed Iris client_context and DGW offline_threading_id only when the exact numeric sender and thread match, in the same account. It does not infer identity from text or timestamps. Distinct messages without matching explicit identifiers cannot be guaranteed deduplicated. Reference: [Aerogram protocol documentation](https://github.com/charindithjaindu/aerogram/blob/main/docs/protocol.md).

### Reel publishing, Notes, and selected conversation activity status

The native web publisher accepts `kind=reel` with an MP4, cover image, optional caption, and the same account confirmation, request ID and pending journal. The total upload limit remains 24 MiB. The configure operation uses the web composer Comet async form with context extracted from the signed-in page, not mobile credentials. The context is not stored or logged. A processing response, malformed reply, timeout or missing media acknowledgement leaves the pending journal unresolved; the gateway does not automatically retry. Inspect Instagram before manual resolution. [Reference: web composer contract](https://github.com/proyecto26/instagram-ai-plugin/blob/main/skills/instagram/scripts/comet.ts).

- GET /social/web/notes: returns the currently visible Notes tray. Missing tray is a protocol error, not an empty list.
- POST /social/web/note-action: social scope, explicit confirmation and matching connected account. Create JSON: `{"action":"create","text":"Hello","audience":0,"account_id":"123","confirm":true}`. The 1–60 character text is sent as Unicode; audience 0 is mutual followers, 1 is close friends. Existing identical own Notes are rejected to avoid duplicate creation. Delete JSON: `{"action":"delete","note_id":"456","account_id":"123","confirm":true}`. Only a confirmed own Note can be deleted. Creation and deletion require readback before verification; uncertain mutations are not repeated automatically.
- GET /social/web/presence?id=THREAD_KEY: a bounded snapshot for the other participant of an existing one-to-one chat, using the observed DGW PresenceUnifiedJSON stream. Both participant identities must be present in the authorized thread. Never subscribes to arbitrary usernames or stores a presence history. `online:null` means unavailable/unknown; the server does not infer offline from silence. Dashboard: More actions → Activity status. This is not a persistent presence subscription.

References: [Mosaik Notes operation registry](https://github.com/kota-zo/Mosaik/blob/main/rust/omnicore/src/ig.rs), [Notes request and response fields](https://github.com/kota-zo/Mosaik/blob/main/rust/omnicore/src/engine_ig.rs), and [presence stream](https://github.com/kota-zo/Mosaik/blob/main/rust/omnicore/src/ig/rt.rs). These independent Go implementations are experimental; live acceptance on a test account remains required.

### Scheduled native web publishing and navigation

The web publisher supports immediate publication or a local persistent schedule. Submit the same multipart request to `POST /social/web/publish-photo`, adding `scheduled_at` (RFC3339, 1 minute to 30 days ahead). HTTP 202 means queued, not published. Example (PowerShell, using curl.exe; replace account ID and credentials):

```powershell
curl.exe -u "admin:YOUR_PASSWORD" -F "request_id=schedule-001" -F "account_id=123" -F "kind=feed" -F "caption=Hello" -F "file=@photo.jpg" -F "scheduled_at=2027-01-01T09:00:00+07:00" -F "confirm=true" -F "experimental=true" http://127.0.0.1:18743/social/web/publish-photo
```

Choose a future timestamp within the accepted window. `GET /social/web/publish-schedule` lists job metadata. `POST /social/web/publish-cancel` accepts `{"request_id":"schedule-001","account_id":"123","confirm":true}` and only cancels queued jobs. The schedule worker checks every 15 seconds while GramRift is running. A connected matching account and available social worker are required. Jobs more than 15 minutes overdue expire rather than posting unexpectedly. Job states: queued, running, acknowledged (upstream accepted; not necessarily visible), failed, uncertain, expired, cancelled. Interrupted running jobs become uncertain; no automatic re-send. Pending publishing blocks further executions until resolved. Jobs and uploaded files are stored in the profile's account-scoped local journal; protect and back up the data directory. Maximum 10 queued/running jobs and 1000 retained records per account; media bytes removed at terminal state. No automatic retry on rate limit or failure. No official Meta token needed.

Dashboard navigation displays Overview, Inbox, Stories, Notes, Publisher and Settings in the main bar; More groups the remaining Instagram views and administration features. Activity uses on-demand selected one-to-one chat status; no tracking history. Publisher has its own queue; optional official publisher and manual browser options are collapsed separately.

Story Like retains the user-tested generic web route. Unlike now uses the Story-specific web operation `usePolarisStoriesV4LikeMutationUnlikeMutation` (doc 26510485515280697), with observed media PK and confirmed own messaging actor from the profile query. Reference: [Mosaik Story operations](https://github.com/kota-zo/Mosaik/blob/main/rust/omnicore/src/ig.rs) and [request construction](https://github.com/kota-zo/Mosaik/blob/main/rust/omnicore/src/engine_ig.rs). Like and Unlike both verify the target state via the Story readback; the Unlike change still needs live acceptance.

### Compact navigation and mixed-media carousel

Main navigation displays Overview, Inbox, Stories, Notes, Publisher and Settings. More opens a grouped feature chooser with separate views for remaining Instagram and gateway features. Navigation is kept within the viewport; header and workspace use explicitly separate grid rows. There is no second row of duplicated Social tabs.

The web carousel publisher accepts 2–10 ordered JPEG/PNG/WebP photos and/or MP4 videos (3–60 seconds per video), up to 24 MiB combined. Use repeated multipart `file` fields with `kind=carousel`. Video slides request upstream cover extraction; no local FFmpeg dependency. The existing publication journal and scheduled execution apply. This is experimental; actual acceptance of automatic covers and mixed media needs live verification.

Feed Unlike continues using its original generic media mutation, independently of the newer Story-specific Unlike operation.

### Experimental native Story browser actions and saved membership

`POST /social/web/story-browser-action` uses the locally authenticated Chrome profile created during GramRift browser login. It requires Chrome, matching account, explicit confirmation, an accessible active Story, and the native English-language composer. The browser verifies the exact Story URL again immediately before submission. It never substitutes an ordinary DM or Feed comment, never injects a mobile identity, and fails if controls are missing or ambiguous. Some account/browser variants may not offer a public comment control. HTTP 202 means only that the native send/post control was clicked; the response is `submitted_unverified`. It is not a delivery receipt. Check the original Instagram DM/Story before repeating any action. Public Story comment uses this browser-backed path; Story replies dispatch to the native GraphQL route described later unless a diagnostic flag is intentionally set.

Example JSON: `{"action":"story-comment","media_id":"123_456","text":"Hello","account_id":"789","confirm":true,"experimental":true}`. Eligible Story viewers may see it. A fresh browser login may be required if the local Chrome profile's cookies are stale. Browser launch has a 45-second timeout; configure reverse proxy request timeout accordingly. No additional Go dependency is needed.

`POST /social/web/collection-action` additionally accepts `add-media` or `remove-media`, with `collection_id`, `media_id` (numeric ID or Instagram post/Reel URL), matching `account_id`, `confirm:true` and `experimental:true`. Only an observed custom collection and a confirmed already-saved item are eligible. The implementation tries historical membership fields over the existing first-party web session, with no mobile credential fallback. It verifies membership using at most five pages, and checks the item remains saved globally. If pagination is incomplete, the preflight refuses to mutate. The endpoint is experimental; its contract is from [historical collection implementation](https://github.com/ryldz07/mgp25/blob/d4720016ee721181e6c7418c3d0c5b9f0ca429c5/src/Request/Collection.php), not a current live web capture. Removal is not a global unsave. Inspect Instagram before retrying an uncertain mutation.

Voice/video call media transport remains unimplemented in the gateway. Full public Story comment enumeration also remains unavailable. Browser submission is not a direct GraphQL mutation implementation or proof of successful delivery. Mixed-media carousel, membership and browser Story actions require live acceptance on an authorized test account.

### Local native browser voice/video call mode

The optional experimental browser-call mode launches a visible Chrome window on the GramRift host using its previously authenticated browser profile. It resolves an existing one-to-one conversation, verifies the account and exact native conversation URL, and clicks a unique visible native voice/video call control. It does not implement native Multiway/WebRTC media in the gateway, incoming call handling, browser remote media streaming, or call connection-state tracking. Audio/video and permission prompts remain in Instagram's native browser. A headless VPS without a desktop and usable microphone/camera cannot use this mode as a normal voice/video client. The browser may remain open until closed, stopped, or the two-hour lifetime expires. Only one browser operation per profile is allowed; login, Story browser actions and profile retirement are guarded while it is active.

- `POST /social/web/call-browser` with `{"thread_key":"123","account_id":"456","mode":"voice","confirm":true,"experimental":true}`; use mode `video` for video. HTTP 202 `submitted_unverified` means the browser clicked the native call control, not that the other person answered or media connected.
- `GET /social/web/call-browser`: checks browser lifetime and returns a call ID if the browser remains open.
- `POST /social/web/call-browser/stop` with `{"call_id":"<returned ID>","account_id":"456","confirm":true}`: closes the browser, not a confirmed upstream hangup receipt. Prefer ending the call within Instagram before closing it.
- Dashboard: Inbox → one-to-one conversation → More actions → Voice call / Video call / Close call browser.

This is a limited browser transport, not a replacement for the future in-dashboard call engine. Actual native button labels, delivery, call setup and media require authorized live testing. No automatic retry, synthetic audio or camera permission bypass is used.

### Browser session continuity and publication readback

The native Story and local call browser restore only the currently connected, already authorized account's Instagram session into the local browser profile, before navigation. This fixes the separate browser/session-cookie lifetime problem. Cookie values remain local and are not exposed in API responses or logs. A different account in the browser profile is rejected; an expired session is not extended. Instagram may still require reauthentication or verification. Browser login now attempts graceful Chrome shutdown. References: [chromedp cookie persistence issue #818](https://github.com/chromedp/chromedp/issues/818), [chromedp session example](https://github.com/chromedp/examples/tree/main/session).

After a publication receipt, GramRift attempts exact media/account readback. `verified` means the item was found in Instagram's own read response; `acknowledged` means Instagram returned a matching media ID but the item has not been observed on readback. No automatic re-upload. `GET /social/web/publish-verify?request_id=...` rechecks an existing local receipt for the connected account. The Publisher offers Verify publication and, when verified, an original Instagram link. A readback error does not prove that publication failed. For a Story, readback is limited to the active Story lifetime. Video cards use a validated poster where provided and display an explicit load error rather than silently presenting a blank player.

### Dashboard toast notifications and local history

GramRift dashboard displays non-modal notifications in the upper-right corner for user-initiated API actions, supported multipart publication and attachment uploads, social read failures, and connection transitions. Green indicates a completed request or explicitly verified action; red indicates a rejected/failed request; amber indicates an uncertain or unverified result; blue indicates queued or processing state including an in-progress idempotent text send. A completed HTTP request is not necessarily proof of Instagram delivery. Automatic typing, read receipts and routine polling do not produce repeated toast notifications.

Open the existing Alerts button in the workspace toolbar. The Activity tab contains notification history; Connection incidents is an admin-only tab in the same panel. The badge combines unread local notifications and active server incidents. It supports severity/unread filtering, individual read status, mark all read and clearing the current history. Toasts disappear automatically; dismissing one does not delete its history. History is bounded to 200 records per local browser, gateway profile, account and role, and is retained in localStorage (memory fallback if unavailable). It is not a server audit log or a synchronized history across devices. Request payloads and successful API response bodies are not stored; error summaries are truncated and common credential patterns redacted. Instagram notifications and the event journal remain separate. Server connection incidents retain their original scope and storage, but share the Alerts panel. Confirmation prompts for destructive/sending actions remain unchanged.

### Native Story composer diagnostics

Story browser submission recognizes exact localized reply labels, associated accessible labels, and dynamic reply-to display names on visible textarea controls in the exact Story page. Hidden and off-screen controls remain excluded. If no unique composer is confirmed, the operation fails before sending. The error includes structural counts: route category, total/visible fields, reply-like/comment-like fields, dialogs, media and visible password input. These do not include page HTML, raw labels, usernames, cookies or message contents.

For local Windows troubleshooting, stop GramRift, set `$env:GRAMRIFT_STORY_BROWSER_DEBUG = "1"` in PowerShell, then start `go run ./cmd/gramrift`. Trigger a Story reply on an accessible Story. Chrome opens visibly and stays briefly for inspection; this diagnostic mode never fills or submits the reply. Check whether the native page actually provides a reply field, displays login/consent, or has another obstruction. The returned diagnostic summarizes the observed structure. Stop the process and run `Remove-Item Env:GRAMRIFT_STORY_BROWSER_DEBUG -ErrorAction SilentlyContinue` before restarting normal operation. A visible desktop is required for this diagnostic mode; do not use it on a headless host. Do not share cookies, passwords or private page contents. This is diagnostic assistance, not proof that a native Story reply can be sent.


### Local Protocol Capture Mode (manual Story diagnostics)

This opt-in research mode uses the existing connected Instagram account and a visible Chrome window. It observes a manually performed Story action, not an automated submission. On Windows, stop GramRift and run:

```powershell
cd D:\chatbot\GramRift
git pull --ff-only origin main
Remove-Item Env:GRAMRIFT_STORY_BROWSER_DEBUG -ErrorAction SilentlyContinue
$env:GRAMRIFT_PROTOCOL_CAPTURE = "1"
go run ./cmd/gramrift
```

Select an accessible Story in GramRift (prefer a consenting test account), enter a harmless test label, and click the reply action. This opens the native Instagram Story. Perform one test reply manually in the Instagram window during the 30-second capture window. GramRift will never fill or send the message itself in this mode. Use the local terminal's `Protocol capture saved:` line to locate the `protocol-capture-*.json` report in the selected profile directory. A capture-complete message in the dashboard is diagnostic, not a submission receipt. Review the JSON before sharing it. Do not share session files, browser profiles, HAR files, credentials, raw network logs, or other private data.

Reports are bounded to 240 records and relevant first-party GraphQL/DM endpoints and outgoing WebSocket metadata. Only known structural keys, primitive types, GraphQL operation names, numeric document IDs and HTTP status are retained. Query strings, raw header values, cookie values, raw payload values, response bodies, binary WebSocket contents and arbitrary map keys are excluded. A missing request body is explicitly marked. The capture can be insufficient to determine a binary protocol or verify delivery; it does not implement or replay a new endpoint. Files remain local and are not served or uploaded by GramRift.

Stop GramRift and run `Remove-Item Env:GRAMRIFT_PROTOCOL_CAPTURE -ErrorAction SilentlyContinue` before restarting normal operations. Chrome is needed for this investigation only; no new dependency or mobile API is introduced.

### Native Story reply (captured web mutation)

Normal Story replies now use `POST /api/graphql` with `IGDirectStoryShareReplyMutation`, document ID `29327482173525974`. This operation was observed in a manually generated, sanitized Instagram Web capture. The missing variable fields and response name are corroborated by [Matte protocol documentation](https://github.com/subhashhhhhh/Matte/blob/b260fbafd4c9250b006a63769a86ed9404498660/docs/dm-protocol.md) and [Finsta implementation](https://github.com/cuckcoded/finsta/blob/f2c19bb36befcc1a49d54e9c10bda5482650192d/src/api/dm/slide.rs). The Go implementation uses the existing authenticated session, checks the exact accessible Story and owner, generates a fresh send context, sends once, and requires a message ID in the native mutation response. It never substitutes an ordinary DM or retries with a mobile identity. HTTP 200 in the original capture alone is not proof of delivery.

Direct API: `POST /social/web/action` with `{"action":"story-reply","media_id":"123_456","text":"Hello","confirm":true}`. The dashboard also uses its existing account-confirmed `/social/web/story-browser-action` compatibility route, which now dispatches Story replies to native GraphQL unless `GRAMRIFT_PROTOCOL_CAPTURE=1` or `GRAMRIFT_STORY_BROWSER_DEBUG=1` is explicitly enabled. Disable both variables for normal runtime; no Chrome is launched for a native reply. Public Story comment continues using the browser route. A successful response has `status:acknowledged`, `transport:native_web_graphql`, `message_id`, and `verification_required:true`. Check the recipient's DM or sent conversation for live confirmation. Errors with unknown outcomes must not be retried blindly. This supersedes the earlier unsupported/direct-reply and browser-only descriptions. Live acceptance of the new Go implementation is still required.

### Publisher media picker and native reply toast

The local publisher uses a format-specific drag-and-drop/file-browser picker, with removable image/video previews and carousel ordering. Feed and photo Story accept one JPEG/PNG/WebP image; video Story and Reel require one MP4 (1–60 seconds); only Reel requires one separate cover image; carousel accepts 2–10 ordered photos/videos (MP4 slides 3–60 seconds). All files including cover must fit within the current GramRift 24 MiB combined limit. Switching formats clears the previous selection. The native multipart field names remain `file` and `cover`.

Feed, carousel and Story configure response parsing now recognizes explicit completed media envelopes in addition to the legacy success object. Non-JSON, empty, login HTML or challenge HTML replies produce a bounded diagnostic with byte length, never raw response contents. Ambiguous outcomes still retain the pending journal; inspect the actual account before manually resolving. This is not proof that the failing Feed endpoint has recovered; live acceptance remains required.

A native GraphQL Story reply acknowledged with a valid message ID displays a successful send toast. Delivery/read state is distinct. Unverified browser clicks and uncertain publication responses remain warnings.

Single-file upload slots (Feed, Story photo/video, Reel video and Reel cover) replace their empty dropzone with the selected preview and disable further selection until removal. Only carousel accepts multiple files and retains an add-media dropzone. The API enforces the same counts. Older queued Story jobs ignore their legacy cover attachment; new Story requests must omit `cover`. Upstream Story video acceptance without a separate cover remains subject to live testing.


### Windows publisher protocol capture automation

The standalone scripts `scripts/publisher-capture.ps1` and `scripts/publisher-capture.cjs` automate a single authorized Instagram Web publishing experiment using visible, installed Google Chrome and Playwright Core (Node.js/npm required). The default specimen directory is `%USERPROFILE%\Downloads\speciment`. Feed uses `Mail.png`, Reel uses exactly one `LOADING*.mp4`, and Carousel uses both in that order. Override the directory with `-SpecimenDir`. The script does not depend on the running GramRift gateway or its pending journal.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\publisher-capture.ps1 -Mode Feed -Publish
```

Log in manually in the opened, isolated Chrome context and complete any verification yourself. The script attempts to select the media, proceed through the native composer, enter a fixed test caption, and click Share once. The `-Publish` flag explicitly authorizes one real publication; without it, the script stops before Share. Use `-Mode Reel` or `-Mode Carousel` in separate runs if desired. The native web UI may not expose a compatible composer, particularly for mixed media. The script stops on unavailable/ambiguous controls, never bypasses challenges, and never automatically retries or deletes a post. Story creation is not included because native desktop composer availability has not been established.

Reports are written under `speciment\capture-results\publisher-<mode>-<random>.json`. They include bounded request/response metadata, static endpoint families, allowlisted operation names/document IDs, field shapes, status codes, and limited non-sensitive flags. They do not contain login credentials, cookies, actual caption contents, media bytes, raw URLs/query strings, HAR, or raw response bodies. Response bodies are analyzed only when their declared size is bounded and their content type is JSON; absent response shape is not evidence of failure. `ui_shared_confirmed` is an observed UI success signal, not proof of independent account readback; `share_clicked_unverified` requires checking Instagram before any further attempt. Review the JSON before sharing. This is a diagnostic utility, not a production publisher or a verified direct protocol implementation.



### Feed publication contract observed in a live web capture

A successful manual Feed test reported photo upload at `i.instagram.com/rupload_igphoto/{upload}` followed by `www.instagram.com/api/v1/media/configure` (both HTTP 200). The configure request included `archive_only`, `caption`, `disable_comments`, `fb_dtsg`, `jazoest`, `like_and_view_counts_disabled`, `media_share_flow`, `source_type`, `upload_id`, and `video_subtitles_enabled`, plus redacted fields. GramRift now uses the observed Feed upload host and a separate Feed form with current authenticated document token and the existing checksum convention. The existing validated JPEG normalization is retained (the captured browser uploaded PNG). The existing Story and Reel contracts are unchanged. The capture did not retain the configure response body or the unknown field names, so live acceptance of the Go implementation remains necessary. No automatic retry or pending journal deletion.

The Windows capture script writes incremental reports and captures sanitized configure JSON shape even when Content-Length is absent (up to 256 KiB retained for analysis; no raw body is written). A report is not itself proof of publication. Inspect the account before retrying.


### Repair Center API (administrator; legacy `/app/protocol-center` routes)

The dashboard labels this workspace **Repair Center**; API paths remain under `/app/protocol-center` for compatibility. `GET /app/protocol-center` returns the current capture, recent capture history, Autopilot summary, connection-local health and compiled read catalog. `GET /app/protocol-center/history?id=<report ID>` reads a sanitized archived report. `POST /app/protocol-center/capture` accepts `account_id`, `flow`, `consent:true`, optional `auto_read_updates:true` and optional numeric `own_media_id`; returns 202 on launch. `POST /app/protocol-center/stop` accepts matching `account_id`; completion is observed through GET. `POST /app/protocol-center/activate` accepts `account_id`, `operation`, `path`, `doc_id`, `confirm:true` and optional `own_media_id` (required for Post read). Only matching completed capture evidence and a successful live read decoder allow activation. `POST /app/protocol-center/rollback` accepts matching account, operation, path and confirmation. `POST /app/protocol-center/analyze` accepts matching account, consent and a bounded optional question; uses Doctor BYOK. See [Repair Center](REPAIR-GUIDE.md), [protocol maintenance](PROTOCOL.md) and [Autopilot](AUTOPILOT.md) for privacy, supported operations, limits and recovery rules. No write retry or source-code execution.

`POST /app/protocol-center/delete-capture` accepts `account_id`, `kind` (feed, reel, story), `media_id`, and `confirm:true`. Admin only. It validates exact owned content using readback, then opens the existing authorized browser on that item and starts a deletion capture. The user performs deletion in Instagram. The route returns 202 on capture startup, not deletion success. No direct delete mutation or automatic retry is performed.

The Repair Center status response includes the compiled read `contracts` catalog and completed-capture `candidates` including `feature`, `requires_owned_media`, `response_shape_available`, and `ambiguous`. These are candidates for live semantic validation, not automatically trusted contracts.

`POST /social/web/story-delete` (admin only, experimental) accepts `account_id`, `media_id`, `confirm:true`, and `experimental:true`. Exact active Story ownership is checked before a single native submission. Success response is `submitted_unverified` with `readback` (not_observed, still_visible or unavailable); do not retry an uncertain operation. The contract requires live validation. Experimental owned Feed/Carousel/Reel deletion uses `POST /social/web/owned-media-delete` and explicit reconciliation through `POST /social/web/owned-media-delete-resolve` only under the exact account-local contract-evidence, ownership and confirmation rules described in [Protocol maintenance](PROTOCOL.md#experimental-owned-content-deletion).


### Chatbot integration capability handshake

`GET /app/integration-capabilities` requires a valid profile-scoped Bearer API key. An optional `X-GramRift-Profile` must match the key's profile. It returns `schema_version: 1`, `profile_id`, `scope` and boolean `capabilities` for `send_text`, `send_new`, `send_media`, `typing`, `read_receipts` and `comment_dm`. These are derived from the same authorization rules as the write routes. `typing` is additionally runtime-aware: it is true only for send/chatbot scope while the Iris transport is connected and reporting ready, because `/chat/typing` is unavailable on DGW-only sessions. Additive fields `runtime` (`known`, `connected`, `transport`, `iris_actions`), `features` (including `media_idempotency`, `media_status`, `thread_metadata`, `group_guard`, `comment_watch_pagination`, `comment_watch_auto_resume`, `typing_requires_iris` and `incoming_media_types`) and `limits` are included for capability negotiation. No session, message, credential or upstream request is exposed. A client should separately call `GET /app/status` and compare the expected account ID; this handshake alone does not establish connectivity, delivery or live protocol compatibility. Existing schema v1 consumers continue to see the original fields.

## Chatbot pairing

The administrator can create a profile-scoped `chatbot` integration key through `POST /app/keys`. It unifies the capabilities needed by the paired chatbot channel: `send_text` (`/send/message` and its idempotent retry/status journal), `send_new`, `send_media` (including optional idempotent journal and `/send/media/status`), read receipts, typing (when the Iris runtime is ready), exact single-username lookup and the existing observed web-commerce comment-DM route. It does not grant arbitrary social mutations, publishing or administration. Because the dashboard scope selector exposes read, send, social and comment, create the `chatbot` key through the API when the unified combined channel is desired; separate `send` and `comment` keys remain valid for least privilege.

Basic Auth administrators can call `POST /app/chatbot/watch` during pairing: it preserves an existing watcher (including paused configurations), otherwise discovers up to three owned posts once and uses the existing 180-second watcher. No new worker or historical replay. `comment.received` is included in fresh default webhook subscriptions; explicitly selected subscriptions remain unchanged. `POST /app/chatbot/webhook` (administrator Basic Auth) accepts `{ "url": "https://..." }`, adds the destination without replacing other destinations, preserves the signing secret or creates one, and ensures `message` and `comment.received` subscriptions. It returns the secret only to the authenticated administrator. No gateway settings unrelated to webhooks are changed. Subscription selection is shared across destinations for the selected profile.

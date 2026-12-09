# GramRift

<img src="cmd/gramrift/logo.svg" alt="GramRift logo" width="96" />

**Independent, self-hosted Instagram Direct Messaging gateway written in Go.**

A native Go DM engine with interactive browser authentication, a local dashboard, REST API and signed webhooks. No Python runtime or external Instagram gateway required.

> Experimental pre-alpha. Live compatibility is unverified. Instagram's private web protocol may change or stop working; accounts may be restricted. Only connect accounts you control and automate authorized conversations. Unofficial and not affiliated with Meta or Instagram.

## Quick start (Windows)

Install Go 1.23+ and Chrome or Chromium. In PowerShell:

    git clone https://github.com/valentinohrynt/GramRift.git
    cd GramRift
    go mod tidy
    go run ./cmd/gramrift

Open http://127.0.0.1:18743. The browser prompts for HTTP Basic Authentication. Default local credentials: admin / admin. Click Connect Instagram, complete the official browser login and any security verification, then wait for CONNECTED.

Open **Settings** in the dashboard to manage server host/port, dashboard availability, Basic Auth credentials, Chrome executable, automatic session reconnect, webhook URL/signing secret/event filters and outgoing events. Webhook and credential changes apply immediately; host, port and UI availability require restart. Browser path applies on the next login.

Settings are stored in data/settings.json and override the initial .env configuration on subsequent starts. No manual .env edits are required for normal operation. The storage directory (GRAMRIFT_DATA) remains a startup-only option. To recover from an incorrect setting, stop GramRift and rename data/settings.json, then restart using the .env/default configuration. This preserves the session and event database. Change the default password before sharing access.

For webhook integration, enter the destination URL in Settings, save, and click Test saved webhook. Generate or explicitly reveal the signing secret only when configuring your trusted receiver.

## Implemented (experimental)

- Native Go browser authentication and persistent session; no login timeout, explicit cancel.
- Versioned GraphQL profile, inbox, thread detail and text send.
- Native DGW framing and real-time event receiver with bounded reconnect and resnapshot.
- SQLite durable event journal, deduplication and signed webhook retries.
- Searchable conversation list, selected-thread history, text composer, replies and emoji insertion; media placeholders.
- Embedded local web dashboard and Basic Auth-protected REST API.
- Unit tests and Windows/Linux CI configuration.

## Roadmap

Media sending/download, MQTT fallback, message pagination, reactions/read receipts, multi-account, Docker remote authentication, protocol fixture regression and verified long-running live reliability. See [protocol maintenance](docs/PROTOCOL.md) for scope and live test gates.

[API documentation](docs/API.md) · [Protocol maintenance](docs/PROTOCOL.md) · [Third-party notices](THIRD_PARTY_NOTICES.md)

## Local port configuration

GramRift defaults to 127.0.0.1:18743, separate from common Laravel (8000), Next.js/Node.js (3000), Vite (5173) and GOWA (3000/8080 depending on configuration) development ports. Change the port in Settings (restart required). Before the first saved UI configuration, it can also be set before launching:

    $env:APP_PORT = "18744"
    go run ./cmd/gramrift

A bind failure is reported explicitly; GramRift does not terminate other services or silently move to a different port. The API and GUI share the same listener. Actual port availability depends on the host.

## Security

Default admin:admin is for local development only. Loopback-only by design in this initial release. Account session data is stored locally in the data directory; restrict access using OS permissions and never publish it. Webhook forwarding is opt-in and transmits DM data to the configured endpoint. No automatic message blasting or account login retries.

## Development branch additions

Session export uses AES-256-GCM, with a local key in the same private data directory. Existing session.json migrates after successful save. This is not OS credential vault protection; protect the full directory, including Chromium's profile. Session metadata records observed expiration, not a guarantee of server validity. Local session removal does not revoke Instagram's server-side login. Experimental cursor pagination and manual dead-letter retry are available in the UI. Tagged versions run a binary prerelease workflow; no tag is created automatically.

### Experimental deployment

The Dockerfile and compose.yaml build a non-root Linux gateway for an existing authorized saved session. Host networking is required because the server binds only to loopback; this is not a public/VPS browser-login solution. The container has no Chromium or display. Stop the native process before sharing its data directory; ensure the container UID 10001 can access that directory. Remote login, full Windows Docker networking and container publishing are not verified. Use SSH port forwarding for private server access; do not expose default credentials. The API Explorer and OpenAPI JSON are embedded; the explorer is not Swagger UI. Authenticated /ws/events streams journal events for the current account; reconnect using the last cursor.

### Account profiles (experimental)

Create additional account profiles from Accounts, then select a profile in the top bar and connect Instagram. The default profile keeps the existing data directory; additional profiles have independent storage and browser state under data/profiles. Configure each extra account's webhook and startup reconnect from Accounts. Global Settings still manages the default webhook. Live multi-account validation is outstanding. The redesign uses a horizontal capsule navigation, soft gradient canvas and compact monochrome controls inspired by the supplied visual reference.

Webhook destinations: enter one URL per line (up to eight) for each account. Deliveries are separately persisted, retried and shown in Events. A failed destination does not cause successful destinations to be retried. Adding a URL never replays earlier events to it. Destinations removed from configuration are skipped when encountered by the worker. All URLs in a profile share its signing secret.

Voice notes can be recorded from the chat composer when the local browser supports MediaRecorder audio/mp4. Recording requires microphone permission, is limited to three minutes and 24 MiB, and can be previewed or discarded before sending. Browsers without M4A recording support can attach an existing M4A file. Live voice delivery remains experimental. Overview includes sanitized protocol health diagnostics (cursor, observed/unhandled deltas, reconnect count and last stream activity), not automatic protocol repair.

### Iris / MQTT (experimental)

Overview permits choosing DGW (default), native Iris/MQTT, or DGW with Iris fallback after bounded transport failures. Disconnect before changing the setting. Authentication/rate-limit/stream rejection errors stop rather than trigger fallback. Iris uses a separate persisted cursor, so switching transports may cause gaps or duplicate messages when upstream IDs differ. No gap-free claim. With Iris connected, the UI exposes explicit typing activity, reactions for text messages with known Iris item IDs, and sharing Instagram post/reel links. These protocol operations have synthetic tests but have not been verified on a live account. Story sharing, edit, unsend, forward, read receipts and group management are not implemented.

### Remote browser deployment (experimental, Linux)

`compose.remote.yaml` builds the optional browser image with Chromium, Xvfb, x11vnc and noVNC. Use a private Linux host, unique Basic Auth credentials and a separate random VNC password. Prepare the data directory for UID 10001, set `APP_BASIC_AUTH` and `GRAMRIFT_VNC_PASSWORD` in the local environment, then run `docker compose -f compose.remote.yaml up -d --build`. Stop any other GramRift instance first. From your computer create an SSH tunnel: `ssh -N -L 18743:127.0.0.1:18743 -L 18745:127.0.0.1:18745 user@your-vps`. Visit the local dashboard and click Connect Instagram, then Open remote browser. Enter the VNC password in noVNC and finish login yourself. Ports 18743, 18745 and internal VNC 18746 are bound to loopback; do not publish them. The VNC password alone is not transport encryption. The viewer is shared by the container's accounts; perform one interactive login at a time. The browser sandbox may require supported kernel/container configuration; do not disable sandbox or run privileged to work around it. Persisted Settings may override initial environment values; review existing credentials and Chrome path before moving data. Browser image build and live Instagram login are separate validation steps. The DM engine is still Go; the optional viewer adds websockify's Python dependency.

Check sync in a conversation compares the newest 20 history messages with the local event journal for a selected time range. It reports unmatched IDs and does not replay events or guarantee complete reconciliation.

Experimental GraphQL message actions (edit/unsend own messages, reactions) are accessible from the message menu. Text forwarding uses source attribution; media forwarding is not implemented. Group creation requires known messaging participant IDs from loaded conversations; rename/add/remove actions depend on Instagram permissions. Non-null mutation responses are reported as received, not proof of success; inspect actual Instagram state. Live validation remains required.

Accounts can be archived/restored from the Accounts page when disconnected. Archiving disables new session connections and delivery scheduling, retains the data directory and never revokes an upstream login. In-flight deliveries may finish. Overview exposes per-profile protocol registry editing and reset; only observed document IDs should be used. Changes require reconnect and live validation.

Chats includes experimental message requests viewing and explicit acceptance, and a Seen control for refreshing upstream read receipt IDs. Only exact matches are marked; real-time receipt webhooks and rejecting requests remain unimplemented. The web session may not support pending inbox operations.

Experimental additions: reject pending requests by hiding the request; share a story URL/numeric ID or known native cutout sticker ID through the web session; forward existing attachments when the upstream history includes a numeric attachment FBID. No sticker catalog or unsupported-media reupload is implemented. Instagram may reject these observed endpoint schemas; no mobile identity spoofing or automatic mutation retry.

Additional accounts can be permanently deleted after archive, worker shutdown, and exact UUID confirmation. The default profile remains the global storage anchor and cannot be deleted; its saved session can be removed separately. Group controls include promote/demote after checking live admin membership, nickname and nickname permissions. Official Swagger UI v5.17.14 is vendored and accessible at /swagger/ with no external validator or CDN.

Inbox now loads older pages as the list approaches its end. Searches fetch up to five extra pages at a time, with manual continuation; repeated cursors and failures stop automatic pagination. Search is not a guaranteed global Instagram server-side search. Only the supported inbox folder is fetched; professional Primary/General folder discovery still requires live protocol confirmation. Additional webhook filters support observed DGW reaction/read and Iris reaction, read, explicit text-edit, and typing patches. Unknown schemas remain unhandled; event delivery depends on the active subscription and live payloads.

Opt-in recovery (Overview) checks at most five recent inbox threads and 20 messages each after a transport interruption or DGW resnapshot, bounded to the previous ten minutes. It journals previously unobserved explicit text messages with known sender and identifiers, marking them recovered; it does not send DMs. Recovery is off by default because it can produce webhook deliveries for historical messages. Exact message/item aliases are deduplicated atomically within one account; unmatched cross-transport IDs, media, offline intervals over ten minutes and non-recent conversations are not guaranteed recoverable. No gap-free or exactly-once claim.

## Preview and live acceptance

The release/preview branch triggers a gated Windows/Linux test, binary build and two GHCR image publications. The resulting GitHub Release is explicitly a prerelease; it is not a stable release and does not require merging the experimental branch into main. Package visibility and permissions are controlled by GitHub. See [live acceptance](docs/LIVE-ACCEPTANCE.md) and scripts/live-check.ps1 for 24–72 hour observational testing on an authorized local session. These tests have not yet been executed.

Media troubleshooting: failures now identify preparation, attachment upload or message-send stage. Upload errors include only sanitized HTTP/error codes or schema details; no raw upstream body or session secrets. A send-stage failure may have applied upstream; inspect Instagram before retrying. Media upload uses the authenticated web request headers and millisecond-based offline context ID. Actual compatibility still requires a live send test.

Still image uploads are normalized to JPEG quality 90, flattened on white, stripped of original metadata and resized to a maximum 2048px edge. Input is limited to 32 megapixels and 24 MiB. GIF/video/audio are unchanged. HEIC is not supported. Instagram error 1357031 indicates attachment rejection, not a proven image-format issue; normalization requires live validation. The new transparent SVG mark is reconstructed from the supplied logo.

### Server operations

Settings → Open operations provides Linux host/container metrics, Go runtime counters, optional session validation (off by default; minimum 15 minutes), recent bounded metadata-only audit records, per-account historical webhook delivery counts, SQLite database snapshots and revocable API keys. The snapshot contains private journal data, not browser sessions or encryption keys. Keys are stored as SHA-256 hashes and scoped to one profile (read or read + send). Existing Basic Auth remains the administrator mechanism. No public port exposure, automatic login, live database restore, external alerts are introduced by this change.

Connection alerts are shown in the dashboard while the process is running; these are local alerts, not external push notifications. Operations also permits importing a database snapshot into a fresh archived profile. This restores journal records and historical delivery outcomes, not sessions, secrets or cursors; pending deliveries are marked skipped. The original account remains unchanged. Only import your own trusted GramRift snapshots (64 MiB maximum). Archive/restore controls are in Accounts.

Audit metadata is checkpointed once per minute to audit.json (up to 2,000 entries and configured age). An abrupt stop can lose recent records. Server operations reports cached data directory size, including browser and database storage; scans stop at 20,000 entries and report partial results. This is not a separate media cache.

Maintenance (Settings → Server operations): configure a separate HTTPS/loopback HMAC-signed connection alert webhook, test it and reveal its signing secret. Alerts are metadata only; one notification per observed failure, with failed attempts throttled to 15 minutes. Scheduled database snapshots are optional (6–168 hours), retain 1–14 files per profile, and are downloadable through UI. They are local, private SQLite files, not off-site or full session backups. Both compose variants rotate Docker logs (10 MiB × 3).

Dashboard users (Operations): existing APP_BASIC_AUTH remains administrator access. Create a generated Basic Auth login scoped to a single profile, with viewer (read) or operator (messaging) access. Generated high-entropy passwords are shown once and stored as hashes. Restricted logins cannot change server settings, manage sessions, access backups, view other profiles or reveal webhook secrets. Revocation takes effect on subsequent requests. Dashboard uses the same chat UI with administrative navigation hidden.

Optional HTTPS and host maintenance are documented in [Host maintenance](docs/HOST-MAINTENANCE.md). Operations generates a Caddy deployment plan and shows the configured public URL. Host scripts provide encrypted offline data backup/restore staging and digest-pinned image deployment with startup-probe rollback. These scripts are intentionally not run from the UI. The gateway stays loopback-only; Caddy handles HTTPS, and noVNC stays private. Host integration is not live verified.

Linux VPS stability sampling: `bash scripts/live-check.sh 24` (requires curl and jq); 48/72 hours are also accepted. The script makes read-only calls to the local gateway, and cannot certify end-to-end delivery. CI validates shell syntax and compose configuration, not real VPS installation.

### Direct messaging UX

The dashboard displays live exact-ID read receipts, reaction badges and edit labels from received journal events, where upstream supplies the required identifiers. Typing notices expire after 12 seconds and are separate from connection notices. Chat preferences are browser-local per profile/account, opt-in: mark only the visible opened thread as read (known mid IDs, no automatic retry), and experimental automatic Iris typing with throttling and idle stop. The media/links gallery covers currently loaded history only; no automatic media storage. Presence is not inferred from recent DMs or gateway connection state. Historical reaction state and live receipt state outside the available journal are not guaranteed complete.

Optional server-wide auto-read is configurable per profile from Overview. It runs independently of the dashboard, using a bounded queue and only new ordinary incoming messages with known long thread IDs from the initial or resnapshot inbox. Messages without a known mapping or fresh timestamp, ephemeral Raven messages, and recovery messages are skipped. Disabled by default; the worker pauses on the first failed request until the next gateway connection. `message.unread` webhook recognizes the exact observed DGW mark-unread delta; a native upstream mark-unread mutation is not implemented.

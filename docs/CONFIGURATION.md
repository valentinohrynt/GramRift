# Configuration

[Back to README](../README.md)

## Precedence

For native execution, pre-existing environment variables override `.env`. Persisted `data/settings.json` overrides initial server settings after the dashboard saves them. Additional profiles retain their own settings. Docker Compose reads its local `.env` for substitution, but only explicitly passed environment variables reach the container; use the dashboard for settings not mapped by Compose.

## Environment variables

| Variable | Default | Purpose |
| --- | --- | --- |
| APP_HOST | 127.0.0.1 | Loopback listener only (localhost or ::1 also supported). `0.0.0.0` is accepted only when explicit `GRAMRIFT_CONTAINER_MODE=true` is enabled inside an isolated Docker container; native execution rejects it. |
| APP_PORT | 18743 | Local HTTP port, 1024-65535 |
| GRAMRIFT_CONTAINER_MODE | false | Explicit Windows/bridge Docker container opt-in. Allows container-internal `0.0.0.0` binding; host-safe loopback validation remains the default. Do not set on native hosts. |
| GRAMRIFT_REMOTE_BROWSER_BIND | 127.0.0.1 | Internal noVNC/websockify bind address. Linux host-network default is loopback; the Windows bridge Compose sets `0.0.0.0` inside the container with host publishing restricted to `127.0.0.1:18745`. x11vnc stays on `127.0.0.1:18746`. |
| APP_BASIC_AUTH | admin:admin | Initial admin credentials; comma-separated username:password entries |
| APP_UI_ENABLED | true | Enable embedded dashboard |
| APP_PUBLIC_URL | empty | Optional exact HTTPS hostname, no path or port |
| GRAMRIFT_ADDR | empty | Legacy bootstrap listener override |
| GRAMRIFT_DATA | data | Private data directory; startup-only |
| GRAMRIFT_CHROME | auto | Browser executable override |
| GRAMRIFT_PROXY | empty | Optional outbound HTTP(S) or SOCKS5 proxy for browser login plus Instagram API, media and WebSocket traffic. Use one stable egress address (e.g. `http://host:3128` or `socks5h://127.0.0.1:1080`); webhook delivery remains direct. |
| INSTAGRAM_AUTO_RECONNECT | true | Start with saved session if available and retry after a FAILED connection state |
| INSTAGRAM_WEBHOOK | empty | Up to 8 HTTPS or loopback HTTP URLs, comma/newline separated |
| INSTAGRAM_WEBHOOK_SECRET | generated when needed | HMAC signing secret, minimum 32 characters |
| INSTAGRAM_WEBHOOK_EVENTS | message,message.deleted,stream.resnapshot,comment.received | Comma-separated supported event filters when unset; an explicit list is honored |
| INSTAGRAM_WEBHOOK_INCLUDE_OUTGOING | false | Include outgoing message events |
| GRAMRIFT_WEBHOOK_URL | empty | Legacy webhook URL fallback |
| GRAMRIFT_WEBHOOK_SECRET | empty | Legacy secret fallback |
| GRAMRIFT_REMOTE_BROWSER | false | Remote browser deployment indicator |
| GRAMRIFT_VNC_PASSWORD | required in remote Compose | Separate remote viewer password |
| GRAMRIFT_AUTOPILOT_GITHUB_TOKEN | empty | Optional fine-grained GitHub credential for reviewed shared protocol updates and technical repair proposals; never commit a real token |

Use [the example configuration](../.env.example) as a native bootstrap template. Keep secret values outside Git. Public HTTPS mode requires administrator passwords at least 16 characters long and accepts the exact configured host only through a loopback proxy. See [host maintenance](HOST-MAINTENANCE.md).

`GRAMRIFT_PROXY` routes interactive browser login plus all Instagram API, media and WebSocket traffic through one proxy endpoint, so sessions keep a consistent egress address. HTTP(S) proxies and SOCKS5/SOCKS5H proxies are supported (`http://host:3128`, `socks5h://127.0.0.1:1080` for a remote SSH dynamic SOCKS tunnel). Webhook delivery stays direct. Authenticated proxy URLs are supported by API clients; Chrome prompts interactively for proxy credentials. Prefer a proxy reachable only over a private tunnel/loopback and restrict it to the gateway host.

**Network disclaimer:** Instagram's web login is risk-scored. Some VPS/datacenter IP addresses are rate-limited (`HTTP 429`), challenged or rejected even with valid credentials, whereas a local/residential connection normally works. GramRift may therefore not operate normally on every VPS. `GRAMRIFT_PROXY` does not create a clean address by itself: provide a trusted residential/ISP HTTP(S) proxy (static or sticky egress), use a non-flagged network, or use the official Instagram messaging API for production. Free proxies, shared VPN exits and Cloudflare Workers are not reliable egress solutions.

## Dashboard settings

| Setting | Effect |
| --- | --- |
| Host/port and UI availability | Saved; restart required |
| Basic Auth | Applied to subsequent requests |
| Webhook destinations | Saving a URL enables delivery; a signing secret is generated when needed and existing advanced overrides are retained |
| Advanced webhook settings | Optional custom signing secret, event subscriptions, signed-alert destination and outgoing-message inclusion |
| Chrome path | Used at next interactive login |
| Auto reconnect | Connect saved session at startup and retry after a FAILED connection state |
| Transport | Change while disconnected: dgw, iris, auto |
| Recovery | Opt-in recent text recovery; can emit historical webhooks |
| Server auto-read | Opt-in for fresh incoming messages with known identifiers; runs with UI closed |
| Chat preferences | Browser-local per profile/account, visible-chat auto-read and Iris auto-typing |
| Protocol registry | Disconnected-only document IDs; Repair Center provides guided capture and validated adaptive read overrides separately |

Additional accounts are created under Accounts. Use the top-bar selector to operate on the correct account. Use the Webhooks page to configure the selected profile directly; the same delivery settings remain available for compatibility under Settings for the default account and Accounts for additional profiles. Archive requires disconnecting, and permanent deletion requires an archived additional profile and exact UUID confirmation. Local session deletion is not upstream logout.

## Operations

The Operations page exposes:
- Session validation every 15–1440 minutes (0 disables); no automatic login on failure.
- Metadata-only audit retention of 1–168 hours, maximum 2,000 records, checkpointed once per minute.
- Local connection alerts and a separate optional signed external webhook.
- Historical webhook statistics over 1–90 days; counts are per destination.
- Scheduled SQLite snapshots every 6–168 hours (0 disables), retention 1–14 per profile. Local scheduled snapshots are limited to 256 MiB each.
- Download a database snapshot or import trusted journal history up to 64 MiB into a separate archived profile. No live overwrite, session import, stream cursor or pending webhook replay in database-only import.
- Create/revoke profile-scoped API keys and restricted dashboard logins (viewer or operator).

API keys are bound to one profile and one scope. `read` covers baseline read endpoints; `send` adds existing-chat and single-recipient DM sends, username lookup and `/send/message/status`; `social` adds explicit social mutations and publisher controls; `comment` adds only the observed web-commerce comment-DM write route; `chatbot` combines the DM and comment-DM write permissions for pairing. The dashboard select offers read, send, social and comment; `POST /app/keys` also accepts `chatbot`. Keys are stored as hashes and returned once at creation. Administrator bootstrap credentials and webhook signing secrets are sensitive configuration values; protect the storage directory even when session encryption is enabled.

## Storage

The default profile uses the root data directory; additional profiles are stored under `data/profiles/`. Important items include SQLite `gateway.db` (and WAL/SHM files), browser profiles, session export/key, settings, disposable media cache, API key/operator records, audit data, adaptive overrides, Autopilot state, account-scoped `shared-protocols-*.json` snapshots and scheduled backups. The Windows Docker deployment isolates its persistent data in `data-windows-docker/` instead of sharing native `data/`; see [Windows Docker Desktop](WINDOWS-DOCKER.md).

Do not copy an active SQLite database as a full backup. Use the snapshot UI for journal data or stop the gateway and follow the encrypted host backup guide. Keep a separate secure copy of deployment configuration. Never share raw session or browser files, signing secrets, database dumps or private message data.

For invalid saved server settings, stop the gateway, securely move `settings.json` aside, and restart with safe bootstrap configuration. Do not delete the session/database to fix a settings-only issue.

## Incoming media configuration

Configure per profile in the Media dashboard, or GET/PUT /app/media/settings. Persistent settings are stored in media-settings.json. Default: auto_download=false; types=image,audio,video,gif,sticker; max_mb=25; quota_mb=512; retention_days=7. No environment variables are required. Limits are in MiB; retention 0 disables time-based cleanup, not quota. See [API reference](API.md#incoming-media-and-normalized-message-context-schema-v2).

## Meta adapter (development preview)

Configure per selected profile under Social → Meta settings. Credentials are encrypted in meta.enc with local meta.key. Jobs are stored in publisher.json. Keep these files private. No environment edits required. See [API reference](API.md#social-workspace-development-preview).

Optional Meta app_secret and verify_token are stored in the same encrypted configuration. Enable comment.received in Webhooks only after the Meta callback is configured.

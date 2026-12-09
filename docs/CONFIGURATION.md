# Configuration

[Back to README](../README.md)

## Precedence

For native execution, pre-existing environment variables override `.env`. Persisted `data/settings.json` overrides initial server settings after the dashboard saves them. Additional profiles retain their own settings. Docker Compose reads its local `.env` for substitution, but only explicitly passed environment variables reach the container; use the dashboard for settings not mapped by Compose.

## Environment variables

| Variable | Default | Purpose |
| --- | --- | --- |
| APP_HOST | 127.0.0.1 | Loopback listener only (localhost or ::1 also supported) |
| APP_PORT | 18743 | Local HTTP port, 1024–65535 |
| APP_BASIC_AUTH | admin:admin | Initial admin credentials; comma-separated username:password entries |
| APP_UI_ENABLED | true | Enable embedded dashboard |
| APP_PUBLIC_URL | empty | Optional exact HTTPS hostname, no path or port |
| GRAMRIFT_ADDR | empty | Legacy bootstrap listener override |
| GRAMRIFT_DATA | data | Private data directory; startup-only |
| GRAMRIFT_CHROME | auto | Browser executable override |
| INSTAGRAM_AUTO_RECONNECT | true | Start with saved session if available |
| INSTAGRAM_WEBHOOK | empty | Up to 8 HTTPS or loopback HTTP URLs, comma/newline separated |
| INSTAGRAM_WEBHOOK_SECRET | generated when needed | HMAC signing secret, minimum 32 characters |
| INSTAGRAM_WEBHOOK_EVENTS | message,message.deleted,stream.resnapshot | Comma-separated supported event filters |
| INSTAGRAM_WEBHOOK_INCLUDE_OUTGOING | false | Include outgoing message events |
| GRAMRIFT_WEBHOOK_URL | empty | Legacy webhook URL fallback |
| GRAMRIFT_WEBHOOK_SECRET | empty | Legacy secret fallback |
| GRAMRIFT_REMOTE_BROWSER | false | Remote browser deployment indicator |
| GRAMRIFT_VNC_PASSWORD | required in remote Compose | Separate remote viewer password |

Use [the example configuration](../.env.example) as a native bootstrap template. Keep secret values outside Git. Public HTTPS mode requires administrator passwords at least 16 characters long and accepts the exact configured host only through a loopback proxy. See [host maintenance](HOST-MAINTENANCE.md).

## Dashboard settings

| Setting | Effect |
| --- | --- |
| Host/port and UI availability | Saved; restart required |
| Basic Auth, webhook destinations/secret/events | Applied to subsequent requests/deliveries |
| Chrome path | Used at next interactive login |
| Auto reconnect | Used when starting with a saved session |
| Transport | Change while disconnected: dgw, iris, auto |
| Recovery | Opt-in recent text recovery; can emit historical webhooks |
| Server auto-read | Opt-in for fresh incoming messages with known identifiers; runs with UI closed |
| Chat preferences | Browser-local per profile/account, visible-chat auto-read and Iris auto-typing |
| Protocol registry | Edit only while disconnected and only with validated protocol observations |

Additional accounts are created under Accounts. Use the top-bar selector to operate on the correct account. Use the Webhooks page to configure the selected profile directly. The same settings remain available in Settings for the default account and Accounts for additional profiles. Archive requires disconnecting, and permanent deletion requires an archived additional profile and exact UUID confirmation. Local session deletion is not upstream logout.

## Operations

The Operations page exposes:
- Session validation every 15–1440 minutes (0 disables); no automatic login on failure.
- Metadata-only audit retention of 1–168 hours, maximum 2,000 records, checkpointed once per minute.
- Local connection alerts and a separate optional signed external webhook.
- Historical webhook statistics over 1–90 days; counts are per destination.
- Scheduled SQLite snapshots every 6–168 hours (0 disables), retention 1–14 per profile. Local scheduled snapshots are limited to 256 MiB each.
- Download a database snapshot or import trusted journal history up to 64 MiB into a separate archived profile. No live overwrite, session import, stream cursor or pending webhook replay in database-only import.
- Create/revoke profile-scoped API keys (read or send) and restricted dashboard logins (viewer or operator).

Keys and generated restricted-user passwords are high-entropy credentials stored as hashes and displayed once at creation. Administrator bootstrap credentials and webhook signing secrets are sensitive configuration values; protect the storage directory even when session encryption is enabled.

## Storage

The default profile uses the root data directory; additional profiles are stored under `data/profiles/`. Important items include SQLite `gateway.db` (and WAL/SHM files), browser profiles, session export/key, settings, protocol and automation preferences, API key/operator records, audit data and scheduled snapshots.

Do not copy an active SQLite database as a full backup. Use the snapshot UI for journal data or stop the gateway and follow the encrypted host backup guide. Keep a separate secure copy of deployment configuration. Never share raw session or browser files, signing secrets, database dumps or private message data.

For invalid saved server settings, stop the gateway, securely move `settings.json` aside, and restart with safe bootstrap configuration. Do not delete the session/database to fix a settings-only issue.

## Incoming media configuration

Configure per profile in the Media dashboard, or GET/PUT /app/media/settings. Persistent settings are stored in media-settings.json. Default: auto_download=false; types=image,audio,video,gif,sticker; max_mb=25; quota_mb=512; retention_days=7. No environment variables are required. Limits are in MiB; retention 0 disables time-based cleanup, not quota. See [API reference](API.md#incoming-media-and-normalized-message-context-schema-v2).

## Meta adapter (development preview)

Configure per selected profile under Social → Meta settings. Credentials are encrypted in meta.enc with local meta.key. Jobs are stored in publisher.json. Keep these files private. No environment edits required. See [API reference](API.md#social-workspace-development-preview).

Optional Meta app_secret and verify_token are stored in the same encrypted configuration. Enable comment.received in Webhooks only after the Meta callback is configured.

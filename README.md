<div align="center">
  <img src="./cmd/gramrift/logo.svg" alt="GramRift logo" width="160" height="160" />

  <h1>GramRift</h1>
  <p><strong>Self-hosted Instagram Direct Messaging gateway</strong></p>
  <p>Native Go engine · Web dashboard · REST API · Signed webhooks</p>
  <p><a href="https://valentinohrynt.github.io/GramRift/"><strong>Documentation website</strong></a> · <a href="docs/DASHBOARD.md">Dashboard user guide</a></p>

  [![CI](https://github.com/valentinohrynt/GramRift/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/valentinohrynt/GramRift/actions/workflows/ci.yml)
  [![Container build](https://github.com/valentinohrynt/GramRift/actions/workflows/container.yml/badge.svg?branch=main)](https://github.com/valentinohrynt/GramRift/actions/workflows/container.yml)
  [![Responsive dashboard](https://github.com/valentinohrynt/GramRift/actions/workflows/responsive.yml/badge.svg?branch=main)](https://github.com/valentinohrynt/GramRift/actions/workflows/responsive.yml)
  [![Releases](https://img.shields.io/github/v/release/valentinohrynt/GramRift?include_prereleases&label=release)](https://github.com/valentinohrynt/GramRift/releases)

  [Quick start](#quick-start) · [Features](#features) · [API](docs/API.md) · [Configuration](docs/CONFIGURATION.md) · [Troubleshooting](docs/TROUBLESHOOTING.md)
</div>

---

**GramRift** is a self-hosted, open-source Instagram DM gateway written in Go. It provides an experimental Instagram Direct Messaging REST API, signed webhooks, real-time messaging events, multi-account session management, and a web inbox for developers integrating authorized Instagram accounts with their own applications, customer-service tools and chatbots. Inspired by the self-hosted gateway architecture of [GOWA](https://github.com/aldinokemal/go-whatsapp-web-multidevice), it implements its own Instagram messaging engine in Go rather than wrapping WhatsApp or a Python Instagram gateway.

> **Experimental / pre-alpha.** GramRift uses unofficial Instagram web protocols that may change without notice. Automated tests do not certify every operation against Instagram, and formal 24–72 hour live acceptance remains outstanding. Use only accounts you control and authorized conversations. GramRift is not affiliated with Instagram or Meta.

## Features

All rows describe implemented capabilities, not a guarantee of live compatibility.

| Area | Capabilities | Limitations |
| --- | --- | --- |
| Authentication | Interactive browser login, manual verification, persistent encrypted sessions, reconnect | Server-side session expiry and account restrictions still apply |
| Accounts | Independent profiles, profile selection, archive/restore, deletion of additional archived profiles | Default profile is the storage anchor; do not connect one account to multiple profiles |
| Inbox | Cursor pagination, infinite scroll, bounded search, conversation history | Not exhaustive global search; Primary/General folders unsupported |
| Messaging | Text, reply, emoji, recipient lookup, new DM, edit, unsend, reaction | Upstream mutation confirmation varies |
| Media | Image, GIF, video, audio, M4A voice notes, supported attachment forwarding | Native single-message captions unsupported; sticker tray/send experimental |
| Sharing | Text forwarding, known attachment IDs, known story/cutout sticker IDs, post/reel sharing with Iris | Experimental; not a full Story or Reels client |
| Read & typing | Mark read, exact-ID Seen badges, live read/reaction/edit updates, opt-in auto-read, Iris typing | Selected-thread activity snapshot experimental; no native mark-unread mutation |
| Group chats | Create, rename, add/remove members, promote/demote, nicknames and nickname permissions | Requires correct upstream identifiers and permissions |
| Requests | Pending inbox, approve and decline | Availability depends on web session |
| Realtime | DGW (default), Iris/MQTT (experimental), bounded fallback, authenticated WebSocket event stream | Transport-specific event coverage; no gap-free guarantee |
| Webhooks | HMAC signing, up to 8 destinations per profile, independent retries, dead-letter retry | At-least-once delivery; receiver must deduplicate |
| Security | Admin Basic Auth, scoped API keys, profile-bound viewer/operator accounts | Loopback by default; secure proxy required for public access |
| Operations | Health checks, connection alerts, audit log, historical statistics, database snapshots and scheduled backups | Full data restore and image update run on the host |
| Deployment | Windows/Linux source builds, Linux Docker, optional remote browser, optional Caddy HTTPS | Real VPS acceptance and long-running stability remain outstanding |

## Architecture

~~~mermaid
flowchart LR
  A[Authorized Instagram account] <-->|Web GraphQL / DGW / Iris| B[GramRift Go gateway]
  B <--> C[(SQLite journal and private session storage)]
  D[Dashboard / Swagger UI] <-->|REST API| B
  E[Chatbot / integration] <-->|Scoped REST API| B
  B -->|Signed webhooks| E
  B -->|Journal WebSocket| F[Authorized event consumer]
~~~

The main gateway and embedded dashboard share one HTTP listener. Each additional account profile has isolated session storage, protocol settings, event database and webhook configuration. The optional Linux browser container includes Chromium and noVNC (websockify adds a Python dependency for the viewer, not the DM engine).

## Quick start

### Windows / local development

Requirements: Git, Go 1.23 or newer, Chrome or Chromium.

~~~powershell
git clone https://github.com/valentinohrynt/GramRift.git
cd GramRift
go mod tidy
go run ./cmd/gramrift
~~~

Open [http://127.0.0.1:18743](http://127.0.0.1:18743). The initial local-development credentials are `admin` / `admin`. Change them in Settings before sharing access. Click **Connect Instagram**, complete the browser login and any requested security verification, and wait for `CONNECTED`.

To update an existing checkout, stop the process first, then:

~~~powershell
git switch main
git pull --ff-only origin main
go mod tidy
go run ./cmd/gramrift
~~~

Preserve the private `data/` directory when updating.

### Ubuntu Server / Docker with remote browser

Requirements: Linux host, Git, Docker Engine, Docker Compose plugin, OpenSSL and SSH. Do not run a second gateway against the same storage.

~~~bash
mkdir -p ~/services
cd ~/services
git clone https://github.com/valentinohrynt/GramRift.git
cd GramRift
mkdir -p data
sudo chown -R 10001:10001 data
umask 077
printf 'APP_BASIC_AUTH=admin:%s\nGRAMRIFT_VNC_PASSWORD=%s\n' \
  "$(openssl rand -hex 24)" "$(openssl rand -hex 4)" > .env
sudo docker compose -f compose.remote.yaml up -d --build
sudo docker compose -f compose.remote.yaml ps
~~~

From your computer, forward the private ports over SSH (replace the SSH username and host):

~~~bash
ssh -N -L 18743:127.0.0.1:18743 -L 18745:127.0.0.1:18745 ubuntu@YOUR_VPS
~~~

Open the local dashboard, authenticate with your generated Basic Auth credentials, choose **Connect Instagram**, then open the remote browser at [http://127.0.0.1:18745/vnc.html](http://127.0.0.1:18745/vnc.html). Complete login yourself. Once connected, closing the SSH tunnel does not stop the gateway.

~~~bash
sudo docker compose -f compose.remote.yaml logs --tail=100 gramrift
~~~

The noVNC display is shared between interactive logins; connect one profile at a time. Keep ports 18743, 18745 and 18746 private. For an already valid saved session, `compose.yaml` is a lighter gateway-only alternative without browser login.

See [host maintenance](docs/HOST-MAINTENANCE.md) for HTTPS, full encrypted backups, digest-pinned updates and rollback. These require host access, not a privileged dashboard.

### Prebuilt releases

Visit [GitHub Releases](https://github.com/valentinohrynt/GramRift/releases) for available Windows/Linux AMD64 binaries and checksums. Preview images are published to `ghcr.io/valentinohrynt/gramrift` and `ghcr.io/valentinohrynt/gramrift-browser` with commit-specific tags. Use the exact release tag or verified digest; published previews may lag behind main. Do not assume a stable or latest image exists.

## Dashboard

All ten primary pages are accessible from the top navigation. See the [complete dashboard guide](docs/DASHBOARD.md) and [documentation website](https://valentinohrynt.github.io/GramRift/).

| Page | Purpose |
| --- | --- |
| Overview | Connection and session health, journal metrics, transport, recovery and auto-read |
| Inbox | Conversations, composer, message actions, requests, preferences and gallery |
| Accounts | Profile lifecycle, selection and account settings |
| Webhooks | Per-account URL destinations, signing, event subscriptions and delivery test |
| Media | Incoming media settings, storage quota, retention and cache |
| Events | Journal, delivery outcomes and dead-letter retries |
| API | API explorer and Swagger |
| Settings | Gateway, authentication, connection and default account preferences |
| Operations | Metrics, alerts, backup, audit, hosting, dashboard roles and scoped API keys |
| Doctor | Local diagnostics and optional OpenRouter BYOK AI analysis |

## Integration example

Obtain the conversation's actual identifiers from the inbox. Keep Instagram identifiers as strings; a long thread ID, thread FBID and thread key are not interchangeable.

~~~bash
curl -u admin http://127.0.0.1:18743/app/status
curl -u admin http://127.0.0.1:18743/chats
~~~

After creating a **Read + Send** key in Operations, use its generated token in your backend:

~~~bash
curl http://127.0.0.1:18743/send/message \
  -H "Authorization: Bearer $GRAMRIFT_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"chat_id":"YOUR_THREAD_ID","message":"Hello from GramRift"}'
~~~

The example assumes the environment variable is already populated securely. Keys are bound to one profile. A 502 or timeout can mean the outcome is unknown; check Instagram before retrying any mutation.

Configure the webhook receiver in the Webhooks page for the selected account. Verify `X-Hub-Signature-256` against the exact request body, deduplicate `X-GramRift-Event-ID`, persist the event before returning a 2xx, and process it asynchronously in your own application. See [API reference](docs/API.md#webhooks) for the envelope and event types.

## Configuration and data

Native startup reads environment variables and optionally `.env`. Saved dashboard settings override bootstrap values; changes to listening address and UI availability require restart. Compose passes only variables explicitly listed in its service environment. See [configuration](docs/CONFIGURATION.md).

Session export uses AES-256-GCM with a local key in the same private storage directory. That directory also holds browser state, settings, webhook secrets, SQLite journals, profiles and backups. Treat the entire directory as sensitive. Never commit `.env`, session files, private databases or raw protocol captures.

## Documentation

| Guide | Contents |
| --- | --- |
| [Dashboard guide](docs/DASHBOARD.md) | Complete guide to all dashboard pages and controls |
| [Doctor AI](docs/DOCTOR.md) | Native diagnostics and optional OpenRouter BYOK |
| [Configuration](docs/CONFIGURATION.md) | Environment variables, profile settings, auto-read, credentials and storage |
| [REST API and webhooks](docs/API.md) | Authentication, identifiers, requests, payloads and endpoint reference |
| [Host maintenance](docs/HOST-MAINTENANCE.md) | Linux HTTPS, encrypted full backup, staged restore, pinned update and rollback |
| [Troubleshooting](docs/TROUBLESHOOTING.md) | Login, session, media, webhook, inbox and VPS diagnostics |
| [Protocol maintenance](docs/PROTOCOL.md) | Versioned schemas, transport behavior and fixture rules |
| [Live acceptance](docs/LIVE-ACCEPTANCE.md) | Controlled test checklist and 24–72 hour observation |
| [Documentation and publishing](docs/README.md) | Documentation build and GitHub Pages |
| [Search indexing](docs/SEO.md) | Repository discoverability and sitemap |
| [Third-party notices](THIRD_PARTY_NOTICES.md) | Upstream references, adapted protocol notices and vendored Swagger UI |

## Development

The `develop/gramrift-next` branch is automatically synchronized after pushes to `main` by the [Sync development workflow](.github/workflows/sync-development.yml). It fast-forwards when possible, preserves independent development commits with a normal merge, and stops without pushing on merge conflicts or concurrent non-fast-forward changes. It never force-pushes. Manual runs are available in GitHub Actions. Pushes made with the workflow's `GITHUB_TOKEN` do not automatically trigger other push-based workflows; run relevant CI checks explicitly if a divergent merge requires validation.

~~~bash
go mod tidy
go vet ./...
go test -race ./...
node tests/dashboard.mjs
npm install --no-save --no-package-lock playwright@1.51.1
npx playwright install chromium
node tests/responsive.mjs
~~~

Use Node.js 22 for dashboard tests. Linux environments may also need Playwright browser system dependencies. The browser tests use synthetic fixtures, not real Instagram accounts. GitHub Actions runs Go tests, Windows/Linux checks, Docker builds, responsive dashboard tests and host script/configuration checks.

## Roadmap

Open work includes persistent presence subscriptions, complete realtime coverage, global message search, professional inbox folders, more chat/group controls, direct-protocol native Story replies and comment writes, full Story comment listing, embedded voice/video calls, incoming call handling, and fuller recovery. The development branch now includes experimental web Story/Feed/Reel publishing, Notes, selected-thread presence, native sticker tray/send and saved collection management. These operations require live acceptance. Track [acceptance issue #2](https://github.com/valentinohrynt/GramRift/issues/2). No unsupported private API operation is considered implemented simply because a UI exists.

## Credits

GramRift is developed by [Valentino Hariyanto](https://github.com/valentinohrynt).

GOWA, created by [Aldino Kemal](https://github.com/aldinokemal), is an architectural inspiration; GramRift does not claim ownership of GOWA. Instagram protocol references include Aerogram, igrapiweb, instagrapi and mautrix/meta. See [third-party notices](THIRD_PARTY_NOTICES.md) for attribution and relevant upstream license text.

GramRift is an independent unofficial project and is not endorsed by Instagram, Meta, GOWA or the referenced projects.

The dashboard uses a fixed light workspace with black top navigation, white outlined cards, responsive mobile navigation, a conversation search shortcut, live journal analytics and right-side detail panels on desktop. Responsive fixtures cover five viewport sizes, recipient resolution and attachment selection. All nine primary pages are directly accessible to administrators.

For normalized JPEG and MP4 audio, the experimental uploader uses the observed Instagram raw web attachment service instead of Mercury. Other media retain the existing route. Live media acceptance remains required.

The dashboard uses a profile-scoped cursor feed for incoming message, read, reaction and edit updates, with periodic visible inbox/history reconciliation and backoff. The composer supports attachment plus accompanying text in one click (two consecutive Instagram messages; native single-message captions remain unsupported). Partial failures preserve the unsent text without re-uploading the acknowledged attachment.

### Social workspace (dev preview)

Experimental social reads and actions, shared DM media resolver, optional official Meta adapter, scheduled professional publishing and comment moderation. See [API guide](docs/API.md#social-workspace-development-preview). Live compatibility and several consumer features remain outstanding.

### Web-only commerce (dev)

Opt-in own-post comment monitoring, signed context webhooks and ordinary DM delivery to verified commenters who request contact. No Meta Graph API token required. See [API guide](docs/API.md#web-only-commerce-experimental-no-meta-graph-api). Experimental, pending live acceptance.

The development branch also includes experimental native browser Story reply/comment and local voice/video call actions, mixed photo/video carousel publishing, saved collection membership, and persistent web scheduling. Browser calls run in a visible Chrome window on the host, not inside the dashboard; these features require live acceptance. See [API documentation](docs/API.md).

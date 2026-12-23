<div align="center">
  <img src="./cmd/gramrift/logo.svg" alt="GramRift logo" width="160" height="160" />

  <h1>GramRift</h1>
  <p><strong>Self-hosted Instagram Direct Messaging gateway</strong></p>
  <p>Native Go engine · Web dashboard · REST API · Signed webhooks</p>
  <p><a href="docs/README.md"><strong>Documentation index</strong></a> · <a href="docs/DASHBOARD.md">Dashboard user guide</a></p>

  <p><a href="#quick-start">Quick start</a> · <a href="#features">Features</a> · <a href="docs/API.md">API</a> · <a href="docs/CONFIGURATION.md">Configuration</a> · <a href="docs/TROUBLESHOOTING.md">Troubleshooting</a></p>
</div>

---

**GramRift** is a self-hosted, open-source Instagram DM gateway written in Go. It provides an experimental Instagram Direct Messaging REST API, signed webhooks, real-time messaging events, multi-account session management, and a web inbox for developers integrating authorized Instagram accounts with their own applications, customer-service tools and chatbots. Inspired by the self-hosted gateway architecture of [GOWA](https://github.com/aldinokemal/go-whatsapp-web-multidevice), it implements its own Instagram messaging engine in Go rather than wrapping WhatsApp or a Python Instagram gateway.

> **Experimental / pre-alpha.** GramRift uses unofficial Instagram web protocols that may change without notice. Automated tests do not certify every operation against Instagram, and formal 24-72 hour live acceptance remains outstanding. Use only accounts you control and authorized conversations. GramRift is not affiliated with Instagram or Meta.

> **VPS / datacenter network disclaimer.** Instagram applies risk-based checks to web login and API traffic. Some VPS/datacenter IP addresses are rate-limited, challenged or rejected (`HTTP 429` or generic login errors) even with valid credentials, while local/residential connections normally work. GramRift may therefore not operate normally on every VPS. Stop retrying from a flagged address; use a clean IP or configure `GRAMRIFT_PROXY` with a trusted HTTP(S) proxy on a residential/ISP egress, or use the official Instagram messaging API for production.

## Features

All rows describe implemented capabilities, not a guarantee of live compatibility.

| Area | Capabilities | Limitations |
| --- | --- | --- |
| Authentication | Interactive browser login, manual verification, persistent encrypted sessions, reconnect | Server-side session expiry and account restrictions still apply |
| Accounts | Independent profiles, profile selection, archive/restore, deletion of additional archived profiles | Default profile is the storage anchor; do not connect one account to multiple profiles |
| Inbox | Cursor pagination, infinite scroll, bounded search, conversation history | Not exhaustive global search; Primary/General folders unsupported |
| Messaging | Text, reply, emoji, recipient lookup, new DM, edit, unsend, reaction, idempotent text retry journal and read-only send-status lookup | Upstream mutation confirmation varies; an acknowledgement is not proof of delivery |
| Media | Image, GIF, video, audio, M4A voice notes, supported attachment forwarding | Native single-message captions unsupported; sticker tray/send experimental |
| Sharing | Text forwarding, known attachment IDs, known story/cutout sticker IDs, post/reel sharing with Iris, experimental native Story reply | Experimental; not a full Story or Reels client; live acceptance required |
| Read & typing | Mark read, exact-ID Seen badges, live read/reaction/edit updates, opt-in auto-read, Iris typing | Selected-thread activity snapshot experimental; no native mark-unread mutation |
| Group chats | Create, rename, add/remove members, promote/demote, nicknames and nickname permissions | Requires correct upstream identifiers and permissions |
| Requests | Pending inbox, approve and decline | Availability depends on web session |
| Realtime | DGW (default), Iris/MQTT (experimental), bounded fallback, authenticated WebSocket event stream | Transport-specific event coverage; no gap-free guarantee |
| Webhooks | HMAC signing, up to 8 destinations per profile with independent parallel delivery, durable retries, dead-letter retry, queue-health diagnostics | At-least-once delivery; receiver must deduplicate |
| Security | Admin Basic Auth, profile-bound viewer/operator accounts, scoped API keys for read, send, social, comment and chatbot integrations | Loopback by default; secure proxy required for public access |
| Operations | Health checks, connection alerts, audit log, statistics, database snapshots, scheduled backups, Repair Center and opt-in Autopilot read-only maintenance | Full data restore and image updates run on the host; live acceptance remains outstanding |
| Deployment | Windows/Linux source builds, local Linux Docker Compose builds, Windows Docker Desktop bridge Compose with optional remote browser, optional Caddy HTTPS | No automatic release or image publishing workflow is included |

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

### Windows Docker Desktop (bridge network, remote browser)

Requirements: Windows 10/11, Docker Desktop with Linux containers, PowerShell, Go only if building outside Docker. Docker Desktop on Windows should use the Windows-specific bridge deployment instead of Linux `network_mode: host`.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/windows-setup.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/windows-up.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/windows-status.ps1
```

Setup generates strong local Basic Auth and VNC credentials in a restricted `.env` without printing them, and creates isolated `data-windows-docker/`. The deployment publishes only `127.0.0.1:18743` (dashboard/REST) and `127.0.0.1:18745` (noVNC); internal VNC port `18746` is not published. Open the dashboard at [http://127.0.0.1:18743](http://127.0.0.1:18743), then complete Instagram login manually at [http://127.0.0.1:18745/vnc.html](http://127.0.0.1:18745/vnc.html). Stop with `scripts/windows-down.ps1`, restart with `scripts/windows-restart.ps1`, inspect logs with `scripts/windows-logs.ps1`, and back up/restore with `scripts/windows-backup.ps1` / `scripts/windows-restore.ps1`. The saved session persists across restarts, rebuilds, and container recreation.

See [Windows Docker Desktop deployment](docs/WINDOWS-DOCKER.md) for setup, storage, backup/restore, updates, recovery, and the separation from Linux host-network Compose.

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

### Existing release artifacts and local image builds

The repository no longer includes automated binary-release or container-publishing workflows. `.github/workflows` has been cleared, and existing GitHub Releases or `ghcr.io/valentinohrynt/gramrift` preview images may remain online as historical snapshots. Do not assume an old binary, tag or `latest` image matches current `main`. Build from the current checkout with the commands above or Docker Compose; if you use a registry image, publish it through your own trusted pipeline and pin a reviewed digest.

## Dashboard

The interface uses a compact top navigation plus a **More** chooser. See the [complete dashboard guide](docs/DASHBOARD.md) for every page and control.

| Navigation group | Pages |
| --- | --- |
| Top navigation | Overview, Inbox, Stories, Notes, Publisher, Settings, More |
| More → Instagram | Feed, Reels, Comments, Instagram notifications, Profiles, Saved, Stickers, Activity |
| More → Gateway & administration | Accounts, Webhooks, Media, Events, API, Operations, Doctor, Repair Center, Meta adapter |

Highlights:

| Area | Purpose |
| --- | --- |
| Overview | Connection and session health, journal metrics, transport, recovery and auto-read |
| Inbox | Conversations, composer, message actions, requests, preferences and gallery |
| Publisher / Social | Stories, Notes, Feed, Reels, Comments, saved items and experimental publishing tools |
| Webhooks / Events | Per-account destinations, automatic signing, delivery outcomes and dead-letter retry |
| Operations | Metrics, alerts, backup, audit, hosting plan, dashboard roles and scoped API keys |
| Repair Center | Guided feature checks, protocol validation, opt-in Autopilot and reviewed shared updates |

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
  -H "Idempotency-Key: order-4827-reply" \
  -H "Content-Type: application/json" \
  -d '{"chat_id":"YOUR_THREAD_ID","message":"Hello from GramRift"}'
~~~

The example assumes the environment variable is already populated securely. Keys are bound to one profile. Persist an idempotency key before the first attempt and reuse the same key and payload for retries. `202` means the recorded send is still in progress; `409` means the key was reused with different content or a new send cannot start. A `502` or timeout can mean the outcome is unknown—check Instagram before retrying any mutation. To inspect an existing attempt without submitting another message, call `GET /send/message/status?account_id=YOUR_ACCOUNT_ID` with the same `Idempotency-Key`. Send keys may also resolve an exact username and create a single-recipient DM; comment and chatbot keys have narrower comment-to-DM permissions. See [API reference](docs/API.md).

Configure the webhook receiver in the Webhooks page for the selected account. Saving a URL is sufficient for delivery; GramRift generates and stores a signing secret automatically when needed. Verify `X-Hub-Signature-256` against the exact request body, deduplicate `X-GramRift-Event-ID`, persist the event before returning a 2xx, and process it asynchronously in your own application. Existing destinations retry independently, so one slow receiver does not block a healthy receiver. See [API reference](docs/API.md#webhooks) for the envelope and event types.

## Configuration and data

Native startup reads environment variables and optionally `.env`. Saved dashboard settings override bootstrap values; changes to listening address and UI availability require restart. Compose passes only variables explicitly listed in its service environment. See [configuration](docs/CONFIGURATION.md).

Session export uses AES-256-GCM with a local key in the same private storage directory. That directory also holds browser state, settings, webhook secrets, SQLite journals, profiles, API-key records, Autopilot state, shared-update snapshots and backups. Treat the entire directory as sensitive. Never commit `.env`, session files, private databases or raw protocol captures.

## Documentation

| Guide | Contents |
| --- | --- |
| [Documentation index](docs/README.md) | Guide map, local documentation build and factory reset |
| [Dashboard guide](docs/DASHBOARD.md) | Complete guide to dashboard navigation, pages and controls |
| [Doctor AI](docs/DOCTOR.md) | Native diagnostics and optional OpenRouter BYOK |
| [Configuration](docs/CONFIGURATION.md) | Environment variables, profile settings, credentials and storage |
| [REST API and webhooks](docs/API.md) | Authentication, identifiers, retries, payloads, endpoint reference and chatbot pairing |
| [Host maintenance](docs/HOST-MAINTENANCE.md) | Linux HTTPS, encrypted full backup, staged restore, pinned update and rollback |
| [Windows Docker Desktop](docs/WINDOWS-DOCKER.md) | Bridge-network Compose, loopback dashboard/noVNC, PowerShell setup/operations, persistent data, backup/restore and updates |
| [Troubleshooting](docs/TROUBLESHOOTING.md) | Login, session, media, webhook queue, inbox, Autopilot and update diagnostics |
| [Repair Center](docs/REPAIR-GUIDE.md) | Feature-by-feature guided checks for 26 capture flows |
| [Protocol maintenance](docs/PROTOCOL.md) | Capture privacy, versioned read contracts, validation, evidence and rollback |
| [Autopilot](docs/AUTOPILOT.md) | Opt-in maintenance, budgets, cooldowns, reviewed shared updates and recorder |
| [Live acceptance](docs/LIVE-ACCEPTANCE.md) | Controlled test checklist and 24-72 hour observation |
| [Documentation and publishing](docs/README.md) | Manual documentation build and static hosting |
| [Search indexing](docs/SEO.md) | Repository discoverability and sitemap |
| [Third-party notices](THIRD_PARTY_NOTICES.md) | Upstream references, adapted protocol notices and vendored Swagger UI |

## Development

GramRift uses `main` as its only long-lived branch. This checkout intentionally contains no hosted CI, release, container-publishing, responsive-test or documentation-deployment workflows; run the relevant checks locally for your change, especially on the target operating system. Existing release tags, images and historical Actions runs do not validate the current tree.

~~~bash
go mod tidy
go vet ./...
go test -race ./...
node tests/dashboard.mjs
npm install --no-save --no-package-lock playwright@1.51.1
npx playwright install chromium
node tests/responsive.mjs
~~~

Use Node.js 22 for dashboard tests. Linux environments may also need playwright browser system dependencies. The browser tests use synthetic fixtures, not real Instagram accounts. Run `go build ./cmd/gramrift` and Docker Compose builds as appropriate for deployment changes.

The documentation site is built separately; see [docs/README.md](docs/README.md). Python and Markdown are documentation-only dependencies and are not required by the Go runtime.

## Roadmap

Open work includes persistent presence subscriptions, complete realtime coverage, global message search, professional inbox folders, full public Story comment listing, native in-gateway WebRTC voice/video call media, incoming call handling, and fuller recovery. The main branch includes experimental web-only Feed/Story/Reel/carousel publishing, Notes, selected-thread activity status, native sticker tray/send, saved collection membership, persistent web scheduling, native Story reply via a captured web mutation, optional local browser call actions, idempotent DM retry status, Repair Center and opt-in Autopilot with reviewed shared protocol updates. These operations require live acceptance. Track [acceptance issue #2](https://github.com/valentinohrynt/GramRift/issues/2). No unsupported private API operation is considered verified simply because a UI exists.

## Credits

GramRift is developed by [Valentino Hariyanto](https://github.com/valentinohrynt).

GOWA, created by [Aldino Kemal](https://github.com/aldinokemal), is an architectural inspiration; GramRift does not claim ownership of GOWA. Instagram protocol references include Aerogram, igrapiweb, instagrapi and mautrix/meta. See [third-party notices](THIRD_PARTY_NOTICES.md) for attribution and relevant upstream license text.

GramRift is an independent unofficial project and is not endorsed by Instagram, Meta, GOWA or the referenced projects.

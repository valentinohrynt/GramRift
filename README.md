# GramRift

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

To customize configuration, copy .env.example to .env (PowerShell: Copy-Item .env.example .env). Environment variables override .env. APP_BASIC_AUTH accepts username:password or comma-separated accounts. The GUI and REST API use the same Basic Auth. No separate API key is required. Change the default password before sharing access.

To receive webhooks, set INSTAGRAM_WEBHOOK to your backend endpoint. Optionally set INSTAGRAM_WEBHOOK_SECRET to your own random secret (32+ characters); otherwise a random secret is saved locally in data/webhook-secret. Restart and use Test webhook in the dashboard.

## Implemented (experimental)

- Native Go browser authentication and persistent session; no login timeout, explicit cancel.
- Versioned GraphQL profile, inbox, thread detail and text send.
- Native DGW framing and real-time event receiver with bounded reconnect and resnapshot.
- SQLite durable event journal, deduplication and signed webhook retries.
- Embedded local web dashboard and Basic Auth-protected REST API.
- Unit tests and Windows/Linux CI configuration.

## Roadmap

Media sending/download, MQTT fallback, full chat UI, message pagination, reactions/read receipts, multi-account, Docker remote authentication, protocol fixture regression and verified long-running live reliability. See [protocol maintenance](docs/PROTOCOL.md) for scope and live test gates.

[API documentation](docs/API.md) · [Protocol maintenance](docs/PROTOCOL.md) · [Third-party notices](THIRD_PARTY_NOTICES.md)

## Local port configuration

GramRift defaults to 127.0.0.1:18743, separate from common Laravel (8000), Next.js/Node.js (3000), Vite (5173) and GOWA (3000/8080 depending on configuration) development ports. Set a different port if needed before launching:

    $env:APP_PORT = "18744"
    go run ./cmd/gramrift

A bind failure is reported explicitly; GramRift does not terminate other services or silently move to a different port. The API and GUI share the same listener. Actual port availability depends on the host.

## Security

Default admin:admin is for local development only. Loopback-only by design in this initial release. Account session data is stored locally in the data directory; restrict access using OS permissions and never publish it. Webhook forwarding is opt-in and transmits DM data to the configured endpoint. No automatic message blasting or account login retries.

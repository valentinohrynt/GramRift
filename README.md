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

Open http://127.0.0.1:18743. Read the gateway access key locally with Get-Content .\data\api-key. Unlock the dashboard, click Connect Instagram, complete login and any verification in the browser, then wait for CONNECTED. Do not share the key, session or browser profile.

Optional environment: GRAMRIFT_CHROME (browser executable), GRAMRIFT_DATA, GRAMRIFT_ADDR (loopback only), GRAMRIFT_API_KEY (minimum 32 characters), GRAMRIFT_WEBHOOK_URL, GRAMRIFT_WEBHOOK_SECRET (minimum 32 characters).

## Implemented (experimental)

- Native Go browser authentication and persistent session; no login timeout, explicit cancel.
- Versioned GraphQL profile, inbox, thread detail and text send.
- Native DGW framing and real-time event receiver with bounded reconnect and resnapshot.
- SQLite durable event journal, deduplication and signed webhook retries.
- Embedded local web dashboard and bearer-protected REST API.
- Unit tests and Windows/Linux CI configuration.

## Roadmap

Media sending/download, MQTT fallback, full chat UI, message pagination, reactions/read receipts, multi-account, Docker remote authentication, protocol fixture regression and verified long-running live reliability. See [protocol maintenance](docs/PROTOCOL.md) for scope and live test gates.

[API documentation](docs/API.md) · [Protocol maintenance](docs/PROTOCOL.md) · [Third-party notices](THIRD_PARTY_NOTICES.md)

## Local port configuration

GramRift defaults to 127.0.0.1:18743, separate from common Laravel (8000), Next.js/Node.js (3000), Vite (5173) and GOWA (3000/8080 depending on configuration) development ports. Set a different port if needed before launching:

    $env:GRAMRIFT_ADDR = "127.0.0.1:18744"
    go run ./cmd/gramrift

A bind failure is reported explicitly; GramRift does not terminate other services or silently move to a different port. The API and GUI share the same listener. Actual port availability depends on the host.

## Security

Loopback-only by design in this initial release. Account session data is stored locally in the data directory; restrict access using OS permissions and never publish it. Webhook forwarding is opt-in and transmits DM data to the configured endpoint. No automatic message blasting or account login retries.

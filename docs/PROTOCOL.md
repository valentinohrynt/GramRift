# Protocol maintenance

This is a native Go experiment; persisted GraphQL document IDs and DGW framing are profile-specific, not stable public contracts.

Initial profile: web-slide-2026-10-10, based on published protocol observations at that date. December 8, 2026 review of mautrix/meta commit 8c7b1a0159081cee80b16e2dabdf6372c5ea6609 confirmed that stream rejection/resnapshot/relogin remains an important failure mode. GramRift independently implements one resnapshot per unhealthy connection sequence and stops after repeated rejection. No Mautrix source is incorporated. GOWA is an architectural reference, not an engine dependency.

Protocol changes should be reviewed with sanitized fixtures, unit tests, authorized live tests and pinned profile versions. Never commit sessions, network captures with secrets, account IDs or private DM content. Do not auto-deploy a changed profile. Do not treat a successful WebSocket handshake as confirmation that every event type works.

## Live validation checklist
- Login, including delayed completion and manual 2FA, cancellation, restart.
- Verify inbox response and stream acknowledgement on a controlled account.
- Receive a test DM, compare message ID and timestamp with the actual inbox.
- Send a single test DM to a consenting recipient; verify exactly once.
- Disconnect network, reconnect, check missed messages against history.
- Rejection, 429 and expired session: stop and show explicit state.
- Restart and validate cursor and journal.
- Webhook destination outage, duplicate delivery, signature verification.
- Multi-day stability test before relying on production.

The development branch supports isolated accounts, experimental native DGW/Iris, media, pagination, message actions and group controls. Each profile has an optional validated protocol.json registry editable in Overview while disconnected. Only known numeric GraphQL document IDs and version can change; no arbitrary URLs or operation names. Reset restores built-ins. A change requires new live testing and may be incompatible with existing cursor state. No automated protocol discovery or repair is claimed.

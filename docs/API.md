# API v1 (experimental)

Default: http://127.0.0.1:18743. Override with GRAMRIFT_ADDR if necessary. All /api/v1 routes require Authorization: Bearer YOUR_KEY. /health is public on loopback.

| Method | Path | Behavior |
|---|---|---|
| GET | /api/v1/status | Engine state, account ID, protocol profile |
| POST | /api/v1/session/login | Starts interactive browser flow asynchronously; 202 |
| POST | /api/v1/session/reconnect | Starts a saved session; 202 |
| POST | /api/v1/session/disconnect | Cancels login/connection; 202 |
| GET | /api/v1/inbox | Experimental raw mailbox response |
| GET | /api/v1/threads/{key} | Experimental raw thread response |
| POST | /api/v1/messages/text | Send to an existing thread_fbid; no automatic mutation retry |
| GET | /api/v1/events | Last 100 journaled events and delivery states |

Text body: {"thread_fbid":"THREAD_ID","text":"Hello","reply_to_message_id":""}

A 502 on send can mean an ambiguous outcome. Read the conversation before any retry. Inbox/thread response schema is not yet stable. Current release supports one account.

## Webhook
Set GRAMRIFT_WEBHOOK_URL and GRAMRIFT_WEBHOOK_SECRET (minimum 32 characters) before launching. Only HTTPS or loopback HTTP accepted. No redirects. Incoming DM, own outgoing DM, deletion, and resnapshot warning events are durably journaled in SQLite. At-least-once delivery, up to 10 attempts, exponential delay. Use event ID for idempotency. A 2xx acknowledges delivery; a failed delivery is retained as dead. The consumer should verify HMAC-SHA256 over timestamp + "." + exact request body, using X-GramRift-Timestamp and X-GramRift-Signature, and reject stale timestamps. X-GramRift-Event-ID is the delivery ID. No default external destination. No automated DM replies.

Delivery guarantees apply after an event has reached the journal; protocol gaps are possible. Stream resnapshot can skip messages and emits a warning. No E2EE support.

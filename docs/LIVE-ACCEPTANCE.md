# Live acceptance (not yet executed)

Use two authorized Instagram test accounts, not production conversations. Record commit SHA, browser version, transport, operating system, and test time. Never put cookies, credentials, raw inbox exports, or webhook signing secrets in GitHub.

## Controlled integration
- Login, verify current session and account, disconnect/reconnect, restart process, confirm encrypted session remains usable.
- From the second account send unique labeled text and media. Verify the actual Instagram conversation, GramRift history, event journal, and webhook receiver independently.
- Send one text, photo, video, audio and recorded voice clip from GramRift, verifying actual recipient delivery. Test reply, edit, unsend, reaction, read and mute.
- Test native sticker using an existing permitted sticker ID, and share an accessible post, reel and story. Forward text and supported attachment; verify attribution.
- Test pending request view, accept and decline with separate approved test conversations. Verify group create, rename, members, promote/demote, nicknames and permissions. Never test against third-party accounts without consent.
- Test infinite scroll and search with old conversations; compare with Instagram's actual inbox. Exercise account switching, archive/restore and deletion on disposable profiles only.
- Configure two controlled webhook receivers; verify HMAC, independent retry, event types, no duplicate logical event for identical IDs and no cross-account leakage.
- Hold one receiver open while the healthy receiver accepts the same event, then recover the slow receiver. Compare the delivery outcomes with the queue age and counts in `/app/diagnostics`.
- Send a text DM to an authorized test account with an `Idempotency-Key`. Repeat the same request before and after a local restart. Verify one upstream message and the same acknowledgement. Repeat with changed text and the same key to verify HTTP 409. Call `GET /send/message/status?account_id=...` with the same key while disconnected and confirm it reads only the local journal. If an attempt is interrupted or becomes unknown, verify that only a matching outgoing echo with the same account, conversation and client context acknowledges it.
- For each supported incoming type (image, video, GIF, sticker, voice, link, quote of text/media, shared post/reel/story), verify schema v2 on the signed webhook and retrieve the returned attachment via authenticated /media/{id}. Verify exact reply IDs, profile_id, MIME, quota, retention, cache deduplication, scoped-key isolation and unavailable/expired content behavior. Confirm that recognized view-once messages are not cached. Check auto-download with the browser closed; do not publish private CDN URLs.
- Test DGW and experimental Iris separately. For a controlled interruption, send labeled messages, restore connectivity, check bounded recovery and deduplication. Do not intentionally trigger Instagram restrictions.
- Test Linux private remote browser login using SSH tunnel; keep loopback services private.
- Open local Swagger UI and verify a read-only endpoint and the selected profile.

## 24–72 hour observation
In PowerShell from the repository:
    powershell -NoProfile -File scripts/live-check.ps1 -Hours 24
Use -Hours 48 or 72 if required. The tool only samples local status/diagnostics. It does not log cookies, usernames, message bodies, or secrets, and does not send automated DMs. It needs the gateway and test account to remain connected.

At spaced intervals, manually exchange uniquely labeled messages and log the expected IDs at the controlled webhook receiver. Include a restart and a short network interruption. Compare each expected event to journal and receiver; distinguish expected at-least-once webhook retries from duplicate logical events. Record gaps, failures and unsupported upstream operations. The JSONL observation report alone cannot establish no missed messages or continuous uptime between samples.

## Acceptance gate
All required operations must be demonstrated, or explicitly scoped out by the project owner. Automated tests, saved checks and preview artifacts are not evidence of live integration. Main includes experimental implementations that still require authorized live acceptance; they are not a completed production release. Keep the acceptance issue open until required operations are demonstrated or explicitly scoped out.

### Linux VPS observation

Install jq and curl, then run `bash scripts/live-check.sh 24` on the VPS with an authorized test account connected. The script prompts for local Basic Auth (not Instagram credentials), records only bounded status/diagnostic metadata, and supports 48 or 72 hours. `GRAMRIFT_PROFILE` selects the profile UUID, `GRAMRIFT_PORT` the local port, and `GRAMRIFT_CHECK_INTERVAL` the polling interval (15–300 seconds). No test has been executed on a real Instagram session by this script yet.

### Social dev acceptance

With authorized test accounts verify every web read/action, shared media, own story viewers, token account binding, professional publishing permissions, photo/Story/Reel/carousel creation, scheduling, draft approval, cancellation and interrupted mutation handling. Verify unsupported functions are not presented as available. No consumer account bypass. Do not merge until accepted or explicitly scoped out.

Verify comment callback challenge, HMAC rejection, account matching, replay deduplication, comment.received filter, delivery and token revocation using an authorized Meta test application.

### Commerce acceptance

With an authorized professional test account, publish a test post, comment with a purchase enquiry from a consenting tester, verify signed comment.received and its context URL, fetch post and parent context, send one private reply, replay the webhook and repeat the API request (no second upstream send), verify Instagram DM receipt and subsequent permitted conversation. Test missing/expired comment, account mismatch, unknown mutation, multiple links, quoted post and restricted media. Test the bounded web-only watcher path separately with consenting commenters and confirm that it sends only an ordinary DM when a customer explicitly requests one. Any newer experimental path—native Story reply, browser Story comments, carousel, Notes, presence or browser call handoff—requires its own authorized live acceptance before being described as working; capability-specific limitations still apply.

### Web-only commerce acceptance

Use own posts and consenting test users. Verify watcher activation, signed comment event, ownership, sender ID, media download, duplicate poll/restart behavior, explicit customer-request flag, confirmed recipient, ordinary DM receipt and refusal to replay interrupted sends. Verify polling pauses on upstream rejection. Latest-page coverage is limited; no native comment quote/private reply or complete history claim. Do not enable on live accounts until tested.

## Bounded media read acceptance (Windows)

With the updated gateway already running and an authorized test profile connected, open a separate PowerShell window:

    powershell -NoProfile -File scripts/media-live-check.ps1 -VerifyReceipt

The script prompts for local GramRift Basic Auth, not Instagram credentials. It checks local delete evidence and receipt counts, then reads the first Feed, Reels, own Story and Notes page. `-VerifyReceipt` optionally checks one existing non-Story receipt without submitting any Instagram mutation (the local receipt may be updated). It stops upstream checks after a failure or ownership mismatch. The exported JSON contains only categorical results and counts. `grid_only_fallback`, `empty`, and `acknowledged_pending` are not proof of full coverage or successful publishing. No new publishing, deletion, complete pagination, or live mutation acceptance is performed. Any live write acceptance must use explicitly confirmed disposable test content and reviewed contract evidence.

The media acceptance script prompts for local credentials directly in the terminal and prints each route and elapsed time without query values. Local preflight requests use a 10-second timeout; media requests default to 35 seconds (adjust with `-TimeoutSeconds`). A failed upstream read stops subsequent checks. Reels validation without eligible own Reels remains pending and does not require creation of test content.

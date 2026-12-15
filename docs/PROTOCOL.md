# Protocol maintenance

This is a native Go experiment. Persisted GraphQL document IDs, DGW framing and web behavior are profile- or account-specific observations, not stable public contracts. Instagram can change any of them without notice. GramRift uses only an authorized web session and never substitutes a mobile identity, bypasses access checks or retries through restrictions.

Initial profile: `web-slide-2026-10-10`, based on published protocol observations at that date. The December 8, 2026 review of mautrix/meta commit `8c7b1a0159081cee80b16e2dabdf6372c5ea6609` confirmed that stream rejection, resnapshot and re-login remain important failure modes. GramRift independently implements one resnapshot per unhealthy connection sequence and stops after repeated rejection. No Mautrix source is incorporated. GOWA is an architectural reference, not an engine dependency.

## Safety and live validation checklist

Protocol changes should be reviewed with sanitized fixtures, unit tests, authorized live tests and pinned profile versions. Never commit sessions, raw network captures with secrets, account IDs or private DM content. Do not auto-deploy changed source. A successful WebSocket handshake, HTTP 200, capture report or fixture test is not confirmation that every event or operation works.

- Log in with delayed completion and manual 2FA; test cancellation and restart.
- Verify inbox response and stream acknowledgement on a controlled account.
- Receive a test DM; compare message ID and timestamp with the actual inbox.
- Send one authorized test DM; verify exactly once.
- Disconnect the network, reconnect, and compare missed messages with history.
- On rejection, 429 or expired session, stop and show an explicit state.
- Restart and validate cursor, journal and any active override.
- Exercise webhook receiver outage, independent destination delivery, duplicate handling and signature verification.
- Run a multi-day stability test before relying on production behavior.

## Manual registry, Repair Center and Autopilot

Each profile retains a disconnected-only `protocol.json` registry for the core engine. It is editable in Overview only while disconnected and accepts only known numeric GraphQL document IDs and a version; no arbitrary URLs or operation names. Reset restores built-ins. A change still needs new live testing and may be incompatible with existing cursor state.

The account-scoped **More → Repair Center** screen (administrator only) is the user-facing maintenance workspace. Its API routes remain under `/app/protocol-center` for compatibility. Repair Center contains:

- **Autopilot** with simplified turn-on/check controls and optional Advanced settings.
- **Live protocol health** with applied fixes, candidates and readable feature status; raw counters are under technical details.
- **Feature check / capture session** with guided instructions for the 26 flows documented in [Repair Center](REPAIR-GUIDE.md).
- **Validated protocol updates** with `Check & apply` validation, optional owned-post target and rollback of an applied fix.

The screen observes live GraphQL results and normalized native REST results. Authentication, rate limiting, transport errors and suspected schema mismatch are distinct. Health counters are scoped to the current connection. A warning or error in Alerts can open Repair Center with a suggested feature flow; opening the screen does not launch Instagram or replay the failed request. Automatic maintenance is opt-in and bounded as documented in [Autopilot](AUTOPILOT.md).

## Guided manual capture

Select the affected feature, review its steps, choose **Start check** (or the capture-start action) and consent. A visible Chrome window opens on the GramRift host with the already connected authorized session. Follow the on-screen steps in Instagram and finish the check; a session can run for up to five minutes. The feature label selects the guide and records intent, not an endpoint filter or an automated scenario. If the browser or account cannot be verified, capture fails. A desktop or configured remote-browser viewer is required.

The recorder covers observed first-party GraphQL operations and known REST families for inbox, messaging, message actions, groups, requests, Stories, Feed, Reels, carousel, Notes, collections, stickers, presence, people, notifications, calls, realtime, publisher, commerce and delete diagnostics. It stores normalized paths, operation and document IDs, allowlisted request field names and type shapes, HTTP status, response category, bounded JSON response shapes and WebSocket direction/type/size. It does not persist raw headers, tokens, cookies, private message values, media bytes, raw response bodies or arbitrary dynamic path/field values. Review any report before sharing it.

Current capture budgets include up to 480 records (80 reserved for priority media/compiled operations), 120 WebSocket frames, 128 ordinary and 64 priority response reads, response framing up to 1 MiB and exported shapes up to 8 KiB. The dedicated browser attempts bounded attachment to additional first-party tabs and workers; early traffic and unsupported target types can still be missed. Unknown endpoints are counted rather than exported. Failed or unsupported capture proves only what was observed for that target and window.

## Adaptive read contracts

Read contracts are validated with the existing authenticated request builder and decoder, never by HTTP status alone. The compiled read catalog drives candidate discovery, semantic validation, dashboard eligibility and opt-in activation for supported readers including Inbox, Stories, primary and alternative Post readback, Notes tray, Saved collections, Sticker tray, Feed profile grids and dedicated profile Reels. The raw operation inventory retains legacy and experimental variants separately.

On explicit **Check & apply**, GramRift first checks retained account-local evidence and then performs the real read. A blank validation target may attempt one own-profile feed read to find an owned post; an operator can instead select a saved publication receipt that still exists or enter a direct post/Reel link or numeric media ID. A blank or missing target leaves the candidate pending. Ambigous observations and unsupported schemas fail closed. Only known boolean provider flags from captured read observations can be retained; arbitrary variables, field rewrites and JSONPath expressions are not learned. Long opaque post path tokens are accepted only for bounded read-only validation when both the returned token and owner match and the numeric-ID read also passes.

Activation writes the exact account-scoped immutable revision locally and takes effect without restart. Manual rollback restores the previous validated revision or compiled default. Interrupted activation or rollback intent is persisted and reconciled on restart rather than blindly replayed. A damaged adaptive registry leaves the compiled engine available while disabling overrides. An activated read is not proof that writes or every account work.

`connection_nodes_v1` is the only declarative layout adaptation. It normalizes a consistently observed `nodes` connection under the compiled Feed/Reels connection roots into the existing edges representation without changing node contents, identity or pagination metadata. Conflicting nodes/edges and unknown layouts are rejected. Layout and document identity are included in candidate digest, revision persistence, validation proof and rollback.

The dedicated own-profile Reels reader is separate from the Feed readers and keeps its own cursor and strict owner/type checks. A profile-grid exact match can prove visibility for an acknowledged post; absence from one bounded page does not prove deletion. Persistent ownership/type checks and multiple profile pages may be needed to resolve identity.

## Automatic boundary and shared registry

Autopilot's automatic promotion allowlist is narrower than the manual Repair Center catalog. Only compiled own Feed initial page (`PolarisProfilePostsQuery`, `/api/graphql`), own Feed pagination (`PolarisProfilePostsTabContentQuery_connection`, `/graphql/query`) and dedicated own Reels (`PolarisProfileReelsTabContentQuery`, `/graphql/query`) are eligible. All other reads remain manual or pending, and no mutation is automatically activated from Autopilot.

The reviewed shared registry is `internal/autopilot/protocols/stable.json`. Entries are embedded in new builds and start unpublished. Running installations with GitHub consent may fetch only published entries from `main` when a supported reader fails. Exact commit, blob hash, supported operation, document and allowed read flags are verified before the candidate goes through normal account-specific spaced validation and rollback. Healthy overrides are not replaced blindly. No executable code, account data, credential or mutation is distributed. Maintainers prepare edits locally with `go run ./cmd/protocol-publish -proposal <reviewed-proposal> -approved`; review, tests and merge remain manual. The repository is private, so fetching shared updates requires the configured GitHub credential and access. There is no separate signing service; trust rests on GitHub HTTPS, repository access, review policy and local validation.

## Doctor advisory

The existing Administrator-only Doctor BYOK model and key can analyze sanitized protocol metadata only with explicit consent. Doctor receives allowlisted operation/endpoint metadata, bounded structural shapes, status, coverage and health; never raw messages, credentials, cookies or private content. Its versioned categorical output is advisory and reviewed, cannot execute tools or commands, and cannot authorize promotion. A missing key or invalid provider output never blocks the compiled engine. Delete and publication-configure evidence is prioritized where available; oversized or unknown rows are skipped rather than exposing raw values.

## Publishing, acknowledgements and readback

The web publisher supports experimental Feed photo, Story photo/video, Reel video with cover, mixed photo/video carousel and local persistence of schedules as documented in [API](API.md). MP4 metadata, duration and dimensions are validated locally; automatic upstream cover extraction for video does not require FFmpeg. These contracts remain account-dependent and require live acceptance.

A pending publication journal is written before an upstream mutation. On a durable acknowledgement, a receipt with the upstream media ID/code is saved before optional readback, and the pending record is cleared. Readback reports `verified` only when Instagram's own response contains the exact account/media identity; `acknowledged` means an ID was returned but presence was not confirmed. A readback error does not prove publication failed and must never trigger automatic re-upload. `GET /social/web/publish-verify?request_id=...` can check a saved receipt without publishing again. For Feed/Carousel/Reels, verification checks the bounded own-profile grid/Reels readers using owner and observed code, with a bounded identity index and Reel-specific reader where applicable. A missing active Story may be expired or deleted. Unknown configure responses keep the journal unresolved until an administrator explicitly resolves it after inspecting Instagram; resolution never submits again.

Shared attachment and message identity parsers reject conflicting numeric IDs, owner IDs and code aliases. Read-only message and comments routes keep exact direct-link codes and require a matching returned owner/media identity. Realtime deduplication uses exact observed Iris `client_context` and DGW `offline_threading_id` only when numeric sender, thread and account match; text or timestamp guesses are never used.

## Experimental owned-content deletion

Deletion endpoints are administrator-only, separate from Autopilot and never automatically replayed. The experimental native Story action `POST /social/web/story-delete` requires exact active Story ownership, matching account and explicit confirmation, then makes at most one native submission and reports separate readback. The experimental `POST /social/web/owned-media-delete` path supports owned Feed/Carousel/Reel kinds only when an exact completed account-local path observation, response shape, current ownership/type and explicit confirmation satisfy its preflight; `POST /social/web/owned-media-delete-resolve` explicitly reconciles a matching blocked journal after checking Instagram. A shape or observed delete request is not by itself a replayable contract.

Uncertain or interrupted native delete attempts reserve a durable account/media journal before submission and block another attempt across refreshes and restarts. Positive visibility of the exact owned item can support explicit resolution; absence from one page is not proof of deletion. Story deletion and Feed/Carousel/Reel deletion remain experimental pending authorized live acceptance. No bulk delete, mobile fallback, automatic activation or retry exists.

## Native browser fallbacks

Some user features intentionally use a visible native Chrome window on the host rather than a direct gateway mutation. Public Story comment browser actions click the native control only after explicit confirmation and return `submitted_unverified`, not a delivery receipt. The optional local browser voice/video call mode launches the native call UI using the already authorized browser profile; it does not implement gateway WebRTC media, incoming calls, remote browser streaming or call state tracking, and is unsuitable for a headless VPS without a desktop and usable media devices. Only one guarded browser operation per profile is allowed. Cookie values remain local and are not exposed in logs or responses; an expired session is not extended.

The normal native Story reply path, by contrast, uses the captured web GraphQL mutation `IGDirectStoryShareReplyMutation` observed through GramRift's sanitized capture workflow. It sends once only after verifying the exact accessible Story and owner, requires a returned message ID and never substitutes an ordinary DM. The opt-in `GRAMRIFT_PROTOCOL_CAPTURE` and `GRAMRIFT_STORY_BROWSER_DEBUG` modes remain manual diagnostics; they do not submit messages themselves and are not evidence of live delivery. Disable diagnostic flags for normal use.

## Current boundaries

This remains an experimental adaptive maintenance layer, not a universal self-healing client. General capture requires user interaction; guarded Autopilot capture is limited to its strict own-profile Feed/Reels contract. Unknown endpoint families, binary/encrypted payloads, WebRTC media and controls absent from the desktop web client are not decoded or guaranteed. Mutation contracts are never autonomously activated, and optional self-updating binaries/deployment are out of scope. Live end-to-end acceptance is tracked in [Live acceptance](LIVE-ACCEPTANCE.md) and [Autopilot live acceptance](AUTOPILOT-LIVE-ACCEPTANCE.md).

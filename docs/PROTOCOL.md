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

The main branch supports isolated accounts, experimental native DGW/Iris, media, pagination, message actions and group controls. Each profile has an optional validated protocol.json registry editable in Overview while disconnected. Only known numeric GraphQL document IDs and version can change; no arbitrary URLs or operation names. Reset restores built-ins. A change requires new live testing and may be incompatible with existing cursor state. No automated protocol discovery or repair is claimed.


## Adaptive Protocol Center

Open **More → Protocol Center** as the administrator. The existing disconnected-only DM registry remains separate and compatible. The new optional account-scoped registry observes live GraphQL request results and normalized native REST request results (not a full semantic success or end-to-end test). Authentication, rate limiting, transport errors and suspected contract incompatibility are distinct. Health counters are in memory for the current connection. A warning/error in Alerts can open Protocol Center with a suggested feature flow; it does not open Instagram or repeat the failed operation.

### General capture

Choose a flow (or All), grant consent and start capture. A visible Chrome window opens on the GramRift host, using its existing connected, authorized Instagram session. Perform the desired action in the native site yourself, then Stop and save. Capture is capped at three minutes; the latest report is checkpointed every two seconds and up to 12 completed reports per profile/account are retained. The flow selector labels the experiment, not a request filter or automated scenario. If the browser/account cannot be verified, the capture fails. A desktop or configured browser viewer is required.

Coverage includes observed first-party GraphQL operations and known REST families for inbox, messaging, message actions, group controls, requests, Stories, Feed, Reels, mixed carousel, Notes, collections, stickers, presence, people, notifications, calls, realtime and commerce. The recorder stores normalized paths, operation/document IDs, allowlisted request field names and type shapes, HTTP status, response content category, bounded JSON response shapes (up to 40 reads), and WebSocket frame direction/type/size. The report is capped at 240 records, with a separate 60-frame WebSocket budget. It observes one browser target; new tabs/popups, unknown endpoint families, encrypted/binary payloads, WebRTC media and features absent from the desktop web client are not decoded or guaranteed. The standalone automated Feed/Reel/Carousel script remains available. No raw headers, tokens, cookies, private messages, media bytes, raw response bodies or arbitrary dynamic path/field values are persisted. Review before sharing.

### Adaptive update policy

The first hot-reload targets are the explicitly allowlisted modern Story read and Post read GraphQL contracts on /api/graphql. A completed local capture with matching name/path/document and HTTP 200 is required. A candidate must pass an actual read using the existing request builder and decoder: the connected account's own Story batch or an explicitly provided numeric owned post ID. The user can select Validate & activate, or opt in to automatically validate unique eligible read candidates after a capture. Nothing is inferred from a mutation's HTTP 200. Mutation, upload, call and realtime protocol changes require review and a code release; no self-modifying Go source, automatic patch deployment, request replay, challenge bypass or rate limit evasion.

The registry persists per account within the selected profile, with bounded version history. Activation is local and atomic, no gateway restart. On explicit required-variable/field mismatch a changed read contract rolls back to its previous validated ID or compiled baseline; no automatic retry is triggered by that rollback. Manual rollback is also available. A prior validated contract may itself be stale. The existing Story read fallback behavior is unchanged. A damaged adaptive registry leaves the normal compiled engine available but disables adaptive overrides.

### Doctor BYOK

Protocol Center uses the existing Doctor model/key, quota, provider and explicit consent. Only filtered operation/endpoint metadata, bounded structural shapes, status and observed health are submitted. Doctor provides advisory analysis and reviewable suggestions, not executable instructions. No second API key or mandatory AI dependency is needed.

### Current boundaries

This implementation is an initial adaptive maintenance layer, not a universal self-healing client. General browser capture requires user operation; automatic capture of native request metadata is observational. Only the two read operations above support validated hot reload. Additional contracts need operation-specific semantic tests before adding them. Native browser success and fixture tests do not prove live gateway compatibility.

### Owned content deletion capture

The `feed-delete`, `reel-delete` and `story-delete` flow labels are available for manual capture of the connected account's own disposable test content. They label the experiment; they do not automate deletion or change the endpoint filter. For each format, record opening the exact item, confirming deletion in Instagram, and checking its subsequent visibility. Use a separate capture per format. A successful HTTP response alone does not establish deletion or ownership. Delete mutations are not implemented by this capture feature and must not be automatically replayed or activated from captured metadata. Native deletion requires an observed contract, explicit per-item confirmation, account and media ownership checks, outcome handling and live acceptance.

### Validated alternative post reads and publication acknowledgement

The observed `PolarisPostActionLoadPostQueryShortcodeQuery` is an eligible alternative post read, not a compiled active document. A completed local capture and an explicit owned-media semantic validation using the current decoder are required before activation. If the response uses an unsupported schema, validation fails safely; a new decoder requires a reviewed fixture. No alternative is activated solely on HTTP 200. A validated alternative is preferred for post reads; explicit variable/field drift or readback identity/schema mismatch permits at most one primary read. Authentication, rate limit and transport failures do not trigger fallback. Rollback disables the alternative if no prior validated document exists.

Recorder response parsing accepts bounded JSON, concatenated JSON/NDJSON and multipart JSON chunks and stores only sanitized shapes and categorical parse issues. It does not reconstruct arbitrary streaming response patches. Publication readback errors retain the acknowledgement and report verification pending; a previously verified receipt is not downgraded by a later transient read failure. Never re-publish because verification is pending.

Targeted deletion capture is available on owned Story, Feed/Carousel and Reel cards. The server rechecks exact media identity and ownership, then opens the connected browser on the canonical item URL. The operator confirms deletion in Instagram and stops/saves the capture; GramRift does not infer successful deletion from the capture. The own-feed readback fallback can verify an exact acknowledged post if the permalink reader returns an identity mismatch, but absence on a single feed page proves nothing. New capture reports use the unversioned schema name; existing saved reports remain readable. Final capture saving drains bounded outstanding response reads where possible.

### Shared read contract catalog

The same compiled catalog drives candidate discovery, validation, dashboard eligibility and opt-in activation for Inbox, Stories, primary and alternative Post readback, Notes tray, Saved collections and Sticker tray. Each candidate executes its existing authenticated read builder and decoder before activation. The health display distinguishes transport response counts from semantic decoder checks where wired. Ambiguous observations require manual validation. Other flows remain monitored, not hot-reloadable; changes to request parameters, response decoders, writes and transports still require reviewed code. The external upstream operation names and existing persisted data compatibility markers are not renamed.

### Read response framing

Compiled adaptive read adapters share the recorder's bounded framing parser for single JSON, concatenated JSON and multipart JSON. Known incremental `data` and append-only `items` patches are assembled without overwriting conflicting observed identity fields. Incomplete streams, unknown patch envelopes and invalid paths fail closed. Mutation acknowledgement parsing is unchanged. This is support for tested fixture formats, not proof that every Instagram response uses those formats.

### Profile posts read

The retired REST user-feed route is replaced by the authenticated profile-grid GraphQL pagination contract reported in [OpenCLI issue #2456](https://github.com/jackwener/OpenCLI/issues/2456). Numeric targets first resolve a matching profile ID to a username through the existing profile reader. The decoder requires matching media ownership and recognized page information; no fallback to alternate identities or replay after authorization/rate failures. The compiled profile-grid contract can be updated from a matching capture after a nonempty own-feed validation. This external observation and fixture coverage do not establish live compatibility on every account.

### Deletion observations

Manual Story capture on 2026-12-09 recorded `usePolarisStoriesV3DeleteMediaMutation`, document `27648950741394648`, and a string `mediaId` variable. The experimental native Story action sends the exact ID read from the connected account's active Story, after explicit per-item confirmation. The capture does not establish the required ID representation or mutation success field; the new path is not live-validated and returns submitted/unverified with a separate readback observation, not verified deletion. No mutation retry or hot-reload. Feed and Reel captures both showed a redacted REST deletion path; native deletion for these formats remains unavailable. Recorder now retains a fixed safe path template and identifier format for recognized deletion paths, and reserves bounded response reads for these operations, even for an unknown MIME type. No raw IDs, bodies or credentials are saved.

### Retained read candidates and validation targets

Eligible read candidates are reconstructed from completed local capture history and a compact account-scoped evidence file (up to 128 distinct recent candidates). On completing a capture, evidence is persisted before old reports rotate. Candidate activation checks retained local evidence, then the existing live semantic validator. New captures do not hide previous candidates; active candidates are filtered out of the pending dashboard list. A blank validation target attempts one own-profile feed read to select an existing owned post. Alternatively, enter an existing owned Instagram post/reel URL or numeric media ID. A missing test post leaves the candidate awaiting validation. No mutation or external AI is required. Automatic activation still considers only the current capture and stops on unexpected errors.

Post read capture now retains bounded boolean Polaris Relay provider flags in addition to the sanitized variable shape. A completed local capture of opening an owned post can supply these flags to validation. The exact flag set is stored only with a semantically validated read contract, and rolled back together with its document. Unrecognized variables, non-boolean values and mutations are not learned. A required-variable error may still require a reviewed builder change if the missing input is not a provider flag. Invalid post references are reported separately from unavailable automatic selection.

The validation form accepts bounded opaque post path tokens in direct Instagram post/reel URLs. This is restricted to read-only validation: it does not decode opaque tokens into numeric IDs or enable mutation targets. A matching response must explicitly return the same token and the connected owner, with a valid numeric media ID. Before activation, a second read using the ordinary numeric-ID-derived shortcode must also pass the existing semantic decoder. Long-link support is experimental; if the server returns a different code or numeric read fails, the candidate stays pending. The original numeric-only SocialMediaID parser is unchanged.

The Protocol Center lists recent local Feed, Carousel and Reel publication receipts as optional numeric-ID validation targets. Select an item that is still visible on Instagram. Receipts do not establish current visibility or bypass live ownership/identity validation. Long-link mismatches are not silently accepted.

Failed protocol validation can display bounded numeric GraphQL error codes, compiled operation names and categorical request diagnostics. Raw upstream error messages, identifiers and variable values are not exposed. This helps diagnose rejected candidates without weakening semantic validation or retrying requests.

Capture 1796832445106 observed a distinct initial profile-grid read, `PolarisProfilePostsQuery` (document `29255230140785580`, `/api/graphql`), with username and nested data fields. The initial page uses that compiled builder; the existing connection operation remains for pagination. Nested default values are reused from the existing builder and are not asserted to have been captured. Unknown redacted inputs may still require review. New publication receipts preserve a bounded upstream media code when available; verification prefers that code over an inferred shortcode while requiring exact numeric ID and ownership. Readback uses an observed permalink code instead of inventing one if available. These changes do not activate the rejected alternate post reader and require live acceptance.

Profile grid capture and validation also support bounded boolean Polaris Relay provider flags, using the same retained evidence and activation rules as post reads. Feed errors now identify the failing GraphQL operation when available, including profile identity lookup versus profile grid. Diagnostics may list recognized absent variable names mentioned in upstream errors, not raw messages or values. Existing captures that redacted profile flags cannot reconstruct them retroactively; no guessed flags are auto-activated.

Publisher restores saved publication receipts from an account-scoped list after a reload. The operator can select a receipt and run verification without publishing again. Feed, Carousel and Reel verification first checks the bounded own-profile grid for exact media ID and owner; an absent item is not proof of deletion. Explicit account/rate or transport failure stops the attempt. The alternative post contract still requires its independent live validation and is not activated by a successful profile-grid read.

Verification now reports profile-grid exact-match absence separately from individual-post rejection. A positive match records its read source; a missing active Story may be expired or deleted, not necessarily unpublished. Owned content cards expose the observed media ID and code in a collapsed Media details section for local comparison with receipts. Delete capture recognizes bounded long opaque path identifiers on the existing fixed first-party deletion templates, storing only the identifier category, never the identifier itself. This is diagnostic support, not a native delete contract; unknown path layouts remain unrecognized.

The owned Feed/Carousel/Reel card offers Check visibility independently of local publishing receipts. It reads the connected account's profile grid once and checks exact media identity and ownership. It reports current observed presence, not original publication acknowledgement; missing items are not assumed deleted. No receipt is fabricated or modified. The endpoint is admin-only and account scoped.

Deletion captures now show a categorical `delete_path_shape` even when the fixed executable-template recognizer does not match. Only fixed path segment labels and anonymous placeholders are retained; arbitrary segments, identifiers and query strings are never exported. The dashboard explicitly distinguishes observed deletion requests from complete contract metadata. A shape is not a replayable contract, and older sanitized reports cannot recover discarded segments. Native Feed/Carousel/Reel deletion remains unavailable pending reviewed evidence.

### Shared observed media identity

Profile reads, owned post validation and publication reconciliation now use the same strict identity parser. Conflicting numeric IDs, owner IDs and code aliases are rejected. The actual observed post code is preserved, including long opaque codes. A bounded scan of up to three profile pages resolves own media; a missing item is not proof of deletion. The post validator uses that observed code and exact numeric identity rather than requiring a fabricated shortcode to succeed. Existing story and DM write adapters are unchanged. This is a shared live identity resolver, not a persistent full media catalog. The individual post contract still requires live acceptance. Existing publication receipts lacking an observed code remain pending if no exact profile match is found.

### Capture coverage and budgets

Recorder reports observed HTTP count, dropped records/WebSocket frames, unclassified first-party API count, request-body recovery attempts and successes, missing bodies, response shapes and gaps. Up to 480 records are retained (80 reserved for priority media/compiled operations), with 120 WebSocket frames, 128 ordinary and 64 priority response reads. Response framing is bounded at 1 MiB and exported shapes at 8 KiB. Missing POST form metadata may be recovered via CDP GetRequestPostData (64 attempts); upload bodies are excluded. Five-minute sessions remain limited to the observed browser target. Unknown endpoints are counted, not exported; no raw payloads, cookies, headers or unknown URLs are saved. Capture completion is not equivalent to full protocol coverage. This does not yet observe every worker or browser target.

Carousel content uses a separate child-aware attachment adapter. It preserves child order, skips restricted content, selects a valid CDN rendition rather than blindly using the first candidate, and carries a per-video poster. This does not establish that all CDN video URLs can play in every browser; DASH-only or expired URLs still require further work. Publisher saves an acknowledgement receipt before attempting optional readback, so a cancelled or failed verification does not discard the upstream media ID. Existing DM normalization remains unchanged.

### Experimental owned-media deletion

Historical web implementations report `/api/v1/web/create/{media_id}/delete/` (e.g. https://gist.github.com/foneazmi/793c626bdcc1191fd20e2ff1bc8bdd5d). The previous recorder omitted the static `create` segment. A dedicated adapter and per-kind capture flow are present, but the adapter requires an exact completed account-local path observation with numeric or explicit composite ID and a response shape. It checks current top-level media identity, kind and ownership, then performs at most one explicitly confirmed submission. No automated activation, retry, bulk delete or mobile fallback. Unknown responses and bounded profile absence are not proof of successful deletion. The form uses current session tokens and existing web form conventions; upstream acceptance is not established. Older redacted captures do not satisfy this gate.

Capture Stop now keeps the dedicated browser alive while pending response/body reads drain. The recorder observes up to four additional first-party visible page targets using separate CDP request-ID namespaces and shared capture budgets. Attachment is best effort and cannot reconstruct requests issued before Network.enable. Worker targets remain counted as unobserved; no unrestricted cross-origin or credential capture is enabled. Counters include attached pages, attachment failures and skipped pages. This improves multi-tab coverage, not a claim of complete browser-wide observation.

Publisher now clears the pending journal after a durable upstream acknowledgement, before optional verification. If the process stops between saving the receipt and journal cleanup, exact same-account request ID, kind and media identity evidence permits local recovery without resubmitting. Unknown outcomes are not unlocked automatically. Feed/Reels/Carousel video cards offer an explicit local playback fallback via the existing registered-media cache when direct CDN playback fails. Cache limits, type validation, profile isolation and expiry policies remain in force; no arbitrary proxy URLs are accepted. Local object URLs are released when the content is cleared. Expired or unsupported video formats can still fail.

Automatic read validation now prioritizes profile readers before post readers that depend on them. A known target or schema mismatch leaves that candidate pending but does not prevent validation of independent read contracts. Rate limits, authentication failures and unknown/transport errors stop the session. Protocol Center displays individual validation outcomes. No automatic mutation activation is allowed.

### Dedicated profile Reels read

A separate read-only Reels connection is implemented using the historical document and response schema described in https://github.com/letoceiling-coder/parser-PC/blob/main/docs/INSTAGRAM-API-RESEARCH.md and its InstagramCometGraphql.ts decoder. The request variable template is provisional; live acceptance is not established. Both known GraphQL paths support locally observed, semantically validated document candidates. Reels has an independent cursor and strict ownership/type checks. Only first-page protocol drift can trigger a labeled grid-only fallback, which is not full Reels coverage. Rate limits, access rejection and transport errors stop. Native Reel deletion and publication reconciliation now resolve media via this dedicated reader rather than only filtering the posts grid.

### Persistent own-media identity hints

Successful profile and individual post reads retain a bounded, account-local identity index (up to 2,000 entries, seven-day hint lifetime). It stores only media identifiers, type, observed shortcode and timestamp, not captions, raw responses or media URLs. The index assists individual post readback; it never authorizes destructive actions. Direct post/Reel URLs in the read-only media and comments routes now preserve their exact code and require a matching returned media identity. Existing numeric-only mutation inputs remain unchanged. Profile pagination cards deduplicate by observed owner and media PK. A stale or invalid index cannot prove current existence.

### Structural capture and worker coverage

Structural summaries now prioritize media and connection fields, preserve up to four distinct sampled array shapes (from at most twelve elements), and allow ten levels of bounded nesting. Oversized shapes are compacted rather than always discarded. This remains an anonymized sample, not a full raw HAR. The dedicated browser attempts to attach up to four first-party workers in addition to four extra tabs; successful and failed worker attachments are reported. Early traffic and unsupported target types can still be missed. Protocol Center explicitly separates local delete-path evidence from proven live mutation success.

### Final media consistency checks

Visibility checks now use bounded profile/Reels reads for the selected media kind. Verification requires the exact media kind, but a known PK and owner can establish presence even when the observed shortcode is absent; no synthetic permalink is emitted. The native delete control is disabled when local evidence is absent. Delete evidence additionally records the fixed first-party host and trailing-slash category, rejecting a mismatch to the compiled adapter or an explicit failed response. Older reports missing those metadata cannot establish readiness. Destructive targets must have an observed permalink and fresh ownership confirmation. A ready path still does not prove live mutation acceptance.

### Capture drain and deletion attempt recovery

Stop accepts terminal events for already observed requests for up to 1.5 seconds before freezing listeners, then drains scheduled body reads. Completed reports are sealed against late body-reader writes. Post actions use the observed shortcode in their referer and readback, not a derived alias. Native owned-post deletion reserves a durable per-account, per-media journal before submission. Any unresolved/ambiguous attempt blocks duplicate submission across refreshes and restarts. Preparation failures remove the reservation; unknown outcomes remain blocked. An administrator can explicitly resolve a matching journal after inspecting Instagram and obtaining positive live visibility of the same owned media. Resolution never sends a mutation. Story deletion remains unchanged. These controls improve reliability; they are not evidence of live delete acceptance.

### Doctor evidence selection

Doctor BYOK now prioritizes delete and publishing configure records, then other priority contracts, instead of taking only the first records in chronological order. Fixed, sanitized delete-template categories, observed host category, trailing-slash category, ID format, response status and bounded read flags are included when available. Coverage counters are supplied alongside the observations. Unknown path segments, raw values and credentials are excluded. Oversized rows are skipped without dropping all following evidence. Analysis remains optional and cannot execute mutations or activate unvalidated write contracts.

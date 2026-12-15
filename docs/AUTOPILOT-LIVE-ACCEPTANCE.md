# Autopilot live acceptance — evidence ledger

Status: **PENDING.** No authenticated Instagram account, disposable fixture or live provider credentials were available to the implementation sessions. Automated tests, historical CI runs and a passive status recorder do not replace operation acceptance. No live mutation, VPS deployment or production data change is authorized by this ledger.

## Record format

For each performed operation, record UTC date/time, exact built source SHA and binary provenance, OS/architecture, flow/operation, expected and actual result, sanitized evidence digest, status (PASS / FAIL / PENDING / UNSUPPORTED), and limitations. Keep account IDs, credentials, raw content, URLs and fixture identifiers in private operator records only. No mutation may be performed without an explicitly authorized disposable fixture, known ownership and a cleanup plan; unknown outcomes require manual reconciliation rather than repeat. Never record a successful result for an operation not tested.

| Flow | Acceptance checks | Current live status |
|---|---|---|
| all | Aggregate coverage counters and explicit gaps | PENDING |
| inbox | Own authenticated inbox, thread identity, pagination, empty inbox | PENDING |
| messages | Thread identity, history, attachments; authorized send/reply/forward fixture only | PENDING |
| message-actions | Explicit fixture, exact message/thread, action-specific postcondition | PENDING |
| groups | Membership and permissions; fixture-only group actions | PENDING |
| requests | Read requests, exact identities; approve/decline fixture only | PENDING |
| stories | Owner, tray, detail, expiration, empty tray | PENDING |
| story-reply | Exact own/authorized story and recipient fixture | PENDING |
| story-comments | Authorized visible story/comment read and fixture write/readback | PENDING |
| story-delete | Disposable owned story, postcondition | PENDING |
| feed | Own grid, mixed media, distinct pagination, duplicate rejection, empty profile, post detail | PENDING |
| feed-delete | Disposable owned feed media, exact type and absence | PENDING |
| publisher | Disposable image/video/reel/carousel/story, configure/readback, partial failure and unknown outcome | PENDING |
| reels | Dedicated own Reels, correct owner/type, pagination, empty reels | PENDING |
| reel-delete | Disposable owned Reel, exact identity/type and absence | PENDING |
| carousel | Parent and ordered children/type, complete readback | PENDING |
| carousel-delete | Disposable owned parent, postcondition | PENDING |
| notes | Read/empty; disposable create/delete fixture | PENDING |
| collections | List/empty; authorized save/unsave fixture | PENDING |
| stickers | List/empty; authorized send fixture | PENDING |
| presence | Existing authorized conversation, privacy boundary | PENDING |
| people | Exact identity and access boundary; fixture-only relationship changes | PENDING |
| notifications | Supported scope, schema and permission; otherwise unsupported | PENDING |
| calls | Disposable consenting participant, explicit action and termination | PENDING |
| realtime | Reconnect, event schema, deduplication, loss/reconciliation | PENDING |
| commerce | Own authorized post/comment, permissions, explicit consent and single fixture action | PENDING |

## Autonomous maintenance acceptance

Use the opt-in Repair Center controls with a disposable account and approved local deployment. Verify disabled mode has no autonomous requests; verify normal traffic, confirmed schema drift and benign empty data separately. A fresh candidate must come from authorized capture rather than invented document identifiers. Exercise capture, strict semantic validation, spaced canary, promotion and rollback only on an actual authorized and reproducible read regression. Otherwise mark that scenario PENDING.

Confirm isolation between profiles, expired/invalid evidence rejection, cancellation, restart after lease expiry and promotion intent, resource block, authentication/challenge and rate-limit stops. Do not deliberately trigger a platform restriction to test the stop mechanism. Verify optional Doctor only with configured BYOK consent. For shared updates, use a reviewed test branch or repository with a non-production credential and confirm published-only selection, consent, rate-limit/outage cooldown and rollback behavior. Never merge or push `main` from these tests.

For stability, run the local read-only recorder described in [Autopilot](AUTOPILOT.md) for 24–72 hours while legitimate passive traffic occurs. Review start/end timestamps, unavailable samples, journal and exact revision events, resource observations, false positives, reconnects, queue growth and rollback. If no repair or relevant traffic occurred, leave the corresponding scenario pending. The recorder is not a mutation harness or an automatic PASS generator.

## Source promotion

Require passing local verification on the exact commit for each target OS (for example `go mod tidy`, `go vet ./...`, `go test -race ./...`, `go build ./cmd/gramrift`, dashboard fixtures and relevant Docker Compose checks) and review by an authorized maintainer. The repository no longer provides hosted CI workflows, so verify the commands and results yourself. Branch protection and review policy must be verified directly in repository settings; do not assume they are enforced.

The optional binary updater remains deferred until signed/checksummed release provenance, compatibility, a monotonic version policy, backup, supervisor health check and rollback are independently proven. Do not self-replace a running binary.

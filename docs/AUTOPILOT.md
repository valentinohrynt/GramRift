# Autopilot and reviewed shared updates

Autopilot is opt-in per local profile and authenticated account. It is disabled by default. The manual **More → Repair Center** tools, Doctor, disconnected-only registry and administrative APIs remain separate and available.

## Turn it on and operate it

Open **More → Repair Center** and choose **Turn on Autopilot** once for the selected connected account. That enables passive monitoring, bounded read-only repair and limited own-profile browser checks for that account. It never enables Doctor advice or shared GitHub updates implicitly. **Check now** queues bounded work; it cannot bypass quotas or cooldowns.

Developer controls live under **Advanced settings**: pause, independently enable/disable read repair, Doctor advisory or guarded capture, adjust thresholds and sweep/capture/retention/cooldown/canary limits, cancel a pending repair job, or roll back an applied repair. The summary shows fixes in progress, confirmed fixes, restored revisions and updates awaiting review. **Technical coverage (optional)** shows the operation inventory and fixture-attestation journal; metadata-only incident/job/audit details are collapsed separately.

The **Enable shared updates** control is separate from turning on Autopilot. Shared updates require a configured `GRAMRIFT_AUTOPILOT_GITHUB_TOKEN` and explicit GitHub consent; when unavailable or off, local maintenance still works. Repository automation is not required for this feature: the running gateway uses the configured credential to read the reviewed registry and optionally submit metadata-only proposals.

Autopilot API access is administrator Basic Auth only, with account and optimistic revision checks on changes. It does not send messages, publish, delete content, edit posts, replace the running binary or deploy a server.

## What automatic maintenance can change

### Observation

Runtime traffic is observed passively. The default trigger is three explicit schema-drift observations within 15 minutes. Threshold is configurable from 3–10 and window from 5–60 minutes. Unknown decoder errors, empty data, authentication failures and transport failures are not confirmed drift.

### Bounded read repair

The automatic allowlist is deliberately small and compiled into the Go engine:

- Own Feed initial page: `PolarisProfilePostsQuery` on `/api/graphql`.
- Own Feed pagination: `PolarisProfilePostsTabContentQuery_connection` on `/graphql/query`.
- Dedicated own Reels reader: `PolarisProfileReelsTabContentQuery` on `/graphql/query`.

All other reads, alternate paths, source changes and every mutation remain manual/review-only for Autopilot. Fresh completed account-local evidence with request/response shapes, document ID and consistent observed flags is required. Variable values are never invented. The supported declarative layout `connection_nodes_v1` converts only observed `nodes` connections for these compiled readers into the existing edges form; conflicting or unknown layouts are rejected. A candidate with a different layout or document contract keeps its own identity through validation, persistence and rollback.

Promotion requires spaced semantic validation: three successful checks by default, configurable to 3–5 checks across a 30–60 minute window, with at least 15 minutes between checks. Validators verify owner identity, media type, eligible nonempty results, duplicate rejection and pagination structure as applicable. Feed and Reels reads with another page require an additional bounded pagination probe; Feed pagination uses its own compiled reader and a genuine initial-page cursor. Promotion persists the exact expected immutable revision before activation and reconciles interrupted intent after restart rather than blindly replaying it. Explicit schema regressions may restore the previous local revision; authentication, rate-limit and transport problems pause instead of cycling contracts.

### Guarded capture

When capture consent is on, Autopilot may use an isolated temporary headless browser for bounded own-profile Feed/Reels navigation. It uses fixed read request/variable allowlists, blocks unknown requests and WebSocket use, validates account identity and never clicks, logs in or solves challenges. A page that does not naturally render the needed response or request stays pending; the browser is not forced to scroll or invent a request. Manual Repair Center capture remains available.

### Doctor advisory

Doctor remains optional and requires existing OpenRouter BYOK configuration. Autopilot can forward only bounded protocol metadata with explicit Doctor consent: no account ID, private content, raw capture or credentials. The response must be strict versioned categorical JSON. Doctor output is advisory and can never authorize promotion by itself.

### Shared updates and technical proposals

The reviewed shared registry lives at `internal/autopilot/protocols/stable.json` in the repository. New builds embed it. Its initial three entries preserve the baseline Feed initial, Feed pagination and Reels document IDs and start with `published: false`. A maintainer promotes a stable local proposal only by reviewing and updating that file in a normal reviewed change. Running installations with shared-update consent fetch only published entries from `main` when a supported reader fails; they verify the exact commit, blob hash, supported operations, document format and allowed read flags, then pass the entry through the same account-specific validation and rollback path. Healthy existing overrides are not replaced blindly. No executable code, credential, mutation or account data is distributed through the registry. This repository is private, so reading the shared registry requires the configured GitHub credential and repository access.

Maintainers can prepare a registry edit locally from a reviewed, independently tested proposal:

```bash
go run ./cmd/protocol-publish -proposal docs/autopilot-proposals/<id>.json -approved
```

The command updates only the local registry file and never pushes or publishes. Review the diff, run tests and merge through the normal GitHub process. Layout changes, unsupported operations and all source changes require source review. No separate signing service is implemented; trust rests on GitHub HTTPS, repository access, review policy and local validation.

When GitHub consent is enabled and the configured token permits it, the gateway can also submit deterministic metadata-only draft proposals for technical review through the existing outbox. A proposal is written under `docs/autopilot-proposals/<digest>.json` on an `autopilot/<digest>` branch targeting `main`; source code is never changed by the proposal writer. It checks repository/base/ref state, uses non-force updates, verifies exact file and parent content, deduplicates draft PR lookup and reconciles ambiguous writes read-only. A changed base or unexpected branch is a conflict for review. Use a fine-grained token limited to `valentinohrynt/GramRift` with repository contents read/write and pull requests read/write, no admin or workflow permissions. The token is never returned by API or stored in proposal state. No automatic main push, PR merge, binary replacement or VPS deployment occurs.

## Budgets, storage and cooldown guarantees

The worker checks every 15 seconds and honors each account's configured sweep interval of 60–300 seconds (default 60), with one sequential deployment worker and account-scoped state in existing SQLite. Reservations persist across restarts: 15 minutes between account probes; deployment-wide spacing of 5 minutes for probes, 30 minutes for captures, 15 minutes for Doctor plus daily quota, and 30 minutes for GitHub/registry work. At most three capture attempts and three distinct repair proposals are allowed per incident cycle; each candidate has a fixed probe/failure budget. Transport failures back off with deterministic positive jitter and a 24-hour cap; schema/identity failures quarantine; missing owned media waits for a fixture. Authentication and rate-limit events pause until administrator review. Active work is cancelled on disconnect or withdrawal of consent where supported; an already in-flight external request may finish.

Bounded storage per profile includes 16 configured accounts, 128 incidents, 64 repair jobs, 32 proposals and 256 audit entries, plus a bounded recent-observation ring. Terminal maintenance metadata and abandoned incidents are compacted after the configured retention period (7–90 days, default 30); active jobs, current revisions and unresolved proposals are pinned. At capacity new entries stop instead of evicting active evidence. New maintenance work is blocked when disk free is below 256 MiB or 10%, available RAM is below 128 MiB or 10%, Go heap exceeds half of physical memory, or host metrics are unavailable. Linux and Windows provide native metrics. Passive observation and ordinary gateway traffic remain separate.

An Instagram throttle pauses the affected account and persists the later of a conservative 30-minute minimum and the client `Retry-After` deadline available when work finishes. Resume cannot shorten the stored deadline. Doctor and GitHub provider throttles/outages extend deployment-wide budgets in SQLite so another profile cannot continue external requests during the cooldown. The browser capture path stops on a throttle and uses the conservative minimum when no deadline is supplied. Successful promotion requires consecutive matching durable validation receipts, not counters alone. Automatic regression rollback and administrator rollback both record intent before changing the local registry; restart reconciles the exact revision. The dashboard exposes the stored cooldown deadline. These controls do not alter ordinary gateway requests or bypass upstream restrictions.

Additional per-account settings are cooldown 30–1440 minutes (default 30), candidate limit 1–3 (default 3), canary checks 3–5 (default 3) and canary window 30–60 minutes (default 30). Settings cannot lower the minimum validation requirement. Automatic promotion remains restricted to the three compiled own Feed/Reels readers above. Other operations retain explicit manual, fixture-only or pending policies; an optional binary updater and self-replacing supervisor are out of scope.

## Repair Center, protocol health and evidence

Repair Center reports compiled read contracts, live protocol health, applied fixes and candidates awaiting validation in plain feature language, with raw technical details collapsed. A warning/error in Alerts can open Repair Center with a suggested feature flow; it does not open Instagram or replay the failed request. **Check & apply** runs the existing authenticated read builder and semantic decoder for a retained local candidate and activates only if it passes. Ambiguous or unsupported evidence stays pending. The disconnected-only document registry remains separate and editable only while disconnected.

A successful local capture or HTTP 200 is not proof of compatibility. Capture records are sanitized and bounded; no raw cookies, headers, message bodies, response bodies or arbitrary URL values are exported. The latest manual capture workflow is described in [Repair Center](REPAIR-GUIDE.md) and [Protocol maintenance](PROTOCOL.md). General capture and repair do not enable writes.

The operation inventory at `GET /app/autopilot/operations` and in Repair Center classifies read, mutation and reconciliation policies separately. The 26 capture flows remain the aggregate; the catalog also inventories known legacy and experimental routes and variants. Status remains unverified unless independent live acceptance is performed. The account-scoped fixture ledger (`GET/POST /app/autopilot/fixtures`, `POST /app/autopilot/fixtures/{id}/transition`) records administrator attestations only; it executes nothing. It accepts bounded digests and fixed categories, expires authorization after one hour, forbids restarting a started fixture and stops at 128 entries rather than erasing prior one-shot evidence. Operator-reported completion is not a live PASS or permission to promote mutation contracts.

`GET /app/autopilot/readiness` distinguishes local service liveness from maintenance readiness. `POST /app/autopilot/review` performs an explicitly requested bounded read-only review against fresh complete local evidence and returns a review-only receipt; it does not change the active contract.

## Passive live observation recorder

From the checkout, build or run the native Go acceptance command against a running, locally authorized gateway. Set `GRAMRIFT_ACCEPTANCE_AUTH` in the local process environment to existing admin Basic Auth credentials; do not commit or log it. The gateway must be on a literal loopback HTTP origin (default port 18743).

```sh
go run ./cmd/autopilot-acceptance -commit "$(git rev-parse HEAD)" -once -output autopilot-preflight.jsonl
go run ./cmd/autopilot-acceptance -commit "$(git rev-parse HEAD)" -duration 24h -output autopilot-24h.jsonl
```

PowerShell uses `(git rev-parse HEAD)` for the same argument. Set `-profile` to the authorized local profile if not default. The recorder polls only `GET /app/autopilot`, emits fixed metadata, excludes account/profile IDs and credentials, refuses overwrite or non-loopback hosts, and records interruptions/unavailable samples. A completed interval is not proof that a repair occurred or that every operation works. Review the journal and authorized fixtures using [Autopilot live acceptance](AUTOPILOT-LIVE-ACCEPTANCE.md).

## Current limitations and verification status

This is bounded maintenance, not universal self-repair. Automatic capture and promotion cover only the compiled Feed/Reels read contracts. Mutation fixtures, other compiled readers, full live capture/probe/promotion/rollback acceptance, per-operation live fixture coverage and optional deployment self-update remain outstanding. Automated tests and mock transport do not prove live Instagram or GitHub behavior.

No hosted CI results are claimed for the current tree; the former standalone workflows and Pages workflow were removed. Run the local checks in [README](../README.md#development) for the exact commit being promoted, and require maintainer review. Do not assume main is protected or a review policy is enforced without verifying the repository settings directly. See [Autopilot acceptance status](AUTOPILOT-ACCEPTANCE.md) for implementation status and verification limits.

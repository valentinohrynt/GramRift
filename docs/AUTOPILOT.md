# Autopilot — bounded protocol maintenance

Autopilot is opt-in per local profile and authenticated account. Default: disabled. Existing manual Protocol Center, Doctor, capture and activation routes remain available.

## Enable

Open Protocol Center. Enable observation first; then separately opt in to read repair, guarded capture, Doctor advisory and GitHub proposals as desired. The dashboard exposes threshold/window, pause/resume, run-now, cancel job, incidents, jobs, candidate hints, audit and proposal status. A run-now request queues a bounded sweep; it cannot bypass budgets. API access is administrator Basic Auth only, with account and optimistic revision checks on changes.

- Observation: existing runtime traffic only; three explicit schema-drift observations within 15 minutes by default. Unknown decode errors, empty data and transport failures are not confirmed drift. Threshold 3–10; window 5–60 minutes.
- Read repair: the initial own Feed grid (`PolarisProfilePostsQuery`, `/api/graphql`) and dedicated own Reels reader (`PolarisProfileReelsTabContentQuery`, `/graphql/query`) are the compiled automatic allowlist. Alternate paths, other reads, and all mutation contracts remain manual. Fresh completed unambiguous local evidence with request/response shapes and consistent observed flags is required. No variable values are invented.
- Guarded capture: optional isolated temporary headless browser, only exact own-profile Feed/Reels navigation; fixed read request/variable allowlists, blocked unknown requests, child-target pause and WebSocket blocking, identity checks, no clicks or login/challenge handling. Captures may remain pending if the page cannot render under the guard or a required variable is unknown. No guarantee of complete worker coverage or live browser compatibility. Existing manual capture is unchanged.
- Doctor: optional configured existing OpenRouter BYOK. Only bounded protocol metadata, no account ID, private content, raw capture or credentials. Strict versioned categorical JSON, advisory only. Invalid output or provider failure cannot authorize promotion.
- Promotion: three successful strict semantic checks at least 15 minutes apart (at least 30 minutes overall). Owner identity, media type, nonempty eligible results, duplicate rejection and pagination structure checked; Feed and Reels with a next page receive one additional bounded check (Feed uses its distinct compiled pagination adapter). Exact active revision CAS and fresh process-local proof required; crash intent reconciled rather than blindly replayed. Subsequent exact-revision own-account semantic successes determine stability. Explicit schema regressions may restore the previous local revision; auth/rate errors pause rather than cycle contracts.

## Limits and state

Worker checks every 15 seconds, honoring each account's configured sweep interval (60–300 seconds, default 60), with one sequential deployment worker and account-scoped state in the existing SQLite database. Reservations persist across restart: 15 minutes between account probes; deployment probe spacing 5 minutes, capture 30 minutes, Doctor 15 minutes plus its daily quota, GitHub 30 minutes. At most three capture attempts and three distinct repair proposals per incident cycle; each candidate at most six probes and three failures. Transport failure backs off; schema/identity failure quarantines; missing owned media waits for a fixture. Auth/rate-limit observations pause until administrator review. Active work is cancelled on disconnect or withdrawal of consent where supported; already in-flight external requests may complete.

Bounded storage per profile: 16 configured accounts, 128 incidents, 64 repair jobs, 32 proposals, 256 audit entries; 128 recent in-memory observations. Terminal maintenance metadata and abandoned incidents are compacted after the configured retention period (7–90 days, default 30); active jobs, current revision records and unresolved proposals are pinned. At capacity new entries stop rather than evict active evidence. The worker blocks new active work when disk free is below 256 MiB or 10%, RAM available is below 128 MiB or 10%, Go heap exceeds half of physical memory, or host metrics are unavailable. Linux and Windows supply native metrics. Passive observation and normal gateway traffic remain separate. SQLite backup includes state and budgets; browser evidence and adaptive registry files are separate local files and require full data-directory backup. History-only import remains history-only. Factory reset removes managed evidence and database; orphan temporary browser directories are cleaned on startup, with a warning if cleanup fails. Unconsumed observations can be lost on restart.

## GitHub review proposals

Optional deployment secret: `GRAMRIFT_AUTOPILOT_GITHUB_TOKEN`. Use a fine-grained credential limited to valentinohrynt/GramRift, repository contents read/write and pull requests read/write (no admin/workflow permissions). Token is never returned by API or persisted in proposal state. If absent, proposals remain local. GitHub review is separate from local runtime promotion.

A stable candidate can create one deterministic JSON-only proposal at `docs/autopilot-proposals/<digest>.json` on `autopilot/<digest>`, targeting `main`. Source code is not changed. Branch/ref and base checks, non-force fast-forward update, exact file/parent verification, deduplicated draft PR lookup, bounded retry and read-only reconciliation after ambiguous writes. A changed base or unexpected branch is a conflict requiring review. No automatic main push, PR merge, binary replacement or VPS deployment. Repository branch protection/review policy must still be configured independently by the administrator.

## Limitations

The automatic read allowlist is deliberately narrow; all 26 capture flows are inventoried, not all automatically repairable. Mutation fixtures, other compiled readers, full live capture/probe/promotion/rollback/GitHub acceptance, operation-level live fixture coverage and optional deployment self-update remain pending. Automated tests and mock transport are not proof of live Instagram or GitHub behavior. See AUTOPILOT-ACCEPTANCE.md.

## Passive live observation recorder

From the feature checkout, build or run the native Go acceptance command against a running, locally authorized gateway. Set `GRAMRIFT_ACCEPTANCE_AUTH` in the local process environment to the existing admin Basic Auth credentials; do not commit or log it. The gateway must be on a literal loopback HTTP origin (default port 18743).

```sh
go run ./cmd/autopilot-acceptance -commit "$(git rev-parse HEAD)" -once -output autopilot-preflight.jsonl
go run ./cmd/autopilot-acceptance -commit "$(git rev-parse HEAD)" -duration 24h -output autopilot-24h.jsonl
```

PowerShell uses `(git rev-parse HEAD)` for the same argument. Set `-profile` to the authorized local profile if not default. The recorder polls only GET /app/autopilot, emits fixed metadata, excludes account/profile IDs and credentials from its report, refuses overwrite or non-loopback hosts, and records interruptions/unavailable samples. A completed interval is not proof that a repair occurred or that every operation works. Review the journal and authorized fixtures using AUTOPILOT-LIVE-ACCEPTANCE.md.

The main branch is currently reported as unprotected by GitHub (branch metadata API); detailed protection endpoint returned HTTP 403 to the integration. Configure required CI and human review before source promotion. The proposal writer never merges or pushes main. Optional signed-release updater requires a separately validated supervisor and deployment approval; no automatic binary replacement is implemented.

## Additional operational controls

The Protocol Center exposes per-account sweep interval, capture timeout (15–45 seconds), retention (7–90 days), state-derived counters, draft PR links, and manual exact-revision rollback. Each completed semantic attempt records its evidence digest, base revision, validator version, result and timestamp. New capture candidates bind a hash of sanitized structural evidence into their identity. Promotion persists the exact expected immutable revision before activation; restart only reconciles that revision, rather than matching document ID alone. Rollback persists its intent before registry changes and reconciles it on restart. Settings changes cancel the current sweep, including optional external requests; an in-flight remote request may already have completed. Shutdown joins the worker with a bounded deadline. Disabled mode never starts upstream work; it may reconcile previously authorized local intents. Automatic promotion remains restricted to compiled initial own Feed and dedicated own Reels readers. Other operations retain explicit manual/fixture-only/pending policies; optional binary replacement is outside this implementation until a tested supervisor is available.

## Durable cooldown and rollback guarantees

An Instagram throttle pauses the affected account and persists the later of a conservative 30-minute minimum and the client Retry-After deadline available at observation/probe completion. Resume cannot shorten the stored deadline. Doctor and GitHub provider throttles/outages extend deployment-wide budgets in SQLite, so another profile cannot continue external requests while a provider cooldown is active. The browser capture path stops on a throttle; when no Retry-After metadata is available it uses the conservative minimum. Successful promotion now requires three consecutive matching durable validation receipts, not just counters. Both automatic regression rollback and administrator rollback record an intent before changing the local registry; exact-revision reconciliation completes interrupted intents. The dashboard exposes the cooldown deadline. These controls do not modify ordinary gateway requests or bypass upstream restrictions.

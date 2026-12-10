# Autopilot acceptance status

Implementation branch: feature/gramrift-autopilot; base: main. Initial main baseline CI was green.

| Phase | Status |
|---|---|
| 0 Baseline | Integration audit and main CI reviewed; 26 flow manifest now lists observation source, validator and fixture reference; full per-operation live fixture evidence/local baseline incomplete. |
| 1 Domain and persistence | Settings, incident journal, repair/capture/proposal leases and budgets implemented in SQLite. |
| 2 Detection/scheduler | Passive explicit drift, exact revision fingerprints, bounded worker, opt-in, pause/resume and run-now implemented. |
| 3 Capture | Experimental guarded headless own Feed/Reels capture and manual evidence ingestion implemented; live browser and full capture coverage pending. |
| 4 Doctor | Existing BYOK reused, separate consent, strict advisory schema and persistent external budget implemented; real provider acceptance pending. |
| 5 Validation/promotion | Strict bounded Feed/Reels semantic checks, spaced canary, exact revision CAS, crash reconciliation and rollback monitoring implemented; other contracts remain manual, live validation pending. |
| 6 GitHub | Metadata-only draft PR outbox, fixed repo/base, non-force refs, deduplication and read-only reconciliation implemented; mock transport only, live credential acceptance pending; main reports unprotected, detailed settings inaccessible (403). |
| 7 Admin API/dashboard | Account-scoped controls, lists, settings, audit, cancel and OpenAPI implemented. |
| 8 CI | Check latest draft PR workflow results; earlier implementation checkpoints passed. |
| 9 Live acceptance | Pending; no authorized live account, disposable mutation fixtures, or 24–72 hour stability evidence available. |

Tests cover policy, persistence, stale revision, lease recovery, capture consent and request gate, strict candidate evidence, typed advisory parsing, promotion/rollback CAS, global budgets, account isolation, and mocked GitHub proposal flow. No actual credentials used in CI. Do not interpret the existence of tests as live verification.

Remaining: full per-operation manifest/fixtures, additional automatic read contracts only after semantic review, cross-target live capture proof, complete end-to-end mock/live acceptance, review policy verification, and optional binary updater/supervisor if separately approved. Resource pressure and 30-day bounded retention are implemented; acceptance recorder is available. No autonomous mutation test, unreviewed merge, or VPS deployment.

Latest verification checkpoints: `82603bd`, `181c297`, `956d674` each passed CI, container, responsive and host workflows. Later changes require fresh checks. Live acceptance is not marked passed.

Source implementation follow-up: added immutable validation receipts, structural evidence hashes, exact activation-intent recovery, manual rollback endpoint and controls, configurable sweep/capture/retention, fair profile rotation, cancellation propagation, bounded shutdown and state-derived metrics. Latest head requires CI; live acceptance remains deliberately deferred by the operator. No claim of universal automatic repair or unattended binary deployment.


## Source-scope follow-up

Implemented operation-level route/variant policy, bounded disposable fixture ledger, admin readiness and non-activating review endpoints, normalized safe error classes, configurable stricter canary and jittered cooldown, and versioned review-only GitHub metadata and status reconciliation. Added corresponding fixture, route, credential and retry/canary regression source. Static inspection matched every documented protocol route against the operation inventory. These additions are implementation evidence, not executed-test evidence.

The last verified green checkpoint before this follow-up was 1ca3cd855d45622c204f7ddb1b79ad58d2cafd4c. Later workflow runs returned failure without assigned runners or executed steps (runner_id=0; job-log retrieval BlobNotFound). Exact-head compilation and regression acceptance therefore remain unverified. Owner requested to defer live testing. Operation-specific live fixtures, universal automatic repair, optional updater, branch protection enforcement and production deployment are not claimed complete.


## Declarative repair follow-up

Added versioned structural normalization, exact candidate layout identity, persistence and rollback tests, own Feed pagination semantic probe, and source-review work orders integrated into the existing consented metadata-only draft PR transport. These are source changes, not evidence of a successful live Instagram repair. Automatic source code generation, arbitrary request-variable remapping, new endpoint discovery and unattended source deployment are not implemented. Live validation remains deferred. Exact-head CI remains required; local checkout is blocked by github.com DNS resolution in the execution environment.

# Autopilot acceptance status

Current line: `main` (the earlier `feature/gramrift-autopilot` implementation branch was merged). Current operating documentation: [Autopilot](AUTOPILOT.md). This page records implementation status and verification limits; it is not evidence that an operation works against live Instagram or GitHub.

| Phase | Current status |
|---|---|
| 0 Baseline | Historical integration audit preserved in [Autopilot baseline](AUTOPILOT-BASELINE.md). The 26-flow manifest includes observation source, validator and fixture references; full per-operation live evidence remains incomplete. |
| 1 Domain and persistence | Settings, incident journal, repair/capture/proposal leases and budgets are implemented in account-scoped SQLite. |
| 2 Detection and scheduler | Passive explicit drift detection, exact revision fingerprints, bounded worker, opt-in controls, pause/resume and run-now are implemented. |
| 3 Capture | Repair Center provides guided checks for 26 flows. Experimental guarded headless own Feed/Reels capture and manual evidence ingestion exist; live browser coverage remains incomplete. |
| 4 Doctor | Existing BYOK is reused with separate consent, strict advisory parsing and persistent budgets; real-provider acceptance remains pending. |
| 5 Validation and promotion | Strict bounded Feed/Reels semantic checks, spaced canary receipts, exact-revision compare-and-swap, crash reconciliation and rollback monitoring are implemented. Live validation remains pending. |
| 6 Shared updates and GitHub | Reviewed registry, published-entry filtering, commit/blob verification, metadata-only draft proposals and read-only reconciliation are implemented. Mock transport and source tests do not replace live credential/repository acceptance. |
| 7 Admin API and dashboard | Account-scoped controls, operation inventory, fixture attestations, readiness/review routes, audit and safe rollback are implemented; the UI uses simplified repair and shared-update language. |
| 8 Automated verification | No hosted CI workflow exists in the current tree. Exact-head local checks must be run manually and recorded by the maintainer; historical green workflow checkpoints are listed below only as history. |
| 9 Live acceptance | Pending. Operation-specific live fixtures, full Autopilot promotion/rollback evidence and 24–72 hour stability evidence are not claimed. See [Autopilot live acceptance](AUTOPILOT-LIVE-ACCEPTANCE.md). |

Implemented source coverage includes policy, persistence, stale revisions, lease recovery, capture consent and request gating, strict candidate evidence, typed Doctor parsing, promotion/rollback compare-and-swap, global budgets and cooldown, account isolation, sanitized review/fixture handling, shared registry validation and mocked GitHub proposal flow. Passing unit or integration tests would still not establish live compatibility.

Current limitations: only the compiled Feed initial, Feed pagination and dedicated own-Reels readers are automatically eligible for Autopilot promotion; other reads remain manual or pending, and mutations are never autonomously replayed. Full live capture, real Doctor/GitHub credentials, branch review policy verification, optional updater/supervisor and per-operation live fixtures remain outstanding. No automatic merge, executable update or deployment exists.

## Historical verification checkpoints

The following notes are retained from earlier implementation sessions and are not current-head test results:

- Historical checkpoints `82603bd`, `181c297` and `956d674` were reported green for the then-present CI, container, responsive and host workflows. Those workflows were later removed, so the reports do not validate current `main`.
- Earlier source follow-ups added immutable validation receipts, structural evidence hashes, exact activation-intent recovery, manual rollback, configurable sweep/capture/retention, fair profile rotation, cancellation propagation, bounded shutdown and state-derived metrics.
- The last historical checkpoint reported green before later source-only follow-ups was `1ca3cd855d45622c204f7ddb1b79ad58d2cafd4c`. Subsequent workflow runs at that time returned failures without assigned runners or executed steps, so later append-only changes were not independently verified in that session.
- Later source work added operation-level route/variant policy, disposable fixture attestations, readiness and review endpoints, typed safe error classes, stricter canary and jittered cooldown, declarative `connection_nodes_v1` adaptation, Feed pagination semantic validation, source-review work orders, simplified controls and reviewed shared updates.
- The current repository has no CI, release, container-publishing, responsive-test or Pages workflow. Use local commands from [README](../README.md#development) on the exact current commit; do not cite the older checkpoints as proof for this revision.

Owner live testing was deferred during the implementation sessions. Operation-specific live fixtures, universal automatic repair, optional binary updater, branch-protection enforcement and production deployment are not claimed complete.

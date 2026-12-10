# Autopilot acceptance status

| Phase | Status |
|---|---|
| 0 Baseline | Integration audit and existing main CI reviewed; full local inventory/tests pending. |
| 1 Domain and persistence | Implemented initial policy, account-scoped SQLite state and unit tests. |
| 2 Detection/scheduler | Implemented passive polling and bounded incident journal; active repair jobs and leases pending. |
| 3 Capture | Manual capture reused for local advisory hints; autonomous headless capture pending. |
| 4 Doctor | Existing manual BYOK preserved; structured automatic adapter pending. |
| 5 Validation/promotion | Existing manual validator/rollback preserved; autonomous path disabled. |
| 6 GitHub synchronization | Pending. |
| 7 Admin API/dashboard | Initial observe-mode controls, coverage and audit implemented; full API pending. |
| 8 Cross-platform CI | Feature PR checks required; do not claim success until results available. |
| 9 Live acceptance | Pending; no authorized live account or 24–72h stability evidence. |

Tests added for disabled mode, repeated explicit drift, deduplication, unknown/expired observations, auth/rate pause, stale settings revision, SQLite restart and account isolation, coverage list and restricted credential scopes. Existing tests remain. No mutation or autonomous activation is performed by the new worker.

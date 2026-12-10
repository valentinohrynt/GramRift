# Autopilot baseline

Base: `main` at `90e70bbe6ef08555826c1f6d1d645c954ca5c32e`, not the retired development branch specified in the original plan. GitHub reported CI (48468740437), container (48468740484), responsive (48468740430) and host checks (48468740492) successful. Local checkout could not be obtained in this session (github.com DNS unavailable); no local full baseline was executed.

| Component | Integration / constraint |
|---|---|
| cmd/gramrift/main.go, profiles.go | Existing lifetime context, account-scoped profile DB and profile lookup; passive scheduler added. |
| internal/store/store.go | Additive table, existing SQLite single connection and account scope. Existing backup snapshot includes the new table; history-only archive import does not restore settings. |
| pkg/instagram/adaptive_registry.go | Fixed compiled read allowlist and existing health observations. A bounded in-memory metadata ring distinguishes explicit schema drift from ambiguous decoder errors. Existing manual activation and rollback unchanged. |
| pkg/instagram/web_capture.go, capture_candidates.go | Completed local reports provide candidate hints; no headless capture implemented. No arbitrary import or automatic activation. |
| cmd/gramrift/protocol_center.go | Existing manual capture, validation, Doctor and rollback controls remain. |
| cmd/gramrift/doctor.go | Existing BYOK remains manual; no new key and no automatic external analysis. |
| cmd/gramrift/factory_reset.go | Existing gateway.db and profile reset includes SQLite state. |
| cmd/gramrift/index.html, openapi.json | Administrator-only observation and account-scoped configuration integrated into Protocol Center. |
| .github/workflows | Main-only push workflow remains intact. Pull request validation used for feature changes. |

Audit includes the integration points above and the current 26-flow manifest in internal/autopilot/coverage.go, derived from the existing capture flow list, compiled read contracts, OpenAPI routes and test file inventory. It identifies fixture references and explicit gaps; live compatibility and per-operation fixture acceptance remain open. The attached specification's earlier `cf8e050` snapshot is not the base of this branch.

2026-12-10: main branch metadata confirms `protected: false`; detailed protection settings endpoint is inaccessible to the integration (HTTP 403). Main remains unchanged. The original base branch was retired; the draft PR targets main for review only, without automatic merge.

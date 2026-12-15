# Autopilot baseline (historical snapshot)

> **Historical record.** This page preserves the pre-implementation integration audit from 2026-12-10 for traceability. It is not the current operating guide. See [Autopilot](AUTOPILOT.md) and [Autopilot acceptance status](AUTOPILOT-ACCEPTANCE.md) for the present project state.

Base: `main` at `90e70bbe6ef08555826c1f6d1d645c954ca5c32e`, not the retired development branch specified in the original plan. At that time GitHub reported historical CI (48468740437), container (48468740484), responsive (48468740430) and host checks (48468740492) successful. Those runs belong to older snapshots; the corresponding standalone workflows were later removed and the current repository includes no workflow files. Local checkout could not be obtained in that implementation session (github.com DNS unavailable), so the original audit executed no local full baseline.

| Component | Integration / constraint at baseline |
|---|---|
| cmd/gramrift/main.go, profiles.go | Existing lifetime context, account-scoped profile DB and profile lookup; passive scheduler added. |
| internal/store/store.go | Additive table, existing SQLite single connection and account scope. Existing backup snapshot includes the new table; history-only archive import does not restore settings. |
| pkg/instagram/adaptive_registry.go | Fixed compiled read allowlist and existing health observations. A bounded in-memory metadata ring distinguishes explicit schema drift from ambiguous decoder errors. Existing manual activation and rollback unchanged. |
| pkg/instagram/web_capture.go, capture_candidates.go | Completed local reports provide candidate hints; no headless capture implemented at this snapshot. No arbitrary import or automatic activation. |
| cmd/gramrift/protocol_center.go | Existing manual capture, validation, Doctor and rollback controls remain. The user-facing screen is now named Repair Center; the historical `/app/protocol-center` API routes remain for compatibility. |
| cmd/gramrift/doctor.go | Existing BYOK remains manual; no new key and no automatic external analysis. |
| cmd/gramrift/factory_reset.go | Existing gateway.db and profile reset includes SQLite state. |
| cmd/gramrift/index.html, openapi.json | Administrator-only observation and account-scoped configuration integrated into the screen later renamed Repair Center. |
| `.github/workflows` | Main-only GitHub Actions workflows existed at this historical checkpoint. They were subsequently removed; the current repository contains no workflow files. |

The audit covered the integration points above and the initial 26-flow manifest, derived from the existing capture flow list, compiled read contracts, OpenAPI routes and test-file inventory. It identified fixture references and explicit gaps; live compatibility and per-operation fixture acceptance remained open. The original specification's earlier `cf8e050` snapshot was not the base of that branch.

On 2026-12-10 the branch metadata API reported `protected: false`; detailed protection settings were inaccessible to the integration (HTTP 403). That observation is historical. Verify current repository protection and review policy independently before source promotion. Autopilot code never merges or pushes `main`.

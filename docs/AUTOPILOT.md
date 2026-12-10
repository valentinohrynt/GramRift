# Autopilot (initial implementation)

Autopilot currently provides **opt-in, passive incident observation**, not unattended protocol repair. It never starts an Instagram request, browser, AI request, or write. Existing manual Protocol Center workflows remain available and unchanged.

In Protocol Center, select the connected profile and click Enable observation. The setting is per profile database and account, default disabled. Pause/disable immediately prevents future persisted observations; resume explicitly and only for the same connected account. Settings use optimistic revision checks. The worker samples existing metadata every 60 seconds. The policy requires three explicit schema-drift observations within 15 minutes by default (threshold 3–10, window 5–60 min). Generic decoder errors, identity mismatch, transport errors and empty data do not establish confirmed drift. Auth and rate-limit observations on allowlisted reads pause observation until an administrator resumes; there are no retries. Old observations are not applied retroactively. New incidents wait for evidence, and a semantic success can close them.

The existing registry retains up to 128 in-memory metadata observations. It stores only operation, allowed path, numeric document ID, fixed category and time; no raw request/response. The database stores up to 128 incidents and 256 audit entries per account, up to 16 configured accounts per profile. At the limit new incidents cannot be added; retention/eviction policy needs further work. On restart persisted state survives, but unconsumed in-memory observations may be lost. The gateway database snapshot includes Autopilot state; history-only import remains history-only. Factory reset removes state with the existing database.

The dashboard and GET /app/autopilot expose the flow coverage manifest and pending candidate hints. A hint needs a complete recent local report after detection, one unambiguous document and available response shape; its digest is advisory, not a semantic validation receipt. Existing capture/Doctor/activation controls remain manual.

PUT /app/autopilot/settings requires admin Basic Auth, exact account, current revision, explicit confirmation, and full settings. API keys and restricted operators cannot access these routes. No new environment variable or credential required.

## Remaining work

- Confirmed decoder-specific categories and full read coverage; bounded queue/leases, retention and resource circuit breakers.
- Authorized isolated headless capture with stronger before/after identity and challenge handling.
- Strict Doctor advisory schema, optional external consent and persistent budgets.
- Separate semantic validation receipts from activation, canary, compare-and-swap, automatic promotion and rollback.
- GitHub outbox with sanitized review-only proposals (target main under current branch policy); deployment/update remains separate.
- Full admin API, scheduling controls and accessibility/acceptance testing.
- All live mutation acceptance stays fixture-only; no automatic mutation testing or ambiguous write replay.

See AUTOPILOT-BASELINE.md and AUTOPILOT-ACCEPTANCE.md.

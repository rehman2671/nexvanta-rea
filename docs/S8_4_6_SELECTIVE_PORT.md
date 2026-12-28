# S8.4.6 selective local assistant, planner and governance port

## Scope

This port selectively brings the S8.4.6a local deterministic issue assistant and the S8.4.6b/c offline planner and governance contracts from the historical S8.4.6 candidate branch onto the current integration line. It does not merge the 33-commit historical branch or modify the already-integrated schema 19 migration.

## Included

- Read-only, repeatable-read issue assistant for fixed reliability rules or exact CVE identifiers.
- Manager/technician session binding, tenant-scoped endpoint lookup, service-role exclusion and bounded keyset reads.
- Same-tenant peer counts with target exclusion, explicit native/synthetic source separation and aggregate withholding above 256 peers.
- Fixed, deterministic investigation facts and next checks; root cause remains unknown.
- Offline minimized planner contract: closed vocabulary, request digest, full permutation validation, mandatory evidence refresh and deterministic fallback.
- Offline governance state machine: revision-CAS policy, bounded reservations/audit, daily cap, cooldown and completion fencing.
- Rollback-only PostgreSQL integration assertions for disabled targets, historical overlap, current target state, foreign-tenant denial and overflow withholding.

## Explicit non-goals and safety limits

The planner and governance packages are pure contracts, not transport, credentials, durable storage, authenticated provider approval or an execution mechanism. They are not wired to an external AI provider. The issue assistant is a local lab command, not a production API or UI. No raw telemetry, endpoint identifiers, tenant identifiers, free-text prompt, external sharing, arbitrary commands, remediation or patch deployment are added. Peer history categories may overlap and do not establish success rates or common causes. No observed absence proves a repair. The assistant always reports root cause as unknown.

The governance package requires a future caller to authenticate the operator and tenant, persist transitions atomically with cross-process CAS/locking, use a trusted clock, retain actor/policy provenance and independently authorize any provider destination. The planner digest is content correlation, not authentication. These requirements remain release blockers for any real provider integration.

## Validation gates

The current integration workflow already applies db/migrations/0019_peer_correlation.up.sql and runs TestPostgresV2PeerCorrelation before the isolated restore drill. This port extends that existing rollback-only test with assistant assertions; it does not edit workflow administration or migration sequencing. Require all three current PR checks—regression, PostgreSQL inbox and native Windows—to pass on the exact PR head. Main remains unchanged and production promotion remains a separate release decision.

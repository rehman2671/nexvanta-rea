# S8.4.6c — Offline AI governance admission contract

Main remains validated S8.4.4 bb1f25876d3fb9cc1ab803420919bcca0499ed00 (schema 18), cumulative CI 47643921715. Schema 19 peer correlation and dependent assistant remain unvalidated: exact workflow run list empty, prior workflow edit blocked by tool safety check. No bypass, no new migration or deployment.

## State machine

internal/diagnosticgovernance is a standard-library-only package with no network, credentials, DB access or provider call. State is keyed by a tenant UUID, with policy and bounded reservation audit. ChangePolicy checks expected policy revision and exact fingerprint format; approval expires after 24 hours. Reserve requires approved matching configuration, exact expected policy revision, valid request digest and unique reservation UUID. At most one pending reservation per state, ten reservations per UTC calendar day, 128 retained audit records; when full, deny, no eviction. Three consecutive nonaccepted completed reservations open the circuit for five minutes; after cooldown allow one trial reservation; accepted completion resets consecutive failures. Policy changes do not reset budget or circuit. Explicit abandonment only after 30 seconds; it consumes budget and counts as failure. Reject stale IDs, digest mismatch, duplicate completion, early abandonment and late responses. Policy changes blocked during active reservation. Approval validity checked at admission; a pending attempt is not a recallable request. Validate checks history ordering, duplicate IDs, time regression, current-policy binding, daily caps and completion shape. This is a pure transition contract, not a tamper-proof audit, authenticated policy or proof of provider behavior.

## Integration requirements

Caller must authenticate the tenant operator and bind the exact tenant key, use a trusted clock, construct the fingerprint from an independently reviewed approved destination/model/contract, and derive the request digest from the minimized local evidence contract. Persist all transitions atomically with a full-state version CAS or row lock, NOT just policy revision CAS. Concurrent calls on independent copies can both produce valid candidates; only the winning durable reservation may dispatch. Persist completion before accepting any reordered plan; discard failed or late results and keep deterministic fallback. Historical policy and actor provenance, immutable audit storage, recovery, authorization and retention must be designed in PostgreSQL. Do not reuse V1 approvals as V2 approvals. Tenant-local caps are not global quotas. Request digest is content correlation, not authentication. No real approval granted and no data sent.

## Validation

Locally authored package and two test functions executed on Linux AMD64, Go 1.23.2, using GO111MODULE=off go test -race -count=1 -v . in an isolated directory. TestApprovalAndFencing and TestCircuitAndBudget passed (1.037s reported package runtime). Equivalent source committed to candidate branch. These tests check pure-state behavior, not database durability, cross-process race fencing, Windows runtime, full repo compilation, provider availability or production authorization. No full checkout/PostgreSQL runtime in local environment.

## Release gates

First resolve authorized CI workflow configuration and run cumulative schema 19 regression. Then integrate governed minimized-context adapter, tenant policy/audit persistence and approved loopback-only planner transport with timeout, fallback and multi-process reservation tests. No external AI provider connection or production release. Source of Truth v1.0-rc1 unchanged; single-agent architecture unchanged.

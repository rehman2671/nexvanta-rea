# S8.4.6c — Offline AI governance admission contract

`internal/diagnosticgovernance` is a pure state-transition package. It models approval, policy revision/fingerprint, bounded reservation admission, daily budgets, completion and circuit-breaker behavior. It has no database, credentials, network access or provider call.

## Admission invariants

- Approval is revision/fingerprint-bound and expires after 24 hours.
- One pending reservation per state; at most ten reservations per UTC day.
- Audit history is bounded at 128 records; when full, new reservations are denied rather than evicting history.
- Three consecutive nonaccepted completions open a five-minute circuit; after cooldown, one trial is allowed.
- Policy changes are blocked during a pending reservation and do not reset the daily budget or circuit.
- Completion, abandonment, stale identifiers and digest mismatch are validated against retained state.

## Integration boundary

This package is not a durable or tamper-proof audit and does not establish authenticated tenant approval. A future adapter must atomically persist transitions with full-state CAS/row locking, enforce tenant authorization, validate destination/model fingerprints, persist completion before accepting any reordered plan, and discard late or failed results. V1 approvals are not automatically V2 approvals. No provider is connected and no user data is sent.

# S8.6.3 notification payload and enqueue integrity

## Scope

Hardens the existing V1 notification outbox before enqueue and dispatch. Validation covers the current capacity, restart, application, fleet, security, diagnostic-case, hardware and platform-preventive producer contracts.

## Changes

- Validate event identity, source, severity, evidence chronology, rule-specific fields and due-time metadata.
- Reject malformed new queue entries before pruning or mutating the outbox.
- Treat reuse of a retained idempotency key with changed event evidence as an identity conflict.
- Preserve exact-event replay behavior while allowing enqueue timestamps to advance.
- Stop the worker before dispatch if a retained payload is invalid; direct sender calls also fail closed without network I/O.

## Guardrails

No new receiver, external URL support, retry policy, queue ordering, worker, schema or remediation. The existing loopback-only receiver and delivery-audit/circuit-breaker flow remain unchanged. Validation does not prove the underlying incident is true.

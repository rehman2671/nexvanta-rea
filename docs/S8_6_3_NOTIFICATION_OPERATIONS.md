# S8.6.3 notification operations review

## Scope

A read-only, administrator-authenticated view of the retained V1 notification outbox. It complements, but does not replace, delivery-channel health and the retained delivery audit/archive.

## Included

- Bounded queue integrity assessment and sanitized result classes; raw transport result labels are never echoed.
- Per-record readiness, retry wait, predecessor blocking and terminal state.
- Pending-age and eligible-delay summaries.
- Incident/source grouping, recovery categories and dependency-chain review.
- Bounded priority list and evidence workbench with explicit omitted counts.
- JSON and HTML reports at `/lab/notification-operations` and `/lab/notification-operations-report`.

## Integrity and limits

The report validates producer payloads and projects live notifications through `internal/deliveryaudit` before trusting the retained attempt ledger. Invalid or over-limit queues do not receive per-record priority/workbench projections. Queue position is the retained order, not a delivery guarantee. A delivered status means receiver acceptance as recorded by the worker, not human receipt. Recovery categories and priorities are review guidance only; they do not retry, repair, mutate or dispatch notifications.

The separate delivery archive remains authoritative for retained attempt history and redrive lineage. This report does not replace archive pagination, channel-health epochs or receiver recovery evidence.

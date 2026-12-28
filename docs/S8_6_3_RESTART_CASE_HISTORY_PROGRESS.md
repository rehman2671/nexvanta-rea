# S8.6.3 read-only restart case history and progress

## Scope

Selectively ports the historical restart case-history and active-investigation progress projections from PR #79. The old PR's notification/delivery stack and unrelated restart intelligence modules are not included.

## Included

- Replays retained REL-002 lifecycle entries before displaying closed-unverified cases.
- Keeps native and synthetic evidence sources separate and validates record IDs, timestamps, lifecycle revisions and event kinds.
- Displays post-action observations only when their action revision, timestamps, freshness and evidence identity agree.
- Exposes active restart investigation progress and bounded recovery decision support as read-only projections.
- Adds authenticated JSON/HTML case-history endpoints and unified-diagnostics progress output.
- Does not expose operator notes; lifecycle records are revalidated rather than trusted as presentation data.

## Safety boundaries

Closed cases remain unverified. A quiet observation window is not a verified fix. A later failure marker is an observed record, not proof that the prior action failed or that the same cause recurred. Recovery decisions are requested human evidence checks only. No mutation endpoint, automated remediation, device command, patch deployment or causal conclusion is added.

## Validation

Focused tests cover lifecycle replay, invalid revisions/transitions, duplicate records, private-note exclusion, source separation, stale/future recovery observations, recurrence identity, authorization and no-store responses. All regression, PostgreSQL and native Windows PR checks must pass on the exact PR head before merge. Main remains unchanged.

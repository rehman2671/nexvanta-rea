# S8.6.3 retained application evidence integrity

## Scope

Validates persisted application snapshots again at report time, rather than assuming that successful ingestion guarantees future stored-state integrity.

## Changes

- Require snapshot device identity to match the requested device.
- Revalidate the complete snapshot using its collection timestamp, so legitimately stale snapshots can still be reported while invalid event fields and future-dated events are rejected.
- Return `identity_mismatch` or `invalid_event_evidence` without projecting evidence or repeated-marker groups.
- Add cross-stream integration coverage for unified diagnostics.

## Limitations

Does not prove event-log completeness, crash uniqueness or root cause. No new collection, remediation or storage schema.

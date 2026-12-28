# S8.6.3 capacity evidence integrity

## Scope

Hardens the existing bounded capacity forecast against malformed retained performance snapshots and history. The forecast remains conditional and is not a calibrated prediction.

## Changes

- Reject zero timestamps before retention pruning.
- Validate CPU, RAM and disk basis-point ranges for retained history.
- Validate the complete retained performance snapshot before reading its latest sample.
- Reconcile all samples in the retained snapshot with the bounded history, rather than validating only the last sample.
- Preserve the existing 14-day retention, hourly latest-sample aggregation and forecast limits.

## Limitations

No new telemetry, persistence, notification, remediation or production readiness claim. Capacity remains OS-volume usage; volume identity and total-capacity changes are not tracked.

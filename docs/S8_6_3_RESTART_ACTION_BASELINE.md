# S8.6.3 restart action-time signature baselines

## Scope

Retain a bounded numeric stop-code baseline from the same endpoint, source and `EW-RESTART` evidence window when an operator reports a maintenance action. A later eligible observation can be compared with that immutable action-time baseline.

## Evidence gates

- Only unambiguous bugcheck-associated boot candidates with one boot anchor and one reported numeric code are eligible.
- Generic unclean-shutdown markers and Event 41 do not supply a stop code.
- Unassigned, ambiguous, conflicting, overflowing or structurally overlapping record references suppress the comparison.
- Local history validates action revision, source, collection/receipt timestamps and signature identity.
- The V2 diagnostic path reconstructs the baseline only from the exact active action receipt, workflow audit revision/generation/time and same-tenant/device/source immutable telemetry inbox record. It uses a dedicated diagnostics-role-only, optional schema-19 lab function.
- The current observation must be a different same-source receipt collected after the action and beyond the full 48-hour restart reassessment window.

## Security and limitations

The SQL helper is a disposable lab contract, not a production migration. It accepts explicit tenant/device/source scope and returns only the active audited restart baseline. It grants execution only to the diagnostics role, not tenant manager/technician/viewer roles. The test installs it in a rollback-only transaction.

Numeric equality is not proof of the same failure, shared cause, repair effectiveness or verified recovery. Operator actions and outcomes remain unverified assertions. No agent command, collection, dispatch, remediation or automatic workflow transition is introduced. Older actions without a retained baseline remain explicitly unavailable.

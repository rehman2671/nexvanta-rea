# S8.6.3 restart maintenance context

## Scope

Adds a bounded, same-endpoint, same-source and same-rule link between retained operator-reported restart maintenance attempts and later eligible boot observations.

## Evidence gates

- Only one retained `EW-RESTART` task for the dossier's source class may be used; duplicate or invalid task history suppresses the context.
- Only unambiguous boot candidates with exactly one boot record, observed after the review timestamp and no later than the report time are linked.
- Any globally unassigned restart marker suppresses temporal comparisons.
- Disabled endpoints and unavailable/native-vs-synthetic source mismatches suppress the panel.

## Limitations

The workflow does not retain historical stop codes in this slice. Operator actions, dispositions and outcomes are unverified assertions. A later boot observation does not establish failure onset, same-signature recurrence, action effectiveness, repair or root cause. This change adds no schema, database receipt, collection, dispatch or remediation behavior.

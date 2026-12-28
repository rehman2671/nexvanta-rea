# S8.6.3 bounded restart interval history and spacing review

## Scope

Compares adjacent same-signature boot-observation intervals inside one bounded 24-hour snapshot. A fixed 12-hour boundary separates earlier and recent intervals; intervals crossing that boundary remain separately visible and are excluded from the spacing comparison.

## Guardrails

- Requires a valid native or synthetic dossier with no unassigned markers.
- Uses existing strict recurrence intervals; no new event association is inferred.
- At least two intervals in each half are required before comparing observed ranges.
- Reports ranges and overlap only; does not infer failure rates, log continuity, stability, improvement, worsening or future failure.
- No mutation, remediation or command execution is added.

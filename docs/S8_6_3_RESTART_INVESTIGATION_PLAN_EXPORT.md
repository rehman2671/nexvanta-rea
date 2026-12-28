# S8.6.3 restart investigation plan and bounded export

## Scope

Adds an evidence-only checklist derived from the current restart summary and validated historical case matches, plus an authenticated JSON dossier export.

## Investigation plan

- Uses only existing bounded evidence-quality, recurrence and case-match projections.
- Historical checks are included only when the exact current boot/signature record sets match the case-match projection.
- Duplicate, conflicting, incomplete or source-inconsistent evidence suppresses plan rows.
- Checklist items request human review; they do not collect evidence, run commands, remediate or infer root cause.

## Export

- Admin-authenticated GET endpoint only.
- JSON is fully marshaled before response headers are written.
- Export is capped at 4 MiB, marked `no-store`, and uses `nosniff`.
- Oversized or invalid reports return an error without a partial attachment.

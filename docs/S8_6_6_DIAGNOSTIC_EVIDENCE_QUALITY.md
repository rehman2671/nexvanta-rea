# S8.6.6 — Diagnostic evidence quality (candidate)

Stacked on open PR #79 at 42a5d97016f7ae054c3b420a7ab19ce8110de665. S8.6.5 Actions run 49176513465 failed. Main remains S8.6.2. Prior CI failure cause and acceptance remain unresolved.

Adds read-only categorical evidence quality to existing restart dossier JSON/HTML, including source class, observed boot records, linked reported signature records, conflict and unassigned records, and deduplicated unverified checks. Source and association gates suppress unavailable, stale and truncated evidence. Incomplete association takes precedence over conflicts while retaining both record sets. Observation counts are not a validated reboot count or causal confidence. Root cause always unverified. No percentage score, new collection, schema change, or remediation. No live endpoint mutation.

Focused Linux Go 1.23.2 test `GO111MODULE=off go test -race -count=1 -v .` passed using minimal matching report types and restartIntersects helper. Tested source/test Git blob hashes b6117aa6d12dd193d8edba7174666fc9baf39a2c and 18f506aa089e0ad6b561056121ce6692e8cd0e8e. Actual full system-event, HTML and JSON integration test added, not executed locally. Full repository CI pending; schema 18 unchanged; production NO-GO.

Exact CI run 49177384489 failed. S8.6.7 candidate stacked; full acceptance remains blocked.

# S8.6.7 — Bounded historical failure comparison (candidate)

Stacked on open PR #79, parent bd708b70fc9cfe4962a2cf6c54f29b2bc624912e. S8.6.6 Actions run 49177384489 failed; full acceptance remains blocked. Main remains S8.6.2.

Adds a single-snapshot comparison of validated adjacent same-code restart intervals. Anchors the 24-hour window to collection time, splits it into earlier [start,boundary) and recent [boundary,end] halves, and lists crossing intervals separately. Per-code items retain boot and signature record IDs and spacing. Unknown source, incomplete association, absent collection time and unavailable reports suppress comparison. Empty intervals do not indicate health, improvement, a failure rate or continuous coverage. No persistent historical storage, trend prediction, schema change or automatic action.

Local Go 1.23.2 Linux: `GO111MODULE=off go test -count=1 -v .` and `GO111MODULE=off go test -race -count=1 -v .` passed TestRestartHistoryComparison using the exact existing recurrence source (blob 7617476f7eeecdc80c28fbe0db82773e8212e62a) with minimal matching report types. New tested source blob 167ea9851e310395b19c5b503d7cacad728ccd4b and test blob 534a493479888827d45df0c55503165ba141748d. Full system-event, HTML and JSON integration test added, not executed locally. Full exact CI pending; schema 18 unchanged; production NO-GO.

Exact CI run 49178051545 failed; S8.6.8 candidate stacked. Acceptance remains blocked.

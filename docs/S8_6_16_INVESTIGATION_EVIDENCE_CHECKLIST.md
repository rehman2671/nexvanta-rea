# S8.6.16 — Investigation evidence checklist (candidate)

Base: f50070e2d4422df8802e3680f92038459990a53f on open PR #79. Prior Actions 49383642405 failed. Main remains S8.6.2; acceptance blocked.

Adds read-only investigation_plan to existing diagnostic HTML/JSON and existing JSON export. Consolidates deduplicated unverified evidence requests, per-code current evidence and next checks, and historical checks recomputed from matched outcome counts. Historical rows must have a unique code and exactly matching ordered current evidence IDs. Conflicts or incomplete associations retain general evidence checks only; unavailable/mixed sources suppress the plan. No task persistence, completion tracking, automatic repair, new privileges, database changes or cause certification.

Actual local Go 1.23.2 Linux isolated harness: GO111MODULE=off go test -race -count=1 -v . passed TestRestartInvestigationPlan (1.016s package time). Uses minimal matching report types and exact historical checks helper (blob c6179ed9b1ca9324cc3b490bb0fb16b99bff315c). Covers deduplication, isolation, mismatched IDs/counts, duplicate history rows, conflicting and incomplete evidence, mixed source and nil report. Tested source fe9644e75cf0986cf97fb31089c0dd7166a91bc3 and test ec554b1a5db238b92feb005bf2e2a2c7bc79704c. Full clone unavailable due to DNS restriction; added system-event/HTML/JSON integration test but not executed locally. Full CI required. Schema 18 unchanged; production NO-GO.

Exact CI run 49384148696 failed. S8.6.17 candidate adds retained active incident progress; full acceptance blocked.

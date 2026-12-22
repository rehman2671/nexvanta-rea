# S8.6.13 — Historical restart case matching (candidate)

Stacked on PR #79 at 97d7713a1546a369cdae889856bb92a3a90fef9f. Prior Actions 49374633190 failed across three jobs with zero recorded steps; failure cause unresolved. Main remains S8.6.2.

Adds read-only per-code historical matches to existing unified diagnostic HTML/JSON, reusing validated retained same-device closed-unverified case history and bounded current recurrence summary. Rechecks source, snapshot freshness, record identity, marker kind, numeric code and earliest supporting event time. Requires strict prior closure and disjoint current/opening/retained recurrence IDs. Suppresses matching for incomplete history or unavailable current evidence. At most ten retained cases per code, with total match count; ordered by code and existing closure ordering. No operator notes, cross-device matches, verified fixes, causal inference, new storage, or automatic action. Case match may be absent even when a real historical relationship exists, e.g. recycled record IDs. PostgreSQL diagnostic reader does not load lab incident history.

Actual local Go 1.23.2 Linux isolated harness: GO111MODULE=off go test -count=1 -v . passed TestMatchRestartCases (0.001s package time). Minimal matching types and supplied case-history projection used; no full repository integration execution. Tested source blob d764eb6a3d5368dca3a209c8f3400b983af0d19f, test blob a425bbe17c1c608a38bb9b3ff5a2440be00c9870. Added real system-event/lifecycle/HTML/JSON integration test, not executed locally. Schema 18 unchanged; production NO-GO.

Exact CI run 49375537606 failed across all three jobs with zero recorded steps. S8.6.14 candidate extends matched case outcomes; acceptance blocked.

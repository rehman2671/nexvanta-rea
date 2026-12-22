# S8.6.12 — Retained post-action resolution evidence (candidate)

Stacked on PR #79 at 5c5f0ef164827d282802932800da683464df7696. Prior Actions 49374109392 failed. Main remains S8.6.2; full acceptance blocked.

Adds read-only resolution_review to existing validated restart case rows and HTML. Binds retained recovery observation to last reported action revision/time and closure; rejects invalid temporal order, reused opening record IDs, unsupported marker kinds and insufficient quiet-window evidence. Distinguishes selected failure markers with same/different/unknown numeric code, unverified quiet observation, stale quiet observation at closure and not established. Reuses existing capped sample/window/freshness rules; no inference of a verified fix, cause or current health. Only last retained action considered; no new history archive, production export, schema changes or remediation.

Local Go 1.23.2 Linux isolated harness, minimal matching types and copied lifecycle/event-kind logic: GO111MODULE=off go test -race -count=1 -v . passed TestRestartCaseHistory and TestRestartResolutionReview (13 combined negative subtests; package 1.016s). Tested blobs 7321b2a1084ca6496098f0ac577745850bc28ad6 (resolution source), d30ed8e8a7640b66098e3662e2613ac83a9afd1e (test), a6b9a628a256a26684a332218588f5148ce67546 (case projection). Full repository and HTTP integration not executed locally. Schema 18 unchanged; production NO-GO.

Exact CI run 49374633190 failed with zero recorded steps. S8.6.13 candidate stacked; acceptance blocked.

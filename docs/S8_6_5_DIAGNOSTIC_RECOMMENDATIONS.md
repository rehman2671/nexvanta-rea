# S8.6.5 — Evidence-backed diagnostic recommendations (candidate)

Stacked on open PR #79 at def772834d2745412522e711088b1a16bce0d6ea. S8.6.4 Actions run 49176066920 failed; full acceptance remains blocked. Main remains S8.6.2.

Add structured, read-only evidence requests per validated recurrence review item. Uses the existing six-category signature catalog and generic unmapped numeric fallback; exposes source boot/signature record IDs, requested evidence, existing next-check text, fixed reference when mapped and an explicit limitation. Integrates existing JSON and HTML reports. No new telemetry, automatic actions, live LLM, root-cause claims, schema or incident threshold changes.

Local Linux Go 1.23.2: gofmt parser check for restart_recommendations.go and restart_recommendations_test.go; `GO111MODULE=off go test -count=1 -v .` passed TestRestartRecommendations using minimal test doubles for review ordering and catalog. This is a focused recommendation mapping test, not validation of actual dependencies. Added actual system-event, JSON and HTML integration test, not executed locally. Full exact CI pending. Schema 18 unchanged; production NO-GO.

Exact Actions run 49176513465 failed. S8.6.6 candidate stacked on PR #79; acceptance remains blocked.

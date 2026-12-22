# S8.6.8 — Observed recurrence spacing intelligence (candidate)

Stacked on open PR #79, parent baf309004ad686487b753697a0f676c5e1413a98. S8.6.7 Actions run 49178051545 failed. Main remains S8.6.2; acceptance blocked.

Compares same-code earlier/recent interval ranges using the existing bounded historical comparison. At least two positive intervals per half required; excludes crossing intervals and mismatched codes. Strict nonoverlap produces shorter/longer observed spacing; touching or overlapping ranges do not imply stability. No inferred failure rate, monotonic trend, severity, forecast, or causal claim. No database migration or endpoint action.

Local Go 1.23.2 Linux `GO111MODULE=off go test -race -count=1 -v .` passed TestRestartSpacingReview with seven subtests and unavailable/mismatched-code cases using minimal matching history types. Source blob 9ee937f54241ed36842b99508da69dff39cafc62 and test blob 3bbca7fbf7c0ff9974da890019b8fe7fc573be03. System-event, HTML and JSON integration test added but not run locally. Full CI pending; schema 18 unchanged; production NO-GO.

Exact CI run 49178425463 failed across three jobs with no recorded steps; S8.6.9 candidate stacked. Acceptance remains blocked.

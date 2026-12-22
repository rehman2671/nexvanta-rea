# S8.6.4 — Evidence-backed restart investigation review order (candidate)

Stacked on open PR #79, parent 893d6e586d37e6351f3740279b29197c0403b6b7. S8.6.3 repeat CI run 49175770303 failed with three jobs, no recorded steps, and regression logs HTTP 404. Failure root cause remains unverified. Main remains at S8.6.2. This is additional candidate application code, not acceptance of the earlier slice.

Groups only validated adjacent same-code intervals from the existing recurrence engine; deterministic descending interval count, then latest observation, then ascending numeric code. Exposes deduplicated boot and signature record IDs, min/max observed gap, latest boot time and existing curated next check in authorized HTML and JSON. No invented risk score, causal probability, severity, incident threshold, remediation, new telemetry or schema changes. Disconnected observations are not merged into an inferred continuous sequence.

Local Go 1.23.2 Linux isolated harness with matching minimal types and stub catalog lookup: `GO111MODULE=off go test -race -count=1 -v .` passed TestRestartReviewItems and prior TestRestartRecurrenceEvidenceIntegrity with six negative subtests. This is not a full repository, native Windows, PostgreSQL, actual catalog integration or HTML/API integration test. Exact GitHub CI pending. Schema 18 unchanged; schema 19 independently blocked; production NO-GO.

Exact CI run 49176066920 failed. S8.6.5 candidate stacked; acceptance still blocked.

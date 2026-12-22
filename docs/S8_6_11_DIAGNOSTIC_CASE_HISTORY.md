# S8.6.11 — Retained restart diagnostic case history (candidate)

Stacked on PR #79 at 10dede848024c83fc8bac10c37458a21344ba449. Previous Actions 49372997969 failed; full acceptance remains blocked; main S8.6.2.

Adds admin-authenticated read-only JSON and HTML endpoints for same-device retained closed-unverified REL-002 incidents; reuses existing store and lifecycle transition validator. Rejects malformed lifecycle, duplicate incident/event IDs, wrong device/source/channel, future timestamps and invalid marker kinds; disabled devices withheld. Sorts by closure time then ID, uses existing 64-incident cap, returns opening record IDs, reported numeric codes and last action revision/time. No operator notes, raw payloads, new archive, database migration, recovery verification or automatic action. Native and synthetic sources labeled separately, not matched as causal peers. Case rows are retained incident projections, not historical consolidated snapshots.

Go 1.23.2 Linux isolated harness: GO111MODULE=off go test -count=1 -v . passed TestRestartCaseHistory and seven negative subtests (0.002s package duration). Harness uses minimal matching types and copied transition/event-kind logic; not a full repository build. Source blob 01f2d76edda80fd3ca9e504ddf60cf8c14f96a6b and test blob ddd9363e7d44f28ebbb852789554bc60962d61ec. HTTP authorization/HTML/JSON integration test added, not run locally. Schema 18 unchanged; production NO-GO.

Exact CI run 49374109392 failed. S8.6.12 candidate extends case review with retained post-action evidence; acceptance blocked.

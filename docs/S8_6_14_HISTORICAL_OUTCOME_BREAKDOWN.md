# S8.6.14 — Historical matched-case outcome breakdown (candidate)

Base: 3a6787a55bf6fc53cb0a5e49c8c4412263ee5640 on open PR #79. Prior Actions 49375537606 failed across all three jobs with zero recorded steps. Main remains S8.6.2; acceptance blocked.

Adds per-code retained_outcomes to existing historical case match JSON and HTML. Counts all eligible same-device, same-source matched cases before the ten-detail display cap: selected failure observed, quiet window recorded unverified, quiet window stale at closure, and not established (including unknown statuses). Each eligible case contributes one count per matched code; a multi-code case may occur in more than one row. No success rates, verified repair claims, causal ranking, new storage, or automatic action.

Actual local Go 1.23.2 Linux isolated harness: GO111MODULE=off go test -race -count=1 -v . passed TestMatchRestartCases (1.056s). Existing matching source and test base hashes verified before editing. Regression covers excluded matches, zero counts, 13 eligible matches with ten displayed details, all outcome categories and unknown fallback. Uses minimal matching report types and supplied history; full application/HTML integration not run. Source blob bd13e3d7270a07c3bc53d937b779bd4c3f27d248; test blob 76d0cf1076fb4b735fec40871c4cc53189539419. Schema 18 unchanged; production NO-GO.

Exact CI run 49379495603 failed. S8.6.15 candidate adds historical evidence guidance; full acceptance blocked.

# S8.6.18 — Active recovery assessment (candidate)

Base: 04cf902c651c42c385601e51115de89c6fee8fb4 on open PR #79. Prior Actions 49384635043 failed across all three jobs with zero recorded steps. Main remains S8.6.2; acceptance blocked.

Adds active_recovery to the validated retained incident progress rows in existing authorized diagnostic HTML, JSON and export. Binds retained observation to latest reported action revision and timestamp. Separates awaiting, observing, insufficient, stale, selected failure, unverified quiet window, inactive, and not established. Checks timestamps, capped samples, 30-minute quiet window, 2-minute collection-to-receipt delay and 10-minute receipt freshness; latched recurrence remains visible with stale freshness. Rejects reused opening record IDs, malformed recurrence and invalid action identity. No verified fix, causal inference, current health claim, automatic action, new storage or privileges.

Actual local Linux Go 1.23.2 isolated harness: `GO111MODULE=off go test -race -count=1 -v .` passed TestRestartActiveRecovery and TestRestartProgress with 14 combined negative subtests (1.025s). Uses matching types and copied lifecycle/event-kind logic; existing progress base hashes checked. Tested blobs: recovery 930cb2d0f894892d0d9b915cefd2bfda518e0376; test 5267d070ee95f672b2afc3a4315fbd1fb2f142a5; progress 7b6076374b993983d4387f4541f9a0e7a089ca77. Full application/HTML/JSON integration test added, not executed locally. No full CI acceptance. Schema 18 unchanged; production NO-GO.

Exact CI run 49386580218 failed across three jobs with zero recorded steps. S8.6.19 candidate adds advisory recovery decision support; acceptance blocked.

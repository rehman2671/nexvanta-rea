# S8.6.17 — Retained investigation progress (candidate)

Base: e1980ba977d39937b3ed3f987435ed0fc7d8d05e on open PR #79. Prior Actions 49384148696 failed; main remains S8.6.2 and acceptance blocked.

Adds investigation_progress to existing authorized diagnostic HTML, JSON and JSON export. Projects active same-device REL-002 incident lifecycle from retained lab state independently of current snapshot availability; validates device, source, channel, unique ID, revision, chronological actor/action history by replaying transitionLifecycle without writing state. Displays stage, revision, opening/update timestamps, reported action count and last action revision; excludes closed incidents and private notes. Stage guidance is human review only. No new write endpoint, checklist completion persistence, technician assignment, schema changes, automatic action or verified fix. PostgreSQL reader does not load lab incident history.

Actual Linux Go 1.23.2 isolated harness: `GO111MODULE=off go test -race -count=1 -v .` passed TestRestartProgress and eight negative subtests (1.011s). Minimal matching types and copied lifecycle transition logic; tested blobs 60749acc1bb84c3d27da21723ad3420b676bdc5d and 3151ae972afe325101e5b05ec20ca7bb57c6125b. Full application/HTML/JSON integration test added but not executed locally. Full CI required; schema 18 unchanged; production NO-GO.

Exact CI run 49384635043 failed across all three jobs with zero recorded steps. S8.6.18 candidate adds active recovery assessment; acceptance blocked.

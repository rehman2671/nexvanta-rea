# S8.6.19 — Recovery decision support (candidate)

Base: d16b760c37fbf12e00e12597b9714d851e21e5c5 on open PR #79. Prior Actions 49386580218 failed across three jobs with zero recorded steps. Main remains S8.6.2; acceptance blocked.

Adds recovery_decision to existing validated active incident progress rows in authorized HTML, JSON and export. Deterministic advisory mapping of awaiting observations, observing, insufficient/stale evidence, retained recurrence and unverified quiet window to human evidence-review requests. Binds guidance to last action revision, validates projected observation consistency, preserves recurrence record identity even when stale, and falls back to validation for unknown or contradictory evidence. No lifecycle mutation, automatic closure, repair execution, verified resolution, new privileges or storage.

Actual local Go 1.23.2 Linux isolated harness: GO111MODULE=off go test -race -count=1 -v . passed TestRestartActiveRecovery, TestRestartProgress and TestRestartRecoveryDecision, including 26 named subtests (1.045s). Existing recovery/progress base hashes verified; copied matching lifecycle/event types from prior harness. Tested blobs: decision 77e40a082f491d8392de0a9da3fd29fb206c5200, test 55920d844d698d873d41f0cd301cf43edb5bfc71, progress 46c7dcb4747bb79d1f6d4f72dd425fd7729a9742. Existing report integration test extended but not executed locally; full CI required. Schema 18 unchanged; production NO-GO.

Exact CI run 49387602858 failed with zero recorded steps across all three jobs. S8.6.20 fixes reproduced producer/report recurrence boundary disagreement; full acceptance blocked.

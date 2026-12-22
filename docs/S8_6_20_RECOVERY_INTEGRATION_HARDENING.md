# S8.6.20 — Recovery producer and report integration hardening (candidate)

Base: 0fc28e3293237f04c75f1e43b927cafc49d68653 on open PR #79. Actions 49387602858 failed across three jobs with zero recorded steps. Main remains S8.6.2. Full acceptance blocked.

## Reproduced defect and fix

The shared observeRecovery producer latched a selected failure at the exact action timestamp, with a zero record ID, or with a reused opening record ID, while downstream restartActiveRecovery rejected the same evidence. The latch prevented future observations from correcting the discrepancy. A valid later marker could also be skipped if an ambiguous marker appeared first.

The producer now treats these selected markers as ambiguous, resets the quiet observation window if no eligible later marker is available, and continues scanning for a valid subsequent marker. Reset clears the recurrence pointer. Applies to System and Application streams, preserves the existing valid-recurrence latch and timing thresholds; older pre-action markers do not block the window. No automatic closure or remediation. Existing invalid latched records are not retroactively rewritten.

## Actual validation

Local Go 1.23.2 Linux isolated multi-component harness. Exact pre-change recovery.go blob 421422135572f74d3872ac3f45b929cef737e42d verified against GitHub. New TestRecoveryEvidenceBoundary reproduced 5 failures out of 7 named cases before the fix. After fix, GO111MODULE=off go test -race -count=1 -v . passed six test functions and 33 named subtests in 1.053s: producer-to-progress-to-decision chain, Application stream boundary, quiet-window reset, existing active recovery/progress/decision tests. Uses exact recovery, active recovery, progress and decision sources plus matching supporting types and copied lifecycle/event classification logic. Source blob 3e1ca2b623fe7968007fcb946cdc1fc1f1082e2b; new test blob 4714e6cce411b89e4aeffbb85762179dac5df833.

Full repository clone blocked by DNS; full regression, Windows and PostgreSQL integration not executed locally. No schema change (18), production NO-GO.

CI run 49388624246 failed. S8.6.21 fixes boot correlation identity defects; full acceptance blocked.

# Nexvanta RAE repository workflow

This private repository is the canonical development repository. The initial import includes the S4.4 cumulative lab prototype at the root, engineering material under `engineering/`, and original released packages and historical specifications under `history/`. The canonical product specification is `docs/SOURCE_OF_TRUTH_v1.0-rc1.md`. This is a lab baseline, not a production release.

For every subsequent development milestone: fetch the current remote head; make scoped changes; run relevant tests; update the implementation ledger and release notes; commit and push without force; verify the remote commit. Never commit private keys, credentials, enrollment tokens, live device data, or runtime state. Keep lab tests, cross-compilation, actual Windows execution, and production validation separate. The repository workflow applies during active development; no unattended background development is implied.

## Current implementation tracking — S8.6.3

- S8.6.2 merged: PR #29, main `c009655d988b00b578774ecf8279957a5932c162`.
- S8.6.3 candidate: restart recurrence timeline, implementation and regression tests in `cmd/eop/restart_recurrence*.go`; status and scope in `docs/S8_6_3_RESTART_RECURRENCE_TIMELINE.md`. Exact CI pending; do not mark accepted until evidence is available.

- S8.6.3 PR #79 follow-up: evidence-integrity hardening and isolated race tests passed; original Actions run 49175264611 failed with unavailable logs. Full CI pending; merge blocked.

- S8.6.4 candidate stacked on PR #79: evidence-backed review ordering; focused isolated race tests passed. Prior CI 49175770303 failed with no steps/logs available; full CI and merge pending. See `docs/S8_6_4_RESTART_REVIEW_ORDER.md`.

- S8.6.5 candidate stacked on PR #79: structured diagnostic evidence requests and integration test; isolated mapping test passed, full CI pending. Prior run 49176066920 failed. See `docs/S8_6_5_DIAGNOSTIC_RECOMMENDATIONS.md`.

- S8.6.6 candidate stacked on PR #79: categorical evidence quality, conflict/unassigned records, unverified checks; focused isolated race test passed. Prior CI 49176513465 failed. Full CI pending. See `docs/S8_6_6_DIAGNOSTIC_EVIDENCE_QUALITY.md`.

- S8.6.7 candidate stacked on PR #79: bounded historical interval comparison, system-event/JSON/HTML integration test added; isolated tests and race detector passed. Prior run 49177384489 failed. Full CI pending; see `docs/S8_6_7_HISTORICAL_FAILURE_COMPARISON.md`.

- S8.6.8 candidate stacked on PR #79: observed recurrence spacing comparison; isolated race test passed, integration test added but not executed locally. Prior CI 49178051545 failed. See `docs/S8_6_8_RECURRENCE_SPACING.md`.

- S8.6.9 candidate stacked on PR #79: consolidated diagnostic summary, isolated race test passed; full integration test added, not run locally. Prior CI 49178425463 failed; acceptance pending. See `docs/S8_6_9_CONSOLIDATED_DIAGNOSTIC_REPORT.md`.

- S8.6.10 candidate stacked on PR #79: authorized JSON report attachment; focused writer test passed; HTTP integration test added but not run locally. Prior CI 49180064956 failed. See `docs/S8_6_10_DIAGNOSTIC_REPORT_EXPORT.md`.

- S8.6.11 candidate stacked on PR #79: retained restart case review, focused isolated test passed; HTTP integration not executed locally. Prior CI 49372997969 failed. See `docs/S8_6_11_DIAGNOSTIC_CASE_HISTORY.md`.

- S8.6.12 candidate stacked on PR #79: retained post-action resolution evidence; isolated race tests passed; full CI pending. Prior run 49374109392 failed. See `docs/S8_6_12_RESOLUTION_INTELLIGENCE.md`.

- S8.6.13 candidate stacked on PR #79: exact same-source historical case matching; isolated test passed; full CI pending. Prior run 49374633190 failed with no recorded steps. See `docs/S8_6_13_HISTORICAL_CASE_MATCHING.md`.

- S8.6.14 candidate stacked on PR #79: matched-case outcome counts before detail cap; isolated race test passed; full CI pending. Prior run 49375537606 failed with zero recorded steps. See `docs/S8_6_14_HISTORICAL_OUTCOME_BREAKDOWN.md`.

- S8.6.15 candidate stacked on PR #79: historical evidence guidance; two isolated race tests passed; full CI pending. Prior run 49379495603 failed. See `docs/S8_6_15_HISTORICAL_EVIDENCE_GUIDANCE.md`.

- S8.6.16 candidate stacked on PR #79: investigation evidence checklist; isolated race test passed; full CI pending. Prior run 49383642405 failed. See `docs/S8_6_16_INVESTIGATION_EVIDENCE_CHECKLIST.md`.

- S8.6.17 candidate stacked on PR #79: retained active investigation progress; isolated race test passed; integration test not executed locally. Prior CI 49384148696 failed. See `docs/S8_6_17_INVESTIGATION_PROGRESS.md`.

- S8.6.18 candidate stacked on PR #79: active recovery assessment; two isolated race tests passed; integration test not executed locally. Prior CI 49384635043 failed with zero recorded steps. See `docs/S8_6_18_ACTIVE_RECOVERY_ASSESSMENT.md`.

- S8.6.19 candidate stacked on PR #79: recovery decision support; three isolated race tests passed; integration test extended but not run locally. Prior CI 49386580218 failed with zero recorded steps. See `docs/S8_6_19_RECOVERY_DECISION_SUPPORT.md`.

- S8.6.20 candidate stacked on PR #79: reproduced and fixed recovery producer/report evidence boundary discrepancy; 5/7 failing boundary cases before fix, six focused race test functions and 33 named subtests passed after fix. Prior CI 49387602858 failed with zero recorded steps; full build unavailable locally. See `docs/S8_6_20_RECOVERY_INTEGRATION_HARDENING.md`.

- S8.6.21 candidate stacked on PR #79: fail-closed correlation for malformed event identities/timestamps; eight failing regression cases before correction, eight passing after correction (isolated race test); full dossier integration test not run locally. Prior CI 49388624246 failed. See `docs/S8_6_21_EVIDENCE_INTEGRITY_HARDENING.md`.

- S8.6.22 candidate stacked on PR #79: shared repeated restart flag suppressed for ambiguous/conflicting boot candidates; three failing cases before correction, two focused race test functions and eleven named subtests passed after correction. Prior CI 49389291110 failed with zero recorded steps. See `docs/S8_6_22_DIAGNOSTIC_CONSISTENCY_HARDENING.md`.

- S8.6.23 candidate stacked on PR #79: invalid System evidence blocked before update marker enumeration; five failed cases before fix, three focused race test functions and 16 named subtests passed after fix. Corrected prior integration test expectation; not executed. Prior CI 49390154577 failed with zero recorded steps. See `docs/S8_6_23_DIAGNOSTIC_EVIDENCE_PROPAGATION.md`.

- S8.6.24 candidate stacked on PR #79: retained Application metadata validation in reports and update associations; isolated helper race test passed ten negative subtests; full report integration not executed. Prior CI 49391229175 failed with zero recorded steps. See `docs/S8_6_24_CROSS_STREAM_EVIDENCE_VALIDATION.md`.

- S8.6.25 candidate stacked on PR #79: resource reader validation and source/association isolation; 11/12 failing new cases before correction, four focused race functions and 23 named subtests passed after correction. Prior CI 49391986255 failed. See `docs/S8_6_25_RESOURCE_EVIDENCE_INTEGRITY.md`.

- S8.6.26 candidate stacked on PR #79: capacity history zero-time/range validation and current-window conflict checks; six of nine new cases failed before correction, five focused race functions and 32 named subtests passed afterward. Prior CI 49393016071 failed with zero recorded steps. See `docs/S8_6_26_CAPACITY_HISTORY_INTEGRITY.md`.

- S8.6.27 candidate stacked on PR #79: capacity incident recovery continuity; two of four new cases failed before correction, six focused race functions and 36 named subtests passed after correction. Prior CI 49394049779 failed. See `docs/S8_6_27_PREDICTIVE_INCIDENT_LIFECYCLE_INTEGRITY.md`.

- S8.6.28 candidate stacked on PR #79: capacity incident peak severity retention and escalation dedup after outbox pruning; both new cases failed before correction, seven focused race functions and 38 named subtests passed after correction. Prior CI 49395079148 failed with zero recorded steps. See `docs/S8_6_28_INCIDENT_NOTIFICATION_ESCALATION_INTEGRITY.md`.

- S8.6.29 candidate stacked on PR #79: V1 delivery queue validation; eight malformed cases dispatched before correction, zero dispatch after; nine focused race functions and 46 named subtests passed. Prior CI 49395896719 failed with zero recorded steps. See `docs/S8_6_29_NOTIFICATION_DELIVERY_RETRY_INTEGRITY.md`.

- S8.6.30 candidate stacked on PR #79: retained notification identity conflict rejection and real temporary-file recovery control; 14 conflicting cases failed before fix, 11 focused race functions and 61 named subtests passed after fix. Prior CI 49398545240 failed with zero recorded steps. See `docs/S8_6_30_NOTIFICATION_PERSISTENCE_RECOVERY_INTEGRITY.md`.

- S8.6.31 candidate stacked on PR #79: V1 rule/source/payload checks before dispatch; 18 malformed cases and isolation failed before correction, 13 focused race functions and 79 named subtests passed afterward. Prior CI 49400063112 failed with zero recorded steps. See `docs/S8_6_31_NOTIFICATION_PAYLOAD_EVIDENCE_INTEGRITY.md`.

- S8.6.32 candidate stacked on PR #79: V1 creation-time payload/initial delivery validation before dedup/prune/append; eight negative cases and atomic-boundary test failed before correction, 15 focused race functions and 87 named subtests passed afterward. Prior CI 49401594896 failed with zero recorded steps. See `docs/S8_6_32_NOTIFICATION_PRODUCER_ATOMIC_TRANSITION_INTEGRITY.md`.

- S8.6.33 candidate stacked on PR #79: read-only notification operations report and dashboard links; 17 focused race functions and 95 named subtests passed, HTTP integration test added but not executed. Prior CI 49402373861 failed with zero recorded steps. See `docs/S8_6_33_NOTIFICATION_OPERATIONS_INTELLIGENCE.md`.

- S8.6.34 candidate stacked on PR #79: bounded incident/source grouping and manager notification summary/review lanes; two focused race functions and five named subtests passed. Operations center integration test added but not executed. Prior CI 49406110729 failed with zero recorded steps. See `docs/S8_6_34_MANAGER_NOTIFICATION_INTELLIGENCE.md`.

- S8.6.35 candidate stacked on PR #79: diagnostic opening-notice traceability with exact identity and delivery-state checks; three focused race functions and 26 named subtests passed. HTTP integration test added but not executed. Prior CI 49591663678 failed with zero recorded steps. See `docs/S8_6_35_INCIDENT_DELIVERY_TRACEABILITY.md`.

- S8.6.36 candidate stacked on PR #79 after parallel S8.6.35: capacity episode retained notification delivery traces; four focused race functions and 43 named subtests passed. HTTP integration added but not executed. See `docs/S8_6_36_CAPACITY_INCIDENT_DELIVERY_TRACEABILITY.md`.

- S8.6.37 candidate stacked on PR #79: fleet incident delivery traces and manager navigation; five focused race functions and 64 named subtests passed, including 21 new fleet cases. HTTP trace assertion added but not executed. Prior CI 49594949330 failed with zero recorded steps. See `docs/S8_6_37_FLEET_INCIDENT_DELIVERY_TRACEABILITY.md`.

- S8.6.38 candidate stacked on PR #79: security review/SLA retained delivery trace and historical deadline matching; six focused race functions and 87 named subtests passed, including 23 new cases. HTTP integration added but not executed. Prior CI 49596516121 failed with zero recorded steps. See `docs/S8_6_38_SECURITY_INCIDENT_SLA_DELIVERY_TRACEABILITY.md`.

- S8.6.39 candidate stacked on PR #79: unified retained incident delivery aggregation and manager review; seven focused race functions and 96 named subtests passed, including nine new cases. Operations Center integration unexecuted. Prior CI 49598852073 failed with zero recorded steps. See `docs/S8_6_39_UNIFIED_INCIDENT_DELIVERY_INTELLIGENCE.md`.

- S8.6.40 candidate stacked on PR #79 after parallel S8.6.39: mutually exclusive unassociated notice reasons, reconciliation and manager display; eight focused race functions and 101 named subtests passed, including five new cases. Integration test extended but not executed. Prior CI 49602840996 failed with zero recorded steps. See `docs/S8_6_40_UNIFIED_DELIVERY_ASSOCIATION_DIAGNOSTICS.md`.

- S8.6.41 candidate stacked on PR #79: pending aging, overdue eligibility, aged predecessor counts and review lanes; two focused race functions and five named subtests passed. Existing manager and HTTP tests updated but not executed. Prior CI 49604507544 failed with zero recorded steps. See `docs/S8_6_41_DELIVERY_BOTTLENECK_AGING_INTELLIGENCE.md`.

- S8.6.42 candidate stacked on PR #79: primary recovery categories and read-only failure-specific guidance; two focused race functions and 16 named subtests passed. HTTP test extended but not executed. Prior CI 49621773272 failed with zero recorded steps. See `docs/S8_6_42_NOTIFICATION_RECOVERY_INTELLIGENCE.md`.

- S8.6.43 candidate stacked on PR #79: predecessor dependency chains, snapshot-local drill-down and identifier-free manager aggregate; four focused race functions and 22 named subtests passed. HTTP test extended but not executed. Prior CI 49646056988 failed with zero recorded steps. See `docs/S8_6_43_NOTIFICATION_PREDECESSOR_DEPENDENCY_INTELLIGENCE.md`.

- S8.6.44 candidate stacked on PR #79: deterministic review tiers, downstream impact and top-20 administrator list with aggregate manager counts; six focused race functions and 28 named subtests passed. HTTP and manager integration tests extended, not executed. Prior CI 49649088227 failed with zero recorded steps. See `docs/S8_6_44_NOTIFICATION_RECOVERY_PRIORITY_INTELLIGENCE.md`.

- S8.6.45 candidate stacked on PR #79: recovery evidence workbench with snapshot-local heads, bounded follower details and explicit omission counts; two focused race functions and 12 named boundary subtests passed. HTTP test extended but not executed. Prior CI 49650314964 failed with zero recorded steps. See `docs/S8_6_45_NOTIFICATION_RECOVERY_EVIDENCE_WORKBENCH.md`.

- S8.6.46 candidate stacked on PR #79: review-first follower selection, retained display order and explicit omitted review counts; three focused race functions and 17 named subtests passed. HTTP test extended, not executed. Prior CI 50137372329 failed with zero recorded steps. See `docs/S8_6_46_NOTIFICATION_RECOVERY_EVIDENCE_COVERAGE.md`.

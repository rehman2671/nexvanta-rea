# S8.6.9 — Consolidated restart diagnostic summary (candidate)

Stacked on open PR #79, parent ca132f9a7f17a3b9a9117d76d4c17b9f1b17a886. S8.6.8 Actions run 49178425463 failed across three jobs with no recorded steps. Main remains S8.6.2; full acceptance blocked.

Adds versioned read-only executive summary to existing authorized HTML/JSON. Projects evidence quality, record counts, conflicts, unassigned markers, unverified checks, per-code ordered recurrence review, spacing status and requested evidence. Source mismatch, incomplete associations or conflicts withhold consolidated review rows without removing detailed dossier sections. Root cause remains unverified; no prediction, automated remediation, incident severity or schema change.

Local Go 1.23.2 Linux isolated harness, minimal matching report types: `GO111MODULE=off go test -race -count=1 -v .` passed TestRestartExecutiveSummary and seven status subtests (1.184s). Tested source blob acd8017509e3c82d45e9577a6b659328c6234694 and test blob c3ea4025c33942c7fcf1cdec68d8552306533462. System-event/HTML/JSON integration test added, not run locally; exact full CI pending. Production NO-GO.

Exact CI run 49180064956 failed. S8.6.10 candidate stacked; full acceptance remains blocked.

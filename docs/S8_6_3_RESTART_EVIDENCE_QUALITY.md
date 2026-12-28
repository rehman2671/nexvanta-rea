# S8.6.3 restart evidence quality and recommendations

## Scope

Adds a read-only evidence-quality projection and bounded evidence requests for repeated, unambiguous numeric restart signatures. The projection is derived from the existing restart dossier and does not change correlation or lifecycle state.

## Evidence quality

- Separates observed boot records, signature records, conflicting records and unassigned records.
- Surfaces missing independent checks without treating absence of evidence as evidence of absence.
- Fails closed for unknown sources and non-review dossier states.
- Root cause remains explicitly unverified.

## Recommendations

- Only repeated signatures with at least two uniquely associated boot candidates are eligible.
- Ambiguous signatures and any unassigned markers suppress recommendations.
- Requests describe evidence for human review only; they do not collect evidence, run commands, change lifecycle, deploy patches or remediate.
- Curated stop-code references are fixed Microsoft Learn documentation links; numeric-code repetition is not a causal diagnosis.
- Output is limited to 16 recommendation groups.

# S8.4.6b — Offline minimized diagnostic planner contract

`internal/diagnosticplan` is a standard-library-only deterministic contract. It accepts a closed issue category, coarse evidence state and bounded historical/peer flags. It creates a minimized request containing fixed investigation-check codes and a SHA-256 content digest.

## Response validation

The accepted response must contain the matching request digest and a complete permutation of every locally approved check index. Unknown fields, duplicate or missing indexes, out-of-range values, trailing data and oversized bodies are rejected. If evidence is unavailable, authorized evidence refresh remains the first required check. Invalid responses fall back to the original deterministic order; invalid inputs produce no plan.

The contract excludes tenant/device identifiers, exact CVEs, source class, receipts, timestamps, free text, names, paths and raw logs. Its digest is content binding, not authentication, authorization or replay protection. The package is not a provider transport and does not itself authorize data sharing.

## Validation and limits

The package includes a finite context/permutation matrix: 60 supported contexts, 1,250 checklist permutations and 3,540 cross-context digest-rejection cases. This is exhaustive over that finite matrix, not proof of provider authentication, database durability, transport security or every possible JSON byte stream. No external provider request is made.

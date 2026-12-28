# S8.6.3 cross-stream retained evidence integrity

## Scope

Revalidates retained System and Performance snapshots at report time before deriving change associations, prior-to-boot resource observations or capacity forecasts.

## Changes

- Reuse ingestion contract validators against each snapshot's collection timestamp, preserving valid stale observations for descriptive reporting.
- Reject mismatched device identity, duplicate/zero event identities, malformed fields and event/sample timestamps after collection.
- Suppress change markers and temporal links when retained System evidence is invalid.
- Suppress performance samples and pre-boot associations when retained resource evidence is invalid.
- Apply the same strict Performance validation to capacity forecasts.
- Add regression coverage for correlation identity, recovery boundaries and capacity incident continuity.

## Limits

Temporal proximity does not establish causation. Boot observation is not failure onset; performance samples are client-reported; capacity is OS-volume usage. No new collection or remediation.

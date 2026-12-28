# S8.6.3 bounded historical restart case matching

## Scope

Adds a read-only comparison between current, uniquely associated adjacent same-signature boot observations and retained closed-unverified restart cases for the same endpoint and evidence source.

## Matching gates

- Current reliability snapshot must be fresh, untruncated, same-device and same-source.
- Current boot and signature record IDs must be present, unique, and consistent with the recurrence intervals.
- Historical case closure must precede the earliest current supporting observation.
- Historical opening and post-action recurrence record IDs must not overlap current evidence.
- Only exact nonzero reported bugcheck-code overlap is counted; at most 16 code groups and 10 case details per group are displayed.

## Interpretation limits

Matching means only same-device, same-source numeric-code overlap. It does not establish a common cause, recurrence probability, a verified fix, or a success/failure rate. Closed cases remain unverified, and outcome counts are descriptive only. No mutation, remediation or command execution is added.

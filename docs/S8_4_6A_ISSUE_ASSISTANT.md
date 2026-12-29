# S8.4.6a — Read-only local issue assistant

The issue assistant is a deterministic, tenant-scoped diagnostic review projection. It combines the current retained incident evaluation, bounded historical action outcomes and same-tenant peer issue summaries. It does not call an LLM or external provider, execute commands, collect evidence or remediate endpoints.

## Entry point

`eop v2-issue-assistant DEVICE reliability|security native|synthetic ISSUE`

The command uses the dedicated V2 diagnostic database login and schema-19 diagnostic review functions. It accepts one explicit device, issue category, source class and a fixed rule/CVE key. It does not accept a tenant override or free-text prompt. The report preserves unknown root cause, labels absent signals as unverified and suppresses current claims for disabled endpoints. Peer aggregates are bounded and do not expose peer device identifiers or raw receipts.

## Boundaries

The assistant returns fixed evidence-review directions, not causal conclusions or repair instructions. It does not expose raw telemetry, report JSON, actor identities or receipt IDs. The peer context is same-tenant/source and report-fenced; it does not prove a shared cause or successful remediation. No new schema or agent behavior is introduced by the assistant slice.

## Validation

The implementation, tests and peer correlation migration are part of the current integration branch. The schema-19 cumulative PostgreSQL, regression and native-Windows gates are required for every integration PR. Main promotion remains a separate release decision; integration success is not a claim that main has been updated.

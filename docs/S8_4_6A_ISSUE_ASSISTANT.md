# S8.4.6a — Evidence-supported local issue assistant (candidate)

## Validation status

Main remains bb1f25876d3fb9cc1ab803420919bcca0499ed00 (S8.4.4 schema 18), last confirmed cumulative CI 47643921715. S8.4.5 peer candidate e1ef55d6b881e0d37ca8ba6f9a33c2d62aec7663 has no registered CI run; the workflow edit was blocked by the tool safety check. This branch depends on that unvalidated schema 19 candidate. No workflow permission bypass, no main promotion, no deployment. The new tests are committed but have not run against PostgreSQL or the full package. Source of Truth v1.0-rc1 unchanged; production NO-GO.

## Local read-only command

    eop v2-issue-assistant DEVICE reliability native EW-RESTART
    eop v2-issue-assistant DEVICE security synthetic CVE-2099-90001

The protected disposable loopback NEXVANTA_LAB_DB_DSN must use a bound manager or technician login, not a global diagnostic/evaluator service identity. No tenant argument, no free-text prompt, no arbitrary query or command execution. Existing session_user role/tenant binding and endpoint RLS plus fixed review functions enforce scope. Reject elevated, mixed service or viewer logins. Invalid, unknown or foreign device is unavailable. Source class explicit; only four reliability issue rules or bounded exact CVE identifier accepted. Requires schema 19 peer function; no schema change in this slice, no additional endpoint agent.

Read-only repeatable-read transaction combines target incident state, maintenance reassessment, retained historical action/first observation counts and peer counts from existing tenant functions. Security incident lookup uses max three 50-row keyset pages within selected source (existing cap 128 historical CVEs/source). Peer as-of is the peer query timestamp; subsequent target freshness checks use their own statement times within the same transaction snapshot. No raw telemetry, report JSON, peer device IDs, evidence receipt values or actor identities in response. References name the contributing report sections, not independent evidence verification or direct receipt links. No incident on target means no retained incident, not health. Disabled target returns historical context only, no current target claim. Peer count partition and historical nesting checked; over 256 peers withholds aggregates and gives lower bound 257. Historical categories overlap and can reflect different catalog revisions; no success rates or causal inference.

Deterministic next checks are fixed reviewed investigation categories, not inferred root causes: restart boot/shutdown/bugcheck and configuration review; app exact fault tuple and changes; CPU/RAM samples and workload context; independent vendor applicability and approved maintenance for CVEs. If stale or missing target context, request fresh authorized evidence. Root cause always unknown; no verified repair, patch deployment or autonomous action. No LLM, prompt logging, network/provider calls, or new AI sharing approval. Existing S6 provider governance is unchanged and not connected to this command. English structured output; future natural language/AI provider context separate.

## Test and release gates

New unit tests check scope, peer denominator, overlap, deterministic next-checks, overflow and disabled target. Extended rollback-only peer integration fixture checks same-tenant historical and current target context, foreign tenant denial and withholding partial aggregates. Cumulative validation remains blocked until authorized workflow configuration includes schema 19 migration and peer test (which includes assistant integration on this branch), plus existing regression and restore gates. Review workflow permissions and proposed migration/test additions with repository owner before enabling. Do not promote either branch until exact cumulative CI passes all three jobs. No real endpoint run, production SSO/API/UI, independent security review, scale verification, external AI or release gate clearance.

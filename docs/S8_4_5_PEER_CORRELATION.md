# S8.4.5 — Bounded similar endpoint issue correlation (candidate)

Parent S8.4.4 bb1f25876d3fb9cc1ab803420919bcca0499ed00 passed cumulative CI 47643921715. PostgreSQL verified two immutable security observations and tenant/source isolation; rollback-only simulated reliability capture, dedup and early-window suppression. Restore 29 tables, 302846 bytes, 189ms dump, 2673ms drill. Main fast-forwarded. Source of Truth v1.0-rc1 unchanged; production NO-GO.

## Scope and contract

Stop disposable lab services and apply 0019. No new tables or endpoint agents. Fixed database-role query:
    SELECT * FROM nexvanta.review_peer_issues(device_uuid,'reliability','native','EW-RESTART');
    SELECT * FROM nexvanta.review_peer_issues(device_uuid,'security','synthetic','CVE-2099-90001');

Manager and technician only, tenant from session_user binding. Target must exist in authorized tenant; no explicit tenant input. Invalid/unknown/foreign target or invalid issue/source yields zero rows. Issue identity is one of four reliability rules or exact bounded CVE ID, not an application crash fingerprint, shared bugcheck signature, product or hardware identity. Native/synthetic separate. Target excluded from every count. Disabled peers included in registered and historical counts, not current positives. Query examines at most 257 registered peers before joining reports/history; above 256 all aggregate counts withheld, only lower bound 257 and scan_limit_exceeded. Exact zero-peer scope returns zero counts (not safety). No partial fleet extrapolation.

Current counts partition registered peers into disabled, positive, recently evaluated without positive, unavailable. Requires matching completed generation, report age under 60s and current catalog revision for security; missing work, stale/pending/failed reports and absent eligibility unavailable. Reliability no-positive requires relevant source coverage; security no-positive requires eligible assessment status. No-positive does not establish absence of disease, fault, exposure or adequate causal evidence. Positive means same rule/CVE association at evaluation, not common cause or simultaneous onset. Use current reports independently, not raw event correlation. Single SQL statement snapshot; no raw reports/telemetry, peer IDs, actor identities or lease tokens returned.

Historical counts are distinct peer endpoints with latched same issue, audited record_action, at least one persisted observation or at least one absence-unverified observation. Categories overlap; one peer may have both observations. Historical security counts can span different catalog revisions and maintenance actions, so not comparable effectiveness or fix rates. No inferred root cause, recurrence frequency, remediation success, advice ranking or verified solution. Disabled historical peers explicitly included. No new event journal, maintenance action description or external AI use.

## Test and release

New real PostgreSQL integration reuses previously evaluated security report and two actual historical observations from prior workflow. Rollback-only owner fixture adds peer endpoints, adjusts report freshness/generation and simulates reliability report from stored opening signal. Verify target exclusion, disabled/missing/positive/no-positive partition, two overlapping outcome categories on one peer, stale/dirty/catalog fence, exact source/tenant boundaries, 257-peer overflow and revoked manager. These are synthetic/rollback fixtures, not a production fleet test. Restore still compares 29 tables and checks function grants. No production query throughput, manager API/SSO/UI, live CVE feed, verified remediation or release gate clearance. Exact candidate CI pending.

Next: deterministic evidence-supported assistant context, then controlled provider integration under existing AI governance. Large fleet pagination, retention and independent security assurance remain separate gates.

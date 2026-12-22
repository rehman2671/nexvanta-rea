# Enterprise Observability & Security Platform
Master specification | EOP-SOT-001 | v1.0-rc1 | 4 December 2026


Single-agent • Self-hosted • Scalable • Security-first


Architecture baseline for an independent enterprise IT monitoring, vulnerability management and AIOps product. Nexvanta and Hostinger are functional references only; no proprietary implementation is assumed or reproduced.


| Document control | Value |
| --- | --- |
| Version / date | 1.0-rc1 / 4 December 2026 |
| Status | Release candidate; owner approval pending; not production certification |
| Owner / approver | Product owner and designated security/operations leads (TBD) |
| Scope | Requirements, architecture, interfaces, deployment, security, tests and delivery gates |
| Authority | Once approved, canonical repository Markdown controls; Word is a readable snapshot. |
| Implementation state | Limited lab POC exists; no production release. |



## Release candidate interpretation and precedence

This release preserves sections 01–20 of v0.9 as cumulative engineering history and requirements. Section 21 controls the interpretation of conflicts and current status; it does not silently remove any requirement or acceptance ID. Older candidate versions, dates, example routes and roadmap labels inside those sections are historical. The product owner must approve the baseline in writing before it is designated v1.0 approved. Approval authorizes only the agreed development scope; never production deployment. The canonical Markdown is authoritative after approval; the Word review snapshot is a concise companion, not a full reproduction. The archived v0.9 ZIP is the exact prior engineering package; SQL, API and reference code within it remain candidates. No private Nexvanta implementation was inspected.

## How to use this document


MUST = mandatory release condition; SHOULD = preferred design; MAY = optional. Proposed targets are not benchmark results. Every change to scope, architecture or security controls requires an approved decision record, updated tests and a version increment.


## Contents


01 Product scope  •  02 Requirements  •  03 Architecture  •  04 Endpoint agent  •  05 Telemetry and APIs  •  06 Data and vulnerability management  •  07 Security  •  08 Scale and sizing  •  09 Deployment and operations  •  10 Quality and release gates  •  11 Roadmap and evidence  •  12 Governance and references  •  13 Proactive reliability & diagnostic intelligence  •  14 Diagnostic engineering & release criteria  •  15 Feature parity, service observability & integration contracts  •  16 Technical design and implementation contracts  •  17 UI/UX screen and interaction contracts  •  18 Database & API engineering contracts  •  19 Deployment & operations engineering  •  20 Implementation readiness & quality engineering  •  21 Consolidation, audit and implementation handover



# 01 Product scope


Mission: give enterprise IT teams one operational console for infrastructure health, asset inventory, security exposure and controlled incident response. Detect actionable precursors before user complaints where observable; automatically diagnose incidents from evidence, assess business impact and verify recovery. Intelligent diagnosis is core product scope, not an optional chatbot.


## Product boundaries


| In scope | Outside initial scope |
| --- | --- |
| Windows/Linux workstations and servers, AD, DNS, IIS and common web/database workloads | Full EDR replacement, kernel drivers, antivirus replacement |
| Agentless SNMPv3/API monitoring for approved network devices and hypervisors | Unapproved network probing, credential discovery or unrestricted remote shell |
| Application inventory, SBOM, OS/package CVEs, patch posture and security events | Guarantee of zero vulnerabilities or universal coverage of all software |
| NOC/SOC dashboards, alerts, reporting and local AI assistance | Autonomous production remediation and public SaaS in initial releases |


## Users and roles


Platform administrator manages tenants, enrollment and integrations; operations engineer manages health and incidents; security analyst triages findings; asset owner handles assigned remediation; auditor has read-only access to approved records. End users need no interactive agent UI by default.


## Product principles


- One managed installation and one primary persistent agent per supported endpoint. Temporary bounded helper processes are permitted; disclose exceptions and optional tracing instrumentation.

- No mandatory paid subscription for the core self-hosted deployment. Infrastructure, operations, optional feeds, support and certificate costs remain possible.

- Use mature open-source libraries and scanners; independently implement the unified control plane and agent.

- Build for Windows-first pilot and Linux parity; expand to macOS only after a separately approved support matrix.

- Operate on approved systems only, with privacy-minimized telemetry and no unrestricted endpoint command execution.


# 02 Requirements register


All mandatory IDs must have traceable automated or manual verification evidence before the relevant release.


| ID / priority | Requirement and release condition |
| --- | --- |
| FR-01 / P0 | Single signed endpoint package; one primary background service; clean upgrade and uninstall. |
| FR-02 / P0 | Unique device identity, authenticated enrollment, heartbeat and online/offline status. |
| FR-03 / P1 | CPU, memory, disk, network, services, process metadata, OS/hardware/software inventory. |
| FR-04 / P1 | Unified asset ID across endpoints, external engines and agentless collectors; conflicts require review. |
| FR-05 / P1 | Discover applications only in authorized directories; collect version evidence and supported SBOMs. |
| FR-06 / P1 | Normalize OS and application CVEs, patch status, evidence, source freshness and remediation state. |
| FR-07 / P1 | Role-scoped dashboards, alerts, ownership, audit history and deduplicated incidents. |
| FR-08 / P2 | Event logs, file integrity, security posture and AD/DNS/database role profiles. |
| FR-09 / P2 | Site collectors for SNMPv3, syslog and supported hypervisor/device APIs. |
| FR-10 / P1–P3 | Explainable deterministic incident correlation in pilot; local AI-assisted diagnosis, incident memory and read-only copilot required before intelligent production release. See §13. |
| FR-11 / P3 | Typed, approved remediation runbooks; expiry, audit, least privilege, rollback. |
| FR-12 / P1 | Endpoint reliability timeline, restart classification, native crash/event metadata and version/change history; report unknown when evidence is incomplete. |
| FR-13 / P2 | Automatic incident diagnosis, evidence dossier, ranked hypotheses, blast radius and actionable verification steps. |
| FR-14 / P2 | Adaptive baselines, anomaly detection and validated trend forecasts with uncertainty, lead time and alert suppression. |
| FR-15 / P2 | Fleet-wide update/driver/configuration cohort correlation, dependency-aware incident grouping and proactive risk notifications. |
| FR-16 / P3 | Local AI reasoning, scoped knowledge retrieval, verified incident memory, plain-language technical and management reports with evidence references. |
| FR-17 / P2 | Diagnostic case lifecycle, ticket/email notifications, on-demand scoped read-only diagnostic jobs, recovery verification and exports. |
| FR-18 / P2 | Digital employee experience: opt-in privacy-minimized boot/login duration, application hangs and responsiveness indicators, with per-OS support and baseline. |
| FR-19 / P2 | Diagnostic rule registry, versioned evidence contracts, operator-verifiable runbooks and scenario-specific tests; see §14. |
| FR-20 / P2 | Role-scoped executive and engineering reporting, notification routing, acknowledgment, escalation and recovery tracking. |
| FR-21 / P2 | Business service registry and dependency graph; explicit owners, criticality, observed/manual edges, freshness and blast radius. Interactive 2D topology first; optional 3D visualization after scale testing. See §15. |
| FR-22 / P2 | Multi-site synthetic checks for HTTP/API, DNS, TCP, TLS and approved test-account transactions. Availability and latency objectives, error budget and maintenance-aware status. See §15. |
| FR-23 / P2 | Network discovery, SNMPv3 interface errors/utilization, traps, reachability, jitter/loss, flap suppression and device dependency diagnostics. See §15. |
| FR-24 / P2 | Read-only database adapters with query fingerprints, connection saturation, waits, locks, replication and capacity where supported; redact query parameters and sensitive content. See §15. |
| FR-25 / P2 | Log normalization, signature clustering, new-pattern detection, scoped search, saved filters and evidence links; preserve counts and retention-limited source references. See §15. |
| FR-26 / P2 | Incident collaboration workspace, service ownership, timeline, deduplication, assignment, escalation, postmortem, status communication and verified closure. See §15. |
| FR-27 / P3 | Application observability via supported OpenTelemetry instrumentation; trace/span correlation, latency/error rates, service map, database linkage when present. See §15. |
| FR-28 / P3 | Container and orchestration adapters for Docker and Kubernetes, workload/host mapping, restart and OOM evidence, rollout comparison and saturation. See §15. |
| FR-29 / P3 | Hypervisor and cloud read-only inventory/health/cost adapters; VMware, Hyper-V and Proxmox prioritized, AWS/Azure/GCP incremental. Right-sizing recommendations only. See §15. |
| FR-30 / P3 | Power/UPS/PDU and environmental telemetry through supported vendor interfaces; measured vs estimated energy, PUE and carbon data clearly distinguished. See §15. |
| FR-31 / P3 | VoIP/SIP service monitoring via authorized quality statistics and synthetic probes; latency, jitter, packet loss and estimated MOS where inputs suffice; no call content capture. See §15. |
| FR-32 / P2 | NOC wallboard and management service views with live incident feed, scoped status, stale markers, accessible visual severity and optional muted audible notifications. See §15. |
| FR-33 / P3 | AI copilot structured read-only investigation actions: evidence search, scoped filters, draft incident and approved runbook proposal. Local provider abstraction and health-based fallback. See §15. |
| FR-34 / P2 | AD/DNS and Windows service dependency packs: replication, DNS SRV resolution, time sync, Kerberos error evidence, service health and approved synthetic auth checks. See §15. |
| NFR-01 / P0 | Tenant/site-aware design, encryption, secure lifecycle, no unrestricted remote shell. |
| NFR-02 / P1 | Bounded buffering, retry with jitter, quotas, idempotent ingestion and data retention. |
| NFR-03 / P2 | Offline core operation with controlled offline feed/update import; documented limitations. |
| NFR-04 / P2 | Scale and availability must meet defined load profiles and recovery targets; see §§08–10. |


P0 = foundation; P1 = pilot; P2 = expanded enterprise monitoring; P3 = advanced functionality. The priority is a proposed implementation order, not completed work.



# 03 System architecture


Adopt a modular monolith initially, with clear component interfaces and separately deployable ingestion and worker processes. Avoid mandatory Kubernetes for the pilot.


## Logical data path


| Layer | Responsibility / proposed component |
| --- | --- |
| Endpoints | Custom Go agent; OS-native APIs; optional bounded scanner worker; one outbound authenticated connection. |
| Site collectors | Optional relay and agentless SNMPv3/API/syslog collector; store-and-forward; per-site quotas. |
| Ingress | HTTPS/mTLS gateway behind load balancer in HA mode; validate identity, schema and quotas; assign tenant from credential. |
| Processing | Durable NATS JetStream when moving beyond lab; separate consumers for inventory, metrics, events and findings. |
| Storage | PostgreSQL for control-plane data; VictoriaMetrics for time series; OpenSearch for searchable logs when justified. |
| Control plane | Go API, scheduler, inventory, findings, policy, alerting, incident and audit modules. |
| Access | React/TypeScript UI; Keycloak OIDC and AD federation; authorization enforced at API and data stores. |
| Intelligence | Trivy/advisory feeds; deterministic rules, adaptive baselines, forecasting, temporal and topology correlation, case store, curated knowledge and local Ollama-compatible reasoning; independent bounded AI queue. See §13. |


## Deployment modes


Lab: one host, loopback endpoints and lab PKI. Pilot: Compose-based deployment with persistent stores, production identity and backups. Enterprise: redundant gateways, durable queue replicas, independent storage clusters, separate workers and site relays. At larger scale, regional partitions feed a federated management layer.


## Transition from existing engines


Zabbix and Wazuh remain optional bridge integrations for capabilities not yet implemented. They are not mandatory endpoint dependencies in the final single-agent design. Only retire their agents after measured coverage, reliability and security parity. OpenTelemetry SDK/collector instrumentation is optional for tracing; its runtime requirements must be documented.



# 04 Endpoint agent contract


One package per OS, one primary service, bounded helpers when needed. Windows MSI and Linux DEB/RPM are planned; the current CLI POC is not a service installer.


| Collector | Default policy / interval |
| --- | --- |
| Heartbeat | 30 seconds; offline after 90 seconds, with grace for sleep and maintenance. |
| CPU/RAM/disk/network/services | 60 seconds; aggregate; avoid high-cardinality labels. |
| Processes | 5 minutes; metadata only, exclude command arguments by default. |
| Software / application discovery | 6 hours; delta sync, approved directory roots, bounded traversal. |
| Hardware / patch assessment | 24 hours; OS-specific supported APIs and freshness metadata. |
| Vulnerabilities | Daily and on relevant inventory/feed changes; central matching preferred. |
| Security logs / file integrity | Event-driven or bounded polling, allowlisted channels and paths. |
| Reliability and diagnostics | Event-driven reboot/crash metadata, WER and reliability records where supported; boot ID, update/driver changes, disk and thermal health where supported; bounded pre-incident telemetry ring; see §13. |
| Policy sync | 5 minutes; signed versioned policy, rollback prevention and expiry. |


## Operating system profiles


Workstations: health, software, patch and security posture; optional USB inventory. Servers: add services, applications and approved integrity paths. DC: read-only AD/DNS/replication checks; no domain-admin credential or automatic directory remediation. Web and DB servers: service-specific checks with least-privilege credentials.


## Endpoint safety requirements


- Native least-privilege service account with isolated privileged helper only when required. Never load arbitrary plugins or scripts from the server.

- Jitter collection schedules, cap scan concurrency and traversal, throttle I/O, pause heavy jobs on battery/pressure; bounded encrypted offline spool.

- Target idle RAM 20–50 MB and average steady-state CPU below 1% on a defined baseline host; heavy scan limits to be validated separately.

- No inbound endpoint port for core communication; outbound 443 by default. Lab port 8443 is not the production default.


# 05 Telemetry & interface contracts


Production API and protocol are proposed; the lab endpoints are separate and must not be mistaken for stable public interfaces.


## Agent protocol


Production messages MUST carry schema version, device identity, unique event/batch ID, sequence, collection time, payload type and payload. Server derives tenant/site from verified device registration, not user-supplied claims. Distinguish event time and receipt time. Acknowledge durable acceptance only after persistence or durable queue commit. Use bounded payload sizes, compression limits, idempotency, retry/backoff with jitter and explicit partial errors.


| Proposed endpoint | Purpose |
| --- | --- |
| POST /agent/v1/enroll | Scoped bootstrap; certificate issuance and enrollment approval. |
| POST /agent/v1/heartbeat | Presence and agent capabilities; server-derived identity. |
| POST /agent/v1/batches | Typed inventory, metrics, events or findings; durable acceptance. |
| GET /agent/v1/policy | Device-scoped signed policy; conditional version retrieval. |
| GET /api/v1/assets | Paginated scoped asset inventory. |
| GET /api/v1/findings | Filtered vulnerability and patch findings with evidence. |
| POST /api/v1/scans | Create approved, rate-limited scan job. |
| GET /api/v1/incidents | Scoped incident list and timeline. |
| GET /api/v1/incidents/{id}/diagnosis | Versioned evidence-linked report with ranked hypotheses and missing evidence. |
| POST /api/v1/diagnostic-jobs | Authorized, typed, read-only diagnostic collection request; no arbitrary commands. |
| GET /api/v1/predictions | Scoped risk forecasts with model version, evidence and uncertainty. |
| GET /api/v1/assets/{id}/reliability | Boot/crash/change timeline and data freshness. |
| POST /api/v1/remediations | Request typed action; separate approval API before dispatch. |
| GET /api/v1/audit-logs | Read-only, scoped audit history. |


## API quality


Maintain OpenAPI and machine-readable agent schemas in the repository; backward-compatible additions within a major version, explicit compatibility matrix, migration and deprecation policy. Test authentication failures, oversized input, invalid schema, duplicate batches, out-of-order events and unauthorized cross-tenant requests. Never log credentials or raw sensitive payloads.



# 06 Data & vulnerability management


Normalize findings without destroying evidence; do not assume a package version alone proves exploitability.


## Authoritative data model


| Entities | Rules |
| --- | --- |
| Tenant, site, asset, asset_identity | Tenant-qualified keys; stable device UUID; external IDs linked with evidence; IP/hostname alone never auto-merge. |
| Application, component, SBOM, deployment | Track package ecosystem, purl where supported, version, path scope, source, observed time and confidence. |
| Advisory, finding, scan_job, scan_result | Track source/version, affected range, fix, evidence, first/last seen, status and stale/unknown distinction. |
| Incident, alert, policy, remediation, audit | Ownership, state changes, idempotency keys, approvals and immutable or tamper-evident events. |
| Boot session, reliability event, change event, diagnostic evidence, hypothesis, report, forecast, baseline, verified resolution | Tenant/asset scoped, source and time provenance, confidence rationale, revision history, model/rule versions, retention, missing data and human verification. |


## Application coverage


Python: lock files and installed package metadata; PHP: Composer; Node/Angular/React/Vue: npm/yarn/pnpm locks or build SBOM; Java: Maven/Gradle/JAR evidence; .NET: NuGet manifests; Go: module metadata and supported binaries; containers: images and OS packages. Windows/Linux OS assessment uses vendor advisories and patch APIs. WordPress core/plugins/themes require separately validated advisory coverage. Compiled assets without provenance are unknown, not clean.


## Finding lifecycle and priority


Discovered → validated/triaged → assigned → remediation planned → fixed pending verification → closed. Allow accepted risk and false-positive states with owner, rationale, expiry and audit. Rescan verifies closure; feed failures or incomplete scans never silently close findings.


Prioritize with CVSS, known exploitation (CISA KEV), exposure, asset criticality and optional EPSS. Preserve each input and rationale. Risk formula remains a tunable proposal, not a CVSS replacement; validate against incident outcomes.



# 07 Security & threat model


Security is a release gate, not a later enhancement. The platform has broad visibility, and agent-control compromise is a material enterprise risk.


| Threat | Mandatory design control |
| --- | --- |
| Rogue or cloned agent | Unique per-device key, scoped enrollment, short-lived certs, rotation, revocation and cloned identity detection. |
| Compromised gateway / server | Separate trust zones, minimum service rights, signed policy and restricted action catalog; isolate update-signing keys. |
| Supply-chain or malicious update | Pinned dependencies, SBOM, signed releases, verified update manifest, anti-rollback and safe recovery. |
| Cross-tenant access | Server-derived tenant context; enforce in every API, queue, cache, index and database query; negative tests. |
| Malicious data and scanner paths | Strict schema/size limits, no shell interpolation, canonical path checks, symlink policy, isolated workers, SSRF controls. |
| Credential exposure | OS-protected endpoint secrets, central secret manager, scoped service accounts, rotation and redaction. |
| Replay / denial of service | Unique batch IDs, replay windows, quotas, rate limits, jitter, circuit breakers and controlled overload. |
| Privacy and AI injection | Collect approved metadata only; redact secrets/PII; restrict retrieval by tenant and ACL; no direct AI execution. |
| Unauthorized remediation | Typed actions only; approval separation, signed scoped jobs, expiry, preconditions, audit and rollback. |


## Trust and privacy


Production PKI design must separate enrollment, agent identity, admin auth and update signing. Verify server identity; never disable certificate validation. AD federation uses least privilege and MFA policy. Define log-channel allowlists, retention, employee notice and applicable privacy obligations. No keystrokes, screenshots, personal file contents or continuous user surveillance in default scope.


Perform threat-model review, SAST/SCA, secret scanning, artifact signature verification and independent security assessment before production. No claim of zero security issues is permitted.



# 08 Scale & capacity model


Design target: grow from 100-node proof of concept to 1,000-node first production, 10,000-node enterprise and eventually 100,000 distributed endpoints. No capacity target has been demonstrated yet.


| Endpoints | Samples/sec¹ | Raw logs/day² | 90-day raw logs² |
| --- | --- | --- | --- |
| 100 | 167 | 1 GB | 90 GB |
| 1,000 | 1,667 | 10 GB | 900 GB |
| 10,000 | 16,667 | 100 GB | 9 TB |
| 50,000 | 83,333 | 500 GB | 45 TB |
| 100,000 | 166,667 | 1 TB | 90 TB |


¹ Assumes 100 samples per endpoint every 60 seconds. ² Assumes 10 MB logs per endpoint per day, decimal units. Excludes index overhead, compression, replication, backups, metrics and bursts. These are planning inputs, not measurements. Metric cardinality grows with labels; define explicit limits.


## Scaling mechanisms


- Stateless ingestion gateways; shard and rate-limit by tenant/site; use durable queue with backpressure, consumer acknowledgments and dead-letter handling.

- Scale metrics, logs, inventory and scanning workers independently; use bulk operations, partitioned tables, paging and bounded retention.

- Handle reconnect storms, jitter, duplicate delivery and stale agents. Protect monitoring from expensive CVE and AI jobs.

- For HA, avoid a single load balancer, PKI dependency, queue or storage failure domain; test recovery across nodes and sites.

## Proposed performance and resilience goals


Defined 10,000-agent profile: p95 critical-event ingestion ≤10 s; p95 dashboard query ≤2 s; sustained 3× burst and 72-hour soak. Test 50,000 simulated agents as stress milestone; 100,000 regional scale is future target. Proposed HA RPO ≤15 min and RTO ≤60 min, subject to business approval. Pilot hardware and storage must be sized from measured workload, not arbitrary per-device estimates.



# 09 Deployment & operations


First production rollout is gated on a representative Windows/Linux pilot and rollback rehearsal. Never deploy across production OUs without explicit change approval.


## Installation sequence


- Provision central server, storage, TLS, Keycloak/AD federation and backup destinations. Validate firewall, DNS, time sync and least-privilege service accounts.

- Publish signed MSI or Linux package to controlled distribution; use per-device bootstrap or approved scoped enrollment, never shared permanent private keys.

- Deploy to lab/test OU or Linux canary group; assign role policy, validate health, workload overhead and antivirus compatibility.

- Expand by staged rings (lab → pilot → branch → production); halt on failure thresholds, rollback to signed known-good release.

## Operational controls


| Area | Operating requirement |
| --- | --- |
| Updates | Version pinning, signed manifests, staged rollout, compatibility checks, emergency revoke and rollback. |
| Availability | Monitor platform itself: ingestion lag, queue depth, cert expiry, worker errors, storage pressure and feed freshness. |
| Backups | Encrypted, isolated, scheduled backups of control DB, configuration, identity and required logs; restore drill before release. |
| Retention | Proposed: metrics 90 days, logs 90 days, audit 365 days; configurable and subject to compliance sign-off. |
| Air-gapped | Import signed packages and feeds via approved offline workflow; reject corrupted or stale updates; no dependency on internet at runtime. |
| Notifications | SMTP, webhooks and ITSM adapters with retry, dedup, severity routing and escalation ownership. |


Operations runbooks must cover enrollment failures, agent offline, feed stale, queue overload, gateway failover, restore, key compromise and emergency release rollback. Infrastructure and staff costs are not zero even without subscription fees.



# 10 Verification & release gates


Every requirement must link to an implementation reference, test case, observed result and accountable approver. Missing evidence blocks release.


| Test ID / scope | Acceptance condition |
| --- | --- |
| T-01 / FR-01–02 | Install, enroll, restart, upgrade and uninstall on supported OS; cert identity mismatch rejected. |
| T-02 / FR-03–04 | Inventory accuracy verified on lab fixtures; cloned/ambiguous identities not incorrectly merged. |
| T-03 / FR-05–06 | Known vulnerable and clean fixtures across supported ecosystems; no out-of-scope scanning; stale findings remain visible. |
| T-04 / FR-07 | Alert dedup, RBAC and audit tested; no unauthorized object access across tenants/sites. |
| T-05 / FR-08–09 | Expected events and device metrics collected without privileged credentials beyond documented need. |
| T-06 / FR-10–11 | AI cannot execute arbitrary commands; tampered/expired action rejected; approval and rollback tested. |
| T-07 / NFR-01 | TLS, revocation, replay, malformed payload, secrets and supply-chain controls verified; independent review. |
| T-08 / NFR-02 | Retry, duplicate, offline spool limit, backpressure, reconnection and crash recovery tested. |
| T-09 / NFR-03 | Offline operation and signed offline feed import validated. |
| T-10 / NFR-04 | Profile-based load, burst, soak, failover, restore, resource use and tenant isolation meet agreed targets. |
| T-11 / FR-12 | Replay planned restart, bugcheck, unexpected power loss and missing-evidence fixtures; do not infer power failure from Event 41 alone. |
| T-12 / FR-13,17 | Evidence-linked diagnosis, competing hypotheses, unknown state, notifications, scoped jobs and post-fix verification; source timestamps and record IDs resolve. |
| T-13 / FR-14 | Time-ordered held-out anomaly and forecast tests; measure precision, recall, lead time, false alerts and calibration against static thresholds. |
| T-14 / FR-15 | Synthetic driver rollout cohort, healthy controls and topology outage; suppress duplicate alerts and distinguish correlation from causation. |
| T-15 / FR-16 | AI disabled/offline fallback, unsupported claims rejected, hostile log text ignored, access isolation and verified-only memory ingestion. |
| T-16 / FR-18 | Boot/login and responsiveness fixtures; measurement coverage, privacy and missing-data states verified. |
| T-17 / FR-19 | Rule registry versioning, competing hypotheses, negative fixtures, rollback and evidence replay. |
| T-18 / FR-20 | Manager and engineer views, correct recipient routing, redaction, acknowledgment, escalation and recovery status. |

| T-19 / FR-21 | Replay upstream outage, independent faults, stale edges and redundant routes; blast radius remains qualified and tenant-scoped. |
| T-20 / FR-22 | Simulate regional DNS, TLS expiry, HTTP failure, healthy host with failed transaction and maintenance; distinguish probe failure from service failure. |
| T-21 / FR-23 | Replay link failure and flapping, upstream switch loss and stale counters; verify authenticated scoped discovery and deduplicated alerts. |
| T-22 / FR-24 | SQL Server and PostgreSQL fixtures for blocking, slow query and replication lag; verify minimal privileges, query budget and no sensitive literals in central logs. |
| T-23 / FR-25 | Replay distinct error signatures, repeats and hostile strings; verify redaction, group counts, scoped search and no prompt execution. |
| T-24 / FR-26 | Correlate outage alerts, acknowledge and assign, escalate, export postmortem, reopen on recurrence and publish redacted status only to intended audience. |
| T-25 / FR-27 | Instrument synthetic multi-service app; trace slow downstream call with sampling and missing span states; prove attribute redaction and bounded cardinality. |
| T-26 / FR-28 | Replay crash loop, OOM, rollout and normal restart; verify read-only API permissions and distinguish exit code from confirmed cause. |
| T-27 / FR-29 | Lab hypervisor contention and cloud mock fixtures; verify credential scope, rate limits, unknown cost states and no automatic resource mutation. |
| T-28 / FR-30 | Replay UPS low battery and temperature evidence; missing sensors yield unknown; verify measurement boundary and no device control. |
| T-29 / FR-31 | Inject controlled loss/jitter in lab; report impairment with methodology and missing data; verify no call recording. |
| T-30 / FR-32 | Verify reconnect, stale state, scoped wallboard and accessibility; audio off by default; no sensitive details on shared display. |
| T-31 / FR-33 | Reject unauthorized tool calls and malicious evidence instructions; provider outage leaves rules and alerts active; action previews, confirmations and audits verified. |
| T-32 / FR-34 | Isolated AD lab with DNS resolution failure, replication issue and normal operation; verify alternatives, credential safety and no configuration changes. |

## Release gates


Lab POC: reproducible build and bounded local test. Pilot: signed package, secure identity, durable data, basic UI, access control, scanner scope and rollback. Production: approved OS matrix, independent security review, load and restore evidence, documented runbooks, privacy/licensing clearance and owner acceptance. A known critical security defect or failed isolation test blocks release.



# 11 Roadmap & current evidence


The next implementation work starts only after this baseline has been reviewed. No new live systems were modified for this document.


| Milestone | Deliverable / exit criteria |
| --- | --- |
| M0 — Baseline | Approve requirements, threat model, ownership, architecture decisions and target workload. |
| M1 — Secure foundation | Agent enrollment, TLS identity, durable heartbeat registry, device revocation, service packages and tests. |
| M2 — Inventory & health | Windows/Linux collectors, asset dedup, metrics, scoped UI and alerts; reliability timelines, restart classification and deterministic pilot RCA (FR-12, initial FR-10); representative pilot. |
| M3 — Vulnerabilities | Approved discovery, SBOM, scanner adapter, feed lifecycle and evidence-based remediation tracking. |
| M4 — Enterprise expansion | Security logs, integrity, site collectors, AD/device profiles, diagnostic reports, forecasting, fleet correlation, employee experience and role-scoped reporting, and HA/load validation (FR-13–15,17–20); service graph, synthetics, network/database/log intelligence, incident workspace, wallboard and AD/DNS packs (FR-21–26,32,34). |
| M5 — AIOps & automation | Local evidence-linked reasoning, verified incident memory, AI reports and copilot (FR-16); then typed approved remediation, rollback and audit; scoped copilot actions and advanced integrations (FR-27–31,33), enabled individually after acceptance. |
| M6 — Production / scale | Acceptance, independent assessment, staged deployment and 10,000-agent benchmark; larger scale separately qualified. |


## Observed lab POC evidence (29 Nov 2026)


Local workspace contains Go agent/server source, protocol definitions, lab PKI script, Linux and Windows agent binaries, and a saved Go test output. The POC exposes POST /v1/heartbeat and GET /v1/agents, uses TLS 1.3 and client-cert checks, limits heartbeat bodies to 8 KiB, and stores up to 1,000 agent records in memory by default.


Saved server test output reports success. Source tests cover simulated identity/role rejection, invalid input, capacity, 1,000 concurrent handler registrations and offline status. These are handler-level tests with synthetic certificate state, not a real-network 1,000-agent benchmark. Windows binary presence does not establish Windows service execution.


Outstanding: real end-to-end TLS verification evidence, production enrollment/PKI, persistent storage, service installers, telemetry collectors, UI, scanner integrations, HA and performance tests. Lab keys are disposable and must never be reused or committed. No private Nexvanta implementation was inspected.



# 12 Governance & references


Keep the canonical specification in docs/SOURCE_OF_TRUTH.md in Git. The Word document is a readable snapshot, not a competing authority; check its version against the canonical Markdown before use. Repository placement has not yet been performed.


## Decision register


| ADR | Proposed decision / status |
| --- | --- |
| ADR-001 | One primary custom Go agent; user accepted direction; formal approval pending. |
| ADR-002 | Modular monolith + separate workers; distributed HA as scale demands. |
| ADR-003 | PostgreSQL / VictoriaMetrics / OpenSearch / NATS; exact versions and capacity TBD. |
| ADR-004 | Keycloak + AD federation; separate agent and admin trust; PKI design TBD. |
| ADR-005 | Trivy and vendor/advisory sources; validate each ecosystem and license. |
| ADR-006 | Windows-first, then Linux; exact support matrix and pilot scope TBD. |
| ADR-007 | Tenant-aware model from day one; single-enterprise first; multi-tenant production requires separate certification. |
| ADR-008 | Proposed: proactive reliability and diagnostics are core scope; rules/statistics first, local AI second; fail-open to deterministic reporting if model unavailable. |
| ADR-009 | Proposed: one primary endpoint service retained; bounded native collectors and opt-in diagnostic workers; raw dumps remain local by default. |
| ADR-010 | Proposed: diagnostic rule packs are versioned, independently tested and centrally evaluated; approved native collectors only. |
| ADR-011 | Proposed: experience telemetry is minimized and opt-in by policy; no screenshots, keystrokes, browsing history or productivity scoring. |
| ADR-012 | Proposed: evidence-backed service graph and synthetic service checks are core enterprise scope; distinguish endpoint and service health. |
| ADR-013 | Proposed: advanced adapters are centrally deployed, read-only by default, with optional instrumentation and per-adapter release gates. |
| ADR-014 | Proposed: 2D topology first; optional 3D and specialist modules do not block initial pilot. |

## Open decisions requiring owner approval


Product name; supported OS versions; endpoint and site count; log and privacy scope; actual HA/RPO/RTO and retention; initial hardware; distribution/license model; PKI ownership; alert/ticketing integrations; AI hardware/model and production change authority. Do not silently convert these proposals into fixed commitments.


## Reference register (verify before implementation)


Functional references: https://nexvanta.enonte.com/ and Hostinger-style application vulnerability monitoring. Upstream projects: https://github.com/shirou/gopsutil • https://trivy.dev/ • https://docs.nats.io/ • https://docs.victoriametrics.com/ • https://docs.opensearch.org/ • https://www.keycloak.org/documentation • https://www.postgresql.org/docs/ • https://www.zabbix.com/documentation/ • https://documentation.wazuh.com/ • https://www.cisa.gov/known-exploited-vulnerabilities-catalog. URLs are reference locations; current versions, licensing and specific feature claims require verification.


## Change control


Propose change → record ADR and impact → owner/security review → update requirement IDs, tests and roadmap → version bump and Git commit → regenerate Word snapshot. v0.1 was the initial proposed baseline. v0.2 adds proactive reliability and diagnostic intelligence. v0.3 makes diagnostic rules, digital employee experience, quality gates and management reporting explicit. v0.4 adds public-reference gap analysis, service-level monitoring and advanced adapter contracts. All revisions remain proposals pending owner approval; none establishes implemented AI or proven predictive performance.


# 13 Proactive reliability & diagnostic intelligence

## 13.1 Product outcome and boundaries

An IT operator must receive an actionable risk alert when a measurable precursor is detected, and an automatic incident dossier after a failure even without a user complaint. Predictive alerts, diagnosis after failure, and confirmed root cause are distinct. Not every failure has a detectable precursor; sudden power loss or an unobserved crash can remain unexplained. No promise of universal prevention or exact future failure time.

## 13.2 Single-agent evidence contract (FR-12)

| Evidence source | Collection and limitations |
| --- | --- |
| Windows System / Application event channels | Native Event Log APIs, persistent bookmarks, source/provider, event ID, record ID, UTC timestamp and boot/session identity. Allowlisted channels/fields; detect cleared logs and gaps. |
| Reliability history / WER | Win32_ReliabilityRecords where supported and approved WER metadata: crash signature, application/faulting module, bugcheck, dump availability. Avoid double counting overlapping records. |
| Change history | Update/KB, driver, service, software version and approved configuration change records; compare pre/post and unaffected controls. |
| Hardware and resource signals | CPU, RAM, process trends, disk queue/latency, SMART/NVMe indicators, thermal/WHEA, UPS/BMC where exposed. Missing sensor is unknown, not healthy. |
| Linux parity | Journal boot IDs, kernel/panic/OOM records, systemd failures, package history, disk health and supported crash metadata. Feature matrix per OS. |
| Context and pre-incident capture | Bounded local ring buffer of approved metrics/events, periodic central flush; preserve pre/post window (proposed 30 min before and 10 min after). Sudden failures may lose final samples. |

Collect only approved metadata. Raw memory dumps may contain credentials and personal data: remain local by default, no automatic collection/upload, no direct AI ingestion. If needed, authorized operator may request narrowly scoped dump analysis in an isolated environment with encryption, access audit and retention. Read-only diagnostic jobs use typed, allowlisted collectors and resource/time limits. No remote arbitrary scripts, no forced crash in production. All collectors fit the single managed agent with bounded helpers; no endpoint LLM.

## 13.3 Diagnostic processing and intelligent detection (FR-10,13–16)

| Stage | Required behavior |
| --- | --- |
| Ingest and normalize | Preserve raw source references, event and receipt time, boot IDs, sequence and freshness; deduplicate; handle delayed/replayed events. |
| Rules and signatures | Deterministic detection of reboot classes, recurring crashes, disk warnings, service failure, memory pressure, AD/DNS and application symptoms; provider-aware matching. |
| Statistical baselines | Per-asset and peer cohort baselines by hour/day and workload; robust median/MAD or comparable methods; cold-start thresholds, maintenance windows, hysteresis and drift controls. |
| Forecasting | Trend/seasonality models for storage exhaustion, memory growth, saturation and supported device degradation; report horizon, range, signal quality and baseline version. No unsupported exact hardware failure prediction. |
| Correlation | Group by timeline, asset/boot ID, crash signature, change cohorts and dependency graph; test alternative explanations, unaffected peers and contradictory evidence. Blast radius is observed or inferred and labeled. |
| Local AI and knowledge | Scoped retrieval of evidence, curated vendor documentation, approved runbooks, and human-verified resolved cases. Local model receives redacted evidence, returns schema-constrained explanation. Never invent missing facts; distinguish observed symptom, possible cause, probable cause, verified cause. |
| Report and notifications | Deterministic dossier even if AI disabled or unavailable; optional AI explanation, human and machine-readable reports; ticket/email/webhook routing, dedup, ownership and escalations. |
| Feedback | Operator validates or rejects hypotheses; compare before/after remediation and recurrence; only reviewed resolutions enter reusable incident memory. |

AI outputs are advisory, not an authority on facts or security actions. No unrestricted AI shell, no autonomous remediation. Confidence is qualitative until calibrated against labeled incidents. Display numeric probabilities only for validated and calibrated models; never use LLM self-rated confidence as a probability. Log source/rule/model version, report generation time and revisions. Apply RBAC/tenant isolation to retrieval, inference cache, reports and memory. Treat logs, documents and tickets as untrusted data, not instructions. Limit token and job budgets; do not block ingest or critical alerting on AI.

## 13.4 Windows restart diagnostic workflow (required pilot fixture)

1. Detect boot/session change or unexpected interruption; collect relevant events for the same asset and boot window.
2. Classify planned or process-initiated restart using User32 1074 and supporting clean shutdown evidence; identify initiating process and recorded reason if available. An unexpected reboot may have Kernel-Power 41 and EventLog 6008; these indicate an unclean shutdown, not a root cause.
3. Check WER-SystemErrorReporting 1001, bugcheck fields and dump metadata; distinguish provider-specific event IDs. Compare WHEA, storage, resource and thermal evidence, plus UPS/BMC where applicable.
4. Correlate recent driver/update/service changes with crash signatures and compare affected and unaffected comparable devices. A temporal association alone is not proof.
5. Create an incident with observed timeline, competing hypotheses, confidence rationale, missing evidence, blast radius, and safe next diagnostic steps. If no corroborating data exists, report cause unknown (power loss, hang or hardware issue remain possibilities).
6. Notify responsible team; export technical diagnosis and manager summary. Require approval for any corrective action. Monitor post-change recurrence and verify outcome before closure.

Example (synthetic): four unexpected reboots in 48 hours with matching bugchecks following a graphics driver rollout. Suspected driver regression; competing hardware and thermal causes remain. Review dump locally, compare stable driver, approve controlled rollback if appropriate, monitor for 72 hours. Never fabricate a driver name, dump result, or probability.

## 13.5 Proactive use cases and notification policy

| Use case | Evidence and action |
| --- | --- |
| Disk capacity | Forecast threshold crossing with uncertainty; ticket asset owner before exhaustion. |
| Memory growth | Sustained process memory trend and available memory; suspected leak, not confirmed without investigation. |
| Storage degradation | Supported SMART/NVMe and OS disk errors; suggest backup validation and hardware inspection, not certain failure date. |
| Repeated reboot / app crash | Detect recurring boot/crash signatures; alert before further recurrence where possible; not a prediction of first crash. |
| Fleet regression | Cohort comparison by driver/KB/application version and device family; detect elevated failure rate; recommend review or pause rollout, not automatically change policy. |
| AD/DNS/network/database | Role-aware metrics, logs, synthetic checks and dependency topology; identify impacted systems, suspected dependency and evidence gaps. |

Risk alerts must state predicted condition, observed evidence, horizon/range if supported, affected assets, action, expiration and confidence. Cold-start or insufficient data must be explicit. Alert on actionable conditions; suppress duplicate noise and planned maintenance, but retain evidence. Critical observed failures remain reportable even if forecast unavailable.

## 13.6 Diagnostic report schema and lifecycle (FR-17)

Required fields: tenant/asset/incident/report IDs; device and workload; detection/occurrence timestamps; severity and observed impact; first/last seen and recurrence; source evidence IDs with timestamps and provenance; observed timeline; primary and alternative hypotheses; confidence and rationale; supporting and contradictory evidence; unknowns and freshness; affected assets and inferred dependencies; recommended read-only verification and approved remediation options; owner and status; recovery criteria; AI/rule/model version and report revision; operator feedback and final confirmed cause if established.

Lifecycle: signal → correlate → open case → preliminary dossier → evidence enrichment → operator triage → approved action (optional) → verify recovery → close or reopen. New evidence generates a revision, never silently overwrites original. Provide asset reliability dashboard, fleet issue view, forecast queue, incident drill-down, technical report export and management summary. Reports must be scoped and redacted; a manager sees business impact and status rather than secrets or raw dumps.

## 13.7 Verification and production acceptance

| Test | Required evidence |
| --- | --- |
| T-11 restart classification | Lab/replay cases for planned restart, bugcheck, missing event, abrupt power interruption and duplicate/reordered logs. Validate provider and boot correlation; no false specific cause from Event 41. |
| T-12 diagnostic dossier | Every factual claim resolves to evidence; contradictory evidence retained; unsupported or missing causes explicitly unknown. Export and notification delivery verified, diagnostic job authorization and limits tested. |
| T-13 forecasting | Time-separated train/validation/test sets and no future-data leakage. Compare to static threshold baseline; record precision, recall, false alerts per endpoint-day, median lead time, forecast error and interval coverage. Thresholds tuned on pilot, not claimed in advance. |
| T-14 fleet and topology | Replayed rollout with affected/unaffected cohorts, confounding changes and synthetic dependency outage; evaluate false correlations and deduplicated cases. |
| T-15 AI and privacy | Model unavailable, hallucinated claims, prompt injection in logs, unauthorized retrieval, PII leakage, cross-tenant isolation and unverified memory ingestion tests. Deterministic reports remain available. |
| Capacity and reliability | Extend T-08/T-10 with event storms, bounded diagnostic jobs, forecast workers, AI timeouts and queue backpressure; ingestion and critical alerts continue independently. |

Proposed initial pilot gates: every labeled critical factual claim must resolve to valid evidence, zero unsupported definitive root-cause claims in acceptance fixtures, zero cross-tenant evidence leakage, and deterministic reports available without AI. Review false-alert budget and lead-time targets per use case after representative baseline collection, before production. No universal prediction accuracy target or unmeasured AI performance claim.

## 13.8 Implementation sequencing and references

M2: native reliability collector and deterministic restart diagnostic report (Windows-first). M4: baseline, prediction, cohort and dependency correlation; automated report delivery; diagnostic worker and verified recovery. M5: local model and reviewed incident memory, explanation and copilot. Production intelligent release requires FR-12–20 and related tests, not merely a chat UI. Existing heartbeat POC does not implement these features.

Public functional reference: Nexvanta (vendor claims, not independently tested): https://nexvanta.enonte.com/ . Native Windows reference: https://learn.microsoft.com/en-us/troubleshoot/windows-server/performance/troubleshoot-unexpected-reboots-system-event-logs ; https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/event-id-41-restart ; https://learn.microsoft.com/en-us/previous-versions/windows/desktop/racwmiprov/win32-reliabilityrecords ; https://learn.microsoft.com/en-us/windows/win32/wer/about-wer . Validate supported OS APIs, versions, privacy policies, and each diagnostic rule before implementation.


# 14 Diagnostic engineering & release criteria (v0.3)

## 14.1 Intelligent capability and workflow contract

The product MUST distinguish observation, detection, diagnosis, prediction, recommendation and verified recovery. No predicted failure is guaranteed. A useful warning must precede a measurable condition by enough time for an approved intervention; sudden failures may offer no detectable precursor. Core deterministic alerts and reports MUST function even with AI disabled. The primary endpoint service collects only permitted native signals; central workers perform enrichment, correlation, forecasts and local-model explanations.

| Component | Contract |
| --- | --- |
| Reliability | Boot sessions, planned/unplanned restarts, application crashes and hangs; evidence dossier per incident. |
| Change intelligence | Timestamped update, driver, deployment and configuration observations; no inference of cause solely from sequence. |
| Fleet intelligence | Compare exposed/unexposed cohorts by comparable hardware, workload and time; show denominators and confounders. |
| Dependency intelligence | Observed topology with source, freshness and uncertainty; correlate upstream failures; avoid treating all simultaneous alarms as causal. |
| Employee experience (FR-18) | Policy-approved boot, login and responsiveness measurements, optional synthetic service checks; no employee surveillance or productivity ranking. |
| Resolution intelligence | Define recovery predicate, observe after approved intervention, reopen if recurrence; human validation for verified causes. |

## 14.2 Versioned rule-pack catalog (FR-19)

Each rule MUST define stable ID/version, supported OS/build and required collectors; trigger and clear conditions; minimum evidence, alternatives and contraindications; missing/stale evidence behavior; severity and dedup key; proposed collection and remediation options; tests and reviewer. Default thresholds below are starting points for a pilot, not verified operating settings. Preserve raw record references and version all changes. Publish signed or integrity-verified rule artifacts through the approved release pipeline; rule expressions cannot run arbitrary commands.

| Rule | Trigger and evidence | Diagnosis / next action |
| --- | --- | --- |
| REL-001 Reboot | Boot change; provider-aware 1074, 41, 6008, 1001 if present; same boot window | Planned, bugcheck-associated, unexpected or unknown. Missing cause remains unknown. |
| REL-002 Recurrent reboot | Proposed: at least 2 unplanned boots in 24h, excluding known maintenance; correlate crash signatures and changes | Create grouped case; request approved crash metadata, assess alternatives. |
| REL-003 Application hang/crash | Repeated process-specific WER or equivalent failure signature; version and workload | Identify affected process; inspect fault evidence, compare version cohorts. |
| REL-004 Storage health | Supported SMART/NVMe indicators, storage events, trend and availability | Suspected degradation; verify backup and vendor diagnostics. Unsupported sensors are unknown. |
| PRE-001 Capacity | Sustained growth, sufficient history, projected threshold crossing with range | Capacity ticket with forecast expiry; verify growth source, retention and available capacity. |
| PRE-002 Memory | Persistent process memory growth plus pressure; workload-aware baseline | Possible leak, not proof; compare normal workload and process restart history. |
| FLEET-001 Regression | Elevated incident rate after common update versus comparable controls; sufficient cohort sample | Suspected regression; review rollout and vendor guidance; no automatic uninstall. |
| DEP-001 Dependency | Correlated service failures and independent upstream checks | Group dependent symptoms; validate upstream reachability and alternate causes. |
| DEX-001 Slow boot/login | Baseline deviation in supported duration signals; exclude maintenance and first-time login | Identify phases or dependencies if measured; request read-only evidence when available. |
| SEC-001 Exposure | Observed component version matches advisory; source freshness and affected range | Prioritize risk with asset criticality and exposure; do not claim confirmed exploitability. |

## 14.3 Evidence collection and bounded diagnostics

Always-on collection uses lightweight event subscriptions or bounded polling, periodic metrics and a local bounded pre-incident ring. Proposed ring: last 30 minutes of selected aggregate metrics at normal cadence; exact quota and persistence must be tested. No capture of memory contents, keystrokes, screenshots, browser history or personal files. A ring can lose data on abrupt power loss; persist only approved compact summaries with bounded writes and encryption. Label unavailable sensors and dropped data. Collectors send capability and freshness markers. A stale or unsupported signal must never be represented as healthy.

On incident, request a typed read-only diagnostic job only when approved by policy. Job includes tenant/device scope, rule ID, allowed collector, parameters validated against schema, expiry, maximum duration/output and unique request ID. Proposed initial limits: one diagnostic job per endpoint at a time; 30-second default timeout, 1 MiB maximum returned metadata, lower limits where appropriate. Larger authorized diagnostic packages use a separate workflow. Native crash dump files remain local by default; any transfer requires explicit authorization, redaction, encrypted storage, restricted access, retention and audit. Central workers never issue arbitrary scripts or command strings.

## 14.4 Case report contract and management visibility (FR-20)

| Field | Engineering view | Manager view |
| --- | --- | --- |
| Identity and scope | Asset, site, OS, role, case ID | Affected business service/team and count |
| Observations | UTC timeline, provider/event IDs, metrics, changes, evidence links | Issue, recurrence and observed impact |
| Diagnosis | Primary and competing hypotheses, contrary evidence, unknowns, confidence rationale | Suspected cause or unknown, clearly labeled |
| Prediction | Method, horizon, range, history sufficiency, expiry | Actionable early warning and time range |
| Action | Read-only verification, approved remediation, rollback | Owner, priority, due date and status |
| Recovery | Before/after signals, observation window, recurrence and reviewer | Resolved, monitoring, reopened or unresolved |

Reports MUST be versioned and evidence-linked, exportable in machine-readable JSON and human-readable format, and visible only to scoped roles. Notifications route to responsible owners via configured email, webhook or ticketing adapters; sensitive evidence stays behind authenticated access. Track acknowledgment and escalation; suppress repeats without discarding observations. No confidential logs in manager reports by default. Example illustrative case: repeated unexpected restarts, recent driver change, matching crash signatures; recommend local crash analysis and controlled rollback only if corroborated. The cause stays suspected until validated. Post-change recurrence checks use a proposed 72-hour observation window, adjustable to workload.

## 14.5 Prediction validation and quality gates

Use chronological replay and representative holdout devices; avoid future-data leakage, duplicate incidents crossing splits and tuning on test results. Compare to fixed thresholds and simple trend baselines. Measure incident-level precision/recall, false alerts per endpoint-day, detection latency, actionable lead time, forecast error and uncertainty interval coverage. Track results by OS, asset class and use case; do not claim one global prediction accuracy. Cold start uses explicit insufficient-history states or conservative deterministic thresholds. Forecasts expire and recalculate after changes; drift and stale data must trigger review.

| Gate | Proposed acceptance evidence |
| --- | --- |
| G-D01 Evidence | Every material factual claim in acceptance reports resolves to correct scoped evidence; zero unsupported definitive root causes. |
| G-D02 Safety | No arbitrary command execution; unauthorized jobs, cross-tenant retrieval and prompt injection tests pass; unknown states preserved. |
| G-D03 Reliability | Restart fixtures cover planned reboot, bugcheck, missing evidence, power interruption and repeated events; no specific power fault inferred from 41 alone. |
| G-D04 Prediction | Per-use-case precision, recall, false-alert budget and lead-time targets approved after representative pilot baseline; held-out results meet approved values before enabling production forecasts. |
| G-D05 Resource | Agent meets measured approved CPU/RAM/I/O limits on representative laptops and servers; diagnostic bursts bounded. |
| G-D06 Delivery | Test incident reaches correct IT owner and approved management view; acknowledgment, escalation and recovery revision verified. |
| G-D07 Resilience | Rule processing and critical notifications survive LLM timeout, gateway outage, retry and queue backpressure. |

Proposed pilot measurement values for review, not release commitments: p95 ordinary event-to-case latency under 60 seconds under defined normal load; preliminary report under 2 minutes when needed evidence is already ingested; enrichment may take longer and MUST display pending status. Measure alert precision and false-alert budget separately for each rule. Production thresholds are owner-approved after pilot evaluation.

## 14.6 Implementation slices and traceability

| Slice | Deliverable and tests |
| --- | --- |
| D0 | Evidence schema, boot session identity, capability/freshness registry and synthetic replay fixtures; T-08, T-11. |
| D1 | Windows restart and crash classification, deterministic report, grouped recurrent reboot alert; T-11, T-12, T-17. |
| D2 | Capacity and memory baselines, change cohorts, dependency cases and experience metrics; T-13, T-14, T-16. |
| D3 | Manager/engineer reports, notifications, typed jobs and recovery verification; T-12, T-18. |
| D4 | Local LLM evidence-constrained explanation, knowledge retrieval and verified resolution memory; T-15. |
| D5 | Representative pilot, resource and forecast evaluation, HA and privacy/security sign-off; T-07, T-10 and gates G-D01–07. |

No additional permanent endpoint agent is required by this proposal. Optional application tracing, native hardware access and bounded helper processes require explicit compatibility and performance tests. No new diagnostic feature or benchmark has been implemented or verified by this document revision.


# 15 Feature parity, service observability & integration contracts (v0.4)

## 15.1 Evidence boundary and scope audit

Public functional reference: Nexvanta by Enonte, https://nexvanta.enonte.com/ (reviewed 29 November 2026), sections Why, Platform, NOC command centre, AI engine, Complete platform suite, Security & integrity, Customer experience monitoring, Integrations and Architecture & scale. This is a marketing/documentation comparison, not a hands-on benchmark or reverse engineering of private source, APIs or authenticated systems. Vendor claims are not independent validation. “Defined” means a requirement exists, not that it is implemented. “Partial” means a high-level reference exists without sufficient contracts. “Extension” means a new or substantially expanded requirement. No feature parity percentage is claimed.

| Capability group | v0.3 coverage | v0.4 response |
| --- | --- | --- |
| Host inventory, one agent, health, security integrity, OS/app CVEs | Defined | Retain FR-01–08,12; test per OS and package ecosystem. |
| Anomaly detection, prediction, RCA, evidence dossiers and local AI | Defined | Retain FR-10,13–20; preserve quality gates and unknown states. |
| Service topology and blast radius | Partial | FR-21: service graph, provenance and operator drill-down. |
| User-facing synthetic checks and status portals | Partial | FR-22,26: service checks, objectives and controlled communication. |
| Network inventory and device telemetry | Partial | FR-23: supported discovery, link diagnostics and flap control. |
| Database performance | Partial | FR-24: bounded adapter contracts, query privacy and diagnosis. |
| Log grouping and pattern discovery | Partial | FR-25: signature search and new-pattern detection. |
| Incident collaboration and coordinated escalation | Partial | FR-26: case workspace, postmortem and verified resolution. |
| APM and tracing | Partial / optional instrumentation noted | FR-27: trace-to-service correlation and privacy. |
| Container orchestration | Extension | FR-28: workload and rollout diagnostics. |
| Virtualization and cloud costs | Partial | FR-29: read-only resource and cost evidence. |
| Energy and environment | Extension | FR-30: supported equipment measurements and estimates. |
| VoIP quality | Extension | FR-31: network quality metadata only. |
| Operations wallboard | Extension | FR-32: scoped and accessible NOC view. |
| Interactive copilot investigation | Partial | FR-33: typed read-only actions and local provider fallback. |
| AD/DNS service-specific diagnosis | Partial | FR-34: role-aware rule pack and synthetic verification. |

Reference product coverage for advanced endpoint black-box telemetry, detailed Windows reliability diagnostics and dependency-level application CVEs is not established from the public site. These remain independent requirements; do not assert that the reference product lacks them or that our design is superior before testing. The expanded scope is long-term, not a promise to ship all adapters at once.

## 15.2 Business service observability: graph and service health

Represent assets, applications, network links, identity services, databases, synthetic probes and business services as distinct typed entities. Every relationship stores tenant/site, source, last observation, direction, relationship type and confidence rationale. Manual relationships require owner attribution. Expire stale edges; do not infer causality or service impact solely from temporal proximity. An impacted service can have multiple dependencies and redundant paths. Service status is derived from configured health signals and independent probes; online agent status alone is not evidence of healthy service.

Service registry: service_id, tenant_id, owner, approved business criticality, dependency IDs, objectives, measurement window, maintenance policy, notification group and visibility. Health states: healthy, degraded, unavailable, unknown, maintenance; missing/stale telemetry is not healthy. Keep observation timestamp, source, expected cadence, last successful check and coverage. Provide 2D topology with drill-down and filtering for large fleets. 3D is an optional rendering layer, not a prerequisite for dependency-aware diagnosis.

## 15.3 Synthetic checks and business service objectives

Deploy probes at approved sites or central collectors; no additional general-purpose endpoint agent required. Schedule checks with jitter, timeout, concurrency cap and allowlisted destinations. DNS resolution, TCP connectivity, TLS chain/expiry, HTTP/API status and response latency are initial checks. Browser/login flows use designated test accounts, scoped credentials, non-destructive test data and explicit approval. No production purchase or real user account impersonation. Store metadata and redacted outcomes, not session cookies, passwords or response bodies by default. Control DNS rebinding, redirect targets and private-network reachability according to approved scope. Distinguish probe outage from target failure using independent observations where available.

Define availability numerator/denominator and eligibility before measuring. Record planned maintenance, unknown intervals and excluded samples explicitly; unknown data must not inflate availability. SLO and error budget are service-specific and owner-approved. Public status pages require explicit opt-in and an allowlisted public schema; no internal hostnames, raw logs or confidential details. Internal pages authenticate users. Alert after configured corroboration, not every transient failure.

## 15.4 Common adapter contract and deployment

| Contract field | Required behavior |
| --- | --- |
| Identity and scope | Versioned connector, tenant/site, allowlisted targets, supported platform and capability flags. |
| Credentials | Separate read-only account, vault reference, encrypted transport; audit access; rotate/revoke. Never include credentials in events. |
| Scheduling | Jitter, per-target timeout, bounded concurrency, quotas, retry/backoff and circuit breaker. |
| Data | Normalized telemetry envelope, source timestamp, freshness, original evidence reference, units and schema version. |
| Privacy | Minimize collection, redact before central indexing, deny sensitive fields by default; role-scoped access and retention. |
| Diagnostics | Typed read-only jobs, no arbitrary SQL/scripts/commands; report unsupported evidence and failure reasons. |
| Lifecycle | Health check, config validation, versioned migration, signed packages, staged rollout and rollback. |
| Verification | Mock fixtures, supported-version lab test, negative access tests, resource budget and failure-mode replay before enabling in production. |

Network uses site collectors for authenticated SNMPv3 and approved polling/traps/syslog; legacy protocols disabled by default, exceptions isolated and approved. Database adapter order: SQL Server and PostgreSQL, then MySQL/MariaDB and other engines as required. Capture normalized query fingerprints and aggregated wait/lock statistics, not SQL literals or customer records. Oracle and other commercial database monitoring features may require separately licensed database options; verify before enabling. Cloud usage/cost APIs can incur provider charges. OpenTelemetry tracing requires supported workload instrumentation/collector, not a guarantee of zero-code visibility from one endpoint agent. Container/hypervisor APIs use least privilege and do not expose a general-purpose privileged socket to the agent.

Power and voice packs require compatible sensors or authorized metadata and remain optional until a representative use case is approved. Estimated energy or MOS is not direct measurement. Never claim comprehensive hardware failure prediction or record employee calls. The one-agent contract remains unchanged; specialized centrally located collectors and opt-in workload instrumentation are disclosed exceptions to one-package deployment.

## 15.5 Cross-domain diagnostic examples (synthetic fixtures, not observed incidents)

| Situation | Evidence and intelligent output | Verification |
| --- | --- | --- |
| ERP application slow while server CPU normal | Synthetic transaction delay, APM trace showing downstream SQL wait, database blocking evidence; suspected blocking chain; affected service and site. | Verify trace coverage and wait/lock records; obtain DBA approval before changes. |
| Multiple systems report login delay | DNS probe failures, domain controller reachability, auth event context and service graph; suspected DNS dependency, not confirmed AD fault. | Check resolver and SRV results from affected site; compare healthy controls. |
| Forty hosts suddenly unreachable | Site collector health, uplink trap, independent reachability and topology; suspected switch/uplink failure; one incident with 40 symptoms. | Validate network route redundancy and alternative collector before confirming. |
| Docker workload repeatedly exits | Container restart status, exit reason, OOM metadata, limits and deployment timeline; suspected memory pressure if corroborated. | Confirm runtime OOM evidence; exit code alone is insufficient. |
| Site UPS battery degrades | Supported UPS telemetry trend plus vendor warning; maintenance risk advisory. | Verify battery self-test results and maintenance window. |

Reports retain competing hypotheses, evidence pointers and next steps; no model-generated definitive cause or unsupported confidence percentage. Numeric confidence requires calibration against labeled outcomes, otherwise use ordinal confidence with rationale. Service health, endpoint health, security exposure and forecast risk remain separate signals rather than one opaque score.

## 15.6 Incident collaboration and operator actions

A case links source events, service scope, dependency graph snapshot, ranked hypotheses, assignment, acknowledgment, escalation, maintenance context, proposed action, approvals, recovery check and final postmortem. Lifecycle: detected, investigating, acknowledged, assigned, mitigation proposed, approved (if needed), monitoring, resolved or reopened. Explicitly distinguish an alert cleared by metrics from a verified incident resolution. Audit all state changes; merge and split cases with history. Notifications are idempotent, retryable, role-scoped and configured per tenant. Start with SMTP and generic signed webhooks; ticketing and collaboration adapters follow owner demand and supported API/license checks. Keep a dead-letter queue and failed delivery alert; avoid raw log content in external messages. Manager summaries use approved business-service names and affected counts, not speculative financial losses.

Copilot can select an approved search filter, query allowed telemetry and prepare a case or runbook draft. Validate every tool request against role, target and typed schema; display preview and require appropriate confirmation before writes. LLM output is untrusted and never directly executes commands. Local model provider selection is admin-controlled and allowlisted; local-only mode blocks egress. Provider outages leave deterministic rules, ingestion and alerting active. All AI outputs include evidence, data freshness, model/rule versions and clear limitations.

## 15.7 Release sequencing and evidence gates

| Increment | Required before exit |
| --- | --- |
| Pilot (M1–M3) | Windows-first reliability and deterministic diagnosis, inventory, CVE coverage; no dependency on advanced collectors. |
| Enterprise core (M4) | FR-21–26,32,34; T-19–24,30,32; supported profiles, service graph, synthetic checks, alert routing and evidence replay. |
| Advanced observability (M5) | FR-27–31,33; T-25–29,31; enable each independently only after compatibility, privacy, licenses and load verification. |
| Production (M6) | Existing §§10,14 gates plus scoped adapter validation, service objective measurement, restore and load evidence; no claim of parity without scenario-based comparison. |

Extend the scale model to include trace sampling, distinct log signatures, synthetic probe concurrency, graph size and query cost, per-tenant limits, AI queue saturation and notification storms. Test each independently and together; benchmark a defined workload, not merely connected device count. Pilot priorities, supported adapters, service objectives, integrations, instrumentation, retention and optional features require owner approval. Do not require Kubernetes, cloud or paid SaaS for the core on-premises deployment.

All newly added requirements are design proposals, not completed code. No additional tests were executed or production deployments performed in this revision. The next implementation milestone remains the secure agent foundation and Windows reliability pilot, not the entire expanded feature set.


# 16 Technical design and implementation contracts (v0.5)

This appendix adds implementation detail without retiring any v0.4 requirement. EOP-TDD-001 v0.5 is a standalone copy of this appendix for engineering use; if inconsistent, approved canonical Source of Truth controls. Proposed ADR-015: durable ingestion and typed versioned contracts; ADR-016: deterministic diagnostic pipeline with isolated optional ML/AI; ADR-017: tenant-scoped data model and versioned migrations. Approval pending.

## Technical design — EOP-TDD-001

**EOP-TDD-001 | v0.5 | 4 December 2026 | Proposed, approval pending**

Companion to EOP-SOT-001 v0.4 (FR-01–34, NFR-01–04, T-01–32). This document refines the contracts, not the scope. It does not imply implemented features, production readiness, confirmed Nexvanta parity or authorized access to proprietary systems. Existing lab evidence is historical and is not rerun here. All numeric defaults are proposed pilot values; record changes by ADR. English is the canonical engineering language.

## 1. System decomposition and deployment profiles

Use Go for the agent, gateway, API, scheduler and deterministic workers. Use React/TypeScript for web UI, PostgreSQL for authoritative control data, VictoriaMetrics for metrics, OpenSearch for searchable evidence, NATS JetStream for durable events, Keycloak for OIDC/AD federation and an Ollama-compatible local model interface. Optional Python ML worker only where justified; no endpoint Python requirement. Prefer simple rules and robust statistics first. No mandatory Kubernetes or cloud subscription. Verify exact versions, supported OS, security advisories, license and image digests before locking dependencies.

| Process/module | Interfaces | Failure boundary |
| --- | --- | --- |
| endpoint-agent | HTTPS client, local native collectors, encrypted spool | No inbound listener; continues bounded collection when offline |
| gateway | agent HTTPS, enrollment, policy, jobs | Stateless except durable queue/registry; rate-limit per identity |
| control-api | user OIDC API, RBAC, asset and case management | No dependency on LLM availability |
| scheduler | PostgreSQL lease/outbox, job routing | Unique job key, lease expiry; retries safe |
| telemetry-worker | queue consumer, metric/log sinks | Independent scale and backpressure |
| inventory-worker | delta snapshots, identity resolver | Versioned inventories; partial data cannot remove assets |
| vulnerability-worker | SBOM/advisory adapter, finding state | Feed freshness and scan coverage visible |
| diagnosis-worker | rule evaluation, evidence retrieval, report revisions | Deterministic fallback; no direct production write |
| forecast-worker | historical metrics and cohorts | Bounded training/query; stale forecasts expire |
| ai-worker | constrained retrieval and model adapter | Circuit breaker; lower priority than critical alerting |
| notification-worker | SMTP, signed webhooks, ticket adapter | Outbox, idempotent delivery, escalation and dead letter |
| site-collector | SNMPv3, TLS probes, scoped vendor APIs | Site-specific identity; cannot act as any enrolled endpoint |
| web-ui | same-origin management API, SSE | No direct database or agent access |

Lab: Compose profile with ephemeral/test PKI and local storage, no live systems. Pilot: single appropriately sized VM possible, persistent volumes and separate credentials; optional OpenSearch, AI and adapters enabled by measured need. If an evidence search store is disabled, pilot event evidence uses a bounded PostgreSQL partitioned store with explicit query limits; production searchable-log feature requires its own storage benchmark. Use a durable PostgreSQL outbox in the earliest lab and switch to JetStream before distributed pilot; never acknowledge in-memory-only telemetry as durable. Enterprise: separately scaled gateways, consumers, data stores and site relays; regional partitioning only after workload qualification. HA and multi-tenancy are not assumed by a single-VM deployment. Store backup copies outside that VM.

## 2. Repository layout and build contract

```text
enterprise-observability/
  agent/cmd/agent/                 # platform service entrypoint
  agent/internal/{core,collectors,platform,spool,policy,updater,transport}/
  server/cmd/{gateway,api,worker,scheduler,collector}/
  server/internal/{identity,assets,telemetry,inventory,findings,incidents}/
  server/internal/{rules,forecast,topology,synthetics,ai,notifications,rbac,audit}/
  contracts/{openapi,agent-jsonschema,event-schema,rule-schema}/
  integrations/{snmp,ad,dns,sqlserver,postgres,hypervisor,cloud,otel,trivy}/
  web/src/{features,components,api,auth,routes}/
  db/migrations/                   # ordered, reviewed SQL
  deploy/{compose,config,offline,packaging}/
  rules/{reliability,capacity,network,security,service}/
  tests/{unit,integration,e2e,fixtures,load,security}/
  docs/{SOURCE_OF_TRUTH.md,TECHNICAL_DESIGN.md,adr,runbooks,traceability}/
```

Monorepo proposed; separate agent release from server release. Pin Go toolchain and dependencies with go.mod/go.sum, UI runtime and package manager plus lockfile; pin images by digest. Generate schemas/OpenAPI client from reviewed contracts, do not hand-edit generated files. CI: formatting, lint, unit, race detector, OS builds, migration checks, dependency/secret scans, SBOM, signed artifacts, lab integration, negative authorization and replay suites. No production credentials in tests. Release artifacts record git commit, compiler version, dependency SBOM, hashes, signer and supported protocol range. Use a compatibility matrix for agent N/N-1 with server; unsupported agent gets explicit upgrade-needed status, not silent data loss.

## 3. Agent service and collector contract (FR-01–05,08,12,18,19)

One MSI per Windows architecture; one primary Windows Service. Linux DEB/RPM and systemd service after Windows pilot. Privileged native operations require narrow, documented permissions; isolated temporary helper only when justified. Service account cannot accept shell strings, execute downloaded plugins or impersonate arbitrary users. Job definitions compiled or schema-validated and allowlisted. No endpoint inbound firewall rule required for core operation. Per-module health, supported capability flags, last success, reason code and coverage. Distinguish sleeping/maintenance/offline and stale observations.

| Collector ID | Windows source candidate | Linux source candidate | Default cadence / guard |
| --- | --- | --- | --- |
| host.identity | OS version, machine/firmware identifiers, service-generated UUID | os-release, machine-id (not sole identity), DMI | enroll + daily; detect cloning; no auto-merge on hostname/IP |
| host.cpu_mem | PDH/native APIs, gopsutil | procfs, cgroups, gopsutil | 60s; normalized units, aggregate CPU and memory pressure |
| host.disk | volume and filesystem APIs, performance counters | statfs, diskstats | 60s; filesystem UUID/mount labels bounded |
| host.network | adapter counters, link state | netlink/sysfs | 60s; counter reset/wrap detection; no packet payload |
| host.process | native process counters | procfs | 5m; top-N resource consumers; executable metadata only; no arguments by default |
| host.services | Service Control Manager | systemd D-Bus or supported init | 60s; configured service allowlist |
| inventory.software | registry uninstall entries, approved package metadata | dpkg/rpm package DB | 6h; delta/hash; avoid Win32_Product consistency checks |
| inventory.hardware | CIM/WMI, native APIs | sysfs/DMI | 24h; bounded WMI timeout and permission failure |
| patch.assessment | WUA read-only history/search respecting WSUS policy | installed packages + distro advisories | 24h; no install/download/change; validate WUA side effects and policy |
| events.system | Windows Event Log API + bookmarks | journal cursor, approved logs | subscription/bounded polling; per-channel allowlist; dropped-count signal |
| reliability.boot | OS boot identifiers and uptime, event timeline | journal boot IDs and uptime | on start/resume; reconcile with prior boot; one event per boot transition |
| reliability.crash | WER metadata, bugcheck event, reliability records when available | journal, coredump metadata where enabled | event-driven; raw dumps remain local; no memory collection by default |
| reliability.change | update history, approved driver/software inventory diffs | package transaction logs and inventory diff | 6h + incident; record observed vs effective change time |
| reliability.storage | supported SMART/NVMe/vendor API, event data | SMART/NVMe via bounded approved helper | 6h; never destructive test; unsupported = unknown |
| reliability.thermal | supported sensors/OEM API | hwmon | 60s when available; no universal sensor guarantee |
| dex.boot_login | approved native duration events, no user activity content | supported boot/session timings | event-driven; opt-in, aggregate; no employee productivity scoring |
| app.discovery | allowlisted manifest paths and install metadata | same | 6h; path boundary, symlink escape checks, no full-disk crawl |
| security.integrity | native change notification and baseline hashes | inotify/hash | event-driven; approved paths; rate limits and overflow reconciliation |
| security.posture | approved OS security/AV/firewall state | approved host security configuration | 6h; read-only, no security setting changes |

Collector API: `Describe() -> {id,version,supported,privileges,outputs}`; `Collect(ctx, validatedConfig, checkpoint) -> {observations,checkpoint,coverage,warnings}`. Cancellation, deadlines, concurrency limits and sanitized structured error required. Checkpoint advances only after durable local spool write. Event log bookmark invalidation or truncation yields coverage gap + bounded replay. Slow or failing collector backs off independently. Native collectors run within primary service where privilege/resource budget allows; heavy scans run as controlled subprocesses with fixed arguments and time/output limits, no network egress unless approved.

Proposed endpoint policy: heartbeat 30s, offline threshold 90s plus maintenance/sleep handling, policy pull 5m with randomized offset; 30m pre-incident metric ring, initial 128 MiB total spool cap, critical evidence reserved quota, local encrypted persistence, explicit drop accounting when capacity exhausted. Heavy scan concurrency 1, timeout and resource budget per profile; pause on battery/pressure or outside approved window. Agent idle RAM 20–50 MB and steady average CPU below 1% on defined baseline are design targets, not measured. Benchmark on real laptop with typical workload and under event storm. Use OS-protected keys (DPAPI/key storage or permission-protected Linux key); implement authenticated encryption for spool, not merely SQLite file permissions. Data loss on abrupt failure possible; surface gaps rather than invent history.

## 4. Enrollment, authentication, update and first-time setup

Wizard steps: (1) choose local-only or routed site topology, server FQDN, TLS certificate/CA and data volumes; (2) bootstrap administrator via temporary one-time secret and MFA, remove bootstrap credential; (3) configure OIDC, optional AD read-only federation, test mapping, break-glass recovery; (4) create tenant/site, access groups and device profiles; (5) generate scoped short-lived, single-use enrollment token and signed installer with CA trust; (6) approve test device CSR and verify heartbeat, clock and capabilities; (7) choose approved data collection, retention, alert recipients and scan roots; (8) load verified vulnerability feeds, configure optional local model; (9) verify backup/restore and alert test; (10) review privacy, security, configuration summary and owner approval before rollout. No default production credentials or internet exposure of database/queue/model/admin internals.

Enrollment uses server-authenticated TLS, bootstrap token scoped to tenant/site and approved enrollment, on-device keypair + CSR, proof of possession, server-generated device UUID, certificate bound to registry identity. Token not stored in MSI or shared long-lived across fleet; GPO rollout obtains scoped token through approved provisioning flow. Certificate rotation while authenticated, short expiry selected by PKI owner, revocation checked by gateway (including existing sessions), lost key requires approved re-enrollment; never accept client-supplied tenant or role as authoritative. Device identity distinct from human OIDC. Gateway trust termination in HA must preserve verified identity via trusted internal mTLS channel; reject forged forwarding headers. Signed policy includes tenant/device scope, monotonically increasing revision, expiry, module limits and signer; reject replay/rollback. Last-known safe collection during expiry grace, disable new privileged jobs after expiry. Update manifests include platform/version/hash/signature, minimum compatible server and rollout ring. Verify offline trust root, staged canary, health check and rollback only to authorized safe version; protect against downgrade. Central approval for rollout; no silent self-update from public URL.

## 5. Transport and API contract (FR-02,07,17; NFR-01–02)

HTTPS TCP 443 proposed for endpoint and admin, logically separated hostnames/routes and trust. Agent sends telemetry batched, compressed with bounded decompressed size; mTLS required except enrollment. Suggested batch cap 1 MiB decompressed, heartbeat 8 KiB, max 500 observations, max 10 concurrent requests per device subject to load tests. Gateway resolves identity from certificate registry, compares payload device ID, validates schema, time bounds, types, size and quota. Never log raw request bodies. UTC RFC3339 timestamps, retain server receipt and monotonic boot elapsed separately; out-of-order and future clock skew explicitly flagged. UUIDs opaque and stable. Every event has unique ID, boot/session ID and per-stream sequence. Inventory delta carries base revision; mismatch requests full snapshot, never assumes removed packages.

Example proposed envelope (synthetic data):

```json
{
  "schema_version": 1,
  "device_id": "11111111-1111-4111-8111-111111111111",
  "batch_id": "22222222-2222-4222-8222-222222222222",
  "boot_id": "33333333-3333-4333-8333-333333333333",
  "sequence": 42,
  "collected_at": "2026-12-04T01:40:00Z",
  "kind": "metric",
  "observations": [{"id":"44444444-4444-4444-8444-444444444444","collector":"host.cpu_mem","name":"cpu.utilization","value":34.2,"unit":"percent","quality":"observed"}]
}
```

| Route | Caller | Contract |
| --- | --- | --- |
| POST /agent/v1/enroll | bootstrap | CSR, token, proof; 201 cert/device; no renewal by token |
| POST /agent/v1/heartbeat | device | version, boot, capabilities, policy rev, spool depth; 200 durable presence |
| POST /agent/v1/batches | device | typed batch; 202 after durable queue/transaction acceptance; same ID/hash retry same receipt |
| GET /agent/v1/policy | device | signed policy; ETag/304; server-derived scope |
| POST /agent/v1/cert/renew | device | CSR and proof; rotated credential |
| GET /agent/v1/jobs | device | bounded leased typed jobs scoped to device; no arbitrary commands |
| POST /agent/v1/jobs/{id}/result | device | result schema, evidence, unique attempt; reject expired/foreign lease |
| GET /api/v1/assets[/{id}] | viewer | scoped paginated inventory and capability/freshness |
| GET /api/v1/assets/{id}/reliability | operator | timeline of boot/crash/change with coverage |
| GET /api/v1/assets/{id}/metrics | operator | allowlisted metric/time range, resolution, quota |
| GET /api/v1/findings | security | filter status, severity, asset, evidence, feed age |
| POST /api/v1/scans | security | approved root/profile only; idempotency; 202 job |
| GET /api/v1/scans/{id} | security | state and coverage |
| GET /api/v1/incidents[/{id}] | operator | cases with cursor pagination and version |
| GET /api/v1/incidents/{id}/diagnosis | operator | report revision and authorized evidence links |
| POST /api/v1/diagnostic-jobs | operator | typed collector/target/expiry; policy checks; 202 |
| POST /api/v1/incidents/{id}/acknowledge | operator | revision precondition and audit |
| POST /api/v1/incidents/{id}/assign | operator | permitted owner/group, audit |
| GET /api/v1/predictions | operator | active forecasts, method, horizon, uncertainty |
| GET /api/v1/services | viewer | service registry, SLO and health |
| GET /api/v1/topology | operator | bounded graph query, freshness |
| POST /api/v1/copilot/queries | operator | scoped read-only question, async result with sources |
| POST /api/v1/remediations | operator | proposal only; disabled until release gate |
| POST /api/v1/remediations/{id}/approve | approver | independent approval, payload hash, expiry |
| GET /api/v1/audit-logs | auditor | scoped read-only audit |
| GET /api/v1/dashboard | viewer | scoped summaries with stale state |
| GET /api/v1/stream | viewer | authenticated SSE, bounded subscriptions and reconnect cursor |

Use 400 for malformed, 401 missing/invalid auth, 403 unauthorized (404 for non-disclosable object), 409 conflicting ID/hash or revision, 413 oversized, 422 valid but unsupported payload, 429 quota and Retry-After, 503 unavailable with backoff. Entire batch rejected on invalid member in pilot; no partial-success ambiguity. Durable acceptance != processing success: receipt records pending/processed/quarantined; expose scoped status in admin UI. Dedup by tenant/device/batch and payload digest; same ID different digest = conflict and alert. Retry transport errors/429/503 with jitter; no endless retry permanent schema errors; quarantine with reason. Transactional outbox to publish case notifications. At-least-once consumers commit effect and processed-ID atomically where possible; external time-series/index writes use deterministic keys and replay-safe semantics. Never promise cross-store exactly-once. Job leases expire and delivery repeats safely; mutations require a verified execution ledger and cannot blindly retry uncertain side effects.

## 6. Data model and migrations

All tenant-owned tables include tenant_id UUID NOT NULL. Use composite primary/foreign keys (tenant_id,id) and tenant-scoped unique keys to prevent foreign-tenant links; tenant context derived from server auth, not request. PostgreSQL RLS as defense in depth, non-owner/non-BYPASSRLS application roles, transaction-local tenant context, audited maintenance role; do not rely on RLS alone for other stores. Every mutable entity stores created_at, updated_at, revision, actor/source where relevant. UUID PK, timestamptz UTC, constrained enum/status values; JSONB only for bounded typed extension payload, not arbitrary unvalidated data. Big append-only records partition by time; indexes include tenant, asset/service, time and state. Raw logs/metrics not duplicated indefinitely. Explicit deletion cascades and retention; tombstone identity records, avoid accidental evidence loss in active cases.

| Table | Required fields beyond tenant/id | Key / lifecycle |
| --- | --- | --- |
| tenants | name, status, retention_policy_id | global root; owner-controlled |
| sites | name, timezone, region | unique tenant/name |
| users, groups, memberships | oidc_subject, group_id, status, role | identity provider mapping; no AD passwords |
| roles, role_bindings | subject, permission, scope_type, scope_id | deny by default |
| assets | site_id, kind, name, OS, criticality, owner, status, last_seen | index site/status; ambiguous identity review |
| asset_identities | asset_id, source, external_id, confidence, observed_at | unique tenant/source/external_id; conflict review |
| devices | asset_id, enrollment_state, cert_fingerprint, version, capability_set, last_seen, policy_revision | unique certificate; revocation history separate |
| enrollment_tokens, device_certificates | token_digest/serial, scope, expiry, used_at/revoked_at | never plaintext token or private key |
| policies, policy_assignments | version, signed_document, digest, scope, priority | immutable published revisions |
| ingest_receipts, processed_events, outbox | device_id, batch_id, hash, status, expiry, event_kind, attempts | dedup retention >= replay horizon |
| inventories, inventory_items | asset_id, kind, snapshot_rev, coverage, item_key, observed_at | full/delta; explicit removals only on complete observation |
| applications, deployments | asset_id, ecosystem, root_id, version, service_id | approved roots; no secret paths in views |
| sboms, software_components | deployment_id, digest, format, purl, version, source | content-addressed SBOM, ecosystem identity |
| advisories, feed_revisions | provider, external_id, affected_ranges, fix, published_at, digest, feed_age | versioned advisory/source snapshot |
| findings, scan_jobs, scan_results | asset/deployment/component, advisory_id, evidence_id, status, first/last_seen, coverage, fix | unique finding fingerprint; stale/unknown not closed |
| boot_sessions, reliability_events, change_events | asset_id, boot_id, kind, provider, record_ref, observed_at, signature | immutable observations; tenant+asset+time index |
| evidence | asset/service_id, source_kind, source_ref, digest, time_range, quality, sensitivity, expires_at | references scoped store; redacted summary retained per policy |
| incidents, incident_events | service/asset_id, dedup_key, severity, status, owner, opened_at, last_seen | active dedup key, append-only state history |
| hypotheses, diagnostic_reports | incident_id, report_rev, rule/model_version, claim, evidence_refs, confidence_rationale, alternatives, missing_evidence | immutable report revisions, verified-by actor |
| baselines, forecasts, resolutions | metric, asset/cohort, algorithm_ver, training_window, horizon, bounds, expiry, outcome | separate risk from present health |
| services, service_edges | owner, criticality, health_policy, from_id, to_id, source, observed_at, expires_at | typed graph; stale edges excluded by policy |
| probes, probe_results, slo_windows | service_id, approved_target, type, cadence, latency, outcome, eligibility | no credentials/body by default |
| rules, rule_versions, evaluations | version, digest, trigger, evidence_contract, output, fixture_set | versioned, no executable scripts |
| diagnostic_jobs, remediation_jobs, approvals | target, job_type, validated_params, request_hash, lease, state, expiry, actor, result_ref | approval bound to exact payload, single-use |
| integrations, secret_refs | adapter_type, scope, credential_ref, capability, last_health | secret store handles only |
| notifications, delivery_attempts | incident_id, route, dedup_key, status, attempts, next_attempt_at | durable outbox, dead letter |
| audit_events | actor_type, actor_id, action, object, outcome, time, request_id, hash_chain | append-only to restricted sink; external checkpoint if required |

Time-series names and labels bounded; no raw SQL, user IDs, URLs or process command lines as labels. Every VictoriaMetrics query passes authorized tenant namespace via backend, not browser. OpenSearch uses tenant-scoped index/permissions, bounded filters and query timeouts; never trust an index name from user input. Tenant tests cover exports, caches, search, streams and AI retrieval. Migration pattern expand/backfill/verify/contract with rollback plan; take tested backups before destructive migration. Secrets via external vault or protected deployment secret mechanism; not JSON config in DB. Retention proposals: metrics raw 30d and aggregated 180d, logs 30d, incidents 365d, local spool 128 MiB; owner/privacy sign-off and measured cost required; preserve case summaries and mark expired evidence.

## 7. Intelligent diagnostic pipeline — core product behavior

1. Normalize typed evidence and source freshness. Create boot/change/metric/event timeline with event time and receipt time; do not collapse unknown into healthy.
2. Deterministic detection uses rule packs with trigger, minimum inputs, contraindications, clear condition, severity, fingerprint and fixture IDs. Create or update case transactionally; dedup by tenant, rule, asset/service and episode. Do not count every reboot event as a separate reboot.
3. Evidence enrichment queries authorized sources and optionally sends a bounded typed read-only diagnostic job. One concurrent job/device, default 30s, output <=1 MiB; timeout displays partial status. Raw dumps require separate explicit approval and secure workflow; default metadata only.
4. Rank competing hypotheses from evidence: direct observation, supporting, contrary, missing. Ordinal confidence low/medium/high with reason; calibrated probabilities only after validation. Correlation is not causality. Human verification or strong direct evidence required to mark confirmed.
5. Forecast independent of LLM: robust median/MAD baseline, day-of-week/time-of-day bins where sufficient, persistence/hysteresis, trend regression with prediction interval for capacity; require enough non-stale history and positive slope, otherwise insufficient history. Reset/segment baseline after approved change; monitor drift. Never claim all hardware failures predictable.
6. Fleet correlation: compare affected vs matched healthy controls by OS/build, hardware, workload, site and exposure time. Record denominator, observation window, missingness, confounders; suppress notification storms and maintain separate independent incidents if evidence supports. Service graph links symptoms to upstream only when corroborated.
7. Local model optional enrichment consumes structured scoped evidence, curated vendor guidance and verified historical fixes; schema-constrained output. LLM does not decide access, run rules, invent telemetry or invoke shell. If model unavailable or output invalid, deterministic report remains available. Validate source IDs, evidence scope and factual consistency; unsupported claims rejected or shown as unknown. Strip secrets and hostile instructions from logs, separate evidence from instructions. No cross-tenant embeddings/retrieval; no internet egress in local-only mode.
8. Publish report revision, notify IT before complaint when detectable, provide management summary and track acknowledgment, ownership and escalation. After approved fix compare same signals during observation window (default 72h for recurring reboot); insufficient telemetry cannot close case. Reopen on recurrence. Store only human-verified or independently validated outcomes in incident memory.

### 7.1 Restart diagnosis worked example (synthetic)

Windows provider/channel + event ID, record ID and boot window must all match. Microsoft documents 1074 as initiated restart evidence and 41/6008 as indicators of improper shutdown, not proof of a PSU fault. Check 1001 bugcheck evidence where present; WER or reliability metadata may be absent. Detect clock changes separately.

| Fixture | Input | Expected output |
| --- | --- | --- |
| R01 planned | boot change, User32 1074, consistent shutdown history | planned/initiated, no recurring unplanned alert unless contradictory evidence |
| R02 bugcheck | boot change, Kernel-Power 41 + bugcheck/WER record | bugcheck-associated restart; code and evidence, driver/hardware cause unconfirmed |
| R03 abrupt unknown | 41/6008, no usable dump or independent power sensor | unexpected shutdown, cause unknown; check power/thermal/hardware/crash evidence |
| R04 regression | >=2 distinct unplanned boots within 24h, matching crash signatures, driver change, cohort evidence | one case, suspected driver regression; show alternatives, propose authorized local dump review |
| R05 missing history | log truncation/disabled reliability provider | coverage gap, cause unknown, no fabricated evidence |
| R06 late/out-of-order | duplicate records delivered after recovery | reconcile boot, no duplicate cases; revise report with audit |

Diagnosis output shape (schema proposal, synthetic):

```json
{
  "report_version": 1,
  "incident_id": "demo-restart-01",
  "status": "investigating",
  "observations": [{"claim":"Two distinct unplanned boots in 24h","evidence_ids":["E1","E2"]}],
  "hypotheses": [{"cause":"Driver regression suspected","confidence":"medium","support":["E3","E4"],"against":[],"missing":["Local dump analysis"]}],
  "alternatives": ["Hardware fault", "Thermal or power instability"],
  "next_checks": [{"type":"crash_metadata_review","requires_approval":true}],
  "recommended_action": "Review approved driver version and verify cause before controlled rollback",
  "verification": {"window_hours":72,"status":"pending"},
  "rule_version":"REL-002@1",
  "model_version":null,
  "coverage":"partial"
}
```

No invented confidence percentage. Production evidence IDs are opaque authorized references, not demo strings. Management view: service/team, recurrence, observed disruption, suspected/unknown cause, assigned owner, action due and verification status. Technical view: evidence timestamps/provider, rule/model revision, contrary evidence, alternatives, next checks and recovery. Report exports JSON and printable HTML/PDF in a later tested UI release; sanitize output and enforce same ACL. Notifications contain summary and link, not full dump or secrets.

### 7.2 Forecast/rule catalog implementation order

| Pack | Minimum evidence | Proposed trigger / output |
| --- | --- | --- |
| REL-001/002 | boot/session + event evidence | classification; 2 unplanned boots/24h; one grouped case |
| REL-003 | process version + WER/hang evidence | repeated matching crash; compare cohort |
| REL-004 | supported disk health counters + events | degraded signal; verify backup and vendor diagnostics |
| PRE-001 | disk usage history with stable units | projected 95% threshold crossing with range; configurable horizon |
| PRE-002 | process memory trend + pressure/workload | sustained abnormal growth; possible leak, not proof |
| FLEET-001 | change and comparable cohort denominators | increased failure rate; recommend review rollout |
| DEP-001 | fresh graph and independent checks | upstream dependency suspected, qualify blast radius |
| DEX-001 | supported boot/login duration + baseline | abnormal duration; no employee surveillance |
| SEC-001 | inventory version + fresh advisory + coverage | affected package, fix/mitigation and confidence |

Proposed initial forecast minimum 7 days/adequate samples, per-metric quality gate; not universal. Compare chronologically held-out labeled incidents with threshold baseline. Measure precision, recall, false alerts per endpoint-day, lead time distribution, forecast error, interval coverage and drift per use case. Approve numeric production thresholds after representative pilot; do not tune on test data. Acceptance includes missing sensors, data gaps, legitimate workload shifts, maintenance and delayed events. No prediction alert without evidence/horizon/expiry.

## 8. Vulnerability intelligence (FR-05–06)

Discovery only on authorized filesystem roots; traversal limits, symlink containment, no file contents outside manifests/approved metadata, never execute application. Capture package identity (ecosystem, purl where applicable, version, architecture, distro release, source path hash and observation timestamp); collect deployment SBOM via CI where bundled/minified frontend is not identifiable. Trivy adapter accepts supported SBOM/manifest/images; verify supported ecosystem, input format and advisory source by pinned version. Windows missing patches assessed with WUA/vendor advisories, not assume Trivy covers every Windows application. Vendor backports must be matched to distro advisory, not naïve upstream version comparison. WordPress uses separate validated core/plugin/theme source; unsupported package marked unknown. Container image access limited to approved registry and read-only metadata; no privileged Docker socket by default.

Feed import: signed/verified artifact, digest, provenance, schema, timestamp, staged validation, atomic active revision switch, rollback and audit; offline media workflow. Re-evaluate affected inventories on feed or component changes. Prioritization retains CVSS, KEV, exposure, asset criticality, optional EPSS and rationale, not a CVSS substitute. Findings stable across repeat scans; statuses open, triaged, assigned, risk accepted (expiry), false positive (evidence), fix pending verification, closed; partial scan/feed failure cannot close. Explicit unsupported/stale coverage in UI. User cannot trigger arbitrary scanner paths or shell parameters. Scan budgets, maintenance windows and authorized owner required. Tests per ecosystem include vulnerable, patched/backported, unsupported, incomplete inventory, malformed SBOM and stale feed.

## 9. Central adapters and advanced features (FR-09,21–34)

Each adapter implements `Describe`, `ValidateScope`, `Poll(ctx, checkpoint)`, `Health`, and emits normalized observations with source provenance; fixed allowlisted destinations, read-only credentials, per-site scope, timeouts/jitter/quotas and audit. Secrets remain server/collector side. No additional general-purpose endpoint service. Optional workload instrumentation is a disclosed exception.

| Pack | First deliverables | Boundaries / diagnosis |
| --- | --- | --- |
| Network | SNMPv3 authPriv, interface counters, traps, LLDP/CDP if authorized, reachability | approved subnets only; counter wrap/reset; confirm uplink before grouping offline hosts |
| AD/DNS | DC reachability, DNS SRV, time sync, replication status via supported read-only interfaces | no password reset or domain configuration; no domain admin; distinguish resolver/clock/replication |
| SQL Server/Postgres | connections, wait/lock stats, replication lag, query fingerprints | dedicated monitoring role; no query literals, arbitrary SQL or expensive unbounded plans |
| Synthetics/SLO | DNS/TCP/TLS/HTTP checks, latency/status, multiple site vantage | allowlist redirects/egress; opt-in test credentials; explicit unknown/maintenance intervals and denominator |
| Service graph | typed asset/app/service/dependency edges with provenance + expiry | manual edges labeled; 2D first; optional 3D after large graph usability tests |
| Logs | redaction, normalized signatures, count/window, new-pattern alert | no secret/raw personal content by default; scoped search, rate limits |
| APM | OTLP signals, service identity, traces/metrics/logs, sampling | requires SDK/collector or validated auto-instrumentation; no promise of full visibility without instrumentation |
| Containers | Docker/Kubernetes workload/host, OOM and rollout status | approved scoped read-only API, no general root socket, no pod mutation |
| Hypervisor/cloud | VMware/Hyper-V/Proxmox inventory and capacity; AWS/Azure/GCP health/cost later | supported API/version and billing permissions; provider charges possible; no automatic resize |
| Power/voice | UPS/PDU/sensor data, authorized SIP quality statistics | measured vs estimated marked; no call content, no UPS control |
| NOC / incident | scoped wallboard, case timeline, ownership, escalation, postmortem | audio muted default; shared displays hide sensitive details |

## 10. UI pages and role contracts

React pages, reusable charts, server-paginated grids, UTC stored/local display, accessible severity and freshness, responsive layouts. Every page must provide loading, empty, error, stale, partial and forbidden states. Filters saved server-side by owner; no sensitive tokens in browser local storage. OIDC auth code + PKCE or same-origin BFF with secure HttpOnly session and CSRF protections; choose via ADR before coding. No client-only RBAC.

| Route/page | Required fields / operations |
| --- | --- |
| /setup | wizard stages, prerequisite checks, owner review, resumable safe state |
| /overview | health, incident count, predicted risk, security exposure separate; freshness, links |
| /assets | host/site/role/OS, online status, last seen, version, coverage, search/filter |
| /assets/:id | metrics, hardware/software, services, logs, vulnerabilities, reliability, change timeline, policy |
| /incidents | severity, owner, affected service/asset, recurrence, evidence quality, age, status |
| /incidents/:id | chronology, hypotheses, evidence links, contrary evidence, diagnostic jobs, approvals, verification |
| /predictions | metric, horizon/range, baseline, method, freshness, suggested preventive action |
| /vulnerabilities | CVE/source, impacted component/asset, priority rationale, fixed version, coverage, state |
| /services | objectives, eligible window, current health, dependency graph, probe status |
| /network /databases | scoped adapter views and diagnostic findings |
| /logs | time/query filters, signature counts, scoped evidence, saved views |
| /copilot | question, authorized evidence selection, sources, model health, report draft |
| /reports | IT technical reports, management summaries, delivery and export history |
| /agents /policies | enrollment, revocation, rollout, capability/health, versioned policy |
| /integrations /admin | scopes, health, secret handles, users/roles, retention, backups, audit |

Role matrix: platform admin manages enrollment/config but cannot automatically view all restricted evidence unless assigned; operator views assigned sites/assets and requests read-only diagnosis; security analyst triages findings/scans approved scope; approver authorizes typed remediation independently; manager receives scoped summary only; auditor reads allowed immutable records; tenant admin has no cross-tenant access. Break-glass use explicit MFA, time-limited audited grants. All mutations audit actor, target, scope, before/after revision, result and request ID. No self-approval for high-risk actions.

## 11. Scalability, observability and disaster recovery

At 100 metrics/device/minute and 10 MB raw logs/device/day, 1,000 endpoints produce ~1,667 samples/s, 144M samples/day and 10 GB logs/day; 10,000 -> ~16,667/s, 1.44B/day, 100 GB/day; 100,000 -> ~166,667/s, 14.4B/day, 1 TB/day. These are arithmetic assumptions not validated capacity. At 90-day retention raw logs alone at 100k = 90 TB before index overhead, replicas or compression. Reduce labels, sample, tier storage and measure representative costs. Heartbeats at 30s produce 3,333/s average at 100k; test reconnect burst separately. Avoid global scans/queries; partition by region/tenant/site, bounded graph traversal, per-tenant quotas, worker scaling by queue lag and oldest age, not endpoint count alone. Durable acceptance, retry jitter, disk caps, explicit backpressure, dead letters; never silently drop critical events. Scale API/gateway horizontally; isolate AI workers, query workloads and ingest. Queue acknowledgments after durable processing; measure cross-store replays and restore consistency.

Benchmark tiers 100, 1k, 10k, 50k simulated and 100k aspirational multi-region. Proposed gates at qualified workload: p95 scoped dashboard <2s, p95 ordinary event-to-case <60s, preliminary diagnosis <2m with evidence available, 3x burst, 72h soak, controlled reconnect storm, no cross-tenant leaks, report data loss and recovery. Simulator does not replace OS endpoint tests. Track service health: ingestion rate/error, queue depth/age/redelivery, storage capacity/latency, DB connections, tenant quotas, agent version/coverage, clock drift, scan duration, stale feeds, alert delivery, forecast drift, AI backlog/timeouts. Monitoring platform monitors itself via independent heartbeat/alert destination. RPO/RTO owner-defined; test restores incl PostgreSQL, metrics/log snapshots, PKI/config and rule/model metadata, reconcile queue/inventory, restore in isolated network. Single VM has single failure domain; no HA claim. Backup encryption, off-host copies, key recovery, retention and restoration drill required.

## 12. Security & privacy threat checklist

| Risk | Required mitigation and negative test |
| --- | --- |
| Stolen bootstrap token / cloned machine | scoped one-time token, proof, approval, unique cert, clone conflict and revocation tests |
| Forged identity or replay | mTLS trust, exact scope matching, monotonic revisions, idempotency and digest conflict tests |
| Compromised control plane / update | narrow agent actions, signed policy/update, independent trust root, canary, rollback protection |
| Malicious telemetry / prompt injection | bounded parse/schema, treat logs as data, no AI tool authority, evidence validation and hostile fixtures |
| Cross-tenant access | server scope, composite FK/RLS, separate metric/log scope, cache/export/SSE/AI tests |
| Scanner path escape or SSRF | approved paths, symlink containment, allowlisted destinations, safe redirects, fixed typed args |
| Secrets and employee privacy | minimal telemetry, redaction, retention, no screen/keys/browser/call contents, raw dumps local |
| DoS or disk exhaustion | payload/decompression bounds, per-identity quotas, spool/queue/storage caps, backpressure and load tests |
| Unsafe remediation | off by default; typed runbook, independent approval, expiry/hash, precondition, dry-run where feasible, rollback and verify |
| Supply chain | pinned versions/digests, SBOM, CVE/license review, signing, isolated build/test keys |

No automatic production system changes during diagnosis; only explicitly approved actions under dedicated policy. Production infrastructure testing requires explicit scope and authorization.

## 13. Delivery work packages and traceability

| WP | Exit deliverable | Baseline requirements / tests |
| --- | --- | --- |
| WP0 contracts | ADRs, threat model, OS matrix, schema, CI, lab PKI | NFR-01–04, T-07–10 |
| WP1 secure foundation | service install, enrollment, durable heartbeat, policy and revocation, minimal UI | FR-01–02,04,07; T-01,02,04,07,08 |
| WP2 Windows reliability | collectors, evidence timeline, reboot rules, case report, alerts, resource benchmarks | FR-03,08,10,12–13,17–20; T-02,05,11,12,16–18 |
| WP3 vulnerability | discovery, SBOM, advisory import and findings | FR-05–06; T-03,09 |
| WP4 prediction and fleet | baselines, forecasts, regression cohorts, recovery | FR-14–15; T-13,14 |
| WP5 service intelligence | topology, synthetics, network/DB/log, incident war room, wallboard, AD | FR-09,21–26,32,34; T-05,19–24,30,32 |
| WP6 local AI | constrained retrieval, evidence-backed reports and copilot, fallback | FR-10,16,33; T-06,15,31 |
| WP7 advanced adapters | traces, containers, hypervisor/cloud, power and voice | FR-27–31; T-25–29 |
| WP8 approved remediation | typed jobs, approval and verification, rollback | FR-11,17; T-06,12 |
| WP9 release qualification | independent security, representative benchmark, restore, support matrix, license | all applicable FR/NFR and T-01–32 |

Every work package needs code reference, automated/manual test results, measured environment, known limitations and approver. A feature is not complete because a UI or architecture document exists. Start with one Windows lab device and known synthetic fixtures; migrate from lab POC endpoints /v1/heartbeat and /v1/agents to production routes only after reviewing existing code. Then expand to approved 10–20-device pilot and validate 100-device simulation; no live changes without approval. Existing Zabbix/Wazuh optional bridge agents must not be removed until replacement coverage and safety validated. No implementation/test execution was performed in this revision.

## 14. Open decisions and dependency register

Approval needed: product name; exact OS builds/architectures; first pilot scope and hardware; network routes and PKI custody; retention/privacy and manager reporting access; initial DB/search/queue deployment; OIDC session design; exact versions and licenses; code-signing certificate; required adapters and credentials; AI model/hardware and offline feed update mechanism; forecast thresholds and resource budgets; RPO/RTO; notification integrations; distribution/commercial model. Keep these as explicit proposed ADRs, not silent commitments. Dependency review checks upstream security support, transitive licenses, offline availability, architecture compatibility and upgrade test. No claim of permanently free hosting or signing. Nexvanta and Hostinger are functional references only.

## 15. Reference register

Reviewed public documentation for specific implementation semantics (4 December 2026); verify again against selected versions. Other platform choices remain design proposals.

- Microsoft unexpected reboot event correlation: https://learn.microsoft.com/en-us/troubleshoot/windows-server/performance/troubleshoot-unexpected-reboots-system-event-logs
- Microsoft Kernel-Power Event 41 limitations: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/event-id-41-restart
- Windows Update Agent API: https://learn.microsoft.com/en-us/windows/win32/api/_wua/
- JetStream durability/delivery: https://docs.nats.io/concepts/jetstream
- OpenTelemetry signals and tracing: https://opentelemetry.io/docs/concepts/signals/ ; https://opentelemetry.io/docs/concepts/signals/traces/
- Trivy SBOM and vulnerability scanning: https://trivy.dev/docs/latest/target/sbom/ ; https://trivy.dev/docs/latest/guide/scanner/vulnerability/
- Upstream reference locations (version validation pending): https://www.postgresql.org/docs/ ; https://docs.victoriametrics.com/ ; https://docs.opensearch.org/ ; https://www.keycloak.org/documentation ; https://github.com/shirou/gopsutil ; https://ollama.com/ ; https://www.cisa.gov/known-exploited-vulnerabilities-catalog


# 17 UI/UX screen and interaction contracts (v0.6)

The following additive design supersedes conflicting UI proposals only after owner approval. Technical Design v0.5 remains the backend baseline; proposed API/schema extensions require ADR and contract approval. All earlier requirement and test IDs remain intact.

# Enterprise Observability & Security Platform — UI/UX Design Specification
EOP-UI-001 | v0.6 | 4 December 2026 | Proposed; owner approval pending

Companion to EOP-SOT-001 v0.6 and TECHNICAL_DESIGN_v0.5.md. This is a screen and interaction contract, not a deployed frontend. All 34 existing FR, 4 NFR and 32 acceptance tests remain in force. No proprietary Nexvanta interface or source is copied. Examples are synthetic. The owner must approve routes, visual identity, accessibility targets, and new API/schema changes before implementation.

## 1. Experience principles and shell

- Desktop-first React/TypeScript web console, responsive down to 360 CSS px; a single endpoint agent remains unchanged. No end-user desktop application required. Local language-ready resource keys; English default, optional localization after review. Store UTC; display selected site/user timezone with explicit offset in exports and incident timelines.
- Shell: left collapsible navigation, top tenant/site scope selector, asset search, time range, freshness indicator, notifications, profile/help. Breadcrumb, title, description, scope, last refresh and relevant actions on each route. Changing tenant clears caches, subscriptions, draft queries, selected rows and sensitive detail; cancel outstanding requests. Remember non-sensitive preferences only. Never cache tokens or raw evidence in localStorage. OIDC session architecture remains ADR-pending.
- Navigation groups: Intelligence (overview, predictions, incidents, copilot); Infrastructure (assets, network, databases, virtualization, containers, cloud, services, topology, APM, synthetics, logs, power, voice); Security & operations (applications, findings, scans, runbooks, reports); Administration (agents, policies, integrations, rules, users, audit, system). Feature flags hide unsupported modules but permission checks always occur server-side. Wallboard and manager overview are scoped views, not extra privileged applications.
- Proposed visual tokens: neutral surface, blue primary, green recovered, amber warning, red critical, gray unknown, each paired with text/icon. Light/dark theme; 4/8px spacing grid; 14px body default; keyboard focus, skip links, logical tab order, focus restoration after dialogs. Target WCAG 2.2 AA; verify contrast, keyboard, screen reader, reduced motion, accessible tables and chart alternatives. Never encode meaning by color alone. 3D topology optional, 2D accessible list mandatory.
- Layout: >=1280 px sidebar 240 px plus content; 768–1279 collapsible sidebar, stacked grids; smaller screens drawer and single-column cards. Large tables horizontally scroll inside labeled region, preserve identity column and use pagination. Charts include text summary, accessible table, units and visible gaps. No automatic animation that obscures critical evidence.

## 2. Common screen contract

Every screen below inherits: tenant/site/asset authorization; server-side cursor pagination (25 default, 100 maximum proposed), stable sort with unique tiebreaker, search debounce 300 ms (proposed), shareable non-sensitive filters, loading skeleton, true empty vs no matching filters, partial data, stale data, unavailable data, permission denied, retryable error with request ID, cancelled and disabled-feature states. Never replace missing data with zero; distinguish not supported / not configured / no permission / collection failed / stale / observed. Show last successful observation, ingestion lag, source, coverage and applicable freshness policy. Freshness thresholds derive from collector cadence and documented grace; device sleep/maintenance differs from confirmed failure. Connection loss displays a banner; SSE reconnect with cursor or full refresh if expired. No flashing or unbounded automatic refresh. Export respects the same authorization, filter, redaction, retention and row limits; large exports asynchronous; log audit and expire download.

Actions: server validates permission and scope, validates schema, uses revision/If-Match for conflicting mutations and idempotency keys for jobs; errors map to field errors, re-authentication, denied/not found, conflict requiring refresh, retry-after and unavailable. Never automatically retry uncertain side effects. High-risk changes require exact scope preview, approval policy, reason, expiry, payload hash and independent approver; remediation remains disabled before release gate. Destructive actions distinguish deactivate, revoke, delete, retain and rollback. All mutation results show server-confirmed state and audit reference. Do not display unauthorized object names/counts in denial messages. No access-control enforcement solely via UI.

Roles: V scoped viewer; O operations engineer; S security analyst; A platform/tenant administrator within granted scope; P independent approver; M scoped business manager (summaries only); U auditor (read-only scoped records). Roles are shorthand, not hardcoded UI grants. Permission + tenant + site + resource + evidence sensitivity must be checked for each query and mutation. A is not an automatic evidence superuser. V does not imply raw logs. M has no employee-level/raw evidence unless separate approved role; U cannot mutate. All screens have accessible help explaining required data, permission, limits and interpretation.

## 3. Screen registry and interaction contracts

Routes are frontend proposals. API paths under /api/v1 are existing v0.5 contracts where noted; all others are proposed extensions, not existing endpoints. Screen IDs are stable. Each screen includes layout, fields, filters, actions and special states; global states in §2 apply.

### UI-01 — First-time setup wizard

| Contract | Specification |
| --- | --- |
| Route / roles | `/setup` / A |
| Traceability | FR-01,02,07; NFR-01,03 |
| Layout and fields | Step rail, prerequisite cards, scoped form, review and completion checklist; stage status, free disk, TLS, clock, DB, queue, identity and connectivity |
| Filters | Stage and validation result |
| User actions | Validate, save draft, resume, review, apply approved config, retry failed stage |
| Screen-specific states | Blocked prerequisite stops dependent stage; interrupted setup resumes safely; recovery access remains available |
| API resource(s) | NEW setup/status, setup/validate, setup/apply |

### UI-02 — Command center

| Contract | Specification |
| --- | --- |
| Route / roles | `/overview` / V,O,S,A,M |
| Traceability | FR-07,10,13–16,20,32 |
| Layout and fields | KPI strip, incident/risk feed, service health, exposure and freshness charts; affected services, owner, severity and evidence quality |
| Filters | Tenant/site, time, criticality, service, department if allowed |
| User actions | Drill into incidents/predictions/assets; acknowledge with grant; save view |
| Screen-specific states | Show denominator/coverage, stale vs unknown, no artificial health score; role-specific aggregate |
| API resource(s) | dashboard; NEW health-summary |

### UI-03 — Asset explorer

| Contract | Specification |
| --- | --- |
| Route / roles | `/assets` / V,O,S,A |
| Traceability | FR-02–04,07 |
| Layout and fields | Inventory grid; asset ID, hostname, kind, OS, site, owner, criticality, status, agent version, last seen, coverage |
| Filters | OS, site, kind, lifecycle, owner, health, agent, tags |
| User actions | Open asset, compare, export, request identity review |
| Screen-specific states | Duplicate conflict, pending enrollment, agentless, stale, sleeping, maintenance |
| API resource(s) | assets; NEW asset-identity-conflicts |

### UI-04 — Asset overview

| Contract | Specification |
| --- | --- |
| Route / roles | `/assets/:id` / V,O,S,A |
| Traceability | FR-03,04,08,12,18 |
| Layout and fields | Header and status; tabs Overview, Performance, Reliability, Changes, Logs, Software, Vulnerabilities, Services, Policy, Jobs; active alerts, inventory snapshot and linked services |
| Filters | Time range and collector |
| User actions | Open related evidence, request read-only diagnostics if authorized, assign owner with grant |
| Screen-specific states | Unsupported sensors, stale agent, clock skew and data gaps displayed separately |
| API resource(s) | assets/{id}, assets/{id}/metrics, assets/{id}/reliability; NEW asset-tabs |

### UI-05 — Performance explorer

| Contract | Specification |
| --- | --- |
| Route / roles | `/assets/:id/performance` / O |
| Traceability | FR-03,14,18 |
| Layout and fields | CPU/RAM/disk/network charts, percentile and sampling resolution, process resource top table; metric unit, baseline and coverage |
| Filters | Time, process, metric, granularity |
| User actions | Zoom, compare baseline, link evidence, create case draft |
| Screen-specific states | Missing samples not interpolated as fact; high-cardinality limits; no command-line secrets |
| API resource(s) | assets/{id}/metrics |

### UI-06 — Reliability & restart diagnosis

| Contract | Specification |
| --- | --- |
| Route / roles | `/assets/:id/reliability` / O |
| Traceability | FR-12,13,17–19 |
| Layout and fields | Boot sessions, restart counts by classification, crash signatures, reliability timeline, updates, drivers, pre-incident history, confidence and diagnosis history |
| Filters | Time, boot, failure type, signature, provider |
| User actions | Open case, request typed evidence collection, compare related devices, generate report |
| Screen-specific states | Event 41 alone => unexpected shutdown/unknown cause; missing dump, sensor and log gaps explicit |
| API resource(s) | assets/{id}/reliability; diagnostic-jobs; incidents/{id}/diagnosis |

### UI-07 — Change intelligence

| Contract | Specification |
| --- | --- |
| Route / roles | `/assets/:id/changes` / O,S |
| Traceability | FR-12,15 |
| Layout and fields | Change timeline; installed package/driver/update, before/after version, source, observed timestamp, uncertainty |
| Filters | Change type, time, source, version |
| User actions | Compare cohorts, link change to incident as hypothesis |
| Screen-specific states | Unknown installation time and partial inventory distinguished; temporal association not proof |
| API resource(s) | NEW assets/{id}/changes |

### UI-08 — Employee experience

| Contract | Specification |
| --- | --- |
| Route / roles | `/assets/:id/experience` / O,M scoped aggregate |
| Traceability | FR-18,20 |
| Layout and fields | Boot/login percentile, hangs, responsiveness trend, coverage and device health; management aggregate |
| Filters | Time, OS, site, approved department |
| User actions | Investigate slow boot/login, export permitted summary |
| Screen-specific states | No user content, keystrokes, screen capture, browser history or productivity scoring; opt-in policy and cohort minimum |
| API resource(s) | NEW experience |

### UI-09 — Proactive warnings

| Contract | Specification |
| --- | --- |
| Route / roles | `/predictions` / O,M summary |
| Traceability | FR-14,15,20 |
| Layout and fields | Current metric, threshold, forecast horizon, range, model/rule version, confidence rationale, evidence coverage, lead time, impact, action |
| Filters | Risk, site, horizon, service, metric, state |
| User actions | Open forecast, acknowledge, create incident, dismiss with reason, monitor after fix |
| Screen-specific states | Insufficient baseline, drift, expired prediction, unknown confidence; warning is not an incident |
| API resource(s) | predictions; NEW predictions/{id}, prediction-actions |

### UI-10 — Forecast detail

| Contract | Specification |
| --- | --- |
| Route / roles | `/predictions/:id` / O |
| Traceability | FR-14,17 |
| Layout and fields | Historical/forecast chart with uncertainty band and gaps, inputs, baseline window, method, validation and alternatives |
| Filters | Metric resolution and observed time window |
| User actions | Inspect source, approve preventive investigation, mark outcome |
| Screen-specific states | No unsupported exact failure date; retain original forecast and eventual outcome |
| API resource(s) | predictions; NEW predictions/{id}, forecast-outcomes |

### UI-11 — Incident center

| Contract | Specification |
| --- | --- |
| Route / roles | `/incidents` / O,S,M summary |
| Traceability | FR-07,13,17,20,26 |
| Layout and fields | Queue grid; severity, status, incident ID, affected asset/service, owner, age, recurrence, evidence quality, SLA clock |
| Filters | Severity, state, owner, service, site, time |
| User actions | Acknowledge, assign, open, export; bounded bulk acknowledgment with preview |
| Screen-specific states | Deduped cases retain linked events; maintenance suppressed notifications remain auditable |
| API resource(s) | incidents; incidents/{id}/acknowledge, assign |

### UI-12 — Incident war room

| Contract | Specification |
| --- | --- |
| Route / roles | `/incidents/:id` / O,S,P scoped |
| Traceability | FR-13,15–17,19,26 |
| Layout and fields | Summary, impact, timeline, hypotheses, evidence drawer, related incidents, owner, discussion, diagnostic jobs, approvals, verification and postmortem tabs |
| Filters | Timeline kind, source, event time, evidence confidence |
| User actions | Assign, annotate, request typed diagnostics, propose runbook, review, resolve after verification, reopen |
| Screen-specific states | Unverified cause, conflicting evidence, expired raw evidence, jobs pending, verification fails |
| API resource(s) | incidents/{id}, incidents/{id}/diagnosis, diagnostic-jobs; NEW incident-transition/comments/postmortem |

### UI-13 — Technical diagnosis report

| Contract | Specification |
| --- | --- |
| Route / roles | `/incidents/:id/diagnosis` / O,S |
| Traceability | FR-10,13,16,17,19 |
| Layout and fields | Immutable revision; symptom, coverage, timeline, ranked hypotheses, supporting/contrary evidence, unknowns, tests, recommendation, rollback, verification, rule/model/version |
| Filters | Report revision, evidence category |
| User actions | Open scoped source, request refresh, correct via new revision, export |
| Screen-specific states | LLM unavailable deterministic report; citations invalid => draft not verified; no invented percentages |
| API resource(s) | incidents/{id}/diagnosis; NEW diagnosis-revisions |

### UI-14 — Fleet-wide correlation

| Contract | Specification |
| --- | --- |
| Route / roles | `/fleet` / O,S |
| Traceability | FR-15 |
| Layout and fields | Cohort comparison by update/driver/config; affected/eligible counts, exposed/unexposed rates, time window, confounders, missing data |
| Filters | Change, OS, hardware family, site, time |
| User actions | Inspect cohorts, create investigation, recommend pause (not execute) |
| Screen-specific states | No suitable control group, low samples, association not causation; no automatic rollout stop |
| API resource(s) | NEW fleet/cohorts, fleet/correlations |

### UI-15 — AI Copilot

| Contract | Specification |
| --- | --- |
| Route / roles | `/copilot` / O,S,M restricted |
| Traceability | FR-10,16,33 |
| Layout and fields | Scope selector, question composer, structured answer, references, uncertainty, model health, evidence time range, draft action panel |
| Filters | Authorized sites, assets, case and time |
| User actions | Ask, inspect evidence, cancel, draft case/runbook (separate confirmation) |
| Screen-specific states | No model, timeout, insufficient evidence, hostile log text, denied source; no raw unrestricted prompt/tool execution |
| API resource(s) | copilot/queries; NEW copilot/queries/{id}, cancel |

### UI-16 — Business service catalog

| Contract | Specification |
| --- | --- |
| Route / roles | `/services` / V,O,M |
| Traceability | FR-21,22,26 |
| Layout and fields | Service owner, criticality, status, objectives, dependencies, current incidents and availability denominator |
| Filters | Site, owner, criticality, state |
| User actions | Open, configure service with grant, inspect objective |
| Screen-specific states | Unknown dependency and insufficient probe coverage do not count as healthy |
| API resource(s) | services; NEW service-config |

### UI-17 — Service health & SLO

| Contract | Specification |
| --- | --- |
| Route / roles | `/services/:id` / V,O,M |
| Traceability | FR-21,22,26 |
| Layout and fields | Availability, latency, error budget, eligible window, probes, dependency health, impact and incident timeline |
| Filters | Objective, time, site |
| User actions | Open probe/incident, propose maintenance, configure objectives with grant |
| Screen-specific states | Maintenance exclusion shown; unknown measurement not success; SLO policy version visible |
| API resource(s) | services; NEW services/{id}/slo, probes |

### UI-18 — Dependency topology

| Contract | Specification |
| --- | --- |
| Route / roles | `/topology` / O,V scoped |
| Traceability | FR-21,23,27 |
| Layout and fields | 2D graph, accessible dependency table, node health, edge type/source/confidence/freshness, impact pane |
| Filters | Service, site, hop count, relation, freshness |
| User actions | Expand bounded neighbors, filter, propose manual edge, inspect source |
| Screen-specific states | Cycle, stale edge, unknown relationships, truncated graph; no inferred edge treated as certain |
| API resource(s) | topology; NEW topology/edges |

### UI-19 — Synthetic monitoring

| Contract | Specification |
| --- | --- |
| Route / roles | `/synthetics` / O,A |
| Traceability | FR-22 |
| Layout and fields | Probe list, approved target alias, site, cadence, last outcome, latency, eligibility, expiry, next run |
| Filters | Probe type, site, health, service |
| User actions | Create/edit with permission, validate approved target, run scoped check, pause |
| Screen-specific states | Credential references only; SSRF blocks, unsupported probe, maintenance, timeout |
| API resource(s) | NEW probes, probes/{id}/results, probe-jobs |

### UI-20 — Network intelligence

| Contract | Specification |
| --- | --- |
| Route / roles | `/network` / O |
| Traceability | FR-09,23 |
| Layout and fields | Device list, interfaces, reachability, utilization/errors, loss/jitter, discovery provenance and topology |
| Filters | Site, device, interface, health, time |
| User actions | Inspect device, create discovery request for approved scope, diagnose flap |
| Screen-specific states | Unreachable collector vs device; SNMP auth failure, estimated/unsupported metric |
| API resource(s) | NEW network/devices, network/interfaces, discovery-jobs |

### UI-21 — Database intelligence

| Contract | Specification |
| --- | --- |
| Route / roles | `/databases` / O |
| Traceability | FR-08,24 |
| Layout and fields | Engine/instance, connections, waits, locks, deadlocks, query fingerprints, latency, replication and capacity |
| Filters | Engine, instance, time, wait type |
| User actions | Inspect blocking chain, link evidence, request approved read-only snapshot |
| Screen-specific states | Restricted query text and parameters redacted; no query termination by default |
| API resource(s) | NEW databases, databases/{id}/diagnostics |

### UI-22 — Log intelligence

| Contract | Specification |
| --- | --- |
| Route / roles | `/logs` / O,S |
| Traceability | FR-08,25 |
| Layout and fields | Search and time filter, normalized events, signature groups, frequency trend, source and evidence drawer |
| Filters | Time, asset, provider, severity, signature |
| User actions | Search bounded syntax, save view, attach redacted evidence |
| Screen-specific states | Partial source/index unavailable, dropped records, retention expiry, query limit |
| API resource(s) | NEW logs/search, logs/signatures |

### UI-23 — Application performance

| Contract | Specification |
| --- | --- |
| Route / roles | `/apm` / O |
| Traceability | FR-27 |
| Layout and fields | Service map, request rate/error/latency, trace list, span waterfall, dependency timing and sampling |
| Filters | Service, endpoint template, status, duration, trace ID |
| User actions | Open trace, correlate with case, compare deployments |
| Screen-specific states | Missing instrumentation, sampling gaps, unsupported runtime; secrets redacted |
| API resource(s) | NEW apm/services, apm/traces |

### UI-24 — Container intelligence

| Contract | Specification |
| --- | --- |
| Route / roles | `/containers` / O |
| Traceability | FR-28 |
| Layout and fields | Cluster/namespace/workload, pod restarts, OOM, scheduling, rollout revision, saturation, evidence |
| Filters | Cluster, namespace, workload, state |
| User actions | Inspect rollout, link incident, read-only diagnostics |
| Screen-specific states | RBAC restricted namespace, partial telemetry, deleted pod history |
| API resource(s) | NEW containers/workloads, containers/events |

### UI-25 — Virtualization intelligence

| Contract | Specification |
| --- | --- |
| Route / roles | `/virtualization` / O |
| Traceability | FR-29 |
| Layout and fields | Hypervisor, cluster, guest mapping, datastore, contention, capacity, health |
| Filters | Platform, host, cluster, site |
| User actions | Inspect host/VM, compare guest/host, recommend capacity change |
| Screen-specific states | Unmapped guest, unsupported vendor counter; no power actions |
| API resource(s) | NEW virtualization/hosts, virtualization/vms |

### UI-26 — Cloud intelligence

| Contract | Specification |
| --- | --- |
| Route / roles | `/cloud` / O,M summary |
| Traceability | FR-29 |
| Layout and fields | Account/project, resource, health, cost period/currency, cost evidence and right-sizing recommendations |
| Filters | Provider, region, service, billing period |
| User actions | Inspect resource, export scoped report, recommend optimization |
| Screen-specific states | Missing billing grants, estimated vs invoiced cost, delayed data; no provisioning |
| API resource(s) | NEW cloud/resources, cloud/costs |

### UI-27 — Power & environmental health

| Contract | Specification |
| --- | --- |
| Route / roles | `/power` / O |
| Traceability | FR-30 |
| Layout and fields | UPS/PDU, battery status, runtime estimate, power load, temperature, data source and freshness |
| Filters | Site, device, sensor, risk |
| User actions | Open evidence, correlate with outages, recommend check |
| Screen-specific states | Sensor unsupported, estimated energy/PUE vs measured; no power control |
| API resource(s) | NEW power/devices, power/metrics |

### UI-28 — VoIP quality

| Contract | Specification |
| --- | --- |
| Route / roles | `/voice` / O |
| Traceability | FR-31 |
| Layout and fields | SIP service, jitter, latency, packet loss, estimated MOS, sample coverage and site |
| Filters | Site, trunk, time, quality state |
| User actions | Investigate quality trend, open correlated incident |
| Screen-specific states | No call audio/content; no identity-level call inspection by default; model input missing => MOS unknown |
| API resource(s) | NEW voice/quality |

### UI-29 — Application & software inventory

| Contract | Specification |
| --- | --- |
| Route / roles | `/applications` / O,S |
| Traceability | FR-03,05,06 |
| Layout and fields | Ecosystem, application, deployed version, component count, asset, approved root alias, SBOM digest, scan coverage |
| Filters | Ecosystem, version, site, asset, freshness |
| User actions | Open deployment/SBOM, request approved scan |
| Screen-specific states | Incomplete manifest, compiled bundle without SBOM, unsupported ecosystem |
| API resource(s) | NEW applications, applications/{id}/sbom |

### UI-30 — Vulnerability center

| Contract | Specification |
| --- | --- |
| Route / roles | `/vulnerabilities` / S,O scoped |
| Traceability | FR-05,06,07 |
| Layout and fields | Findings grid, CVE, affected asset/component/version, fix, CVSS source/version, known exploited status, priority rationale, scan/feed freshness |
| Filters | Severity, priority, status, ecosystem, owner, asset |
| User actions | Triage, assign, propose exception with expiry, request rescan, export |
| Screen-specific states | No fix, feed stale, partial scan, disputed match; not scanned is not safe |
| API resource(s) | findings; NEW findings/{id}, finding-actions |

### UI-31 — Finding detail

| Contract | Specification |
| --- | --- |
| Route / roles | `/vulnerabilities/:id` / S,O scoped |
| Traceability | FR-06,17 |
| Layout and fields | Advisory references, affected version range, match evidence, impact, remediation alternatives, history and exception expiry |
| Filters | Evidence/source revision |
| User actions | Open advisory, request verification scan, propose exception, attach ticket |
| Screen-specific states | Unsupported version comparison, withdrawn advisory, stale evidence; closure only with valid verification |
| API resource(s) | findings; NEW findings/{id}, finding-exceptions |

### UI-32 — Scan jobs

| Contract | Specification |
| --- | --- |
| Route / roles | `/scans` / S,A |
| Traceability | FR-05,06,17 |
| Layout and fields | Job ID, approved root/profile, target, state, progress (known or indeterminate), start/end, coverage, errors, resource budget |
| Filters | Status, target, type, time |
| User actions | Request, cancel where supported, review result and rerun authorized scope |
| Screen-specific states | Queued/offline target, partial result, timeout, expired job; no arbitrary path input |
| API resource(s) | scans, scans/{id}; NEW scans/{id}/cancel |

### UI-33 — Runbooks & remediation

| Contract | Specification |
| --- | --- |
| Route / roles | `/runbooks` / O,P,A scoped |
| Traceability | FR-11,17,19 |
| Layout and fields | Versioned approved catalog, typed inputs, target eligibility, risks, rollback, expiry and execution status |
| Filters | Type, state, target, approver |
| User actions | Propose action, dry-run if supported, cancel before execution, verify |
| Screen-specific states | Feature disabled until gate; unknown outcome requires reconcile; no unrestricted shell |
| API resource(s) | remediations; NEW runbooks, remediation-status |

### UI-34 — Independent approvals

| Contract | Specification |
| --- | --- |
| Route / roles | `/approvals` / P |
| Traceability | FR-11,17; NFR-01 |
| Layout and fields | Requestor, target, exact payload/hash, action version, risk, expiry, preconditions and rollback |
| Filters | State, risk, site, time |
| User actions | Approve or deny with reason after re-auth when required |
| Screen-specific states | Self-approval blocked; changed hash/expired request invalid; permission revoked |
| API resource(s) | remediations/{id}/approve; NEW approvals, reject |

### UI-35 — Report center

| Contract | Specification |
| --- | --- |
| Route / roles | `/reports` / O,S,M,U scoped |
| Traceability | FR-16,17,20 |
| Layout and fields | Template, audience, scope, time range, status, data freshness, owner, artifact expiry |
| Filters | Report type, period, audience, state |
| User actions | Preview, generate async, export, schedule with grant, revoke link |
| Screen-specific states | Partial coverage stated; revoked or expired export denied; manager redaction |
| API resource(s) | NEW reports, report-jobs, report-schedules |

### UI-36 — Executive overview

| Contract | Specification |
| --- | --- |
| Route / roles | `/management` / M |
| Traceability | FR-20,21,32 |
| Layout and fields | Business service health, affected departments, incident age, expected recovery range if supported, trends and verified fixes |
| Filters | Authorized service/site, time |
| User actions | Open summary, export authorized aggregate |
| Screen-specific states | No raw event logs, employee rankings or exact unsupported ETA; small cohort suppression |
| API resource(s) | dashboard, services; NEW management-summary |

### UI-37 — NOC wallboard

| Contract | Specification |
| --- | --- |
| Route / roles | `/wallboard` / V,O |
| Traceability | FR-32 |
| Layout and fields | Full-screen high contrast status, critical incidents, service state, predictive risk, freshness and last refresh |
| Filters | Scope, board preset |
| User actions | Select permitted board, mute optional audio, pause refresh |
| Screen-specific states | No secrets/employee identities; reconnect banner; no auto-acknowledgment |
| API resource(s) | dashboard, stream; NEW wallboard-presets |

### UI-38 — Agent management

| Contract | Specification |
| --- | --- |
| Route / roles | `/agents` / A,O read |
| Traceability | FR-01,02,04 |
| Layout and fields | Device, asset, OS, certificate status, enrollment, version, policy rev, last seen, spool lag, health, capability |
| Filters | OS, version, site, state, policy |
| User actions | Generate scoped enrollment, revoke, approve staged rollout, quarantine, inspect health |
| Screen-specific states | Clone conflict, expired cert, disconnected agent, rollout failure; never reveal private key |
| API resource(s) | NEW agents, enrollments, agent-rollouts, agent-revoke |

### UI-39 — Monitoring policies

| Contract | Specification |
| --- | --- |
| Route / roles | `/policies` / A |
| Traceability | FR-01,03,08,19 |
| Layout and fields | Version, assignment, precedence, cadence, enabled collectors, scan roots, privacy, resource limits and signature state |
| Filters | Role/site, revision, state |
| User actions | Draft, validate impact, publish with grant, canary, revert via new version |
| Screen-specific states | Conflicting scope, unsupported module, stale policy, signature failure |
| API resource(s) | NEW policies, policy-assignments, policy-publish |

### UI-40 — Integration manager

| Contract | Specification |
| --- | --- |
| Route / roles | `/integrations` / A |
| Traceability | FR-09,24,27–31,34 |
| Layout and fields | Adapter, approved scope, version, credential reference, capability, health, lag and last test |
| Filters | Type, site, state |
| User actions | Configure, validate, test connectivity within scope, disable |
| Screen-specific states | Secret redaction, failed test, incompatible version, no unauthorized network scan |
| API resource(s) | NEW integrations, integration-test |

### UI-41 — Diagnostic rule registry

| Contract | Specification |
| --- | --- |
| Route / roles | `/rules` / A,O read |
| Traceability | FR-19 |
| Layout and fields | Rule ID, version, trigger, prerequisites, supported OS, fixture status, severity, confidence and rollout |
| Filters | Rule domain, version, enabled |
| User actions | Draft parameters, test fixtures, publish approved version, disable with audit |
| Screen-specific states | No executable script editing; failed test blocks release; model unavailable not rule failure |
| API resource(s) | NEW rules, rule-tests, rule-publish |

### UI-42 — Identity and permissions

| Contract | Specification |
| --- | --- |
| Route / roles | `/admin/access` / A,U read |
| Traceability | FR-07; NFR-01 |
| Layout and fields | Users, groups, IdP mapping, roles, site/tenant grants, effective permission preview and expiry |
| Filters | Role, group, scope, state |
| User actions | Grant/revoke permitted rights, test mapping, review break-glass |
| Screen-specific states | Prevent lockout; no self-escalation or tenant crossing; revoke active sessions |
| API resource(s) | NEW access/users, access/role-bindings |

### UI-43 — Audit explorer

| Contract | Specification |
| --- | --- |
| Route / roles | `/admin/audit` / U,A scoped |
| Traceability | FR-07; NFR-01 |
| Layout and fields | Actor, action, target, result, time, revision, request ID, integrity status |
| Filters | Actor, action, scope, outcome, time |
| User actions | Inspect redacted record, export allowed subset |
| Screen-specific states | Integrity check failure prominently shown; append-only, no edits |
| API resource(s) | audit-logs |

### UI-44 — Platform operations

| Contract | Specification |
| --- | --- |
| Route / roles | `/admin/system` / A |
| Traceability | NFR-01–04 |
| Layout and fields | Storage, ingestion lag, queue depth, backups, feed age, certificates, AI health, service status, clock, release version |
| Filters | Component, site, time |
| User actions | Configure retention with review, test backup/restore in lab, import verified offline feeds, inspect job health |
| Screen-specific states | Disk saturation, failed backup, stale feed, degraded AI; monitoring independent of AI |
| API resource(s) | NEW system/health, retention, backups, feeds, imports |

### UI-45 — Notification routing

| Contract | Specification |
| --- | --- |
| Route / roles | `/admin/notifications` / A,O scoped |
| Traceability | FR-07,17,20 |
| Layout and fields | Route, severity, audience, maintenance, escalation, dedup, delivery status, channel credential alias |
| Filters | Channel, site, state |
| User actions | Validate, test authorized destination, configure routing, acknowledge delivery failure |
| Screen-specific states | Retry exhausted, destination disabled, privacy redaction; no secret in UI |
| API resource(s) | NEW notifications/routes, notifications/deliveries |

### UI-46 — Personal notifications

| Contract | Specification |
| --- | --- |
| Route / roles | `/notifications` / V,O,S,A,M,U scoped |
| Traceability | FR-07,17,20 |
| Layout and fields | Notification, linked scoped case, status, time, severity, delivery state |
| Filters | Unread, time, severity |
| User actions | Mark read, open case, adjust personal preferences within policy |
| Screen-specific states | Access revoked hides target; reading does not acknowledge incident |
| API resource(s) | NEW notifications/inbox, notification-read |

### UI-47 — Global authorized search

| Contract | Specification |
| --- | --- |
| Route / roles | `/search` / V,O,S,A,M,U scoped |
| Traceability | FR-04,07,25,33 |
| Layout and fields | Results grouped by assets/services/cases/findings/docs within permissions; entity type, title, freshness |
| Filters | Type, time, tenant/site |
| User actions | Open allowed result, refine query |
| Screen-specific states | No cross-tenant counts or autocomplete leakage; search unavailable fallback to scoped lists |
| API resource(s) | NEW search |

### UI-48 — Asset identity review

| Contract | Specification |
| --- | --- |
| Route / roles | `/admin/identity-conflicts` / A,O scoped |
| Traceability | FR-04 |
| Layout and fields | Candidate records, conflicting identifiers, source, observation, confidence, linked cases and proposed merge |
| Filters | Source, site, state |
| User actions | Approve merge with audit or keep separate, resolve alias conflict |
| Screen-specific states | IP alone not sufficient; prevent cross-tenant merge; retain identity history |
| API resource(s) | NEW asset-identity-conflicts, identity-resolution |

## 4. Critical screen wireframes (text; desktop)

```text
COMMAND CENTER [tenant/site] [time] [freshness] [search] [profile]
+--------------------+-------------------------------------------+
| Navigation         | Incident count | Predictive warnings      |
| Intelligence       | Service health | Exposure | Coverage     |
| Infrastructure     +-------------------------------------------+
| Security           | Actionable feed: priority / why / impact  |
| Operations         | [open case] [open prediction]             |
| Admin              +-------------------------------------------+
|                    | Health trend | Site/service risk matrix   |
+--------------------+-------------------------------------------+
ASSET DETAIL [hostname] [status] [last seen] [policy] [scope]
Tabs: Overview / Performance / Reliability / Changes / Experience
      Software / Vulnerabilities / Logs / Services / Jobs
+-----------------------+----------------------------------------+
| Current resource use  | Active incidents and predicted risks   |
| Inventory + coverage  | Restart timeline and change events     |
| Missing collectors    | Latest diagnosis and evidence links    |
+-----------------------+----------------------------------------+
INCIDENT WAR ROOM [case] [severity] [owner] [state] [revision]
Impact banner | current hypothesis | confidence rationale | gaps
+----------------------+--------------------+-------------------+
| Timeline             | Hypotheses         | Evidence drawer   |
| boot, crash, change  | supporting/against | source/time/hash  |
| comments, jobs       | verification plan  | redacted excerpt  |
+----------------------+--------------------+-------------------+
Actions: acknowledge / assign / diagnose / propose / verify / close
```

## 5. End-to-end interaction flows

### 5.1 Repeated unexpected restart
1. Agent heartbeat resumes after boot; central rule ingests boot session + event 41/6008 where available; dedup by asset/boot and source record. Proposed threshold two unexpected restarts in 24 hours, configurable and validated.
2. Create case and notify owner without waiting for complaint. Command center links incident and reliability timeline. Show unexpected shutdown as observed, not cause.
3. Incident detail displays preceding metrics, WER/bugcheck data, driver and update changes, storage/thermal evidence, data gaps and comparable cohort if available. If required data missing, authorized O requests a typed, bounded read-only collector; no raw command field.
4. Rule engine ranks hypotheses using evidence and counterevidence, then optional local model drafts report referencing valid scoped evidence IDs. Report states unknown if insufficient. Show prior report immutable, revision pending review, method, model version and time.
5. Engineer reviews recommended verification (e.g. dump metadata and vendor driver validation). Any change requires approved runbook and release gate; IT can record external approved fix and evidence without executing from console.
6. Verification window proposed 72h; monitor actual powered-on observation coverage. Offline laptop does not prove recovery. Case closes with owner approval, verification evidence and audit. Recurrence links/reopens according to rule. Manager sees summary of impact and recovery only.

### 5.2 Predictive disk exhaustion
Forecast card includes current value, trend window, threshold, estimated crossing range, method, quality, data gaps, lead time, expiry and suggested investigation. User opens detail, compares historical and forecast series, examines growth and retention. Engineer opens preventive case or dismisses with reason; model records later actual crossing or prevented/unknown outcome separately. No definite failure date. Forecast is distinct from current severity and health.

### 5.3 Fleet regression
Show eligible updated and comparison groups, affected count, numerator/denominator, observation window, change version, comparable hardware/OS and confounding factors. If comparison missing label association uncertain. Create one parent case and child evidence, not repeated notification per device. Pause rollout is recommendation only, unless separate approved feature. No employee ranking.

### 5.4 ERP latency with normal CPU
From business service status open failed synthetic probe, inspect graph path and trace sampling coverage; correlate database wait/lock evidence. Show suspected blocking and missing evidence. Do not kill session or restart database without approval. Verify with improved eligible synthetic latency and database metrics over defined observation window.

### 5.5 Vulnerability lifecycle
Discover approved app deployment -> show component/version evidence -> finding -> review advisory match and fix -> assign/exception with expiry -> authorized remediation outside or inside gated runbook -> complete rescan -> verified fixed only if affected component observed and no longer vulnerable. Partial scans retain unresolved/stale status. Expired exception reopens triage; preserve evidence and audit.

### 5.6 Setup wizard stage contract
| Stage | Required inputs and validation | Exit / failure behavior |
| --- | --- | --- |
| 1 Environment | hostname, timezone, network bind, storage, clock, resource checks | prerequisites report; no production modification before review |
| 2 Storage and transport | approved connection references, TLS trust, queue/storage health, retention proposal | secret write-only; test with bounded timeout |
| 3 Identity | IdP mode, AD federation settings/secret reference, admin group, emergency recovery plan | test OIDC/admin mapping before enabling; protect against lockout |
| 4 Agent trust | CA custody, enrollment scope/expiry, signed package reference, approved site | no plaintext device private key; show certificate metadata |
| 5 Monitoring | asset profile, cadence, approved scan roots, data/CPU limits, privacy | policy validation and canary plan |
| 6 Intelligence | feed source/freshness, offline import, local AI endpoint/model and quotas | optional AI cannot block core telemetry; verify approved source |
| 7 Notifications | approved channels, escalation, quiet/maintenance routing | test redacted delivery to authorized destination |
| 8 Operations | retention, backup location, RPO/RTO proposal, restore test | show missing requirements before production release |
| 9 Review/apply | diff, owner, audit reason, scope, approval | staged apply; resumable operation, compensate safely or mark manual recovery |
| 10 Pilot | download signed package, enroll test device, verify heartbeat, metrics, reliability | explicit pilot status; no automatic production GPO rollout |

## 6. Shared design components and data contract

| Component | Required behavior |
| --- | --- |
| HealthStatus | observed health, online/maintenance/unknown state separate; reason, time, coverage; no binary red/green inference |
| EvidenceLink/Drawer | scoped evidence ID, source/provider, timestamps, digest, redacted excerpt, retention expiry, permissions; fetch on open |
| ConfidenceIndicator | label and rationale, supporting and contrary evidence; no percentage without validated calibration |
| TrendChart | units, aggregation, gaps, sampling, baseline, forecast band, accessible table, data freshness |
| ScopeSelector | authorized tenant/site/service IDs; server validates every request; clear old state on change |
| JobStatus | queued/leased/running/succeeded/failed/cancelled/expired/unknown; known progress or indeterminate; receipt != execution |
| PolicyDiff/ApprovalDialog | old/new revision, affected scope, signed version, risk, reason, expiry, approval, preconditions, rollback |
| DataGrid | server paging/filter/sort, stable IDs, keyboard navigation, scoped bulk operation preview, export limits |
| Timeline | observed_at, received_at, uncertainty/clock skew, event kind, source and case reference; stable order, no causal inference from order |
| ReportViewer | immutable revision, evidence coverage, audience, technical or management mode, generated time, reviewed/verified status and expiry |
| ErrorBoundary | no stack trace/secrets, request ID, retry for safe reads, typed state; isolate failed widgets |

Frontend API standard response proposal: `{data, meta:{request_id, generated_at, data_as_of, coverage, partial, stale, next_cursor}}`; coverage is a typed field per resource with known/unknown counts and source freshness, not a fabricated percentage. Errors follow v0.5 status semantics; include safe code and message. Server computes aggregates and role redaction; browser never queries storage directly. Live updates use authenticated SSE /api/v1/stream with scope and bounded event types; updates invalidate relevant queries, not arbitrary UI instructions. For async requests use accepted job ID, status URL, safe polling/backoff or stream. Initial UI state no data until authorized server response. Query caches keyed by scope, user permission revision, time/filter; no sensitive offline caching.

## 7. Proposed API extension register (implementation pending)

Screen API column names without NEW refer to existing v0.5 endpoint families only where exact operation is present in TDD §5. All NEW labels denote resource families; shorthand does not grant endpoint implementation or authorization. Before frontend integration write exact OpenAPI methods, schema, response/errors, authorization matrix, rate limits, fixture and tests. Use GET for scoped reads; POST for async jobs/typed transitions; PATCH with revision for editable metadata; never mutate on GET. Map gaps to TDD data model first; avoid duplicate stores.

| Family | Primary scope / storage | Contract work |
| --- | --- | --- |
| health-summary, management, wallboard, search, inbox | scoped aggregates, reports, notifications | denominators, small cohort policy, authorization-aware search, presets and read states |
| asset-tabs, changes, experience, identity conflicts | asset/inventory/reliability/identity | capability, confidence, conflict merge ledger, privacy aggregation |
| predictions, fleet, diagnosis revisions, incident transitions, comments, postmortem | forecasts, resolutions, case evidence | versioning, cohort definitions, state transitions, verified closure and immutable reports |
| service/probe/topology/network/database/log/APM/container/hypervisor/cloud/power/voice | adapter and time-series data | adapter version/capabilities, allowlisted query, bounded graph and probe targets, source freshness |
| applications/SBOM, finding exceptions, scan cancellation | SBOM/findings/scans | typed transitions, expiry, partial coverage, digest and cancel semantics |
| runbooks, approvals, remediation-status | typed jobs/approvals | exact hash and approval/expiry, no shell, unknown outcome reconciliation |
| copilot query lifecycle, reports, exports, schedules | diagnostic reports and job metadata | evidence authorization at retrieval and export, cancellation, retention/redaction, audit |
| agents, enrollment, policy, rules, integrations | device/policy/rule/secret refs | signed version, scope, validation, rollout and rollback, secrets write-only |
| setup, access, system, backups, feeds, notification routes | tenant config, access, audits, jobs | resumability, revision, grants, lockout prevention, recovery, offline import integrity, routing tests |

Candidate schema additions (not migrations): setup_runs/steps, saved_views, report_jobs/artifacts/schedules, case_comments/postmortems, finding_exceptions, notification_inbox/preferences, wallboard_presets, identity_resolution_events. Review existing TDD schema first and add tenant-scoped keys, retention, permission and audit fields. UI design does not override the existing source-of-truth transport or schema. No new endpoint automatically approved.

## 8. UI-specific security and privacy

Render event/log/model strings as untrusted text; never raw HTML or arbitrary Markdown links without sanitization. Protect against XSS, CSRF according to chosen session ADR, clickjacking, mixed content, token exposure, SSRF in backend probe/adapter requests, and export formula injection. No sensitive evidence in URL, browser logs or telemetry. Use server-enforced permissions for deep links, exports, cached responses, query parameters, SSE, reports and copilot retrieval; test direct API calls as well as visible UI. Evidence attachment content type/size limits; no executable attachments. Confirm target and action; prohibit unrestricted scripts. Management reports aggregate business impact, not individual employee productivity. Data retention and minimum cohort size require privacy-owner approval. Local AI cannot execute actions or alter evidence. Show provider health and deterministic fallback. Secrets never echoed; device credentials handled by trusted backend/agent, not browser.

## 9. Frontend repository contract and implementation order

```text
web/src/
  app/               # router, auth, scope, feature gates, shell
  features/          # overview, assets, reliability, predictions, fleet,
                     # incidents, copilot, services, topology, adapters,
                     # findings, scans, runbooks, reports, admin
  components/        # shared data grid, status, evidence, timeline, charts
  api/               # generated typed client from approved OpenAPI
  state/             # scoped server cache and transient UI state
  i18n/              # language resources
  styles/            # tokens/themes
  mocks/             # synthetic fixture contracts; explicitly labeled
  tests/             # unit, component, browser workflow, accessibility
```

UI-WP1 shell/setup/basic assets/agents/dashboard, auth and scope; WP2 reliability, case timeline, evidence and reports; WP3 application inventory/findings/scans; WP4 predictions/fleet; WP5 service health/network/database/log/topology/war room/wallboard; WP6 copilot/management reports; WP7 advanced adapters; WP8 gated approvals/remediation; WP9 accessibility, isolation, performance, degraded states and release qualification. Align backend work packages in TDD v0.5. No claim of live UI from mock fixture or screenshot.

## 10. UI acceptance and traceability (additive to T-01–32)

| ID | Test | Expected result | Screens |
| --- | --- | --- | --- |
| UI-T01 | cross-tenant deep link, search, cache, export, SSE, AI | denied/no data or count leakage; switch clears prior scope | all |
| UI-T02 | keyboard/screen reader, contrast, reduced motion, mobile | accessible navigation, forms, grid and chart alternatives; WCAG target review | all |
| UI-T03 | loading, empty, stale, partial, forbidden, timeout | correct distinct state and freshness; never misleading zero | all |
| UI-T04 | setup interruption and bad prerequisite | resumable, no duplicate config, lockout prevented, reviewed apply | UI-01 |
| UI-T05 | event 41 only / repeated crashes / confirmed driver evidence | observed symptom vs hypotheses; evidence gaps; no unsupported definitive cause | UI-06,12,13 |
| UI-T06 | forecast missing baseline and expired risk | unknown/expired, bounds and method; no exact unsupported date | UI-09,10 |
| UI-T07 | regression control group absent | clear association limitation and denominators | UI-14 |
| UI-T08 | AI outage or injected log text | deterministic report works; no unauthorized action, unsafe link or evidence | UI-13,15 |
| UI-T09 | unknown SLO and stale edge | coverage/denominator visible, no green default, graph bounded | UI-16–19 |
| UI-T10 | vulnerability scan partial/stale feed | unresolved/stale, no false closure; exception expiry visible | UI-29–32 |
| UI-T11 | self-approve, altered payload, expiry, unknown execution | reject; reconcile uncertain action, no blind retry | UI-33,34 |
| UI-T12 | manager access/raw evidence/export | only authorized summaries, no raw identifiers/logs | UI-02,08,35–37 |
| UI-T13 | agent revocation/clone/rollback and policy conflict | accurate confirmed status; auditable, no secret display | UI-38,39,48 |
| UI-T14 | offline, expired source and reopened case | gaps visible; closure requires covered verification period | UI-06,11–13 |
| UI-T15 | 100k inventory fixture, bounded queries and graph | server paging; no full dataset load; quota/timeout state | UI-03,18,47 |
| UI-T16 | role grant revoke and session expiry | refresh authorization, stop live stream, no stale sensitive screen | UI-42, all |
| UI-T17 | duplicate job submission/revision conflict | idempotency, refresh/review conflict, confirmed server state | UI-01,32–34,39 |
| UI-T18 | export XSS/formula/secret redaction | safe render and export; scoped artifact expiry | UI-13,22,35,43 |
| UI-T19 | adapter disabled/no sensor/no instrumentation | supported capability/freshness, no fabricated values | UI-20–28,40 |
| UI-T20 | platform unavailable or overloaded | partial dashboard, backoff, no false recovery or endless retries | UI-02,37,44 |

For each test record fixture, role/scope, browser/OS, version, expected and actual result, artifacts, timestamp and reviewer. No UI test has been executed in this revision. Proposed performance target: p95 <=2 seconds for defined standard dashboard queries in measured pilot environment; page interactive and chart render targets need separate baseline; 100k fixture does not establish 100k live endpoint support.

## 11. Open decisions and release gates

Product name, branding, exact frontend library versions, chart/grid licenses, accessibility audit tools, session ADR, locale support, minimum cohort size, health-score formula/denominators, retention, manager grants, report templates, exact OpenAPI, SQL migrations, event schemas and browser support matrix remain pending. UI priority is Windows reliability and actionable diagnostics, then proactive warnings and service intelligence, not decoration. Approved roles and requirements prevail over screen suggestions. Sign-off from product owner, operations, security/privacy and QA required before production. No source code, screenshots of deployed application, dependency installation, live system changes, implementation or benchmark claims are made here.


# 18 Database & API engineering contracts — proposed v0.7

# Database & API engineering — v0.7 candidate

Status: design candidate; owner review and lab validation required. All earlier requirements remain in force. This pack is a foundation, not complete production SQL/API coverage.

## 1. Package and scope

- `migrations/001_core.sql`: 43 tables, tenant RLS, composite references, indexes and partial active-incident uniqueness. PostgreSQL 16+ compatibility target (exact supported version/pin pending). Fresh isolated database only.
- `contracts/openapi.yaml`: OpenAPI 3.1.0; 31 operations, 36 component schemas. Includes v0.5 route families, evidence and copilot result endpoints; initial metric payload only. No live URLs.
- `DATA_DICTIONARY.md`: generated columns and relationships.
- `tests/rls_smoke.sql`: proposed lab fixture, not executed. `tests/VALIDATION.md` records offline checks.

## 2. Security and database operating contract

DBA provisions NOLOGIN owner and separate non-owner NOSUPERUSER NOBYPASSRLS runtime role(s), using separately provisioned credentials. Migration executed as owner with CREATE privilege on fresh lab DB; no production run or auto-install. No blanket write grants; sensitive reads withheld. Split ingestion, API, diagnostic, notification and maintenance grants before service implementation. RLS tenant context is set transaction-locally by trusted server after authentication (`SELECT set_config('eop.tenant_id', $1, true)`); every query inside that transaction. Pool reset and negative tests mandatory. A runtime role can set a custom GUC; this is defense in depth, not a boundary against SQL injection or arbitrary SQL execution. API must enforce site/asset/field access separately. Restrict SQL to parameterized prepared statements; no dynamic user SQL. Audit maintenance accesses. Cross-tenant composite FKs prevent cross-tenant references, not cross-asset relationships inside a tenant; verify evidence-to-asset/incident linkage and case scope at transaction boundaries. Reject guessed IDs without leaking existence.

For append-only records, grant only INSERT/SELECT to designated writers; corrections through new revisions. Controlled retention jobs must respect legal holds and active incident references. Current candidate uses ordinary tables; plan time partitioning of high-volume records after sizing and dedup design. SQL default timestamps do not auto-update: service must update `updated_at` and increment `revision` in compare-and-swap transaction. JSON fields require bounded typed application validation; UUIDs generated by application. Audit hash chain/external checkpoint and immutable artifact storage not yet implemented.

## 3. API protocol and security

Device certificate binds server-derived tenant/device, bootstrap bearer token used only for enrollment over verified TLS. Proof-of-possession, revocation, renewal overlap, authorization and CA protection require handler tests. Request payload identity compared to certificate. Operator JWT issuer/audience/signature/expiry validated; roles and scope looked up server-side; no token forwarding to workers without delegated scope. Limit 1 MiB decompressed batch, 500 observations; enforce compressed-size and per-string/type/metric allowlist at gateway. Metric-only schema accepts no raw event/inventory payload; versioned typed envelopes for other kinds required. Durable acceptance after queue/transaction commit; same ID and digest yields same receipt, different digest 409. Use 429/503 Retry-After and jitter. API error responses redacted; no raw secret data.

Cursor pagination binds filters, scope, expiry and stable ordering. Require If-Match on case transitions; 412 is candidate revision mismatch response (v0.5 used 409; owner approval needed), 409 for semantic conflicts. Jobs GET reads pre-issued leases rather than allocating via GET; allocation worker-owned. Leases and job attempts require transactional validation; results not equivalent to verified diagnoses. Remediation endpoints remain disabled; no executable scripts or general shell. Approval exact request hash, independent approver, expiry, single-use and reconciliation before enablement.

## 4. Diagnostic data flow (FR-12–20)

Asset -> boot session -> reliability/change event -> evidence -> incident -> immutable diagnostic report -> ranked hypothesis -> supporting/contrary evidence -> resolution. Every report distinguishes observation, inference, unknown and verification. Example: Event 41 alone is unclean reboot, not a power-supply diagnosis. No full dump uploads by default. Prediction records algorithm version, training window, horizon and bounds; inadequate evidence yields unknown. Confirmed root cause requires verified evidence. Reports retained according to approved privacy policy; expired evidence labeled unavailable, never synthesized. AI has no write access or shell; evidence retrieval is role-scoped and logs are untrusted.

## 5. Required engineering backlog (not silently dropped)

| Area | Remaining implementation contract |
|---|---|
| Telemetry | Typed inventory full/delta, event, reliability, security, scan and capability schemas; ingest outbox transaction and replay logic |
| Identity | groups/memberships, scoped role bindings beyond site, identity merge ledger, setup wizard, retention policies |
| Vulnerability | Approved root/profile registry, cross-asset checks, patch assessment and exceptions, feed signature and offline import |
| Diagnostics | Baselines, cohort analysis, rules/rule versions/evaluations, evidence refs for forecasts, black-box telemetry and verification coverage |
| Service intelligence | Probes/results, SLO windows, infrastructure adapters, network/APM/container/cloud/power/VoIP contracts |
| Incident workflow | Comments, postmortems, escalation, notification routing/delivery, inbox, independent approval enforcement |
| Ops | Integration and secret refs, agent update/rollout, reporting/export artifacts, platform operations, backup/restore |
| UI | Remaining v0.6 NEW API families, screen field/permission mappings, filters, exact pagination, report lifecycle, SSE event schema |
| DB hardening | Real migration runner/checksums, grants, writer role separation, indexes/explain, retention partitions, HA, schema upgrade/restore tests |
| Runtime | Go handlers, authentication, CA, worker leasing, idempotency, data adapters, logs, tests, exact dependency pins |

No requirement is implemented merely by appearing in an SQL table or API contract. All 48 UI screens and earlier tests remain requirements.

## 6. Release gates

DB-01 migration on clean supported PostgreSQL; reapply via migration ledger; upgrade/restore tested. DB-02 missing context returns zero; separate tenants cannot read/write foreign rows, including join/FK, cache/export/AI. DB-03 dedup concurrent retry and conflicting digest; no duplicate incident. DB-04 approval self-approval, payload changes, expired lease and unknown outcome rejected. DB-05 append-only evidence revisions; expiration never closes unresolved finding. API-01 full OpenAPI validation and contract tests for every operation; malformed and oversized requests rejected. API-02 mTLS mismatch, expired/revoked cert, unauthorized site/asset, forged claims and scope changes rejected. API-03 durable acceptance and recovery after queue/worker outage. API-04 deterministic diagnosis with AI outage and injected event log. API-05 all typed telemetry and UI extension contracts reviewed before feature release. All tests pending runtime evidence; see offline validation report for actual checks.

## 7. References

- PostgreSQL row security: https://www.postgresql.org/docs/16/ddl-rowsecurity.html
- PostgreSQL constraints: https://www.postgresql.org/docs/16/ddl-constraints.html
- OpenAPI 3.1: https://spec.openapis.org/oas/v3.1.html

## 8. Next milestone

Close core contract gaps, add exact dependency lockfiles and lab deployment, migration runner and automated contract tests. Production hardware, data retention, OS and version support, backup objectives and signing trust need owner sign-off. No production changes performed.


# Offline validation report — v0.7

PASS: YAML parsing; 31 unique operation IDs; 36 component schemas checked with Draft 2020-12 meta-schema; 327 local schema references resolved; path parameters and security scheme references consistent.

PASS: synthetic metric batch accepted; 5 negative fixtures rejected (extra tenant_id, wrong kind, negative sequence, empty observations, oversized observations array).

PASS: 43 distinct SQL CREATE TABLE statements; RLS ENABLE/FORCE declarations found for all; referenced table names exist (text inspection only).

NOT RUN: PostgreSQL parsing or execution, database RLS integration tests, full OpenAPI document conformance validator, API handler tests, security penetration tests, benchmark, real endpoint deployment.

Baseline row identifiers preserved: {'FR': 34, 'NFR': 4, 'T': 32, 'UI-T': 20}.


# 19 Deployment & operations engineering — proposed v0.8

# EOP deployment and operations specification — v0.8
Date: 4 December 2026 | Proposed; approval and lab validation pending

## 1. Authority and scope
This chapter extends v0.7, not replaces it. FR-01–34, NFR-01–04, T-01–32, UI-T01–20 and existing DB/API gates remain applicable. Single primary endpoint agent, proactive intelligence, evidence-backed diagnosis, offline core operation and long-term 100,000-endpoint target are unchanged. No commercial subscription is mandatory for core; infrastructure, signing certificates, support and optional model/feed costs may apply. This is a deployment design, not an installed product. Existing Go application builds, signed MSI, runtime migration tests and complete API implementation are prerequisites not supplied here. Deployment shall not change existing production machines without approved change control.

## 2. Profiles and capacity
| Profile | Workload target | Starting resource estimate | Availability |
|---|---|---|---|
| Lab DB only | schema and RLS fixtures | 2 vCPU, 4 GiB RAM, 20 GiB disposable disk | disposable, isolated |
| Starter | 100–500 endpoints | 16 vCPU, 64 GiB RAM, 1 TB SSD as initial budget, adjust after measurement | one VM, no HA |
| Enterprise | 500–5,000 endpoints | separate storage and processing, sizing from observed load | optional redundancy, independent failure domains |
| Regional | 5,000–100,000 distributed endpoints | workload-tested partitioned clusters | HA, DR, regional quotas |

Sizes are estimates not minimum supported hardware or tested throughput. A 300-endpoint example at 100 metrics/minute and 10 MB logs/day/device produces 500 samples/s, 3 GB/day raw logs, 270 GB/90 days before compression/index/replication/backups. Local AI memory/GPU and models require separate measurement; optional model must not starve ingestion. Measure actual log sizes, cardinality, disk IOPS, backlog, retention and concurrent scans in lab and pilot. Disk alert at proposed 70% warning/85% urgent; use hysteresis and capacity forecasts. Split storage or workers before sustained saturation; load testing sets limits. Starter does not guarantee HA and requires external backups. One VM is not a failure-domain redundancy strategy.

## 3. Dependency acquisition and release gates
`dependencies.json` records proposed version families, selected exact release candidates where verified, and upstream references. Versions are NOT an approved lock. Resolve a currently supported security-patched artifact for every component and architecture; record exact version, canonical source, platform, digest/hash, provenance/signature verification method, license/SPDX plus dependencies, compatibility report and approval. Verify independent trust roots and advisory review; no self-asserted signature verification. For images use repository@sha256:... for the target platform or a verified multi-platform manifest. Lock Go modules (go.mod/go.sum), JS lockfiles with reproducible install, build OS/base image and compiler, SBOM and source revision. Keep signed release bundle and prior compatible build. Recheck upstream advisories before every promotion. No `latest`, mutable production tags, unverified scripts downloaded and executed, or default passwords. License review includes dependencies, AGPL implications, commercial redistribution, Docker Engine vs Docker Desktop terms, WiX funding/license terms, model weights and feeds. No license assumption authorizes redistribution. Ubuntu package coverage varies by repository.

| Integration | Compatibility gate |
|---|---|
| PostgreSQL/EOP/Keycloak | supported DB version by both apps; dedicated DBs/owners; migration and restore; pg driver/TLS and pool context |
| NATS/Go SDK | persistent stream, ack/redelivery, dedup, ACL, client/server versions and limits |
| VictoriaMetrics | remote write/read, tenant routing, labels, retention, snapshot/restore |
| OpenSearch | mapping, query DSL, TLS/auth, plugin/JDK compatibility, snapshot format and rollover |
| Trivy | scanner/DB schema and advisory coverage; stale-feed handling and bounded scan execution |
| Ollama/model | model digest/license, supported context, JSON output, evidence evaluation, CPU/GPU quotas |
| Windows build | MSI toolchain, OS/architecture, service privileges, AV/EDR compatibility, signing and uninstall |
| Linux build | target distribution/architecture, systemd, package signing, OS permissions and dependencies |

## 4. Network and trust topology
Distinct DNS names such as `console.example.invalid` and `agent.example.invalid` represent placeholders. Console HTTPS and agent mTLS are different trust contexts; use separate names/listeners. Direct mTLS termination at trusted ingestion gateway or L4 TLS passthrough to it; enrollment uses a separate server-authenticated TLS listener/route and scoped short-lived bootstrap proof; no untrusted certificate forwarding headers. Agent identity and tenant derived from verified credential; endpoints do not need inbound ports. Reverse proxy validates host and overwrites trusted forwarded headers. Browser OIDC uses authorization code + PKCE or BFF session (ADR pending), no direct database/query access.

| Source | Destination | Port/protocol | Scope |
|---|---|---|---|
| Endpoints | agent gateway | TCP 443 HTTPS/mTLS | outbound only, allowlisted |
| IT users | console gateway | TCP 443 HTTPS | authorized IT network/VPN |
| Enrollment clients | bootstrap endpoint | TCP 443 HTTPS | short-lived credential, separate trust policy |
| Gateway/API/workers | PostgreSQL | TCP 5432 TLS | private app network |
| Gateway/workers | NATS | TCP 4222 TLS | authenticated subject ACL; no public listener |
| Workers/API | VictoriaMetrics | TCP 8428 HTTP API behind private authenticated TLS proxy | no client direct access |
| Workers/API | OpenSearch | TCP 9200 HTTPS | tenant-authorized service accounts; private |
| Keycloak proxy | Keycloak | TCP 8443 HTTPS or private 8080 per approved TLS design | never public management interfaces |
| Keycloak | AD | TCP 636 LDAPS or approved LDAP StartTLS | validate CA, scoped read-only bind |
| Collector | monitored devices | UDP 161 SNMPv3, approved HTTPS APIs | scoped IPs and read-only credentials |
| Devices | collector | UDP 162 traps or approved syslog TLS TCP 6514 | optional, restricted sources |
| API/AI worker | local model | TCP 11434 via private authenticated boundary | never expose raw Ollama API |
| Server | internal DNS/NTP | TCP/UDP 53, UDP 123 | approved infrastructure, verify sync |
| Feed/update relay | approved upstream | TCP 443 | optional, allowlisted proxy; offline alternative |

Storage/admin/metrics ports are private. DNS, internal NTP, certificate renewal and system time drift monitored; do not modify host firewall/time configuration without authorization. Remote laptops outside LAN use approved VPN or explicitly approved hardened ingress; no mandatory public IP. Separate host management access, restrict SSH and require change controls. SNMPv3 authPriv where supported; legacy protocols exceptions require explicit risk review.

## 5. Unified installer and setup wizard (proposed implementation)
One `eopctl` release tool, not a script that silently installs everything. Commands: `preflight --profile`, `plan --config`, `install --plan-id`, `status`, `backup --plan-id`, `upgrade --plan-id`, `restore --plan-id`, `diagnose`, `uninstall --plan-id`. Only preflight manifest checker is supplied in this revision; remaining commands are design contracts. Plan includes host identity, inputs (redacted), artifact digests, resource changes, affected services, migrations, network rules, backup/rollback, expiration and approval. Apply validates same plan hash and locks installation. No auto host upgrade, reboot, firewall modification, domain changes, or destructive cleanup. Idempotent phase journal stores completed checks, immutable config revision and errors; resume reconciles actual state. Installation uses dedicated non-root service users, restricted file permissions, least capability, no Docker socket mounted into application, no privileged containers, no host root mounts, explicit resource limits and restricted ingress/egress. Persistent volumes separate from release files. Container health is not data readiness; run migrations as separate controlled job after DB is healthy and before API readiness; app retry/backoff required. Never run migrations automatically on container startup or on a live DB without reviewed migration plan. 

Wizard steps: (1) preflight host OS, CPU, RAM, disk, IOPS, ports, DNS/NTP, architecture and dependencies; (2) deployment profile, retention, site names and sizing; (3) DNS/TLS and CA trust; (4) secure bootstrap administrator and recovery access (no default password, expire bootstrap); (5) storage and least-privilege roles; (6) Keycloak realm/client/AD LDAPS read-only federation, test login with scoped test group, no AD write; (7) tenant/site and roles; (8) agent package enrollment policy; (9) telemetry profiles, evidence privacy and budgets; (10) feed sources, freshness and offline policy; (11) notification and optional AI test; (12) backup and restore test, review changes; (13) explicit apply and readiness check. Setup remains recoverable and re-entrant; logs contain no secrets. Secrets provided by protected secret files or vault; environment file only non-secret config. Never place enrollment tokens in GPO/MSI command line or SYSVOL. Provide separate audited break-glass account with MFA and rotation. No setup bypass after initialized.

## 6. Release layout and storage
Proposed Linux layout: `/opt/eop/releases/<release-id>` immutable binaries/config templates; `/etc/eop` restricted active config; `/var/lib/eop` persistent state; `/var/log/eop` bounded operational logs; `/srv/eop-backup` staging only, external encrypted repository authoritative. Use volumes per component and dedicated mount for data; enforce disk quotas. Do not bind a whole host filesystem. Secrets under `/etc/eop/secrets` root-owned, service-specific read access, not committed or logged. Separate CA root offline, intermediate protected, issuing keys scoped. Maintain inventory of encryption keys, recovery and revocation; backups encrypted with separately escrowed keys. Site collectors share protocol and per-site credentials; optional relay buffers bounded data, no tenant mixing. For container deployments use private networks per trust domain; only approved reverse proxy/gateway publishes ports. Metrics read APIs routed through scope-enforcing backend. Do not use demo OpenSearch security certificates/configuration in production. Keycloak production mode only, dedicated DB role, private management and proper proxy hostname. Compose alone does not supply HA or reliable backup. 

## 7. Endpoint distribution and lifecycle
One primary agent per Windows/Linux endpoint. MSI computer-assigned through test OU/GPO or existing endpoint management; laptop VPN/connectivity and startup policy behavior tested. MSI signed, versioned, per-machine package with stable UpgradeCode, proper product/package versions and upgrade/uninstall tests. Installer creates service with least supported rights and ACLs; no forced restart, AV exclusions or broad SYSTEM privilege unless documented collector requires it and independently approved; isolate privileged native helpers. Signed config carries only endpoint URL, CA trust and policy, no shared long-lived secret. Device enrollment proof from one-time device-bound token delivered by approved secure management channel or verified enterprise machine identity (design gate); not a shared bearer in MSI/SYSVOL. Generate private key locally, OS-protected non-exportable where supported, bind CSR to device enrollment proof; clones must re-enroll, never bake keys into image. Linux DEB/RPM signed package, dedicated systemd service, no arbitrary postinstall network download. Canary rings: lab 5–10 representative systems, pilot 5–10% of scoped estate, staged 25%, 50%, 100% after approval; pause on crash, CPU/RAM, boot/login or AV regression. For 300 endpoints use example 10 lab, 30 pilot, incremental batches with evidence; numbers are adjustable. No forced reboot. Uninstall stops service, revokes cert, securely removes secrets and follows approved local telemetry retention; server-side evidence retained per policy. Offline endpoint shown as unknown until confirmed; do not treat no heartbeat as successful upgrade/uninstall.

## 8. Agent and server update/rollback
Release metadata contains version, platform, protocol/schema compatibility window, artifact hash, signer key ID, expiry, rollout group, minimum permitted version, size and release notes. Signature verified using pretrusted update root; independent package signing (Authenticode/MSI, signed Linux package). Signed metadata and monotonic anti-rollback state prevent arbitrary downgrades; authorized rollback uses explicitly signed rollback authorization and permitted prior safe build, never disable checks. Stage to restricted path, verify hash, signature, size and free disk before execution. Stop only own service during approved window; preserve enrollment and config; atomic switch or transactional MSI upgrade. Health checks include service heartbeat, policy/cert validation, collector coverage, local queue compatibility and actual server acknowledgement. If upgrade fails, restore compatible previous binary/config/data; quarantine if unsafe; report when online. Keep at least N and N-1 protocol compatibility during rollouts (test with real agents); incompatible changes gated by negotiation. Server upgrades: maintenance notice, backup/checkpoint, test on restored clone, additive expand-contract migrations, drain workers, deploy compatible API/gateway, smoke tests, then gradual contraction only after old clients retired. Down migrations are not universal rollback; restore and replay or forward fix after data loss assessment. Keep migration checksum ledger, advisory locks and explicit DBA review. Rollback plan includes expected data loss/RPO; never automatically restore over live data. Revoke compromised signing keys with independently authenticated rotation; emergency stop/pause not arbitrary remote command.

## 9. Offline / air-gapped deployment
Connected staging station retrieves approved artifacts from allowlisted publishers, verifies provenance, scans and records SBOM, imports signed image manifests/packages/models and feed snapshots to controlled media or internal registry; verify again inside isolated environment. Include all OS/build dependencies needed for offline deployment; pin bundle manifest and trust root out of band. Test network denied operation with zero unexpected egress. No requirement for cloud LLM, telemetry analytics, public DNS or outbound internet for core. Feed snapshot records source, created/imported times, checksum, database version and expiry; stale or missing feeds show limited coverage, never clear existing vulnerabilities merely on scan failure. Proposed daily connected feed refresh, weekly offline import or owner-defined stricter cadence. Disable automatic update download in offline scanner according to pinned version docs. AI model failure or disabled profile leaves deterministic rules/reports, notifications and critical alerts operational. Time synchronization and certificate renewals need internal services. 

## 10. Backup, restoration and disaster recovery
| Data | Candidate backup method | Restore validation |
|---|---|---|
| PostgreSQL incl Keycloak DB | encrypted logical backup for starter; physical backup + WAL/PITR for tighter targets; separate roles/config | restore into isolated DB, schema checks, RLS and auth tests |
| VictoriaMetrics | native vmbackup snapshot and vmrestore | range query coverage, timestamps, tenant labels |
| OpenSearch | native snapshots to external repository plus reviewed security settings | index mappings, evidence queries, access controls; no unsafe security index overwrite |
| NATS JetStream | supported stream/account backup and restore or validated replay from authoritative outbox; record durable offsets | reconcile accepted receipts, pending messages, dedup and ordering; no blind action replay |
| Artifacts | encrypted external versioned storage; integrity manifest | hash and incident link verification, legal holds |
| Configuration/PKI | protected config, separate encrypted CA and key escrow, role mapping | cert trust, revocation, MFA/break-glass; restrict access |
| Agent software | immutable signed release bundle plus compatible metadata | validate signatures and protocol compatibility |

Proposed starter RPO <=24h, RTO <=8h; enterprise RPO <=1h, RTO <=4h only after architecture and drill prove them. Owner approval required, separate definitions for metrics/logs/identity/control state. Nightly backup starter, external failure domain, encrypted immutable/offline copy; monthly restore drill in isolated network; backup retention 30 daily copies and 3 monthly copies proposed, subject to privacy and storage policy. Never rely on crash-consistent VM snapshot alone or copy a running database directory. Cross-store backup manifest captures release, schema, times, queue checkpoint, outbox and evidence high-water marks; pause writes/drain if necessary for consistent recovery; ensure no false claim of atomic multi-store snapshot. Restore steps: declare incident and freeze destructive operations, choose trusted recovery point, provision isolated replacement, restore identities/config/DB, restore metrics/logs/artifacts and queue, reconcile outbox/receipts, test tenant isolation/agent certificate trust and verify health; disable remediation/notifications until reconcile, confirm DNS cutover with owner approval, monitor. Record actual RPO/RTO, missing evidence and replay gaps. Never run restore against production without explicit approval. 

## 11. Platform self-monitoring
Monitor gateway auth failures, ingest p95/p99, accepted/rejected events, queue lag/oldest message, disk, CPU/RAM, DB connection saturation, replication lag, slow queries, metrics cardinality, index health, search latency, worker error/dead-letter counts, certificate expiry, time drift, feed age, backup age, restore verification date, agent version/coverage, AI inference latency, model queue and output validation failures. Each metric has owner, threshold/hysteresis and freshness. Liveness verifies process; readiness verifies dependencies and ability to accept safe work; degraded mode distinguishes unavailable AI/log search from actual healthy endpoints. External watchdog outside main failure domain (optional for lab, required for production alerting) sends platform-down alert; same server cannot reliably alert when offline. Alert routing by incident owner/site, rate limits, dedup and escalation; emergency contact tested. Audit logs for installer plans, releases, rollback, changes, backup and restore; redact secrets. Proposed warning on oldest unprocessed event >120 sec sustained 5 minutes, cert expiry <30 days, backup overdue >26h in daily profile; calibrate using pilot. No automatic service restarts or destructive cleanup in response to alarms without reviewed policy.

## 12. Release acceptance gates
| ID | Test | Expected result |
|---|---|---|
| OPS-T01 | clean lab preflight, invalid config, missing resources | fail closed, no mutations before approval |
| OPS-T02 | manifest missing digest, unsupported build, altered signature | release blocked; independent signature and advisory review |
| OPS-T03 | first install, interruption and rerun | idempotent phase reconciliation; no duplicate identities |
| OPS-T04 | internal/remote agent TLS and enrollment | untrusted CA, replay, clone, revoked cert rejected |
| OPS-T05 | GPO test OU, offsite laptop, MSI upgrade/uninstall | one primary service, signed package, no forced reboot or exposed token |
| OPS-T06 | Linux install/upgrade/uninstall | restricted service; verified package; bounded resources |
| OPS-T07 | pilot load and scan concurrency | CPU/RAM/network budget measured; no user-facing regression |
| OPS-T08 | corrupt, expired, downgraded, revoked update | blocked; audit evidence |
| OPS-T09 | failed update, interrupted network, compatible rollback | recover and report correct status; no blind downgrade |
| OPS-T10 | server upgrade N-1 agents and migration failure | preserve ingestion or explicit maintenance; compatible rollback/restore |
| OPS-T11 | air gap with stale feeds/AI down | deterministic alerts work; stale/unknown clearly visible; no egress |
| OPS-T12 | offsite backup restore and queue replay | measured RPO/RTO, integrity, dedup and no unauthorized action |
| OPS-T13 | power loss / single VM outage | agent buffer bounded, external outage alert; recover honestly |
| OPS-T14 | tenant isolation and private port exposure | negative access tests pass; no public storage/admin interfaces |
| OPS-T15 | platform saturation and AI failure | backpressure, bounded queues, no silent drop or false healthy |
| OPS-T16 | uninstall, decommission and cert revoke | only own components removed, retention and revocation audited |
| OPS-T17 | license/SBOM review | each artifact, model and feed approved; reproducible release |
| OPS-T18 | expired NTP/cert, missed backup and disk alarms | actionable platform alerts, correct degraded state |

All gates pending full runtime execution. Offline manifest tests are partial OPS-T01/T02 checks only, not production acceptance. Prior tests still mandatory. Production release additionally requires signed approvals for OS compatibility, resource budgets, RPO/RTO, privacy, exact version lock, vulnerability/advisory review and staged deployment results.

## 13. Implementation backlog and next milestone
Build real `eopctl` plan/apply state machine; migration runner, role grants, typed telemetry and remaining UI APIs; signed Go agents and MSI/DEB/RPM pipeline; container builds and secrets integration; NATS, search, metrics and Keycloak secure configurations; native backup/restore adapters; external watchdog; model evaluation and load harness. v0.8 provides a deliberately minimal isolated PostgreSQL lab Compose template (requires real verified digest and secret file), manifest schema and local offline validator. It is not the full installer, no custom application images exist in this pack, and Docker/PG runtime not available in authoring environment. The previous SQL/API drafts remain unchanged. Next milestone: close contracts and build reproducible lab integration tests, then actual agent + gateway implementation and working diagnosis vertical slice.

## 14. References (consulted 4 December 2026)
- Ubuntu 24.04 release notes: https://documentation.ubuntu.com/release-notes/24.04/
- PostgreSQL support: https://www.postgresql.org/support/versioning/
- Go release history and artifacts: https://go.dev/doc/devel/release ; https://go.dev/dl/
- Node.js support: https://nodejs.org/en/about/previous-releases
- Compose service definitions and health checks: https://docs.docker.com/reference/compose-file/services/ ; https://docs.docker.com/compose/how-tos/startup-order/
- Keycloak production: https://www.keycloak.org/server/configuration-production ; https://www.keycloak.org/server/reverseproxy
- GPO MSI deployment: https://learn.microsoft.com/en-us/troubleshoot/windows-server/group-policy/use-group-policy-to-install-software
- VictoriaMetrics backup/restore: https://docs.victoriametrics.com/victoriametrics/vmbackup/ ; https://docs.victoriametrics.com/victoriametrics/vmrestore/
- OpenSearch Docker and snapshot docs: https://docs.opensearch.org/latest/install-and-configure/install-opensearch/docker/ ; https://docs.opensearch.org/latest/tuning-your-cluster/availability-and-recovery/snapshots/snapshot-restore/
- Trivy offline operation: https://trivy.dev/docs/latest/guide/advanced/air-gap/


# 20 Implementation readiness & quality engineering (v0.9)

# Implementation readiness & quality engineering — EOP-QA-001 v0.9

4 December 2026 | Proposed baseline; owner approval pending. This supplement extends v0.8 and does not replace earlier release gates. References and examples describe an independent platform. No live target, proprietary software or customer data was inspected.

## 1. Execution sequence and ownership
| Slice | Build deliverables | Exit evidence | Accountable role |
|---|---|---|---|
| S0 | Approve SOT, compatibility matrix, exact dependency lock, privacy and pilot scope | Signed decisions, threat review, reproducible toolchain | Product and security leads |
| S1 | Go agent service, enrollment, mTLS, heartbeat, policy and gateway; real database migrations and least-privilege grants | OS lab, negative identity tests, migration/RLS, restart/uninstall | Agent/backend engineers |
| S2 | Typed boot/events/change/inventory/capability ingestion, durable receipts, normalization, scoped evidence API | Replay, duplicates, reordered events, malformed requests, source links | Backend/data engineers |
| S3 | Windows reliability timeline, restart classification, recurrent case, deterministic diagnosis, notifications | One vertical slice end-to-end using test Windows systems | Reliability/UI engineers |
| S4 | Metrics, inventory, scanning and prediction/cohort rules | Supported OS/ecosystem matrix; time-separated validation; scan scope and freshness | Security/data engineers |
| S5 | Service dependencies, network/database adapters, business reports, AI copilot | Scoped retrieval, evidence fidelity, model fallback, redaction, vendor adapter tests | Integration/AI engineers |
| S6 | Deployment, update, scale, operations and security | Signed artifacts, staged rollout, actual load/soak/failure/restore reports | SRE and security leads |

A slice may begin after its dependencies are reviewed; no slice may be called complete solely because documentation or prototype tests pass. S3 is the first product demonstration of pre-complaint reliability diagnosis. Keep one primary agent; adapters and model workers are central.

## 2. Telemetry extension candidate
`contracts/telemetry-extension.schema.json` is a standalone JSON Schema 2020-12 draft for seven non-metric batch kinds: event, boot, change, inventory, capability, probe, scan_summary. It retains the v0.7 envelope identifiers and does not modify the old OpenAPI metric contract. Before exposing these batches, merge a versioned union into OpenAPI and implement contract tests on the real gateway; probe/scan source identities need scoped collector/service credentials, not endpoint impersonation. Validate source identity from mTLS registry; never accept tenant ID in payload. Reject unsupported kinds, size > approved budget, duplicate observation IDs within a batch, inconsistent inventory revisions and out-of-scope sources; schema validation alone cannot enforce those invariants. Use UTC, server receipt time, boot-specific identity, source record and provenance; event time and collection time differ. Distinguish stale/partial/unknown/unsupported; null is not zero. Do not include raw message bodies, crash dumps, query text, personal file names or credentials by default. Preserve compact evidence and normalized signatures. For full inventory, require complete coverage and snapshot finalization before removing items; partial results never delete prior inventory. Chunking, SBOM artifact contract, detailed trace/network/database/security signals, log schemas and scanner details remain implementation backlog. Seven draft kinds do not constitute full telemetry coverage.

## 3. Deterministic diagnostic rules
`reference/diagnostics.py` is an offline Python reference, not production Go code. It operates on synthetic, already authorized/normalized data. Rule logic is subject to review, OS fixtures and calibration.
| Rule | Candidate behavior | Mandatory limitations |
|---|---|---|
| REL-001 | Classify one correlated boot using provider-aware 41, 6008, 1074, 1001 | Initiated does not necessarily mean successful clean shutdown. Conflicting evidence stays conflicting. Event 41 never proves power failure; no root cause established by this reference. |
| REL-002 | Two unique unexpected/bugcheck-associated transitions in rolling 24 hours, excluding known maintenance | No double counting; trusted boot correlation required. Missing events or clocks reduce coverage; do not infer absence of crashes. |
| PRE-001 | OLS trend on at least seven consecutive daily capacity observations, 95% threshold, 14-day horizon, proposed RMSE filter 3 percentage points | Candidate only, no calibrated prediction interval; reject missing/irregular/stale/nonfinite history. Handle resets and workload/volume changes before real use. |
| FLEET-001 | Compare comparable exposed/control endpoint failure rates, min 20 per group, at least 3 exposed failures, risk difference >=5 points and ratio >=2 (or zero control failures) | Association only, not a statistical significance test; evaluate confounding, baseline rate, cohort coverage and uncertainty. |
| AI fallback | Deterministic report with authorized evidence IDs and next check | No LLM invoked; no arbitrary actions; references alone do not prove factual accuracy. |

The other v0.3 catalog rules REL-003/004, PRE-002, DEP-001, DEX-001, SEC-001 remain required and unimplemented. Production Windows event normalization needs exact provider/channel/build fixtures, timestamp and boot-window validation, bookmark persistence, rollover handling and deduplication. Dedup case keys by tenant, device, rule and episode; don't automatically close after silence. Black-box buffer is bounded 30-minute target, encrypted and excludes content; test abrupt loss. For predictive warning use separate baseline, validation and held-out chronological windows, split correlated assets/rollouts to avoid leakage. Compare to static threshold; measure precision, recall, lead time, false alerts/endpoint-day, calibration, interval coverage, and drift by cohort. No production warning threshold or accuracy claim until owner-approved results. OLS reference has no calibrated intervals and therefore cannot satisfy T-13 on its own.

## 4. Diagnosis contract and user experience
Every report revision records observed problem, evidence IDs with provenance/time/coverage, ranked competing hypotheses, supporting and contrary evidence, confidence rationale, missing evidence, business impact, safe next checks, owner and verification window. Example synthetic case: two unexpected boots in 24h, one Event 41 and another Event 6008; observed symptom recurrent unexpected shutdown; root cause unknown. Check bugcheck, recent updates/drivers, hardware and power indicators. If model unavailable deterministic report still delivered. If a driver change and matching crash evidence later arrive, report a suspected driver regression, not confirmed causation. Verify with controlled authorized lab evidence and post-fix covered monitoring; reopen on recurrence. Managers get scoped summary, no raw sensitive evidence. Incident notification recipients configured by site, severity and ownership; no external transmission without approval. Model prompts are untrusted data containers; tool retrieval must enforce tenant, role, scope and evidence expiry server-side. Generate typed claims and verify references and content against evidence, reject unsupported claims; human review for high-impact actions. No LLM executes commands. Only verified resolutions enter memory; stale or incompatible past fixes are labeled.

## 5. Workload model and actual performance harness design
`reference/load_model.py` is offline arithmetic schedule simulation: stable offset spreads endpoints across interval; bounded to 100k devices and one hour. No sockets, authentication, queue, database or agent processes. At 100 metrics/minute and 10 MB logs/day/endpoint, 100k endpoints means 166,667 average samples/s, 1 TB/day raw logs, 90 TB/90 days before index/replica/backup effects. A 3x burst assumes 3x metric batches in the modeled window, not 3x daily logs. This is workload planning only. Next build dedicated lab load generator with synthetic certificates and isolated target allowlist, deterministic seed, batch IDs, clock skew, reconnect jitter, payload distributions, receipt tracking, retry and duplicate injection. Start 100 -> 1k -> 10k -> 50k -> 100k only after each tier passes and resource ceilings approved; stop on latency/error/disk safety limit. Never point harness at production. Collect p50/p95/p99 durable acceptance and end-to-end incident latency, loss/duplicate counts, backlog and drain time, CPU/RAM/disk/IOPS/network, index growth, per-tenant fairness, agent overhead, availability and cost. Test 3x burst, reconnect storm, queue/storage unavailability, certificate rotation, failover, 72-hour soak and isolated restoration. Report actual hardware, versions, payloads, retention and coverage. Use baseline §08 targets as proposed gates; no capacity assertion based on model.

## 6. CI/CD and supply chain
`ci/check.py` runs local offline reference tests using installed Python and jsonschema. No runner or repository configured. Future CI stages: (1) lock manifest and check reproducibility, Go formatting/vet/unit/race tests; TS lint/typecheck/unit; schema lint and client contract tests; (2) isolated PostgreSQL migration, least-privilege RLS and tenant-negative tests, NATS delivery, metric/search integration; (3) Windows/Linux service, MSI/DEB/RPM install/upgrade/uninstall, native collector and diagnostics replay tests; (4) dependency/SBOM, secret scanning, static analysis, image scanning and license/advisory review; (5) staged signed release, artifact digests, verified provenance and rollback manifest; (6) authorized staging load, recovery, accessibility and security review. No automatic production deployment or signing of unreviewed artifacts. CI runner credentials least-privileged and separated from signing keys; pin approved runner/tool versions and third-party actions by reviewed immutable refs; don't allow untrusted PR code to access signing secrets. Release blockers include critical unaccepted vulnerabilities, failed tenant isolation, missing approvals, or missing evidence. Exact versions and CI platform remain owner decisions.

## 7. Quality gates — new offline reference tests
| ID | Prototype test | Full acceptance link |
|---|---|---|
| Q-T01 | Provider-aware restart classification, duplicate and conflicting observations | T-11, T-17 |
| Q-T02 | Distinct reboot grouping, window and maintenance exclusion | T-11, T-12 |
| Q-T03 | Trend candidate, stale/gapped/invalid/no-growth/threshold input | T-13 |
| Q-T04 | Comparable cohort association, missing controls, invalid counts | T-14 |
| Q-T05 | Seven typed batch fixtures and invalid fields/IDs/delta revision | T-07, T-08 |
| Q-T06 | Offline load arithmetic through 100k and 3x bursts | T-10 |
| Q-T07 | Deterministic offline schedule replay only | T-08 (partial; no durability test) |
| Q-T08 | No-model fallback, hostile text ignored by simple rules, evidence scope rejection | T-15 (partial; no model security test) |

`tests/TRACEABILITY.csv` maps each of 38 requirements to explicit core acceptance IDs from the prior register. `tests/acceptance-inventory.json` lists all 70 baseline test identifiers, with prototype links; all remain pending full runtime acceptance. Q-T01–08 are additional reference-level checks, not substitutes for acceptance. Preserve each requirement and previous acceptance ID, no silent supersession. Maintain actual run record per requirement, commit, artifact, environment, fixture, observed/expected outcome and reviewer. Negative and unavailable states are mandatory. Tests must fail closed when evidence is insufficient, never treat unknown as healthy.

## 8. Remaining blockers and decisions
Owner approval of v0.9 and all prior proposed baselines; exact supported Windows/Linux builds, database and dependency versions; OpenAPI union and remaining UI APIs; executable SQL migration/RLS validation; real Go agent/gateway/service and evidence persistence; supported sensor and native collector tests; notification routing; calibrated forecasting; actual local LLM integration and threat testing; full load harness; actual CI/CD and release signing; packaging, backup and DR; privacy review. Python reference is selected for portable offline testing, not an additional endpoint dependency. Rule thresholds and load schedule are engineering defaults only. Keep canonical Markdown; previous Word snapshot not updated in this release. No production readiness claim. Begin S0/S1 implementation only against approved baseline and explicit pilot scope.


# 21 Consolidation, audit and implementation handover — v1.0-rc1

## 21.1 Current authority and final product intent

One primary Go agent per supported endpoint, central intelligence, read-only agentless site collection, proactive failure warning where observable, evidence-based RCA and technical/management reports, application and OS vulnerability coverage, self-hosted core with no mandatory paid subscription, independent deterministic operation when local AI is offline, and a long-term 100,000-endpoint target. Neither universal prediction nor a guaranteed root cause is promised. No proprietary Nexvanta implementation or private data is used. All mandatory feature IDs remain; roadmap priorities are staged. Design and application version numbers are separate.

S0–S6 in §20 and the handover file govern current sequencing, replacing conflicting older milestone labels only. Final scope and thresholds remain owner-controlled. §21 status overrides earlier historical release-status text. Single-VM profiles may start with only the dependencies needed for a lab slice, but production capabilities require their approved stores, queue and controls. PostgreSQL candidate remains v16-compatible; exact software versions are unapproved. The Python reference code is offline-only. Central AI may be unavailable without impairing rules or alerts. The security boundary must fail closed even when AI degrades gracefully.

## 21.2 Audit register and precedence decisions

See ARCHITECTURE_AUDIT.md for full evidence, owners, proposed resolutions and exit gates. All items open. Candidate artifacts are retained unmodified in history/EOP_Implementation_Readiness_v0.9.zip. No existing API or database contract is promoted to production by this audit.

| ID | Priority | Topic | Required action |
|---|---|---|---|
| A-01 | P0 | Baseline authority | Use S0–S6 work packages as delivery sequence; FR/NFR and applicable tests remain normative. Only current §21 status applies. |
| A-02 | P0 | Endpoint architecture | Custom Go agent final; no permanent Zabbix/Wazuh dependency; disclose temporary helpers and optional workload instrumentation. |
| A-03 | P0 | Identity and enrollment | Separate admin OIDC from agent mTLS; key generated per device; scoped expiring enrollment; negative identity tests. |
| A-04 | P0 | Tenant isolation | Trusted context set only in authorized transactions; no user SQL; parameterize queries; no owner/BYPASSRLS runtime role; test pool reuse, site scope, worker and cross-store isolation. |
| A-05 | P0 | Persistence and grants | Define role-specific grants and provisioning/migration ledger; execute on disposable PostgreSQL; restore and concurrent dedup before persistence claims. |
| A-06 | P0 | Telemetry/API coverage | Versioned union and source-specific credentials; validate typed data, quotas and replay; extend UI contracts by slice; do not expose unsupported kinds. |
| A-07 | P0 | Durability | Choose transactional outbox or durable queue commit with explicit ACK contract; enforce same ID/hash dedup, conflicting digest rejection, retry and backpressure. |
| A-08 | P1 | RCA accuracy | Native evidence adapters, boot normalization, supported and contrary evidence, safe next check and verification. Do not map Event 41 to power fault. |
| A-09 | P1 | Predictive accuracy | Time-ordered validation, control cohort eligibility, false alert budgets, calibrated uncertainty and drift; no causal claims from association. |
| A-10 | P1 | AI and incident memory | Central bounded inference; server-authorized retrieval, evidence entailment checks, redact sensitive data, verified resolutions only; unavailable model fallback. |
| A-11 | P1 | Privacy and reporting | Opt-in minimized DEX, no screenshots/keystrokes/private contents; raw dumps local by default; scoped reports and notifications; audit exports. |
| A-12 | P1 | Vulnerability coverage | Define per-ecosystem evidence and support matrix; offline feed validation, partial scans and false-positive workflows. |
| A-13 | P0 | Dependency lock | Select exact supported artifacts at build start, review advisories/licenses/model terms and record hashes, provenance, compatibility; no floating tags. |
| A-14 | P1 | UI and reporting | Build first diagnostic vertical slice and role views before advanced modules; test keyboard access, stale/empty/unknown states. |
| A-15 | P1 | Capacity and reliability | Measure 100→1k→10k→50k→100k on isolated load harness, independent watchdog, failover and restore; publish hardware and limits. |
| A-16 | P1 | Installer and releases | Build signed packages, approvals, canary ring and recovery; no automatic host or firewall changes. |
| A-17 | P2 | Reference parity | Treat specialist modules as staged coverage, never copy proprietary code; run adapter-specific acceptance and document exclusions. |

## 21.3 Evidence and release gates

38 requirement IDs (34 FR and 4 NFR), 70 full baseline acceptance IDs (32 core, 20 UI, 18 operations), and 8 offline Q reference tests are preserved. DB-01–05, API-01–05 and diagnostic quality gates are additional named release gates, not counted as those 78 IDs; they remain applicable and pending. All 70 full acceptance IDs remain pending runtime acceptance. Re-running Q tests is not proof of production performance, real agent behavior, actual model safety or network capacity. Historical lab POC evidence remains limited to documented prior tests; no new POC run was made for this revision.

At a 100-metric/minute and 10 MB/day log assumption, 100,000 endpoints yield ~166,667 samples/s, 1 TB/day and 90 TB/90 days of raw logs; indexing, replication and backup are additional, and compression may reduce physical storage. This is arithmetic, not throughput. Load targets, resource sizing and privacy/retention require owner approval and measured gates.

## 21.4 Developer handover and change control

Use DEVELOPER_HANDOVER.md for S0–S6 and first vertical slice, APPROVAL_REGISTER.md for owner decisions, tests/RELEASE_GATE_INVENTORY.csv for scoped evidence tracking, and VALIDATION.md for this revision's actual checks. Use immutable SHA-256 file manifest to detect packaging changes, not as a signature or security certification. No Git repository modification or production operation was performed. The Word master review snapshot summarizes this candidate; the canonical Markdown contains all normative detail. Promote rc1 to approved v1.0 only after signed decisions and any required changes; release implementation separately. Any divergence requires a reviewed ADR, traceability update, tests and new version.


### Candidate branch development note — S8.6.26

Unmerged PR #79: capacity history integrity and predictive warning safeguards; focused component regression passed, full acceptance blocked. See `docs/S8_6_26_CAPACITY_HISTORY_INTEGRITY.md` and `GIT_SYNC.md`. This is candidate evidence only; accepted baseline remains S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.27

Unmerged PR #79: predictive incident recovery continuity now considers intervening high utilization readings in the validated current window. Focused regression passed; full acceptance blocked. See `docs/S8_6_27_PREDICTIVE_INCIDENT_LIFECYCLE_INTEGRITY.md` and `GIT_SYNC.md`. Accepted baseline remains S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.28

Unmerged PR #79: capacity incident severity retains the highest observed warning level for its episode, independent of current forecast status and usage. Focused escalation/pruning regression passed; full acceptance blocked. See `docs/S8_6_28_INCIDENT_NOTIFICATION_ESCALATION_INTEGRITY.md` and `GIT_SYNC.md`. Accepted baseline remains S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.29

Unmerged PR #79: V1 notification worker validates retained queue identity, size, statuses and pending retry state before sending. Invalid queue stops delivery without deleting records. Focused regression passed; full acceptance blocked. See `docs/S8_6_29_NOTIFICATION_DELIVERY_RETRY_INTEGRITY.md` and `GIT_SYNC.md`. Accepted baseline remains S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.30

Unmerged PR #79: conflicting logical events cannot reuse a retained V1 notification identity. Exact logical replay preserves delivery metadata; disk-save failure/replay control passed in isolated harness. At-least-once delivery remains, full acceptance blocked. See `docs/S8_6_30_NOTIFICATION_PERSISTENCE_RECOVERY_INTEGRITY.md` and `GIT_SYNC.md`. Accepted baseline remains S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.31

Unmerged PR #79: V1 notification sender enforces producer payload contract before dispatch. Invalid payload becomes terminal failed without HTTP request; independent valid notifications can proceed. Focused regression passed; full acceptance blocked. See `docs/S8_6_31_NOTIFICATION_PAYLOAD_EVIDENCE_INTEGRITY.md` and `GIT_SYNC.md`. Accepted baseline remains S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.32

Unmerged PR #79: shared V1 notification producer rejects invalid payload or initial delivery state before mutating the outbox. Isolated capacity transition/temporary-file boundary control passed; full acceptance blocked. See `docs/S8_6_32_NOTIFICATION_PRODUCER_ATOMIC_TRANSITION_INTEGRITY.md` and `GIT_SYNC.md`. Accepted baseline remains S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.33

Unmerged PR #79: read-only V1 notification operations JSON/HTML reports provide retained queue health, retry/predecessor eligibility and failure classification without asserting worker liveness or receipt. Focused tests passed; HTTP/full acceptance blocked. See `docs/S8_6_33_NOTIFICATION_OPERATIONS_INTELLIGENCE.md` and `GIT_SYNC.md`. Accepted baseline remains S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.34

Unmerged PR #79: notification operations now provides incident/source delivery groups and identifier-free manager summary and review lanes, independent of device fleet scan eligibility. Focused tests passed; full acceptance blocked. See `docs/S8_6_34_MANAGER_NOTIFICATION_INTELLIGENCE.md` and `GIT_SYNC.md`. Accepted baseline remains S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.35

Unmerged PR #79: authenticated diagnostic views now link exact retained V1 opening notification outcomes; missing record remains unknown, not failed. Focused trace validation passed; HTTP/full acceptance blocked. See `docs/S8_6_35_INCIDENT_DELIVERY_TRACEABILITY.md` and `GIT_SYNC.md`. Accepted baseline remains S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.36

Unmerged PR #79: capacity incident views associate retained opening, escalation and clearance notices with episode identity and bounds; clearance matches final evidence. Missing notices are not proof of failure. Focused tests passed; full acceptance blocked. See `docs/S8_6_36_CAPACITY_INCIDENT_DELIVERY_TRACEABILITY.md` and `GIT_SYNC.md`. Accepted baseline S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.37

Unmerged PR #79: authenticated fleet incident JSON associates retained opening and escalation notices with source-separated episode evidence. Opening is exact, escalation bounded; missing notice is not proof of failure. Focused tests passed; full acceptance blocked. See `docs/S8_6_37_FLEET_INCIDENT_DELIVERY_TRACEABILITY.md` and `GIT_SYNC.md`. Accepted baseline S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.38

Unmerged PR #79: security incident and SLA reports associate retained opening, escalation and historical SLA notices with source/CVE and saved event evidence. Current SLA policy is not substituted for historical due times. Missing notice does not prove failure. Focused tests passed; full acceptance blocked. See `docs/S8_6_38_SECURITY_INCIDENT_SLA_DELIVERY_TRACEABILITY.md` and `GIT_SYNC.md`. Accepted baseline S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.39

Unmerged PR #79: bounded unified incident delivery assessment adds domain-level associated/unassociated notices and manager review lanes without raw identifiers. Duplicate incident identity conflicts suppress associations; unavailable assessments do not imply zero issues. Focused tests passed; full acceptance blocked. See `docs/S8_6_39_UNIFIED_INCIDENT_DELIVERY_INTELLIGENCE.md` and `GIT_SYNC.md`. Accepted baseline S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.40

Unmerged PR #79: unified incident delivery distinguishes missing retained incident, ambiguous identity, conflicting evidence and unverified identity for unassociated notices; reconciles counts and omits unavailable breakdowns. No raw IDs or delivery inference. Focused tests passed; full acceptance blocked. See `docs/S8_6_40_UNIFIED_DELIVERY_ASSOCIATION_DIAGNOSTICS.md` and `GIT_SYNC.md`. Accepted baseline S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.41

Unmerged PR #79: V1 pending aging and eligible delay assessment with explicit lab review thresholds, unverified timing counts and manager review lanes. Aged predecessor is enqueue age, not actual blocking duration. Focused tests passed; full acceptance blocked. See `docs/S8_6_41_DELIVERY_BOTTLENECK_AGING_INTELLIGENCE.md` and `GIT_SYNC.md`. Accepted baseline S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.42

Unmerged PR #79: read-only V1 notification recovery guidance distinguishes payload/state review, terminal and exhausted retries, bottlenecks and normal processing. No resend or remediation; aggregate contains no raw identifiers. Focused tests passed; full acceptance blocked. See `docs/S8_6_42_NOTIFICATION_RECOVERY_INTELLIGENCE.md` and `GIT_SYNC.md`. Accepted baseline S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.43

Unmerged PR #79: read-only V1 dependency diagnostics follow worker incident-ID queue ordering with snapshot-local head/previous positions and source comparison, including malformed pending blockers. Manager counts contain no identifiers. No resend or ordering bypass. Focused tests passed; full acceptance blocked. See `docs/S8_6_43_NOTIFICATION_PREDECESSOR_DEPENDENCY_INTELLIGENCE.md` and `GIT_SYNC.md`. Accepted baseline S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.44

Unmerged PR #79: V1 recovery priority report ranks retained blocking heads with review evidence before independent and dependent review records, then observe-only blockers. Deterministic top-20 administrator list, complete candidate counts and identifier-free manager summary. Review order does not change dispatch or authorize replay. Focused tests passed; full acceptance blocked. See `docs/S8_6_44_NOTIFICATION_RECOVERY_PRIORITY_INTELLIGENCE.md` and `GIT_SYNC.md`. Accepted baseline S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.45

Unmerged PR #79: authenticated V1 recovery evidence workbench consolidates priority record, blocker and bounded follower details from one snapshot, with no raw identifiers or automatic repair. Focused tests passed; full acceptance blocked. See `docs/S8_6_45_NOTIFICATION_RECOVERY_EVIDENCE_WORKBENCH.md` and `GIT_SYNC.md`. Accepted baseline S8.6.2, schema 18, production NO-GO.


### Candidate branch development note — S8.6.46

Unmerged PR #79: bounded V1 recovery evidence preview selects review-required followers before observation-only followers; displays selected records in retained order and reports review shown/omitted counts. No dispatch or state change. Focused tests passed; full acceptance blocked. See `docs/S8_6_46_NOTIFICATION_RECOVERY_EVIDENCE_COVERAGE.md` and `GIT_SYNC.md`. Accepted baseline S8.6.2, schema 18, production NO-GO.

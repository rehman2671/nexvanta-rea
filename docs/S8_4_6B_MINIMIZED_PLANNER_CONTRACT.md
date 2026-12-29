# S8.4.6b — Offline minimized diagnostic planner contract

Main remains S8.4.4 bb1f25876d3fb9cc1ab803420919bcca0499ed00, schema 18, last validated cumulative CI 47643921715. S8.4.5 peer correlation and S8.4.6a issue assistant depend on unvalidated schema 19; neither has a registered exact CI run. The prior workflow update was blocked by a tool safety check. No workflow bypass or main promotion. No production deployment.

## Offline package

internal/diagnosticplan uses only the Go standard library. It is independent of the existing database, transport, V1 AI gateway and governance, and V2 assistant. It is not yet wired into a runtime command or provider. The contract is an offline design and validation component, not permission to send information.

Build accepts a closed category (restart/application/cpu/ram/security), evidence state (positive/no_positive_unverified/unavailable), and two coarse flags for observed historical actions and peer positive observations. False flags mean not asserted in the supplied context, not proven absence. A future authorized adapter must derive these values from fenced local assessments, not user input or raw telemetry. Disabled/unauthorized targets must not be submitted. The request includes version, closed context and two to five fixed investigation check codes. It excludes tenant/device UUID, exact CVE, source class, exact peer counts, receipts, timestamps, free text, prompts, names, paths and raw logs. Even these coarse flags may be sensitive; explicit approval remains required before dispatch.

Build returns exact JSON bytes and SHA-256 correlation digest. AcceptOrder accepts only an object with request_sha256 and check_order: complete permutation of every locally approved check index, no invented/omitted/duplicate checks, no free-form response. Reject wrong digest, extra/duplicate keys, null index, out-of-range index, trailing data or body >1024 bytes. When evidence unavailable, refresh_authorized_evidence must remain first. Invalid reply returns original deterministic check order; invalid input returns no order. The provider cannot rewrite facts, remove caveats, generate commands or set root cause. Digest is content binding, not authentication, authorization or replay protection (identical contexts have identical digests). A future transport must independently establish approved destination, request correlation and response authentication as appropriate.

## Validation

Standalone package source and tests were reproduced locally, gofmt applied, and tested with Go 1.23.2 Linux AMD64:
    GO111MODULE=off go test -race -count=1 -v .
TestMinimizedContract and TestRefreshPrerequisite passed. This validates the standalone package only, not the full repository build, Windows runtime, SQL migrations, DB integration or current GitHub commit CI. Local environment lacks a full private repository checkout and PostgreSQL runtime. No real provider request or data sharing occurred. No schema change or new endpoint agent.

## Next gate

Obtain authorized CI configuration review and run exact schema 19 cumulative regression (Linux, native Windows, PostgreSQL, 29-table restore) before promotion. Review the local assistant adapter and implement tenant-scoped provider policy, durable reservation/completion audit, rate/circuit limits and a disposable approved loopback planner with no external dispatch. Existing V1 governance is not silently reused as V2 sharing authorization. No cloud provider or production release until approved and validated. Source of Truth v1.0-rc1 unchanged.

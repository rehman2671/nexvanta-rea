# S8.7.6 — Notification channel health and circuit breaker

Candidate stacked on S8.7.5 PR #41 head f142eb4e003b65c344904ce44696c6f448109ae3. Its Actions run 48182861146 reports all three jobs failed with zero recorded steps. Do not merge this stack without a valid cumulative CI run.

## Runtime behavior
- One persisted circuit for the one explicitly configured loopback notification receiver. No arbitrary endpoint discovery or external provider.
- Persist an attempt lease and revision before HTTP dispatch. A second worker is blocked while the lease is active; after a process crash the lease can be reclaimed after 15 seconds. Stale completion revisions are rejected. The health report distinguishes active and expired leases so recovery is visible.
- Three consecutive unavailable outcomes (transport, HTTP 408/429/5xx) open the circuit. Cooldown is 30 seconds, then 60, 120, 240, capped at 5 minutes. At cooldown expiry one half-open probe is permitted.
- HTTP 2xx closes the circuit and resets the failure streak. HTTP 4xx/redirect means the receiver was reachable but rejected the notification: delivery can fail, but the availability circuit does not open. Local encoding/request-construction errors are not misreported as receiver outages.
- The existing per-notification retry schedule and idempotency key remain unchanged. Queued notifications are held during circuit-open cooldown; no queue deletion, automatic repair, external routing, or alert suppression.
- Circuit state is part of the existing atomic lab state file, compatible with prior state files by zero-value default. Its receiver identity is a SHA-256 digest of the already validated loopback URL; changing the configured receiver starts a fresh circuit epoch rather than inheriting the previous receiver's open state. It is not a distributed lock or independent durable monitoring service.

## Administrator visibility
Authenticated read-only GET /lab/delivery-channel-health (JSON) and GET /lab/delivery-channel-health-report (HTML). Reports current circuit, observed outcomes, timestamps, pending/due queue depth and oldest pending timestamp. Links are added to Alert Center, delivery archive and root dashboard.

## Validation
Standalone internal/channelhealth tests use the Go race detector and Windows AMD64 test-binary cross-compilation. Application integration tests cover 503 threshold, cooldown suppression, half-open recovery, authorization and report rendering; full app tests not executed here. HTTP acceptance is not human delivery. Production NO-GO.

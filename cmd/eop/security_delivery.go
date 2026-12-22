package main

import "time"

type SecurityDeliveryEvent struct {
	Kind  string     `json:"kind"`
	DueAt *time.Time `json:"historical_due_at,omitempty"`
	DiagnosticDeliveryTrace
}
type SecurityDeliveryTrace struct {
	Status     string                  `json:"status"`
	Events     []SecurityDeliveryEvent `json:"events"`
	Limitation string                  `json:"limitation"`
}

func securityDeliveryMilestone(kind string) int {
	switch kind {
	case "sla_ack_overdue":
		return 0
	case "sla_assignment_overdue":
		return 1
	case "sla_unresolved_overdue":
		return 2
	}
	return -1
}

// Verify against the policy at queue time, not today's tightened deadline.
func (x *diagnosticDeliveryIndex) securityTrace(v SecurityIncident, now time.Time) SecurityDeliveryTrace {
	r := SecurityDeliveryTrace{Status: "not_retained", Events: []SecurityDeliveryEvent{}, Limitation: "Retained V1 security review and SLA notices only. Opening and SLA markers match saved evidence; severity escalation is bounded, not an immutable observation. Missing notices may have been pruned or never queued. Receiver acceptance is not human receipt, verified vulnerability or remediation."}
	if !x.valid {
		r.Status = "queue_unavailable"
		return r
	}
	openingSeverity := securityIncidentSeverity(v.Opening.Priority)
	latestSeverity := securityIncidentSeverity(v.Latest.Priority)
	if !uuidRE.MatchString(v.ID) || v.Rule != securityIncidentRule || v.Status != "open" || !validAdvisorySource(v.Source) || !advisoryID.MatchString(v.CVE) || v.Opening.At.IsZero() || v.Latest.At.Before(v.Opening.At) || v.Latest.At.After(now) || v.Opening.Priority.CVE != v.CVE || v.Latest.Priority.CVE != v.CVE || openingSeverity == "" || latestSeverity == "" || v.PeakMatched < v.Opening.Priority.MatchingDevices || v.PeakMatched < v.Latest.Priority.MatchingDevices || v.PeakMatched > fleetMaxDevices || (v.Severity != "warning" && v.Severity != "high") || (v.Severity == "warning" && (openingSeverity == "high" || latestSeverity == "high")) {
		r.Status = "incident_identity_unverified"
		return r
	}
	markers := map[string]SecuritySLAEvent{}
	var prevMarker time.Time
	for _, m := range v.SLAEvents {
		i := securityDeliveryMilestone(m.Kind)
		hours, ok := securitySLAHours(m.Severity)
		_, dup := markers[m.Kind]
		if i < 0 || !ok || dup || m.QueuedAt.Before(prevMarker) || m.QueuedAt.Before(m.DueAt) || m.QueuedAt.After(now) || !m.DueAt.Equal(v.Opening.At.Add(time.Duration(hours[i])*time.Hour)) || (m.Severity == "warning" && openingSeverity == "high") || (m.Severity == "high" && v.Severity != "high") {
			r.Status = "incident_identity_unverified"
			return r
		}
		markers[m.Kind] = m
		prevMarker = m.QueuedAt
	}
	matches := x.byIncident[v.ID]
	if len(matches) == 0 {
		return r
	}
	conflict := func() SecurityDeliveryTrace {
		r.Status = "notification_conflict"
		r.Events = []SecurityDeliveryEvent{}
		return r
	}
	pending := false
	highSeen := openingSeverity == "high"
	var prev time.Time
	for i, n := range matches {
		if !notificationPayloadValid(n) || n.Source != v.Source || n.SecurityCVE != v.CVE || n.CreatedAt.Before(v.Opening.At) || n.CreatedAt.Before(prev) || n.CreatedAt.After(now) || n.EvidenceAt.Before(v.Opening.At) || n.EvidenceAt.After(v.Latest.At) || (pending && n.Status != "pending") || (n.Severity == "warning" && highSeen) || (n.Severity == "high" && v.Severity != "high") {
			return conflict()
		}
		event := SecurityDeliveryEvent{Kind: n.Kind}
		switch n.Rule {
		case securityIncidentRule:
			if n.SecuritySLADueAt != nil || n.SecurityMatched > v.PeakMatched || !n.EvidenceAt.Equal(n.CreatedAt) {
				return conflict()
			}
			switch n.Kind {
			case "opened":
				if i != 0 || !n.CreatedAt.Equal(v.Opening.At) || n.SecurityMatched != v.Opening.Priority.MatchingDevices || n.Severity != openingSeverity {
					return conflict()
				}
			case "severity_increased":
				if highSeen || openingSeverity != "warning" || v.Severity != "high" {
					return conflict()
				}
			default:
				return conflict()
			}
		case securitySLARule:
			m, ok := markers[n.Kind]
			if !ok || n.SecuritySLADueAt == nil || !n.SecuritySLADueAt.Equal(m.DueAt) || !n.CreatedAt.Equal(m.QueuedAt) || n.Severity != m.Severity {
				return conflict()
			}
			due := m.DueAt
			event.DueAt = &due
		default:
			return conflict()
		}
		if n.Severity == "high" {
			highSeen = true
		}
		prev = n.CreatedAt
		event.DiagnosticDeliveryTrace = retainedDeliveryOutcome(n, now, DiagnosticDeliveryTrace{})
		if n.Status == "pending" {
			if pending && event.Status != "delivery_state_unverified" {
				event.Status = "waiting_predecessor"
				event.NextAttempt = nil
			}
			pending = true
		}
		r.Events = append(r.Events, event)
	}
	r.Status = "retained_trace"
	return r
}

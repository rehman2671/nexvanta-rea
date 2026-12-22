package main

import "time"

type CapacityDeliveryEvent struct {
	Kind string `json:"kind"`
	DiagnosticDeliveryTrace
}

type CapacityDeliveryTrace struct {
	Status     string                  `json:"status"`
	Events     []CapacityDeliveryEvent `json:"events"`
	Limitation string                  `json:"limitation"`
}

// Capacity episodes retain latest evidence, not immutable opening/escalation
// observations. Match those notices by identity and time bounds only; clearance
// must match the final retained observation exactly.
func (x *diagnosticDeliveryIndex) capacityTrace(v CapacityIncident, deviceID string, now time.Time) CapacityDeliveryTrace {
	r := CapacityDeliveryTrace{Status: "not_retained", Events: []CapacityDeliveryEvent{}, Limitation: "Retained V1 capacity notices only. Opening and escalation match episode bounds, not immutable historical samples. Missing notices may have been pruned or never queued. Receiver acceptance is not human receipt or verified remediation."}
	if !x.valid {
		r.Status = "queue_unavailable"
		return r
	}
	if !uuidRE.MatchString(v.ID) || !uuidRE.MatchString(deviceID) || v.DeviceID != deviceID || (v.Source != sourceFixture && v.Source != performanceWindows) || (v.Severity != "high" && v.Severity != "warning") || v.OpenedAt.IsZero() || v.OpenedAt.After(now) || v.LastEvidenceAt.IsZero() || v.LastEvidenceAt.After(now) || v.LastWarningAt.IsZero() || v.LastWarningAt.After(v.LastEvidenceAt) || v.LastUsageBP < 0 || v.LastUsageBP > 10000 {
		r.Status = "incident_identity_unverified"
		return r
	}
	closed := v.Status == "warning_cleared"
	if (v.Status != "open" && !closed) || (!closed && v.ClosedAt != nil) || (closed && (v.ClosedAt == nil || v.ClosedAt.Before(v.OpenedAt) || v.ClosedAt.Before(v.LastEvidenceAt) || v.ClosedAt.After(now) || v.LastUsageBP > recoveryThreshold || (v.LastStatus != "no_rising_trend" && v.LastStatus != "outside_warning_horizon"))) {
		r.Status = "incident_identity_unverified"
		return r
	}
	matches := x.byIncident[v.ID]
	if len(matches) == 0 {
		return r
	}
	rank := map[string]int{"opened": 1, "severity_increased": 2, "warning_cleared": 3}
	lastRank := 0
	var previous *Notification
	for _, n := range matches {
		k := rank[n.Kind]
		valid := notificationPayloadValid(n) && n.Rule == "" && n.DeviceID == deviceID && n.Source == v.Source && k > lastRank && !n.CreatedAt.Before(v.OpenedAt) && !n.CreatedAt.After(now) && !n.EvidenceAt.After(v.LastEvidenceAt) && (v.Severity == "high" || n.Severity == "warning")
		if previous != nil {
			valid = valid && !n.CreatedAt.Before(previous.CreatedAt) && n.EvidenceAt.After(previous.EvidenceAt)
		}
		switch n.Kind {
		case "opened":
			valid = valid && n.CreatedAt.Equal(v.OpenedAt) && !n.EvidenceAt.After(v.LastWarningAt)
		case "severity_increased":
			valid = valid && v.Severity == "high" && !n.EvidenceAt.After(v.LastWarningAt) && (previous == nil || previous.Severity == "warning")
		case "warning_cleared":
			valid = valid && closed && n.CreatedAt.Equal(*v.ClosedAt) && n.EvidenceAt.Equal(v.LastEvidenceAt) && n.Severity == v.Severity && n.UsageBP == v.LastUsageBP && n.ForecastStatus == v.LastStatus
		default:
			valid = false
		}
		if closed && n.CreatedAt.After(*v.ClosedAt) {
			valid = false
		}
		if !valid {
			r.Status = "notification_conflict"
			return r
		}
		lastRank = k
		copy := n
		previous = &copy
	}
	r.Status = "retained_trace"
	pending := false
	for _, n := range matches {
		outcome := retainedDeliveryOutcome(n, now, DiagnosticDeliveryTrace{})
		if n.Status == "pending" {
			if pending && outcome.Status != "delivery_state_unverified" {
				outcome.Status = "waiting_predecessor"
				outcome.NextAttempt = nil
			}
			pending = true
		} else if pending {
			// The worker cannot reach a later terminal result before an earlier pending notice.
			r.Status = "notification_conflict"
			r.Events = []CapacityDeliveryEvent{}
			return r
		}
		r.Events = append(r.Events, CapacityDeliveryEvent{Kind: n.Kind, DiagnosticDeliveryTrace: outcome})
	}
	return r
}

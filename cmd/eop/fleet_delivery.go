package main

import "time"

type FleetDeliveryEvent struct {
	Kind string `json:"kind"`
	DiagnosticDeliveryTrace
}

type FleetDeliveryTrace struct {
	Status     string               `json:"status"`
	Events     []FleetDeliveryEvent `json:"events"`
	Limitation string               `json:"limitation"`
}

// Fleet marker times can move backwards as the qualifying cohort changes.
// Only the opening observation is immutable; escalation is bounded evidence.
func fleetDeliveryGroupValid(g FleetGroup, at time.Time) bool {
	return (g.Source == sourceApplication || g.Source == sourceFixture) && g.Affected >= fleetMinDevices && g.Affected <= g.Reporting && g.Reporting <= fleetMaxDevices && !g.FirstAt.IsZero() && !g.LastAt.Before(g.FirstAt) && !g.FirstAt.Before(at.Add(-fleetWindow)) && !g.LastAt.After(at)
}

func (x *diagnosticDeliveryIndex) fleetTrace(v FleetIncident, now time.Time) FleetDeliveryTrace {
	r := FleetDeliveryTrace{Status: "not_retained", Events: []FleetDeliveryEvent{}, Limitation: "Retained V1 fleet opening and escalation notices only. Opening matches immutable evidence; escalation matches episode bounds, not an immutable escalation observation. Missing notices may have been pruned or never queued. Receiver acceptance is not human receipt or verified remediation."}
	if !x.valid {
		r.Status = "queue_unavailable"
		return r
	}
	if !uuidRE.MatchString(v.ID) || v.Rule != fleetIncidentRule || v.Status != "open" || v.OpenedAt.IsZero() || v.LastQualifiedAt.Before(v.OpenedAt) || v.LastQualifiedAt.After(now) || !fleetDeliveryGroupValid(v.Opening, v.OpenedAt) || !fleetDeliveryGroupValid(v.Latest, v.LastQualifiedAt) || fleetGroupKey(v.Opening) != fleetGroupKey(v.Latest) || v.PeakAffected < v.Opening.Affected || v.PeakAffected < v.Latest.Affected || v.PeakAffected > fleetMaxDevices || v.Severity != fleetSeverity(v.PeakAffected) {
		r.Status = "incident_identity_unverified"
		return r
	}
	matches := x.byIncident[v.ID]
	if len(matches) == 0 {
		return r
	}
	lastRank := 0
	pending := false
	for _, n := range matches {
		rank := 0
		valid := notificationPayloadValid(n) && n.Rule == fleetIncidentRule && n.Source == v.Opening.Source && !n.CreatedAt.Before(v.OpenedAt) && !n.CreatedAt.After(v.LastQualifiedAt) && !n.EvidenceAt.Before(n.CreatedAt.Add(-fleetWindow)) && n.FleetAffected <= v.PeakAffected
		switch n.Kind {
		case "opened":
			rank = 1
			valid = valid && n.CreatedAt.Equal(v.OpenedAt) && n.EvidenceAt.Equal(v.Opening.LastAt) && n.FleetAffected == v.Opening.Affected && n.Severity == fleetSeverity(v.Opening.Affected)
		case "severity_increased":
			rank = 2
			valid = valid && v.Opening.Affected < fleetHighDevices && v.Severity == "high" && n.Severity == "high"
		}
		if !valid || rank <= lastRank || (pending && n.Status != "pending") {
			r.Status = "notification_conflict"
			r.Events = []FleetDeliveryEvent{}
			return r
		}
		lastRank = rank
		outcome := retainedDeliveryOutcome(n, now, DiagnosticDeliveryTrace{})
		if n.Status == "pending" {
			if pending && outcome.Status != "delivery_state_unverified" {
				outcome.Status = "waiting_predecessor"
				outcome.NextAttempt = nil
			}
			pending = true
		}
		r.Events = append(r.Events, FleetDeliveryEvent{Kind: n.Kind, DiagnosticDeliveryTrace: outcome})
	}
	r.Status = "retained_trace"
	return r
}

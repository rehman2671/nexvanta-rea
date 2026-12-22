package main

import "time"

const unifiedDeliveryIncidentLimit = 4096

type UnifiedDeliveryDomain struct {
	Domain             string `json:"domain"`
	Incidents          int    `json:"incident_records"`
	Traced             int    `json:"traced_incidents"`
	NotRetained        int    `json:"not_retained"`
	Conflicts          int    `json:"conflicting_incidents"`
	Unverified         int    `json:"unverified_incidents"`
	Notices            int    `json:"associated_notices"`
	Ready              int    `json:"ready_to_process"`
	Retry              int    `json:"waiting_retry"`
	Predecessor        int    `json:"waiting_predecessor"`
	Delivered          int    `json:"delivered"`
	Failed             int    `json:"failed"`
	UnverifiedOutcomes int    `json:"unverified_outcomes"`
	SLANotices         int    `json:"sla_notices"`
}

// Mutually exclusive reasons for unassociated retained notification records.
// A missing retained incident does not establish that it never existed.
type UnifiedDeliveryReasons struct {
	NoRetainedIncident  int `json:"no_retained_incident"`
	AmbiguousIdentity   int `json:"ambiguous_incident_identity"`
	ConflictingEvidence int `json:"conflicting_evidence"`
	UnverifiedIdentity  int `json:"unverified_incident_identity"`
	Unclassified        int `json:"unclassified"`
}

type UnifiedDeliveryReport struct {
	Status              string                  `json:"status"`
	Available           bool                    `json:"assessment_available"`
	Retained            int                     `json:"retained_notices"`
	Associated          int                     `json:"associated_notices"`
	Unassociated        int                     `json:"unassociated_notices"`
	Domains             []UnifiedDeliveryDomain `json:"domains"`
	UnassociatedReasons *UnifiedDeliveryReasons `json:"unassociated_reasons,omitempty"`
	Limitation          string                  `json:"limitation"`
}
type unifiedDeliveryRecord struct {
	id       string
	domain   int
	status   string
	outcomes []string
	sla      int
}

// Inspect retained records only; never rescan telemetry or infer missing deliveries.
func makeUnifiedDelivery(s State, now time.Time) UnifiedDeliveryReport {
	r := UnifiedDeliveryReport{Status: "queue_unavailable", Retained: len(s.Notifications), Domains: []UnifiedDeliveryDomain{}, Limitation: "Retained V1 notices and incident records only. Associations are not complete delivery history, human receipt or verified remediation. Domain totals pool sources only after source-specific matching. Unassociated notices may outlive pruned incidents or have conflicting evidence. Counts unavailable when queue or scan bounds fail."}
	x := newDiagnosticDeliveryIndex(s.Notifications)
	if !x.valid {
		return r
	}
	if len(s.Devices) > fleetMaxDevices {
		r.Status = "scan_limit_exceeded"
		return r
	}
	count := len(s.FleetIncidents) + len(s.SecurityIncidents)
	if count > unifiedDeliveryIncidentLimit {
		r.Status = "scan_limit_exceeded"
		return r
	}
	for _, d := range s.Devices {
		count += len(d.DiagnosticIncidents) + len(d.CapacityIncidentHistory)
		if d.CapacityIncident != nil {
			count++
		}
		if count > unifiedDeliveryIncidentLimit {
			r.Status = "scan_limit_exceeded"
			return r
		}
	}
	records := make([]unifiedDeliveryRecord, 0, count)
	ids := map[string]int{}
	statusByID := map[string]string{}
	add := func(v unifiedDeliveryRecord) {
		records = append(records, v)
		ids[v.id]++
		statusByID[v.id] = v.status
	}
	capacity := func(v CapacityIncident, owner string) {
		trace := x.capacityTrace(v, owner, now)
		row := unifiedDeliveryRecord{id: v.ID, domain: 1, status: trace.Status}
		for _, e := range trace.Events {
			row.outcomes = append(row.outcomes, e.Status)
		}
		add(row)
	}
	for key, d := range s.Devices {
		owner := d.ID
		if key != d.ID {
			owner = ""
		}
		for _, v := range d.DiagnosticIncidents {
			trace := x.trace(v, owner, now)
			row := unifiedDeliveryRecord{id: v.ID, domain: 0, status: trace.Status}
			switch trace.Status {
			case "ready_to_process", "waiting_retry", "delivered", "failed", "delivery_state_unverified":
				row.status = "retained_trace"
				row.outcomes = []string{trace.Status}
			}
			add(row)
		}
		if d.CapacityIncident != nil {
			capacity(*d.CapacityIncident, owner)
		}
		for _, v := range d.CapacityIncidentHistory {
			capacity(v, owner)
		}
	}
	for _, v := range s.FleetIncidents {
		trace := x.fleetTrace(v, now)
		row := unifiedDeliveryRecord{id: v.ID, domain: 2, status: trace.Status}
		for _, e := range trace.Events {
			row.outcomes = append(row.outcomes, e.Status)
		}
		add(row)
	}
	for _, v := range s.SecurityIncidents {
		trace := x.securityTrace(v, now)
		row := unifiedDeliveryRecord{id: v.ID, domain: 3, status: trace.Status}
		for _, e := range trace.Events {
			row.outcomes = append(row.outcomes, e.Status)
			if e.DueAt != nil {
				row.sla++
			}
		}
		add(row)
	}
	r.Domains = []UnifiedDeliveryDomain{{Domain: "Diagnostic"}, {Domain: "Capacity"}, {Domain: "Fleet"}, {Domain: "Security and SLA"}}
	for _, v := range records {
		d := &r.Domains[v.domain]
		d.Incidents++
		if ids[v.id] > 1 {
			d.Conflicts++
			continue
		}
		switch v.status {
		case "retained_trace":
			d.Traced++
			d.SLANotices += v.sla
			for _, outcome := range v.outcomes {
				d.Notices++
				r.Associated++
				switch outcome {
				case "ready_to_process":
					d.Ready++
				case "waiting_retry":
					d.Retry++
				case "waiting_predecessor":
					d.Predecessor++
				case "delivered":
					d.Delivered++
				case "failed":
					d.Failed++
				default:
					d.UnverifiedOutcomes++
				}
			}
		case "not_retained":
			d.NotRetained++
		case "notification_conflict":
			d.Conflicts++
		default:
			d.Unverified++
		}
	}
	r.Unassociated = r.Retained - r.Associated
	reasons := UnifiedDeliveryReasons{}
	for _, n := range s.Notifications {
		switch {
		case ids[n.IncidentID] == 0:
			reasons.NoRetainedIncident++
		case ids[n.IncidentID] > 1:
			reasons.AmbiguousIdentity++
		default:
			switch statusByID[n.IncidentID] {
			case "retained_trace":
				// The domain trace accounts for every retained notice for this ID.
			case "notification_conflict":
				reasons.ConflictingEvidence++
			case "incident_identity_unverified":
				reasons.UnverifiedIdentity++
			default:
				reasons.Unclassified++
			}
		}
	}
	if reasons.NoRetainedIncident+reasons.AmbiguousIdentity+reasons.ConflictingEvidence+reasons.UnverifiedIdentity+reasons.Unclassified != r.Unassociated {
		// Do not present inconsistent counts if a future domain trace changes its contract.
		return UnifiedDeliveryReport{Status: "association_count_mismatch", Retained: r.Retained, Domains: []UnifiedDeliveryDomain{}, Limitation: r.Limitation}
	}
	r.UnassociatedReasons = &reasons
	r.Available = true
	r.Status = "assessed"
	return r
}

func unifiedDeliveryReview(r UnifiedDeliveryReport) []OperationsReview {
	out := []OperationsReview{}
	add := func(reason, unit, path string, n int) {
		if n > 0 {
			out = append(out, OperationsReview{Area: "Incident delivery", Source: "all sources", Reason: reason, Count: n, Unit: unit, Path: path})
		}
	}
	path := "/lab/notification-operations-report"
	if !r.Available {
		add("Incident delivery assessment unavailable", "assessments", path, 1)
		return out
	}
	add("Retained notices without verified incident association", "notification records", path, r.Unassociated)
	conflicts, unverified, outcomes := 0, 0, 0
	for _, d := range r.Domains {
		conflicts += d.Conflicts
		unverified += d.Unverified
		outcomes += d.UnverifiedOutcomes
	}
	add("Conflicting incident delivery associations", "incident records", path, conflicts)
	add("Unverified incident delivery identity", "incident records", path, unverified)
	add("Unverified associated delivery outcomes", "notification records", path, outcomes)
	return out
}

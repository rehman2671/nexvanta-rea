package main

import (
	"net/http"
	"time"
)

const fleetIncidentRule = "FLEET-001"
const fleetIncidentLimit = 128
const fleetHighDevices = 10

type FleetIncident struct {
	ID string `json:"id"`
	Rule string `json:"rule"`
	Status string `json:"status"`
	Severity string `json:"severity"`
	OpenedAt time.Time `json:"opened_at"`
	LastQualifiedAt time.Time `json:"last_qualified_at"`
	Opening FleetGroup `json:"opening_observation"`
	Latest FleetGroup `json:"last_qualifying_observation"`
	PeakAffected int `json:"peak_affected_devices"`
}

type FleetEvaluation struct {
	At time.Time `json:"at"`
	Status string `json:"status"`
	MatchingGroups int `json:"matching_groups"`
	SuppressedNewGroups int `json:"suppressed_new_groups"`
}

func fleetGroupKey(g FleetGroup) fleetKey {
	return fleetKey{g.Source,g.App,g.Module,g.Exception}
}

func fleetSeverity(n int) string {
	if n >= fleetHighDevices { return "high" }
	return "warning"
}

func queueFleetTransition(n *State, v FleetIncident, kind string, now time.Time) error {
	return appendNotification(n, Notification{ID:v.ID+":"+kind, IncidentID:v.ID, Rule:fleetIncidentRule, Source:v.Latest.Source, Kind:kind, Severity:v.Severity, FleetAffected:v.Latest.Affected, EvidenceAt:v.Latest.LastAt, CreatedAt:now, Status:"pending", NextAttempt:now})
}

// Called with a cloned state under the existing store lock. Copy-on-write
// ensures that an outbox error cannot leak partial incident changes.
func evaluateFleetIncidents(n *State, now time.Time) error {
	if n.FleetEvaluation != nil && now.Before(n.FleetEvaluation.At) { return nil }
	r := scanFleetReport(n.Devices, now, 0)
	next := *n
	next.FleetIncidents = append([]FleetIncident(nil), n.FleetIncidents...)
	e := FleetEvaluation{At:now, Status:r.Status, MatchingGroups:r.MatchingGroups}
	index := map[fleetKey]int{}
	for i, v := range next.FleetIncidents {
		index[fleetGroupKey(v.Opening)] = i
	}
	for _, g := range r.Groups {
		k := fleetGroupKey(g)
		if i, ok := index[k]; ok {
			v := next.FleetIncidents[i]
			v.Latest = g
			v.LastQualifiedAt = now
			if g.Affected > v.PeakAffected { v.PeakAffected = g.Affected }
			if v.Severity == "warning" && g.Affected >= fleetHighDevices {
				v.Severity = "high"
				if err := queueFleetTransition(&next,v,"severity_increased",now); err != nil { return err }
			}
			next.FleetIncidents[i] = v
			continue
		}
		if len(next.FleetIncidents) >= fleetIncidentLimit {
			e.SuppressedNewGroups++
			continue
		}
		v := FleetIncident{ID:uuid(), Rule:fleetIncidentRule, Status:"open", Severity:fleetSeverity(g.Affected), OpenedAt:now, LastQualifiedAt:now, Opening:g, Latest:g, PeakAffected:g.Affected}
		if err := queueFleetTransition(&next,v,"opened",now); err != nil { return err }
		index[k] = len(next.FleetIncidents)
		next.FleetIncidents = append(next.FleetIncidents,v)
	}
	if e.SuppressedNewGroups > 0 { e.Status = "incident_limit_reached" }
	next.FleetEvaluation = &e
	*n = next
	return nil
}

type FleetIncidentView struct {
	FleetIncident
	EvidenceState string `json:"evidence_state"`
	Current *FleetGroup `json:"current_qualifying_observation,omitempty"`
	Delivery *FleetDeliveryTrace `json:"notification_delivery,omitempty"`
}
type FleetIncidentReport struct {
	AsOf time.Time `json:"as_of"`
	CurrentScanStatus string `json:"current_scan_status"`
	Coverage FleetCoverage `json:"coverage"`
	LastEvaluation *FleetEvaluation `json:"last_evaluation,omitempty"`
	Incidents []FleetIncidentView `json:"incidents"`
	Limitation string `json:"limitation"`
}

func makeFleetIncidentReport(n State, now time.Time) FleetIncidentReport {
	return makeFleetIncidentReportWithDelivery(n, now, nil)
}

func makeFleetIncidentReportWithDelivery(n State, now time.Time, delivery *diagnosticDeliveryIndex) FleetIncidentReport {
	r := scanFleetReport(n.Devices, now, 0)
	out := FleetIncidentReport{AsOf:now, CurrentScanStatus:r.Status, Coverage:r.Coverage, LastEvaluation:n.FleetEvaluation, Incidents:[]FleetIncidentView{}, Limitation:"One latched open incident per source and exact signature; last qualifying and peak counts are historical, not current impact. Absence of a current qualifying cluster does not prove recovery. Severity is a provisional count threshold and never automatically decreases. No common cause, verified regression, fleet closure or automatic remediation. Reports include bounded device ID samples only."}
	current := map[fleetKey]FleetGroup{}
	for _, g := range r.Groups { current[fleetGroupKey(g)] = g }
	for _, v := range n.FleetIncidents {
		row := FleetIncidentView{FleetIncident:v, EvidenceState:"not_currently_supported"}
		if r.Status == "scan_limit_exceeded" { row.EvidenceState = "scan_limit_exceeded" }
		if g, ok := current[fleetGroupKey(v.Opening)]; ok {
			row.EvidenceState = "currently_supported"
			row.Current = &g
		}
		if delivery != nil { trace := delivery.fleetTrace(v, now); row.Delivery = &trace }
		out.Incidents = append(out.Incidents,row)
	}
	return out
}

func (a *app) getFleetIncidents(w http.ResponseWriter, r *http.Request) {
	if !a.admin(w,r) { return }
	a.s.mu.Lock()
	out := makeFleetIncidentReportWithDelivery(a.s.s,time.Now().UTC(),newDiagnosticDeliveryIndex(a.s.s.Notifications))
	a.s.mu.Unlock()
	jsonOut(w,200,out)
}

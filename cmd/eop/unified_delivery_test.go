package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestUnifiedDelivery(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	at := now.Add(-2 * time.Hour)
	owner := "00000000-0000-4000-8000-000000000001"
	ids := []string{"00000000-0000-4000-8000-000000000002", "00000000-0000-4000-8000-000000000003", "00000000-0000-4000-8000-000000000004", "00000000-0000-4000-8000-000000000005", "00000000-0000-4000-8000-000000000006"}
	diag := DiagnosticIncident{ID: ids[0], DeviceID: owner, Rule: "REL-002", Source: sourceWindows, Channel: "System", Severity: "high", OpenedAt: at, EvidenceAt: at}
	cap := CapacityIncident{ID: ids[1], DeviceID: owner, Source: sourceFixture, Status: "open", Severity: "high", OpenedAt: at, LastEvidenceAt: at, LastWarningAt: at, LastStatus: "threshold_reached", LastUsageBP: 9700}
	g := FleetGroup{Source: sourceApplication, App: "demo.exe", Module: "demo.dll", Exception: "c0000005", Affected: 3, Reporting: 3, FirstAt: at, LastAt: at}
	fleet := FleetIncident{ID: ids[2], Rule: fleetIncidentRule, Status: "open", Severity: "warning", OpenedAt: at, LastQualifiedAt: at, Opening: g, Latest: g, PeakAffected: 3}
	obs := SecurityObservation{At: at, Priority: SecurityPriority{CVE: "CVE-2026-1234", MatchingDevices: 1, Queue: "urgent_review", MetadataStatus: "reviewed_assertion"}}
	due := at.Add(time.Hour)
	sec := SecurityIncident{ID: ids[3], Rule: securityIncidentRule, Source: advisoryCurated, CVE: obs.Priority.CVE, Status: "open", Severity: "high", Opening: obs, Latest: obs, PeakMatched: 1, SLAEvents: []SecuritySLAEvent{{Kind: "sla_ack_overdue", DueAt: due, QueuedAt: due, Severity: "high"}}}
	a := Notification{ID: diag.ID + ":opened", IncidentID: diag.ID, DeviceID: owner, Rule: diag.Rule, Source: diag.Source, Kind: "opened", Severity: "high", CreatedAt: at, EvidenceAt: at, Status: "delivered", Attempts: 1, LastResult: "http_204"}
	b := managerNotice(cap.ID, "opened", at)
	b.DeviceID = owner
	b.Attempts = 1
	b.LastResult = "http_503"
	b.NextAttempt = now.Add(time.Minute)
	c := Notification{ID: fleet.ID + ":opened", IncidentID: fleet.ID, Rule: fleet.Rule, Source: g.Source, Kind: "opened", Severity: "warning", FleetAffected: 3, CreatedAt: at, EvidenceAt: at, Status: "failed", Attempts: 1, LastResult: "http_400"}
	d := Notification{ID: sec.ID + ":opened", IncidentID: sec.ID, Rule: sec.Rule, Source: sec.Source, Kind: "opened", Severity: "high", SecurityCVE: sec.CVE, SecurityMatched: 1, CreatedAt: at, EvidenceAt: at, Status: "pending", NextAttempt: at}
	e := Notification{ID: sec.ID + ":sla_ack_overdue", IncidentID: sec.ID, Rule: securitySLARule, Source: sec.Source, Kind: "sla_ack_overdue", Severity: "high", SecurityCVE: sec.CVE, SecuritySLADueAt: &due, CreatedAt: due, EvidenceAt: at, Status: "pending", NextAttempt: due}
	orphan := managerNotice(ids[4], "opened", at)
	s := State{Devices: map[string]Device{owner: {ID: owner, DiagnosticIncidents: []DiagnosticIncident{diag}, CapacityIncident: &cap}}, FleetIncidents: []FleetIncident{fleet}, SecurityIncidents: []SecurityIncident{sec}, Notifications: []Notification{a, b, c, d, e, orphan}}
	t.Run("four domains and SLA", func(t *testing.T) {
		before, _ := json.Marshal(s)
		r := makeUnifiedDelivery(s, now)
		if !r.Available || r.Associated != 5 || r.Unassociated != 1 || len(r.Domains) != 4 || r.Domains[0].Delivered != 1 || r.Domains[1].Retry != 1 || r.Domains[2].Failed != 1 || r.Domains[3].Ready != 1 || r.Domains[3].Predecessor != 1 || r.Domains[3].SLANotices != 1 {
			t.Fatal(r)
		}
		data, _ := json.Marshal(r)
		after, _ := json.Marshal(s)
		for _, id := range append(ids, owner, sec.CVE) {
			if strings.Contains(string(data), id) {
				t.Fatal(string(data))
			}
		}
		if string(before) != string(after) || !reflect.DeepEqual(r, makeUnifiedDelivery(s, now)) || len(unifiedDeliveryReview(r)) != 1 {
			t.Fatal(r)
		}
	})
	t.Run("duplicate cross domain", func(t *testing.T) {
		w := s
		f := fleet
		f.ID = diag.ID
		w.FleetIncidents = []FleetIncident{f}
		r := makeUnifiedDelivery(w, now)
		if r.Associated != 3 || r.Unassociated != 3 || r.Domains[0].Conflicts != 1 || r.Domains[2].Conflicts != 1 {
			t.Fatal(r)
		}
	})
	t.Run("owner mismatch", func(t *testing.T) {
		w := s
		w.Devices = map[string]Device{ids[4]: s.Devices[owner]}
		r := makeUnifiedDelivery(w, now)
		if r.Domains[0].Unverified != 1 || r.Domains[1].Unverified != 1 || r.Associated != 3 {
			t.Fatal(r)
		}
	})
	t.Run("unverified outcome", func(t *testing.T) {
		w := s
		w.Notifications = append([]Notification(nil), s.Notifications...)
		w.Notifications[0].LastResult = "private-raw"
		r := makeUnifiedDelivery(w, now)
		if r.Domains[0].UnverifiedOutcomes != 1 || r.Domains[0].Delivered != 0 || r.Associated != 5 || len(unifiedDeliveryReview(r)) != 2 {
			t.Fatal(r)
		}
	})
	t.Run("pruned", func(t *testing.T) {
		w := s
		w.Notifications = nil
		r := makeUnifiedDelivery(w, now)
		if !r.Available || r.Associated != 0 || r.Unassociated != 0 || r.Domains[0].NotRetained != 1 || r.Domains[3].NotRetained != 1 {
			t.Fatal(r)
		}
	})
	t.Run("invalid queue", func(t *testing.T) {
		w := s
		w.Notifications = []Notification{a, a}
		r := makeUnifiedDelivery(w, now)
		if r.Available || r.Status != "queue_unavailable" || len(r.Domains) != 0 || len(unifiedDeliveryReview(r)) != 1 {
			t.Fatal(r)
		}
	})
	t.Run("incident bound", func(t *testing.T) {
		w := s
		w.FleetIncidents = make([]FleetIncident, unifiedDeliveryIncidentLimit+1)
		r := makeUnifiedDelivery(w, now)
		if r.Available || r.Status != "scan_limit_exceeded" || len(r.Domains) != 0 {
			t.Fatal(r)
		}
	})
	t.Run("device bound", func(t *testing.T) {
		w := s
		w.Devices = make(map[string]Device)
		for i := 0; i <= fleetMaxDevices; i++ {
			w.Devices[time.Unix(int64(i), 0).String()] = Device{}
		}
		r := makeUnifiedDelivery(w, now)
		if r.Available || r.Status != "scan_limit_exceeded" || len(r.Domains) != 0 {
			t.Fatal(r)
		}
	})
	t.Run("empty", func(t *testing.T) {
		r := makeUnifiedDelivery(State{}, now)
		if !r.Available || r.Associated != 0 || len(r.Domains) != 4 || len(unifiedDeliveryReview(r)) != 0 {
			t.Fatal(r)
		}
	})
}

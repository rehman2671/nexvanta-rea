package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestUnifiedDeliveryReasons(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	at := now.Add(-time.Minute)
	owner := "00000000-0000-4000-8000-000000000001"
	ids := []string{"00000000-0000-4000-8000-000000000002", "00000000-0000-4000-8000-000000000003", "00000000-0000-4000-8000-000000000004", "00000000-0000-4000-8000-000000000005", "00000000-0000-4000-8000-000000000006"}
	incident := func(id string) DiagnosticIncident {
		return DiagnosticIncident{ID: id, DeviceID: owner, Rule: "REL-002", Source: sourceWindows, Channel: "System", Severity: "high", OpenedAt: at, EvidenceAt: at}
	}
	notice := func(id string) Notification {
		return Notification{ID: id + ":opened", IncidentID: id, DeviceID: owner, Rule: "REL-002", Source: sourceWindows, Kind: "opened", Severity: "high", CreatedAt: at, EvidenceAt: at, Status: "pending", NextAttempt: at}
	}
	good, duplicate, conflict, invalid := incident(ids[0]), incident(ids[1]), incident(ids[2]), incident(ids[3])
	invalid.DeviceID = ids[4]
	a, b, c, d, e := notice(ids[0]), notice(ids[1]), notice(ids[2]), notice(ids[3]), notice(ids[4])
	c.Source = sourceFixture
	// The second notice belongs to the ambiguous ID; count notices, not incidents.
	extra := b
	extra.Kind = "severity_increased"
	extra.ID = b.IncidentID + ":" + extra.Kind
	s := State{Devices: map[string]Device{owner: {ID: owner, DiagnosticIncidents: []DiagnosticIncident{good, duplicate, duplicate, conflict, invalid}}}, Notifications: []Notification{a, b, c, d, e, extra}}
	t.Run("exclusive notice counts", func(t *testing.T) {
		before, _ := json.Marshal(s)
		r := makeUnifiedDelivery(s, now)
		want := UnifiedDeliveryReasons{NoRetainedIncident: 1, AmbiguousIdentity: 2, ConflictingEvidence: 1, UnverifiedIdentity: 1}
		if !r.Available || r.Associated != 1 || r.Unassociated != 5 || r.UnassociatedReasons == nil || *r.UnassociatedReasons != want {
			t.Fatal(r, r.UnassociatedReasons)
		}
		after, _ := json.Marshal(s)
		body, _ := json.Marshal(r)
		if string(before) != string(after) || !reflect.DeepEqual(r, makeUnifiedDelivery(s, now)) {
			t.Fatal("mutated or nondeterministic")
		}
		for _, id := range append(ids, owner) {
			if strings.Contains(string(body), id) {
				t.Fatal("identifier exposed")
			}
		}
	})
	t.Run("unverified delivery still associated", func(t *testing.T) {
		w := s
		w.Notifications = []Notification{a}
		w.Notifications[0].Status = "delivered"
		w.Notifications[0].Attempts = 1
		w.Notifications[0].NextAttempt = time.Time{}
		w.Notifications[0].LastResult = "private-raw"
		r := makeUnifiedDelivery(w, now)
		if !r.Available || r.Associated != 1 || r.Unassociated != 0 || r.UnassociatedReasons == nil || *r.UnassociatedReasons != (UnifiedDeliveryReasons{}) || r.Domains[0].UnverifiedOutcomes != 1 {
			t.Fatal(r)
		}
	})
	t.Run("invalid queue unavailable", func(t *testing.T) {
		w := s
		w.Notifications = []Notification{a, a}
		r := makeUnifiedDelivery(w, now)
		if r.Available || r.UnassociatedReasons != nil {
			t.Fatal(r)
		}
	})
	t.Run("incident bound unavailable", func(t *testing.T) {
		w := s
		w.FleetIncidents = make([]FleetIncident, unifiedDeliveryIncidentLimit+1)
		r := makeUnifiedDelivery(w, now)
		if r.Available || r.UnassociatedReasons != nil {
			t.Fatal(r)
		}
	})
	t.Run("empty measured zero", func(t *testing.T) {
		r := makeUnifiedDelivery(State{}, now)
		if !r.Available || r.UnassociatedReasons == nil || *r.UnassociatedReasons != (UnifiedDeliveryReasons{}) {
			t.Fatal(r)
		}
	})
}

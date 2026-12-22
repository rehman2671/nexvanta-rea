package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestFleetDeliveryTrace(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 10, 0, 0, time.UTC)
	opened := now.Add(-5 * time.Minute)
	escalated := now.Add(-3 * time.Minute)
	g := FleetGroup{Source: sourceFixture, App: "demo.exe", Module: "demo.dll", Exception: "c0000005", Affected: 3, Reporting: 4, FirstAt: opened.Add(-time.Minute), LastAt: opened}
	latest := g
	latest.Affected = 10
	latest.Reporting = 12
	latest.LastAt = opened.Add(-time.Second)
	v := FleetIncident{ID: "00000000-0000-4000-8000-000000000002", Rule: fleetIncidentRule, Status: "open", Severity: "high", OpenedAt: opened, LastQualifiedAt: escalated, Opening: g, Latest: latest, PeakAffected: 10}
	a := Notification{ID: v.ID + ":opened", IncidentID: v.ID, Rule: fleetIncidentRule, Source: g.Source, Kind: "opened", Severity: "warning", FleetAffected: 3, CreatedAt: opened, EvidenceAt: g.LastAt, Status: "pending", NextAttempt: opened}
	b := a
	b.ID = v.ID + ":severity_increased"
	b.Kind = "severity_increased"
	b.Severity = "high"
	b.FleetAffected = 10
	b.CreatedAt = escalated
	b.EvidenceAt = latest.LastAt
	b.NextAttempt = escalated
	delivered := func(n Notification) Notification {
		n.Status = "delivered"
		n.Attempts = 1
		n.LastResult = "http_204"
		n.NextAttempt = time.Time{}
		return n
	}
	check := func(t *testing.T, q []Notification, w FleetIncident, want string) FleetDeliveryTrace {
		t.Helper()
		before := append([]Notification(nil), q...)
		r := newDiagnosticDeliveryIndex(q).fleetTrace(w, now)
		if r.Status != want || !reflect.DeepEqual(q, before) {
			t.Fatal(r)
		}
		return r
	}
	t.Run("rolling marker and valid escalation", func(t *testing.T) {
		r := check(t, []Notification{delivered(a), b}, v, "retained_trace")
		if len(r.Events) != 2 || r.Events[0].Status != "delivered" || r.Events[1].Status != "ready_to_process" {
			t.Fatal(r)
		}
	})
	t.Run("pruned opening", func(t *testing.T) {
		r := check(t, []Notification{b}, v, "retained_trace")
		if len(r.Events) != 1 || r.Events[0].Kind != "severity_increased" {
			t.Fatal(r)
		}
	})
	t.Run("missing", func(t *testing.T) { check(t, nil, v, "not_retained") })
	t.Run("retry and predecessor", func(t *testing.T) {
		x := a
		x.Attempts = 1
		x.LastResult = "http_503"
		x.NextAttempt = now.Add(time.Second)
		r := check(t, []Notification{x, b}, v, "retained_trace")
		if r.Events[0].Status != "waiting_retry" || r.Events[1].Status != "waiting_predecessor" || r.Events[1].NextAttempt != nil {
			t.Fatal(r)
		}
	})
	t.Run("terminal behind pending", func(t *testing.T) {
		r := check(t, []Notification{a, delivered(b)}, v, "notification_conflict")
		if len(r.Events) != 0 {
			t.Fatal(r)
		}
	})
	t.Run("reverse order", func(t *testing.T) { check(t, []Notification{b, a}, v, "notification_conflict") })
	t.Run("duplicate", func(t *testing.T) { check(t, []Notification{a, a}, v, "queue_unavailable") })
	t.Run("unverified outcome", func(t *testing.T) {
		x := delivered(a)
		x.LastResult = "private-raw"
		r := check(t, []Notification{x}, v, "retained_trace")
		body, _ := json.Marshal(r)
		if r.Events[0].Status != "delivery_state_unverified" || strings.Contains(string(body), "private-raw") {
			t.Fatal(r)
		}
	})
	for _, tc := range []struct {
		name   string
		change func(*Notification)
	}{
		{"opening count", func(n *Notification) { n.FleetAffected++ }},
		{"opening marker", func(n *Notification) { n.EvidenceAt = n.EvidenceAt.Add(-time.Second) }},
		{"source", func(n *Notification) { n.Source = sourceApplication }},
		{"device scope", func(n *Notification) { n.DeviceID = v.ID }},
		{"opening time", func(n *Notification) { n.CreatedAt = n.CreatedAt.Add(time.Second) }},
	} {
		t.Run(tc.name, func(t *testing.T) { x := a; tc.change(&x); check(t, []Notification{x}, v, "notification_conflict") })
	}
	t.Run("escalation above peak", func(t *testing.T) { x := b; x.FleetAffected++; check(t, []Notification{x}, v, "notification_conflict") })
	t.Run("escalation outside marker window", func(t *testing.T) {
		x := b
		x.EvidenceAt = x.CreatedAt.Add(-fleetWindow - time.Second)
		check(t, []Notification{x}, v, "notification_conflict")
	})
	t.Run("high opening cannot escalate", func(t *testing.T) {
		w := v
		w.Opening.Affected = 10
		w.Opening.Reporting = 12
		check(t, []Notification{b}, w, "notification_conflict")
	})
	t.Run("source mismatch incident", func(t *testing.T) {
		w := v
		w.Latest.Source = sourceApplication
		check(t, []Notification{a}, w, "incident_identity_unverified")
	})
	t.Run("invalid peak", func(t *testing.T) {
		w := v
		w.PeakAffected = 9
		check(t, []Notification{a}, w, "incident_identity_unverified")
	})
	t.Run("invalid reporting", func(t *testing.T) {
		w := v
		w.Latest.Reporting = 9
		check(t, []Notification{a}, w, "incident_identity_unverified")
	})
	t.Run("future qualification", func(t *testing.T) {
		w := v
		w.LastQualifiedAt = now.Add(time.Second)
		check(t, []Notification{a}, w, "incident_identity_unverified")
	})
	t.Run("native opening", func(t *testing.T) {
		w := v
		w.Opening.Source = sourceApplication
		w.Latest.Source = sourceApplication
		x := a
		x.Source = sourceApplication
		check(t, []Notification{x}, w, "retained_trace")
	})
}

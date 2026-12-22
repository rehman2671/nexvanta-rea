package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestSecurityDeliveryTrace(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	opened := now.Add(-10 * time.Hour)
	escalated := opened.Add(5 * time.Hour)
	g := SecurityObservation{At: opened, Priority: SecurityPriority{CVE: "CVE-2026-1234", MatchingDevices: 2, Queue: "elevated_review", MetadataStatus: "reviewed_assertion"}}
	latest := g
	latest.At = escalated
	latest.Priority.Queue = "urgent_review"
	latest.Priority.MatchingDevices = 4
	v := SecurityIncident{ID: "00000000-0000-4000-8000-000000000002", Rule: securityIncidentRule, Source: sourceFixture, CVE: g.Priority.CVE, Status: "open", Severity: "high", Opening: g, Latest: latest, PeakMatched: 4}
	ack := SecuritySLAEvent{Kind: "sla_ack_overdue", DueAt: opened.Add(4 * time.Hour), QueuedAt: opened.Add(4 * time.Hour), Severity: "warning"}
	assign := SecuritySLAEvent{Kind: "sla_assignment_overdue", DueAt: opened.Add(4 * time.Hour), QueuedAt: escalated.Add(time.Minute), Severity: "high"}
	v.SLAEvents = []SecuritySLAEvent{ack, assign}
	a := Notification{ID: v.ID + ":opened", IncidentID: v.ID, Rule: securityIncidentRule, Source: v.Source, Kind: "opened", Severity: "warning", SecurityCVE: v.CVE, SecurityMatched: 2, EvidenceAt: opened, CreatedAt: opened, Status: "pending", NextAttempt: opened}
	b := a
	b.Kind = "severity_increased"
	b.ID = v.ID + ":" + b.Kind
	b.Severity = "high"
	b.SecurityMatched = 4
	b.EvidenceAt = escalated
	b.CreatedAt = escalated
	b.NextAttempt = escalated
	notice := func(m SecuritySLAEvent, evidence time.Time) Notification {
		return Notification{ID: v.ID + ":" + m.Kind, IncidentID: v.ID, Rule: securitySLARule, Source: v.Source, Kind: m.Kind, Severity: m.Severity, SecurityCVE: v.CVE, SecuritySLADueAt: &m.DueAt, EvidenceAt: evidence, CreatedAt: m.QueuedAt, Status: "pending", NextAttempt: m.QueuedAt}
	}
	c, d := notice(ack, opened), notice(assign, escalated)
	delivered := func(n Notification) Notification {
		n.Status = "delivered"
		n.Attempts = 1
		n.LastResult = "http_204"
		n.NextAttempt = time.Time{}
		return n
	}
	check := func(t *testing.T, q []Notification, w SecurityIncident, want string) SecurityDeliveryTrace {
		t.Helper()
		before := append([]Notification(nil), q...)
		r := newDiagnosticDeliveryIndex(q).securityTrace(w, now)
		if r.Status != want || !reflect.DeepEqual(q, before) {
			t.Fatal(r)
		}
		return r
	}
	t.Run("historical warning SLA before escalation", func(t *testing.T) {
		r := check(t, []Notification{delivered(a), delivered(c), delivered(b), d}, v, "retained_trace")
		if len(r.Events) != 4 || !r.Events[1].DueAt.Equal(ack.DueAt) || r.Events[3].Status != "ready_to_process" {
			t.Fatal(r)
		}
	})
	t.Run("pruned opening and escalation", func(t *testing.T) {
		r := check(t, []Notification{d}, v, "retained_trace")
		if len(r.Events) != 1 || r.Events[0].Kind != assign.Kind {
			t.Fatal(r)
		}
	})
	t.Run("missing", func(t *testing.T) { check(t, nil, v, "not_retained") })
	t.Run("retry and predecessor", func(t *testing.T) {
		x := a
		x.Attempts = 1
		x.LastResult = "http_503"
		x.NextAttempt = now.Add(time.Second)
		r := check(t, []Notification{x, c, b, d}, v, "retained_trace")
		if r.Events[0].Status != "waiting_retry" || r.Events[1].Status != "waiting_predecessor" || r.Events[3].NextAttempt != nil {
			t.Fatal(r)
		}
	})
	t.Run("terminal behind pending", func(t *testing.T) { check(t, []Notification{a, delivered(c)}, v, "notification_conflict") })
	t.Run("duplicate", func(t *testing.T) { check(t, []Notification{a, a}, v, "queue_unavailable") })
	t.Run("reverse", func(t *testing.T) { check(t, []Notification{b, a}, v, "notification_conflict") })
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
		n      Notification
		change func(*Notification)
	}{
		{"source", a, func(n *Notification) { n.Source = advisoryCurated }},
		{"CVE", a, func(n *Notification) { n.SecurityCVE = "CVE-2026-1235" }},
		{"opening count", a, func(n *Notification) { n.SecurityMatched++ }},
		{"opening time", a, func(n *Notification) { n.CreatedAt = n.CreatedAt.Add(time.Second); n.EvidenceAt = n.CreatedAt }},
		{"escalation above peak", b, func(n *Notification) { n.SecurityMatched++ }},
		{"SLA wrong due", c, func(n *Notification) { x := opened.Add(time.Hour); n.SecuritySLADueAt = &x }},
		{"SLA wrong queued time", d, func(n *Notification) { n.CreatedAt = n.CreatedAt.Add(time.Second) }},
		{"SLA wrong historical severity", c, func(n *Notification) { n.Severity = "high" }},
		{"SLA marker missing", d, func(n *Notification) { n.Kind = "sla_unresolved_overdue"; n.ID = v.ID + ":" + n.Kind }},
		{"future evidence", d, func(n *Notification) { n.EvidenceAt = now }},
	} {
		t.Run(tc.name, func(t *testing.T) { x := tc.n; tc.change(&x); check(t, []Notification{x}, v, "notification_conflict") })
	}
	t.Run("bad marker historical policy", func(t *testing.T) {
		w := v
		w.SLAEvents = append([]SecuritySLAEvent(nil), v.SLAEvents...)
		w.SLAEvents[0].DueAt = opened.Add(time.Hour)
		check(t, []Notification{c}, w, "incident_identity_unverified")
	})
	t.Run("duplicate marker", func(t *testing.T) {
		w := v
		w.SLAEvents = []SecuritySLAEvent{ack, ack}
		check(t, []Notification{c}, w, "incident_identity_unverified")
	})
	t.Run("warning after high", func(t *testing.T) {
		x := c
		x.CreatedAt = d.CreatedAt
		check(t, []Notification{delivered(b), x}, v, "notification_conflict")
	})
	t.Run("invalid peak", func(t *testing.T) {
		w := v
		w.PeakMatched = 3
		check(t, []Notification{a}, w, "incident_identity_unverified")
	})
	t.Run("native curated", func(t *testing.T) {
		w := v
		w.Source = advisoryCurated
		x := a
		x.Source = w.Source
		check(t, []Notification{x}, w, "retained_trace")
	})
}

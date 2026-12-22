package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestCapacityDeliveryTrace(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 10, 0, 0, time.UTC)
	opened := now.Add(-5 * time.Minute)
	escalated := now.Add(-3 * time.Minute)
	closed := now.Add(-time.Minute)
	v := CapacityIncident{ID: "00000000-0000-4000-8000-000000000002", DeviceID: "00000000-0000-4000-8000-000000000001", Source: sourceFixture, Status: "warning_cleared", Severity: "high", OpenedAt: opened, LastEvidenceAt: closed, LastWarningAt: escalated, LastStatus: "no_rising_trend", LastUsageBP: 8500, ClosedAt: &closed}
	makeNotice := func(kind, severity, status string, bp int, at time.Time) Notification {
		return Notification{ID: v.ID + ":" + kind, IncidentID: v.ID, DeviceID: v.DeviceID, Source: v.Source, Kind: kind, Severity: severity, ForecastStatus: status, UsageBP: bp, CreatedAt: at, EvidenceAt: at, Status: "pending", NextAttempt: at}
	}
	a := makeNotice("opened", "warning", "projected_threshold", 8800, opened)
	b := makeNotice("severity_increased", "high", "threshold_reached", 9700, escalated)
	c := makeNotice("warning_cleared", "high", "no_rising_trend", 8500, closed)
	delivered := func(n Notification) Notification {
		n.Status = "delivered"
		n.Attempts = 1
		n.LastResult = "http_204"
		n.NextAttempt = time.Time{}
		return n
	}
	check := func(t *testing.T, q []Notification, w CapacityIncident, owner, status string) CapacityDeliveryTrace {
		t.Helper()
		before := append([]Notification(nil), q...)
		r := newDiagnosticDeliveryIndex(q).capacityTrace(w, owner, now)
		if r.Status != status || !reflect.DeepEqual(q, before) {
			t.Fatal(r)
		}
		return r
	}
	t.Run("all events", func(t *testing.T) {
		r := check(t, []Notification{delivered(a), delivered(b), c}, v, v.DeviceID, "retained_trace")
		if len(r.Events) != 3 || r.Events[0].Status != "delivered" || r.Events[1].Status != "delivered" || r.Events[2].Status != "ready_to_process" {
			t.Fatal(r)
		}
	})
	t.Run("pruned opening", func(t *testing.T) {
		r := check(t, []Notification{delivered(b), c}, v, v.DeviceID, "retained_trace")
		if len(r.Events) != 2 || r.Events[0].Kind != "severity_increased" {
			t.Fatal(r)
		}
	})
	t.Run("missing", func(t *testing.T) {
		r := check(t, nil, v, v.DeviceID, "not_retained")
		if len(r.Events) != 0 {
			t.Fatal(r)
		}
	})
	t.Run("retry and predecessor", func(t *testing.T) {
		x := a
		x.Attempts = 1
		x.LastResult = "http_503"
		x.NextAttempt = now.Add(time.Second)
		r := check(t, []Notification{x, b, c}, v, v.DeviceID, "retained_trace")
		if r.Events[0].Status != "waiting_retry" || r.Events[1].Status != "waiting_predecessor" || r.Events[2].NextAttempt != nil {
			t.Fatal(r)
		}
	})
	t.Run("open episode", func(t *testing.T) {
		w := v
		w.Status = "open"
		w.ClosedAt = nil
		r := check(t, []Notification{delivered(a), b}, w, w.DeviceID, "retained_trace")
		if len(r.Events) != 2 {
			t.Fatal(r)
		}
		check(t, []Notification{c}, w, w.DeviceID, "notification_conflict")
	})
	t.Run("wrong owner", func(t *testing.T) {
		check(t, []Notification{a}, v, "00000000-0000-4000-8000-000000000003", "incident_identity_unverified")
	})
	t.Run("queue duplicate", func(t *testing.T) { check(t, []Notification{a, a}, v, v.DeviceID, "queue_unavailable") })
	t.Run("reverse order", func(t *testing.T) { check(t, []Notification{b, a}, v, v.DeviceID, "notification_conflict") })
	t.Run("terminal behind pending", func(t *testing.T) {
		r := check(t, []Notification{a, delivered(b)}, v, v.DeviceID, "notification_conflict")
		if len(r.Events) != 0 {
			t.Fatal(r)
		}
	})
	t.Run("high opening cannot escalate", func(t *testing.T) {
		x := a
		x.Severity = "high"
		x.UsageBP = 9700
		x.ForecastStatus = "threshold_reached"
		check(t, []Notification{x, b}, v, v.DeviceID, "notification_conflict")
	})
	for _, tc := range []struct {
		name   string
		change func(*Notification)
	}{
		{"source", func(x *Notification) { x.Source = performanceWindows }},
		{"wrong device", func(x *Notification) { x.DeviceID = "00000000-0000-4000-8000-000000000003" }},
		{"wrong opening time", func(x *Notification) { x.CreatedAt = x.CreatedAt.Add(time.Second) }},
		{"wrong rule", func(x *Notification) { x.Rule = "REL-002"; x.Severity = "high" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := a
			tc.change(&x)
			check(t, []Notification{x}, v, v.DeviceID, "notification_conflict")
		})
	}
	t.Run("wrong clearance usage", func(t *testing.T) {
		x := c
		x.UsageBP++
		check(t, []Notification{x}, v, v.DeviceID, "notification_conflict")
	})
	t.Run("wrong clearance time", func(t *testing.T) {
		x := c
		x.EvidenceAt = x.EvidenceAt.Add(-time.Second)
		check(t, []Notification{x}, v, v.DeviceID, "notification_conflict")
	})
	t.Run("unverified outcome", func(t *testing.T) {
		x := delivered(a)
		x.LastResult = "private-raw"
		r := check(t, []Notification{x}, v, v.DeviceID, "retained_trace")
		body, _ := json.Marshal(r)
		if r.Events[0].Status != "delivery_state_unverified" || strings.Contains(string(body), "private-raw") {
			t.Fatal(r)
		}
	})
}

package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDiagnosticDeliveryTrace(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	v := DiagnosticIncident{ID: "00000000-0000-4000-8000-000000000002", DeviceID: "00000000-0000-4000-8000-000000000001", Rule: "REL-002", Source: sourceWindows, Channel: "System", Severity: "high", OpenedAt: now, EvidenceAt: now.Add(-time.Second)}
	n := Notification{ID: v.ID + ":opened", IncidentID: v.ID, DeviceID: v.DeviceID, Rule: v.Rule, Source: v.Source, Severity: v.Severity, Kind: "opened", CreatedAt: v.OpenedAt, EvidenceAt: v.EvidenceAt, Status: "pending", NextAttempt: now}
	check := func(t *testing.T, q []Notification, incident DiagnosticIncident, device, status string, at time.Time) DiagnosticDeliveryTrace {
		t.Helper()
		before := append([]Notification(nil), q...)
		got := newDiagnosticDeliveryIndex(q).trace(incident, device, at)
		if got.Status != status || !reflect.DeepEqual(before, q) {
			t.Fatal(got, q)
		}
		return got
	}
	t.Run("not retained", func(t *testing.T) { check(t, nil, v, v.DeviceID, "not_retained", now) })
	t.Run("initial pending", func(t *testing.T) {
		r := check(t, []Notification{n}, v, v.DeviceID, "ready_to_process", now)
		if r.Attempts != 0 || r.NextAttempt == nil || !r.NextAttempt.Equal(now) {
			t.Fatal(r)
		}
	})
	t.Run("retry", func(t *testing.T) {
		x := n
		x.Attempts = 1
		x.LastResult = "http_503"
		x.NextAttempt = now.Add(5 * time.Second)
		r := check(t, []Notification{x}, v, v.DeviceID, "waiting_retry", now)
		if r.ResultClass != "retryable_http" || r.Attempts != 1 {
			t.Fatal(r)
		}
		check(t, []Notification{x}, v, v.DeviceID, "ready_to_process", x.NextAttempt)
	})
	t.Run("delivered", func(t *testing.T) {
		x := n
		x.Status = "delivered"
		x.Attempts = 2
		x.LastResult = "http_204"
		x.NextAttempt = time.Time{}
		r := check(t, []Notification{x}, v, v.DeviceID, "delivered", now)
		if r.ResultClass != "receiver_accepted" || r.NextAttempt != nil {
			t.Fatal(r)
		}
	})
	t.Run("failed", func(t *testing.T) {
		x := n
		x.Status = "failed"
		x.Attempts = 5
		x.LastResult = "transport_error"
		x.NextAttempt = time.Time{}
		check(t, []Notification{x}, v, v.DeviceID, "failed", now)
	})
	t.Run("application", func(t *testing.T) {
		w := v
		w.Rule = "REL-003"
		w.Channel = "Application"
		w.Source = sourceFixture
		w.Severity = "warning"
		x := n
		x.Rule = w.Rule
		x.Source = w.Source
		x.Severity = w.Severity
		check(t, []Notification{x}, w, w.DeviceID, "ready_to_process", now)
	})
	t.Run("unrelated record", func(t *testing.T) {
		x := n
		x.IncidentID = "00000000-0000-4000-8000-000000000003"
		x.ID = x.IncidentID + ":opened"
		check(t, []Notification{x}, v, v.DeviceID, "not_retained", now)
	})
	t.Run("queue duplicate", func(t *testing.T) { check(t, []Notification{n, n}, v, v.DeviceID, "queue_unavailable", now) })
	t.Run("queue overflow", func(t *testing.T) {
		check(t, make([]Notification, notificationLimit+1), v, v.DeviceID, "queue_unavailable", now)
	})
	t.Run("device mismatch", func(t *testing.T) {
		check(t, []Notification{n}, v, "00000000-0000-4000-8000-000000000003", "incident_identity_unverified", now)
	})
	t.Run("wrong channel", func(t *testing.T) {
		w := v
		w.Channel = "Application"
		check(t, []Notification{n}, w, w.DeviceID, "incident_identity_unverified", now)
	})
	t.Run("multiple same incident", func(t *testing.T) {
		x := n
		x.ID = v.ID + ":other"
		x.Kind = "other"
		check(t, []Notification{n, x}, v, v.DeviceID, "notification_conflict", now)
	})
	for _, tc := range []struct {
		name   string
		change func(*Notification)
	}{
		{"source", func(x *Notification) { x.Source = sourceFixture }},
		{"device", func(x *Notification) { x.DeviceID = "00000000-0000-4000-8000-000000000003" }},
		{"rule", func(x *Notification) { x.Rule = "REL-003"; x.Severity = "warning"; x.Source = sourceApplication }},
		{"creation", func(x *Notification) { x.CreatedAt = now.Add(time.Second) }},
		{"evidence", func(x *Notification) { x.EvidenceAt = now }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := n
			tc.change(&x)
			check(t, []Notification{x}, v, v.DeviceID, "notification_conflict", now)
		})
	}
	for _, tc := range []struct {
		name   string
		change func(*Notification)
	}{
		{"false delivered", func(x *Notification) {
			x.Status = "delivered"
			x.Attempts = 1
			x.LastResult = "private-raw"
			x.NextAttempt = time.Time{}
		}},
		{"early terminal failure", func(x *Notification) {
			x.Status = "failed"
			x.Attempts = 1
			x.LastResult = "http_503"
			x.NextAttempt = time.Time{}
		}},
		{"pending accepted", func(x *Notification) { x.Attempts = 1; x.LastResult = "http_204" }},
		{"terminal retry timestamp", func(x *Notification) { x.Status = "delivered"; x.Attempts = 1; x.LastResult = "http_204" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := n
			tc.change(&x)
			r := check(t, []Notification{x}, v, v.DeviceID, "delivery_state_unverified", now)
			b, _ := json.Marshal(r)
			if r.Attempts != 0 || r.ResultClass != "" || r.NextAttempt != nil || strings.Contains(string(b), "private-raw") {
				t.Fatal(r, string(b))
			}
		})
	}
}

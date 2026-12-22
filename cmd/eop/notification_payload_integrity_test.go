package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func payloadCapacityNotice(incident, kind string, n time.Time) Notification {
	return Notification{ID: incident + ":" + kind, IncidentID: incident, DeviceID: "00000000-0000-4000-8000-000000000001", Source: sourceFixture, Kind: kind, Severity: "high", UsageBP: 9700, ForecastStatus: "threshold_reached", EvidenceAt: n, CreatedAt: n, Status: "pending", NextAttempt: n}
}

func TestNotificationPayloadIntegrity(t *testing.T) {
	n := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	id := "00000000-0000-4000-8000-000000000002"
	base := payloadCapacityNotice(id, "opened", n)
	restart := base
	restart.Rule = "REL-002"
	restart.Source = sourceWindows
	restart.UsageBP = 0
	restart.ForecastStatus = ""
	application := restart
	application.Rule = "REL-003"
	application.Source = sourceApplication
	application.Severity = "warning"
	fleet := application
	fleet.Rule = fleetIncidentRule
	fleet.DeviceID = ""
	fleet.FleetAffected = 3
	security := fleet
	security.Rule = securityIncidentRule
	security.Source = advisoryCurated
	security.FleetAffected = 0
	security.SecurityCVE = "CVE-2026-1234"
	security.SecurityMatched = 1
	sla := security
	sla.Rule = securitySLARule
	sla.Kind = "sla_ack_overdue"
	sla.ID = id + ":" + sla.Kind
	sla.SecurityMatched = 0
	due := n.Add(-time.Hour)
	sla.SecuritySLADueAt = &due
	projected := base
	projected.Severity = "warning"
	projected.UsageBP = 8800
	projected.ForecastStatus = "projected_threshold"
	cleared := base
	cleared.Kind = "warning_cleared"
	cleared.ID = id + ":" + cleared.Kind
	cleared.UsageBP = 8500
	cleared.ForecastStatus = "no_rising_trend"
	cases := []struct {
		name   string
		notice Notification
		mutate func(*Notification)
	}{
		{"unknown rule", base, func(v *Notification) { v.Rule = "UNKNOWN" }},
		{"wrong identity", base, func(v *Notification) { v.ID = "other" }},
		{"invalid device", base, func(v *Notification) { v.DeviceID = "other" }},
		{"future evidence", base, func(v *Notification) { v.EvidenceAt = n.Add(time.Second) }},
		{"missing creation", base, func(v *Notification) { v.CreatedAt = time.Time{} }},
		{"unsupported severity", base, func(v *Notification) { v.Severity = "critical" }},
		{"capacity source", base, func(v *Notification) { v.Source = sourceWindows }},
		{"capacity overflow", base, func(v *Notification) { v.UsageBP = 10001 }},
		{"capacity false threshold", base, func(v *Notification) { v.UsageBP = 9400 }},
		{"invalid clearance", cleared, func(v *Notification) { v.UsageBP = 9300 }},
		{"restart source", restart, func(v *Notification) { v.Source = sourceApplication }},
		{"application source", application, func(v *Notification) { v.Source = sourceWindows }},
		{"fleet count", fleet, func(v *Notification) { v.FleetAffected = 2 }},
		{"fleet device scope", fleet, func(v *Notification) { v.DeviceID = base.DeviceID }},
		{"security CVE", security, func(v *Notification) { v.SecurityCVE = "invalid" }},
		{"security count", security, func(v *Notification) { v.SecurityMatched = 0 }},
		{"SLA missing due", sla, func(v *Notification) { v.SecuritySLADueAt = nil }},
		{"SLA future due", sla, func(v *Notification) { x := n.Add(time.Second); v.SecuritySLADueAt = &x }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := tc.notice
			tc.mutate(&v)
			calls := 0
			c := &http.Client{Transport: deliveryIntegrityTransport(func(*http.Request) (*http.Response, error) {
				calls++
				return &http.Response{StatusCode: 204, Body: io.NopCloser(strings.NewReader(""))}, nil
			})}
			result := sendNotification(context.Background(), c, "http://127.0.0.1:8444/notifications", v)
			if result.accepted || result.retry || result.label != "invalid_payload" || calls != 0 {
				t.Fatal(result, calls)
			}
		})
	}
	for _, v := range []Notification{base, projected, cleared, restart, application, fleet, security, sla} {
		c := &http.Client{Transport: deliveryIntegrityTransport(func(r *http.Request) (*http.Response, error) {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["notification_id"] != v.ID || r.Header.Get("Idempotency-Key") != v.ID {
				t.Fatal(body, err)
			}
			if v.DeviceID == "" && body["device_id"] != nil {
				t.Fatal("aggregate scope leaked device identity", body)
			}
			return &http.Response{StatusCode: 204, Body: io.NopCloser(strings.NewReader(""))}, nil
		})}
		if r := sendNotification(context.Background(), c, "http://127.0.0.1:8444/notifications", v); !r.accepted {
			t.Fatal(v, r)
		}
	}
}

func TestNotificationInvalidPayloadIsolation(t *testing.T) {
	n := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	invalid := payloadCapacityNotice("00000000-0000-4000-8000-000000000002", "opened", n)
	invalid.Source = "unknown"
	valid := payloadCapacityNotice("00000000-0000-4000-8000-000000000003", "opened", n)
	s := &store{dir: t.TempDir(), s: State{Notifications: []Notification{invalid, valid}}}
	calls := 0
	c := &http.Client{Transport: deliveryIntegrityTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Header.Get("Idempotency-Key") != valid.ID {
			t.Error("invalid dispatch")
		}
		return &http.Response{StatusCode: 204, Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	for i := 0; i < 2; i++ {
		if ok, err := deliverOne(context.Background(), s, c, "http://127.0.0.1:8444/notifications", n); !ok || err != nil {
			t.Fatal(ok, err)
		}
	}
	got := s.s.Notifications[0]
	if got.Status != "failed" || got.LastResult != "invalid_payload" || got.Attempts != 1 || !got.NextAttempt.IsZero() || s.s.Notifications[1].Status != "delivered" || calls != 1 {
		t.Fatal(s.s.Notifications, calls)
	}
}

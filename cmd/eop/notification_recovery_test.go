package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestNotificationRecovery(t *testing.T) {
	now := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	base := managerNotice("00000000-0000-4000-8000-000000000002", "opened", now.Add(-20*time.Minute))
	seconds := func(v int64) *int64 { return &v }
	pending := NotificationOperationsRow{PayloadValid: true, State: "ready_to_process", PendingAgeSeconds: seconds(1200), EligibleDelaySeconds: seconds(1200)}
	terminal := func(label string, attempts int) Notification {
		n := base
		n.Status, n.LastResult, n.Attempts, n.NextAttempt = "failed", label, attempts, time.Time{}
		return n
	}
	failed := NotificationOperationsRow{PayloadValid: true, State: "failed"}
	accepted := terminal("http_204", 1)
	accepted.Status = "delivered"
	retry := base
	retry.Attempts, retry.LastResult, retry.NextAttempt = 1, "http_503", now.Add(time.Second)
	cases := []struct {
		name string
		n    Notification
		row  NotificationOperationsRow
		want string
	}{
		{"overdue", base, pending, "overdue_eligible"},
		{"payload", base, NotificationOperationsRow{}, "payload_review"},
		{"retry exhausted HTTP", terminal("http_503", notificationAttempts), failed, "retry_exhausted"},
		{"retry exhausted transport", terminal("transport_error", notificationAttempts), failed, "retry_exhausted"},
		{"premature terminal", terminal("http_503", 1), failed, "state_review"},
		{"rejected", terminal("http_400", 1), failed, "receiver_rejection"},
		{"local", terminal("request_error", 1), failed, "local_failure"},
		{"unknown", terminal("private-result", 1), failed, "state_review"},
		{"accepted", accepted, NotificationOperationsRow{PayloadValid: true, State: "delivered"}, "receiver_accepted"},
		{"aged predecessor", base, NotificationOperationsRow{PayloadValid: true, State: "waiting_predecessor", PendingAgeSeconds: seconds(900)}, "aged_predecessor"},
		{"predecessor", base, NotificationOperationsRow{PayloadValid: true, State: "waiting_predecessor", PendingAgeSeconds: seconds(899)}, "waiting_predecessor"},
		{"aged retry", retry, NotificationOperationsRow{PayloadValid: true, State: "waiting_retry", PendingAgeSeconds: seconds(900)}, "aged_pending"},
		{"retry scheduled", retry, NotificationOperationsRow{PayloadValid: true, State: "waiting_retry", PendingAgeSeconds: seconds(899)}, "retry_scheduled"},
		{"ready", base, NotificationOperationsRow{PayloadValid: true, State: "ready_to_process", PendingAgeSeconds: seconds(299), EligibleDelaySeconds: seconds(299)}, "ready"},
		{"unmeasured", base, NotificationOperationsRow{PayloadValid: true, State: "ready_to_process"}, "state_review"},
		{"state contradiction", retry, pending, "state_review"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := notificationRecoveryCode(tc.n, tc.row, &NotificationOperationsReport{AsOf: now}); got != tc.want {
				t.Fatal(got, tc.want)
			}
		})
	}
	q := []Notification{base, terminal("private-result", 1), accepted}
	before := append([]Notification(nil), q...)
	r := NotificationOperationsReport{AsOf: now, QueueValid: true, Rows: []NotificationOperationsRow{pending, failed, {PayloadValid: true, State: "delivered"}}}
	s := makeNotificationRecovery(q, &r)
	if !s.Available || s.Status != "review_required" || len(s.Categories) != 3 || s.Categories[0].Code != "state_review" || s.Categories[1].Code != "overdue_eligible" || r.Rows[0].RecoveryCode != "overdue_eligible" || !reflect.DeepEqual(q, before) {
		t.Fatal(s, r.Rows)
	}
	body, _ := json.Marshal(s)
	if strings.Contains(string(body), base.ID) || strings.Contains(string(body), "private-result") {
		t.Fatal(string(body))
	}
}

func TestNotificationRecoveryBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	for _, r := range []NotificationOperationsReport{{AsOf: now}, {QueueValid: true}, {AsOf: now, QueueValid: true, Rows: []NotificationOperationsRow{{}}}} {
		if s := makeNotificationRecovery(nil, &r); s.Available || s.Status != "unavailable" || len(s.Categories) != 0 {
			t.Fatal(s)
		}
	}
	r := NotificationOperationsReport{AsOf: now, QueueValid: true}
	if s := makeNotificationRecovery(nil, &r); !s.Available || s.Status != "no_review_signal" || len(s.Categories) != 0 {
		t.Fatal(s)
	}
}

package main

import (
	"reflect"
	"testing"
	"time"
)

func TestNotificationAging(t *testing.T) {
	now := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	id := "00000000-0000-4000-8000-000000000002"
	old := managerNotice(id, "opened", now.Add(-15*time.Minute))
	old.Attempts = 1
	old.LastResult = "http_503"
	old.NextAttempt = now.Add(time.Second)
	blocked := managerNotice(id, "severity_increased", now.Add(-15*time.Minute))
	ready := managerNotice("00000000-0000-4000-8000-000000000003", "opened", now.Add(-5*time.Minute))
	fresh := managerNotice("00000000-0000-4000-8000-000000000004", "opened", now.Add(-5*time.Minute+time.Second))
	future := managerNotice("00000000-0000-4000-8000-000000000005", "opened", now.Add(time.Second))
	invalid := managerNotice("00000000-0000-4000-8000-000000000006", "opened", now.Add(-time.Hour))
	invalid.LastResult = "private-result"
	terminal := managerNotice("00000000-0000-4000-8000-000000000007", "opened", now.Add(-time.Hour))
	terminal.Status = "delivered"
	terminal.NextAttempt = time.Time{}
	terminal.Attempts = 1
	terminal.LastResult = "http_204"
	q := []Notification{old, blocked, ready, fresh, future, invalid, terminal}
	before := append([]Notification(nil), q...)
	r := makeNotificationOperations(q, now)
	a := r.Aging
	if a == nil || a.MeasuredPending != 4 || a.UnverifiedPending != 2 || a.AgedPending != 2 || a.OverdueReady != 1 || a.AgedPredecessor != 1 || a.OldestPendingSeconds == nil || *a.OldestPendingSeconds != 900 || a.MaxReadyDelaySeconds == nil || *a.MaxReadyDelaySeconds != 300 {
		t.Fatal(a)
	}
	if r.Rows[0].EligibleDelaySeconds != nil || r.Rows[1].EligibleDelaySeconds != nil || r.Rows[2].EligibleDelaySeconds == nil || *r.Rows[2].EligibleDelaySeconds != 300 || r.Rows[4].PendingAgeSeconds != nil || r.Rows[5].PendingAgeSeconds != nil || r.Rows[6].PendingAgeSeconds != nil || !reflect.DeepEqual(q, before) {
		t.Fatal(r.Rows)
	}
	m := notificationManagerSummary(r)
	if !reflect.DeepEqual(m.Aging, a) {
		t.Fatal(m)
	}
	found := map[string]int{}
	for _, lane := range notificationManagerReview(m) {
		found[lane.Reason] = lane.Count
	}
	if found["Pending notices aged at least 15 minutes"] != 2 || found["Eligible notices overdue at least 5 minutes"] != 1 || found["Aged notices waiting for predecessor"] != 1 || found["Pending timing evidence unverified"] != 2 {
		t.Fatal(found)
	}
}

func TestNotificationAgingBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	a := managerNotice("00000000-0000-4000-8000-000000000002", "opened", now)
	t.Run("empty measured zero", func(t *testing.T) {
		r := makeNotificationOperations(nil, now)
		if r.Aging == nil || r.Aging.MeasuredPending != 0 || r.Aging.OldestPendingSeconds != nil {
			t.Fatal(r.Aging)
		}
	})
	t.Run("invalid queue", func(t *testing.T) {
		r := makeNotificationOperations([]Notification{a, a}, now)
		if r.Aging != nil || notificationManagerSummary(r).Aging != nil {
			t.Fatal(r.Aging)
		}
	})
	t.Run("overflow", func(t *testing.T) {
		if r := makeNotificationOperations(make([]Notification, notificationLimit+1), now); r.Aging != nil {
			t.Fatal(r.Aging)
		}
	})
	t.Run("exactly eligible", func(t *testing.T) {
		r := makeNotificationOperations([]Notification{a}, now)
		if r.Aging == nil || r.Aging.OverdueReady != 0 || r.Rows[0].EligibleDelaySeconds == nil || *r.Rows[0].EligibleDelaySeconds != 0 {
			t.Fatal(r)
		}
	})
	t.Run("retry earlier than creation", func(t *testing.T) {
		v := a
		v.Attempts = 1
		v.LastResult = "http_503"
		v.NextAttempt = now.Add(-time.Second)
		r := makeNotificationOperations([]Notification{v}, now)
		if r.Aging == nil || r.Aging.UnverifiedPending != 1 || r.Aging.MeasuredPending != 0 || r.Rows[0].EligibleDelaySeconds != nil {
			t.Fatal(r)
		}
	})
}

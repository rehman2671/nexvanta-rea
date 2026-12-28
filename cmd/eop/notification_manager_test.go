package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestNotificationManagerSummary(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	id := "00000000-0000-4000-8000-000000000002"
	first := managerNotice(id, "opened", now)
	first.NextAttempt = now.Add(time.Minute)
	first.Attempts = 1
	first.LastResult = "http_503"
	second := managerNotice(id, "severity_increased", now)
	failed := managerNotice(id, "warning_cleared", now)
	failed.UsageBP, failed.ForecastStatus, failed.Status = 8500, "no_rising_trend", "failed"
	failed.NextAttempt = time.Time{}
	failed.Attempts = 1
	failed.LastResult = "http_400"
	other := managerNotice("00000000-0000-4000-8000-000000000003", "opened", now)
	other.Source = performanceWindows
	invalid := managerNotice("00000000-0000-4000-8000-000000000004", "opened", now)
	invalid.Source = "private-invalid-source"
	q := []Notification{first, second, failed, other, invalid}
	before := append([]Notification(nil), q...)
	r := makeNotificationOperations(q, now)
	m := notificationManagerSummary(r)
	if !m.BreakdownAvailable || !m.IncidentGroupsAvailable || m.IncidentGroups != 2 || m.GroupsWithFailures != 1 || m.GroupsWithPending != 2 || m.Pending != 4 || m.Ready != 2 || m.WaitingRetry != 1 || m.WaitingPredecessor != 1 || m.InvalidPayloads != 1 || m.Failed != 1 {
		t.Fatal(m)
	}
	if len(r.IncidentGroups) != 2 || r.IncidentGroups[0].IncidentID != id || r.IncidentGroups[0].Pending != 2 || r.IncidentGroups[0].Failed != 1 || r.IncidentGroups[0].WaitingPredecessor != 1 || r.IncidentGroups[1].Ready != 1 {
		t.Fatal(r.IncidentGroups)
	}
	lanes := notificationManagerReview(m)
	if len(lanes) != 4 || lanes[0].Count != 1 || lanes[1].Count != 1 || lanes[2].Count != 1 || lanes[3].Count != 1 || lanes[3].Reason != "Pending timing evidence unverified" {
		t.Fatal(lanes)
	}
	b, err := json.Marshal(struct {
		Summary NotificationManagerSummary
		Review  []OperationsReview
	}{m, lanes})
	if err != nil || strings.Contains(string(b), id) || strings.Contains(string(b), "private-invalid-source") || !reflect.DeepEqual(q, before) {
		t.Fatal(string(b), err)
	}
	if !reflect.DeepEqual(r, makeNotificationOperations(q, now)) {
		t.Fatal("nondeterministic report")
	}
}

func TestNotificationManagerBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	a := managerNotice("00000000-0000-4000-8000-000000000002", "opened", now)
	t.Run("empty", func(t *testing.T) {
		m := notificationManagerSummary(makeNotificationOperations(nil, now))
		if m.Status != "empty" || !m.IncidentGroupsAvailable || len(notificationManagerReview(m)) != 0 {
			t.Fatal(m)
		}
	})
	t.Run("invalid queue", func(t *testing.T) {
		r := makeNotificationOperations([]Notification{a, a}, now)
		m := notificationManagerSummary(r)
		if !m.BreakdownAvailable || m.IncidentGroupsAvailable || len(r.IncidentGroups) != 0 || m.QueueBlocked != 2 || len(notificationManagerReview(m)) != 2 {
			t.Fatal(r, m)
		}
	})
	t.Run("overflow", func(t *testing.T) {
		m := notificationManagerSummary(makeNotificationOperations(make([]Notification, notificationLimit+1), now))
		if m.BreakdownAvailable || m.IncidentGroupsAvailable || len(notificationManagerReview(m)) != 1 || m.Retained != notificationLimit+1 {
			t.Fatal(m)
		}
	})
	t.Run("source separation", func(t *testing.T) {
		b := managerNotice(a.IncidentID, "severity_increased", now)
		b.Source = performanceWindows
		r := makeNotificationOperations([]Notification{a, b}, now)
		if len(r.IncidentGroups) != 2 || r.IncidentGroups[0].Source == r.IncidentGroups[1].Source || r.IncidentGroups[1].WaitingPredecessor != 1 {
			t.Fatal(r)
		}
	})
	t.Run("full nonprunable", func(t *testing.T) {
		q := make([]Notification, notificationLimit)
		for i := range q {
			q[i] = managerNotice(fmt.Sprintf("00000000-0000-4000-8000-%012d", i+10), "opened", now)
		}
		m := notificationManagerSummary(makeNotificationOperations(q, now))
		lanes := notificationManagerReview(m)
		if m.Status != "capacity_exhausted" || m.IncidentGroups != notificationLimit || len(lanes) != 1 || lanes[0].Unit != "queues" {
			t.Fatal(m, lanes)
		}
		q[0].Status = "delivered"
		q[0].NextAttempt = time.Time{}
		q[0].Attempts = 1
		q[0].LastResult = "http_204"
		m = notificationManagerSummary(makeNotificationOperations(q, now))
		if m.Status == "capacity_exhausted" || len(notificationManagerReview(m)) != 0 {
			t.Fatal(m)
		}
	})
}

func managerNotice(id, kind string, now time.Time) Notification {
	return Notification{ID: id + ":" + kind, IncidentID: id, DeviceID: "00000000-0000-4000-8000-000000000001", Source: sourceFixture, Kind: kind, Severity: "high", UsageBP: 9700, ForecastStatus: "threshold_reached", EvidenceAt: now, CreatedAt: now, Status: "pending", NextAttempt: now}
}

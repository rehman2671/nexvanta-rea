package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestNotificationDependencies(t *testing.T) {
	now := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	a := managerNotice("00000000-0000-4000-8000-000000000002", "opened", now.Add(-20*time.Minute))
	a.Attempts, a.LastResult, a.NextAttempt = 1, "http_503", now.Add(time.Minute)
	b := managerNotice(a.IncidentID, "severity_increased", now)
	b.Source = performanceWindows
	c := managerNotice(a.IncidentID, "warning_cleared", now)
	c.UsageBP, c.ForecastStatus = 8500, "no_rising_trend"
	d := managerNotice("00000000-0000-4000-8000-000000000003", "opened", now)
	e := managerNotice(d.IncidentID, "severity_increased", now)
	f := managerNotice("00000000-0000-4000-8000-000000000004", "opened", now)
	f.Status, f.LastResult, f.Attempts, f.NextAttempt = "delivered", "http_204", 1, time.Time{}
	g := managerNotice(f.IncidentID, "severity_increased", now)
	q := []Notification{a, d, b, f, e, c, g}
	before := append([]Notification(nil), q...)
	r := makeNotificationOperations(q, now)
	s := r.Dependencies
	if s == nil || !s.Available || s.BlockingHeads != 2 || s.BlockedNotices != 3 || s.HeadsNeedingReview != 1 || s.BlockedBehindReview != 2 || s.CrossSourceBlocked != 1 || s.UnverifiedSourceBlocked != 0 || s.MaxBlockedPerHead != 2 {
		t.Fatal(s)
	}
	if r.Rows[0].BlocksPending != 2 || r.Rows[1].BlocksPending != 1 || r.Rows[6].Dependency != nil || r.Rows[6].BlocksPending != 0 {
		t.Fatal(r.Rows)
	}
	if got := r.Rows[2].Dependency; got == nil || got.HeadPosition != 1 || got.PreviousPosition != 1 || got.PendingAhead != 1 || got.SourceRelation != "different_source" || got.HeadRecoveryCode != "aged_pending" || got.HeadState != "waiting_retry" {
		t.Fatal(got)
	}
	if got := r.Rows[5].Dependency; got == nil || got.HeadPosition != 1 || got.PreviousPosition != 3 || got.PendingAhead != 2 || got.SourceRelation != "same_source" {
		t.Fatal(got)
	}
	if got := r.Rows[4].Dependency; got == nil || got.HeadPosition != 2 || got.PreviousPosition != 2 || got.HeadRecoveryCode != "ready" {
		t.Fatal(got)
	}
	body, _ := json.Marshal(s)
	if strings.Contains(string(body), a.IncidentID) || strings.Contains(string(body), b.Source) || !reflect.DeepEqual(q, before) || !reflect.DeepEqual(r, makeNotificationOperations(q, now)) {
		t.Fatal("summary leaks or state changed", string(body))
	}
}

func TestNotificationDependencyBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	a := managerNotice("00000000-0000-4000-8000-000000000002", "opened", now)
	b := managerNotice(a.IncidentID, "severity_increased", now)
	t.Run("invalid payload head still blocks", func(t *testing.T) {
		x := a
		x.Source = "private-source"
		r := makeNotificationOperations([]Notification{x, b}, now)
		s, link := r.Dependencies, r.Rows[1].Dependency
		if s == nil || !s.Available || s.UnverifiedSourceBlocked != 1 || s.HeadsNeedingReview != 1 || s.BlockedBehindReview != 1 || link == nil || link.HeadPosition != 1 || link.HeadRecoveryCode != "payload_review" || link.SourceRelation != "unverified" || r.Rows[0].ID != "" {
			t.Fatal(s, link)
		}
	})
	t.Run("failed predecessor does not block", func(t *testing.T) {
		x := a
		x.Status, x.LastResult, x.Attempts, x.NextAttempt = "failed", "http_400", 1, time.Time{}
		r := makeNotificationOperations([]Notification{x, b}, now)
		if !r.Dependencies.Available || r.Dependencies.BlockedNotices != 0 || r.Rows[1].Dependency != nil || r.Rows[1].State != "ready_to_process" {
			t.Fatal(r)
		}
	})
	t.Run("empty", func(t *testing.T) {
		r := makeNotificationOperations(nil, now)
		if !r.Dependencies.Available || r.Dependencies.BlockingHeads != 0 {
			t.Fatal(r)
		}
	})
	t.Run("duplicate queue", func(t *testing.T) {
		r := makeNotificationOperations([]Notification{a, a}, now)
		if r.Dependencies.Available || r.Rows[1].Dependency != nil {
			t.Fatal(r)
		}
	})
	t.Run("overflow", func(t *testing.T) {
		r := makeNotificationOperations(make([]Notification, notificationLimit+1), now)
		if r.Dependencies.Available || len(r.Rows) != 0 {
			t.Fatal(r)
		}
	})
	t.Run("row mismatch suppresses partial annotation", func(t *testing.T) {
		q := []Notification{a, b}
		r := makeNotificationOperations(q, now)
		r.Rows[0].BlocksPending, r.Rows[1].Dependency = 0, nil
		r.WaitingPredecessor++
		if s := makeNotificationDependencies(q, &r); s.Available || r.Rows[0].BlocksPending != 0 || r.Rows[1].Dependency != nil {
			t.Fatal(s, r.Rows)
		}
	})
}

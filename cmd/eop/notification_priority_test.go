package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestNotificationPriorityOrder(t *testing.T) {
	now := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	id := func(i int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", i) }
	a := managerNotice(id(2), "opened", now.Add(-20*time.Minute))
	b := managerNotice(id(3), "opened", now)
	c := managerNotice(id(4), "opened", now.Add(-10*time.Minute))
	d := managerNotice(id(5), "opened", now)
	a1 := managerNotice(a.IncidentID, "severity_increased", now)
	a2 := managerNotice(a.IncidentID, "warning_cleared", now)
	a2.UsageBP, a2.ForecastStatus = 8500, "no_rising_trend"
	b1 := managerNotice(b.IncidentID, "severity_increased", now)
	b1.Source = "private-source"
	d1 := managerNotice(d.IncidentID, "severity_increased", now)
	q := []Notification{a, b, c, d, a1, a2, b1, d1}
	before := append([]Notification(nil), q...)
	r := makeNotificationOperations(q, now)
	p := r.Priority
	if !p.Summary.Available || p.Summary.Status != "review_required" || p.Summary.BlockingReview != 2 || p.Summary.IndependentReview != 1 || p.Summary.DependentReview != 1 || p.Summary.BlockingObserve != 1 || p.Summary.Total != 5 || p.Summary.Shown != 5 || p.Summary.Omitted != 0 {
		t.Fatal(p)
	}
	positions := []int{}
	for _, item := range p.Items {
		positions = append(positions, item.Position)
	}
	if !reflect.DeepEqual(positions, []int{1, 2, 3, 7, 4}) || p.Items[0].BlockedFollowers != 2 || p.Items[1].ReviewFollowers != 1 || p.Items[3].HeadPosition != 2 || p.Items[1].RecoveryCode != "ready" {
		t.Fatal(p.Items)
	}
	body, _ := json.Marshal(p)
	if strings.Contains(string(body), a.IncidentID) || strings.Contains(string(body), b1.Source) || !reflect.DeepEqual(q, before) || !reflect.DeepEqual(p, makeNotificationPriority(r)) {
		t.Fatal("raw data exposed, mutation or unstable output", string(body))
	}
}

func TestNotificationPriorityBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	id := func(i int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", i) }
	a := managerNotice(id(2), "opened", now)
	b := managerNotice(id(2), "severity_increased", now)
	t.Run("observe head", func(t *testing.T) {
		p := makeNotificationOperations([]Notification{a, b}, now).Priority
		if !p.Summary.Available || p.Summary.Status != "observe_dependencies" || p.Summary.BlockingObserve != 1 || len(p.Items) != 1 || p.Items[0].Position != 1 {
			t.Fatal(p)
		}
	})
	t.Run("empty or accepted", func(t *testing.T) {
		v := a
		v.Status, v.Attempts, v.LastResult, v.NextAttempt = "delivered", 1, "http_204", time.Time{}
		for _, q := range [][]Notification{nil, {v}} {
			p := makeNotificationOperations(q, now).Priority
			if !p.Summary.Available || p.Summary.Status != "no_review_signal" || len(p.Items) != 0 {
				t.Fatal(p)
			}
		}
	})
	t.Run("invalid or overflow", func(t *testing.T) {
		for _, q := range [][]Notification{{a, a}, make([]Notification, notificationLimit+1)} {
			p := makeNotificationOperations(q, now).Priority
			if p.Summary.Available || len(p.Items) != 0 {
				t.Fatal(p)
			}
		}
	})
	t.Run("mismatch", func(t *testing.T) {
		r := makeNotificationOperations([]Notification{a, b}, now)
		r.Rows[0].BlocksPending++
		if p := makeNotificationPriority(r); p.Summary.Available || len(p.Items) != 0 {
			t.Fatal(p)
		}
	})
	t.Run("unknown recovery", func(t *testing.T) {
		r := makeNotificationOperations([]Notification{a}, now)
		r.Rows[0].RecoveryCode = "private-unknown"
		if p := makeNotificationPriority(r); p.Summary.Available || len(p.Items) != 0 {
			t.Fatal(p)
		}
	})
	t.Run("bounded stable sort", func(t *testing.T) {
		q := make([]Notification, notificationPriorityLimit+3)
		for i := range q {
			q[i] = managerNotice(id(i+10), "opened", now.Add(-10*time.Minute))
		}
		q[len(q)-1] = managerNotice(id(len(q)-1+10), "opened", now.Add(-11*time.Minute))
		p := makeNotificationOperations(q, now).Priority
		if p.Summary.Total != len(q) || p.Summary.IndependentReview != len(q) || p.Summary.Shown != notificationPriorityLimit || p.Summary.Omitted != 3 || p.Items[0].Position != len(q) || p.Items[1].Position != 1 || p.Items[19].Position != 19 {
			t.Fatal(p)
		}
	})
}

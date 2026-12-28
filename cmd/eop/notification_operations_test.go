package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestNotificationOperations(t *testing.T) {
	n := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	a := payloadCapacityNotice("00000000-0000-4000-8000-000000000002", "opened", n)
	a.NextAttempt = n.Add(time.Minute)
	a.Attempts = 1
	a.LastResult = "http_503"
	b := payloadCapacityNotice(a.IncidentID, "severity_increased", n)
	c := payloadCapacityNotice("00000000-0000-4000-8000-000000000003", "opened", n)
	d := payloadCapacityNotice("00000000-0000-4000-8000-000000000004", "opened", n)
	d.Status = "failed"
	d.LastResult = "transport_error"
	d.Attempts = 1
	d.NextAttempt = time.Time{}
	d.NextAttempt = time.Time{}
	e := payloadCapacityNotice("00000000-0000-4000-8000-000000000005", "opened", n)
	e.Status = "delivered"
	e.LastResult = "http_204"
	e.Attempts = 1
	e.NextAttempt = time.Time{}
	e.NextAttempt = time.Time{}
	q := []Notification{a, b, c, d, e}
	before := append([]Notification(nil), q...)
	r := makeNotificationOperations(q, n)
	if r.Status != "attention_required" || !r.QueueValid || r.Pending != 3 || r.Failed != 1 || r.Delivered != 1 || r.Ready != 1 || r.WaitingRetry != 1 || r.WaitingPredecessor != 1 || r.NextEligibleAt == nil || !r.NextEligibleAt.Equal(n) || r.Rows[0].ResultClass != "retryable_http" || r.Rows[3].ResultClass != "transport_error" || r.Rows[4].ResultClass != "receiver_accepted" || !reflect.DeepEqual(q, before) {
		t.Fatal(r)
	}
	// Compare reported eligibility with actual worker selection.
	s := &store{dir: t.TempDir(), s: State{Notifications: q}}
	calls := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		calls = append(calls, req.Header.Get("Idempotency-Key"))
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	target := server.URL + "/notifications"
	client, err := notificationClient(target)
	if err != nil { t.Fatal(err) }
	if ok, err := deliverOne(context.Background(), s, client, target, n); !ok || err != nil || !reflect.DeepEqual(calls, []string{c.ID}) {
		t.Fatal(ok, err, calls)
	}
	r = makeNotificationOperations(s.s.Notifications, n)
	if r.Ready != 0 || r.WaitingRetry != 1 || r.NextEligibleAt == nil || !r.NextEligibleAt.Equal(a.NextAttempt) {
		t.Fatal(r)
	}
}

func TestNotificationOperationsBoundaries(t *testing.T) {
	n := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	a := payloadCapacityNotice("00000000-0000-4000-8000-000000000002", "opened", n)
	t.Run("empty", func(t *testing.T) {
		r := makeNotificationOperations(nil, n)
		if r.Status != "empty" || !r.QueueValid || r.NextEligibleAt != nil || r.Rows == nil {
			t.Fatal(r)
		}
	})
	t.Run("invalid queue", func(t *testing.T) {
		r := makeNotificationOperations([]Notification{a, a}, n)
		if r.Status != "invalid_queue" || r.QueueValid || r.QueueBlocked != 2 || r.Ready != 0 || r.NextEligibleAt != nil {
			t.Fatal(r)
		}
	})
	t.Run("overflow bounded", func(t *testing.T) {
		r := makeNotificationOperations(make([]Notification, notificationLimit+1), n)
		if r.Status != "invalid_queue" || len(r.Rows) != 0 || r.Retained != notificationLimit+1 {
			t.Fatal(r)
		}
	})
	t.Run("invalid payload not raw", func(t *testing.T) {
		v := a
		v.ID = "private-invalid"
		v.LastResult = "private-result"
		r := makeNotificationOperations([]Notification{v}, n)
		if r.Status != "attention_required" || r.InvalidPayloads != 1 || r.Ready != 1 || r.Rows[0].ID != "" || r.Rows[0].ResultClass != "unknown_result" {
			t.Fatal(r)
		}
	})
	t.Run("full pending", func(t *testing.T) {
		q := make([]Notification, notificationLimit)
		for i := range q {
			q[i] = a
			q[i].ID = string(rune(i + 1000))
			q[i].IncidentID = q[i].ID
		}
		r := makeNotificationOperations(q, n)
		if r.Status != "capacity_exhausted" || r.Retained != notificationLimit || r.Pending != notificationLimit {
			t.Fatal(r)
		}
	})
	t.Run("full with delivered", func(t *testing.T) {
		q := make([]Notification, notificationLimit)
		for i := range q {
			q[i] = a
			q[i].ID = string(rune(i + 1000))
			q[i].IncidentID = q[i].ID
		}
		q[0].Status = "delivered"
		q[0].Attempts = 1
		q[0].LastResult = "http_204"
		q[0].NextAttempt = time.Time{}
		r := makeNotificationOperations(q, n)
		if r.Status == "capacity_exhausted" || r.Delivered != 1 {
			t.Fatal(r)
		}
	})
	t.Run("terminal predecessor", func(t *testing.T) {
		v := a
		v.Status = "failed"
		v.Attempts = 1
		v.LastResult = "http_400"
		v.NextAttempt = time.Time{}
		b := payloadCapacityNotice(a.IncidentID, "severity_increased", n)
		r := makeNotificationOperations([]Notification{v, b}, n)
		if r.Ready != 1 || r.WaitingPredecessor != 0 {
			t.Fatal(r)
		}
	})
	t.Run("result classes", func(t *testing.T) {
		for label, want := range map[string]string{"": "not_recorded", "http_429": "retryable_http", "http_400": "nonretryable_http", "http_0204": "unknown_result", "http_999": "unknown_result", "invalid_payload": "invalid_payload", "encode_error": "local_error"} {
			if got := notificationResultClass(label); got != want {
				t.Fatal(label, got, want)
			}
		}
	})
}

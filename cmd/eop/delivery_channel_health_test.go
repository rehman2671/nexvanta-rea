package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"eop.local/s1lab/internal/channelhealth"
)

func TestNotificationChannelCircuitBreakerAndProbeRecovery(t *testing.T) {
	now := time.Now().UTC()
	s := notifyStore(t, now)
	calls := 0
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls <= 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer receiver.Close()
	target := receiver.URL + "/notifications"
	client, err := notificationClient(target)
	if err != nil {
		t.Fatal(err)
	}
	for _, offset := range []time.Duration{0, 5 * time.Second, 15 * time.Second} {
		if ok, err := deliverOne(context.Background(), s, client, target, now.Add(offset)); !ok || err != nil {
			t.Fatal(ok, err)
		}
	}
	if s.s.DeliveryChannel.Circuit != "open" || s.s.DeliveryChannel.ConsecutiveFailures != 3 || calls != 3 {
		t.Fatal(s.s.DeliveryChannel, calls)
	}
	// The open state survives a process/store reload before the probe deadline.
	s, err = loadStore(s.dir)
	if err != nil || s.s.DeliveryChannel.Circuit != "open" {
		t.Fatal(s.s.DeliveryChannel, err)
	}
	history := channelhealth.BuildHistory(s.s.DeliveryChannelHistory, now.Add(15*time.Second))
	if history.Active != 1 || len(history.Episodes) != 1 || history.Episodes[0].UnavailableAttempts != 3 || history.Episodes[0].BreakerOpenedAt == nil { t.Fatal(history) }
	for _, offset := range []time.Duration{35 * time.Second, 44 * time.Second} {
		if ok, err := deliverOne(context.Background(), s, client, target, now.Add(offset)); ok || err != nil || calls != 3 {
			t.Fatal("circuit did not suppress request", ok, err, calls)
		}
	}
	if ok, err := deliverOne(context.Background(), s, client, target, now.Add(45*time.Second)); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if calls != 4 || s.s.Notifications[0].Status != "delivered" || s.s.DeliveryChannel.Circuit != "closed" || s.s.DeliveryChannel.ConsecutiveFailures != 0 {
		t.Fatal(calls, s.s.Notifications, s.s.DeliveryChannel)
	}
	history = channelhealth.BuildHistory(s.s.DeliveryChannelHistory, now.Add(45*time.Second))
	if history.AcceptedRecoveries != 1 || history.Active != 0 || history.Episodes[0].ObservationSpanSeconds != 45 { t.Fatal(history) }
}

func TestDeliveryChannelHealthAuthorizationAndReport(t *testing.T) {
	dir, a, server, client, _ := lab(t)
	now := time.Now().UTC()
	next := clone(a.s.s)
	next.Notifications = []Notification{{ID: uuid(), IncidentID: uuid(), Status: "pending", CreatedAt: now, NextAttempt: now}}
	next.DeliveryChannel = channelhealth.State{
		Circuit: "open", ConsecutiveFailures: 3, OpenCount: 1,
		NextProbeAt: now.Add(30 * time.Second), LastAttemptAt: now,
		LastUnavailableAt: now, LastOutcome: string(channelhealth.Unavailable),
	}
	a.s.mu.Lock()
	err := a.s.save(next)
	a.s.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	password, err := read(dir, "admin-password")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/lab/delivery-channel-health", "/lab/delivery-channel-health-report", "/lab/delivery-channel-history"} {
		response, err := client.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusUnauthorized {
			t.Fatal(path, response.StatusCode)
		}
		request, _ := http.NewRequest(http.MethodGet, server.URL+path, nil)
		request.SetBasicAuth("lab-admin", string(password))
		response, err = client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != http.StatusOK || response.Header.Get("Cache-Control") != "no-store" {
			response.Body.Close()
			t.Fatal(path, response.StatusCode, response.Header)
		}
		if strings.HasSuffix(path, "-history") {
			var report channelhealth.HistoryReport
			err = json.NewDecoder(response.Body).Decode(&report)
			response.Body.Close()
			if err != nil || report.Status != "no_retained_episodes" { t.Fatal(report, err) }
		} else if strings.HasSuffix(path, "-health") {
			var report channelhealth.Report
			err = json.NewDecoder(response.Body).Decode(&report)
			response.Body.Close()
			if err != nil || report.Status != "circuit_open" || report.Pending != 1 || report.Due != 1 || report.NextProbeAt == nil {
				t.Fatal(report, err)
			}
		} else {
			body, err := io.ReadAll(response.Body)
			response.Body.Close()
			if err != nil || !strings.Contains(string(body), "Notification channel health") || !strings.Contains(string(body), "circuit_open") {
				t.Fatal(err, string(body))
			}
		}
	}
}

func TestNotificationReceiverChangeResetsOldCircuit(t *testing.T) {
	now := time.Now().UTC()
	s := notifyStore(t, now)
	oldTarget := "http://127.0.0.1:19001/notifications"
	s.s.DeliveryChannel = channelhealth.State{
		ReceiverKey: digest([]byte(oldTarget)), Circuit: "open",
		ConsecutiveFailures: 3, OpenCount: 1, NextProbeAt: now.Add(time.Hour),
	}
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer receiver.Close()
	target := receiver.URL + "/notifications"
	client, err := notificationClient(target)
	if err != nil { t.Fatal(err) }
	if ok, err := deliverOne(context.Background(), s, client, target, now); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if s.s.DeliveryChannel.ReceiverKey != digest([]byte(target)) || s.s.DeliveryChannel.Circuit != "closed" || s.s.Notifications[0].Status != "delivered" {
		t.Fatal(s.s.DeliveryChannel, s.s.Notifications)
	}
}

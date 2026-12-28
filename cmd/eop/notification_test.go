package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNotificationTransitions(t *testing.T) {
	now := time.Now().UTC()
	d := Device{ID: uuid()}
	id, p, h := capacityFixture(now, func(i int) int { return 7360 + 20*i })
	d.ID = id
	current := evaluateCapacityIncident(Device{ID: id, Performance: p, CapacityHistory: h}, now)
	n := State{}
	if e := queueIncidentTransition(&n, d, current, now); e != nil {
		t.Fatal(e)
	}
	if len(n.Notifications) != 1 || n.Notifications[0].Kind != "opened" {
		t.Fatal(n.Notifications)
	}
	if e := queueIncidentTransition(&n, d, current, now); e != nil || len(n.Notifications) != 1 {
		t.Fatal("duplicate", e)
	}
	high := incidentFixture(current, now.Add(time.Minute), 9700, false)
	if e := queueIncidentTransition(&n, current, high, now.Add(time.Minute)); e != nil || len(n.Notifications) != 2 || n.Notifications[1].Kind != "severity_increased" {
		t.Fatal(n.Notifications, e)
	}
	repeat := incidentFixture(high, now.Add(2*time.Minute), 9800, false)
	if e := queueIncidentTransition(&n, high, repeat, now.Add(2*time.Minute)); e != nil || len(n.Notifications) != 2 {
		t.Fatal("repeat", e)
	}
	low := incidentFixture(repeat, now.Add(3*time.Minute), 8500, true)
	cleared := incidentFixture(low, now.Add(4*time.Minute), 8500, true)
	if e := queueIncidentTransition(&n, low, cleared, now.Add(4*time.Minute)); e != nil || len(n.Notifications) != 3 || n.Notifications[2].Kind != "warning_cleared" {
		t.Fatal(n.Notifications, e)
	}
}
func TestNotificationFull(t *testing.T) {
	now := time.Now().UTC()
	d := Device{ID: uuid()}
	cur := incidentFixture(d, now, 9700, false)
	n := State{Notifications: make([]Notification, notificationLimit)}
	for i := range n.Notifications {
		n.Notifications[i] = Notification{ID: uuid(), Status: "pending"}
	}
	if e := queueIncidentTransition(&n, d, cur, now); e == nil || len(n.Notifications) != notificationLimit {
		t.Fatal("pending eviction")
	}
	n.Notifications[1].Status = "delivered"
	n.Notifications[1].IncidentID=uuid()
	n.Notifications[1].Severity="warning"
	n.Notifications[1].CreatedAt=now
	n.Notifications[1].Attempts=1
	removed := n.Notifications[1].ID
	if e := queueIncidentTransition(&n, d, cur, now); e != nil || len(n.Notifications) != notificationLimit {
		t.Fatal(e)
	}
	for _, x := range n.Notifications {
		if x.ID == removed {
			t.Fatal("delivered entry not pruned")
		}
	}
}
func TestNotificationReceiverRestrictions(t *testing.T) {
	for _, s := range []string{"https://127.0.0.1:8444/notifications", "http://localhost:8444/notifications", "http://127.0.0.2:8444/notifications", "http://127.0.0.1:8444/notifications?x=1", "http://user@127.0.0.1:8444/notifications", "http://127.0.0.1:80/notifications", "http://127.0.0.1:8444/other", "http://example.com:8444/notifications"} {
		if _, e := notificationClient(s); e == nil {
			t.Fatal(s)
		}
	}
	if _, e := notificationClient("http://127.0.0.1:8444/notifications"); e != nil {
		t.Fatal(e)
	}
}
func notifyStore(t *testing.T, now time.Time) *store {
	t.Helper()
	dir := t.TempDir()
	if e := initLab(dir + "/server"); e != nil {
		t.Fatal(e)
	}
	s, e := loadStore(dir + "/server")
	if e != nil {
		t.Fatal(e)
	}
	d := Device{ID: uuid()}
	n := clone(s.s)
	if e = queueIncidentTransition(&n, d, incidentFixture(d, now, 9700, false), now); e != nil {
		t.Fatal(e)
	}
	if e = s.save(n); e != nil {
		t.Fatal(e)
	}
	return s
}
func TestNotificationRetryAndRestart(t *testing.T) {
	now := time.Now().UTC()
	s := notifyStore(t, now)
	id := s.s.Notifications[0].ID
	calls := 0
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var body map[string]any
		if json.NewDecoder(r.Body).Decode(&body) != nil || body["notification_id"] != id || body["source"] != sourceFixture || r.Header.Get("Idempotency-Key") != id || body["attempts"] != nil {
			t.Error("invalid payload", body)
		}
		if calls == 1 {
			w.WriteHeader(503)
		} else {
			w.WriteHeader(204)
		}
	}))
	defer receiver.Close()
	target := receiver.URL + "/notifications"
	c, e := notificationClient(target)
	if e != nil {
		t.Fatal(e)
	}
	if ok, e := deliverOne(context.Background(), s, c, target, now); !ok || e != nil {
		t.Fatal(ok, e)
	}
	if s.s.Notifications[0].Attempts != 1 || s.s.Notifications[0].Status != "pending" {
		t.Fatal(s.s.Notifications)
	}
	s, e = loadStore(s.dir)
	if e != nil {
		t.Fatal(e)
	}
	if ok, e := deliverOne(context.Background(), s, c, target, now.Add(4*time.Second)); ok || e != nil {
		t.Fatal("early retry", e)
	}
	if ok, e := deliverOne(context.Background(), s, c, target, now.Add(5*time.Second)); !ok || e != nil {
		t.Fatal(ok, e)
	}
	s, e = loadStore(s.dir)
	if e != nil || s.s.Notifications[0].Status != "delivered" || s.s.Notifications[0].Attempts != 2 {
		t.Fatal(e, s.s.Notifications)
	}
	if ok, e := deliverOne(context.Background(), s, c, target, now.Add(time.Hour)); ok || e != nil || calls != 2 {
		t.Fatal(ok, e, calls)
	}
}
func TestNotificationTerminalFailureAndRedirect(t *testing.T) {
	for _, code := range []int{400, 302, 503} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			now := time.Now().UTC()
			s := notifyStore(t, now)
			calls := 0
			receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Location", "/other")
				w.WriteHeader(code)
			}))
			defer receiver.Close()
			target := receiver.URL + "/notifications"
			c, e := notificationClient(target)
			if e != nil {
				t.Fatal(e)
			}
			for i := 0; i < 6; i++ {
				if _, e = deliverOne(context.Background(), s, c, target, now.Add(time.Duration(i)*time.Minute)); e != nil {
					t.Fatal(e)
				}
			}
			want := 1
			if code == 503 {
				want = 5
			}
			if calls != want || s.s.Notifications[0].Status != "failed" {
				t.Fatal(calls, s.s.Notifications)
			}
		})
	}
}
func TestNotificationIngestAndAdmin(t *testing.T) {
	dir, _, server, c, tok := lab(t)
	out, dc, _ := device(t, dir, server, c, tok)
	now := time.Now().UTC()
	in := perfInput(out.DeviceID, now)
	in.Samples[len(in.Samples)-1].Disk = 9700
	status(t, dc, server.URL+"/lab/agent/performance", "", j(t, in), 200)
	restored, e := loadStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if len(restored.s.Notifications) != 1 || restored.s.Notifications[0].IncidentID != restored.s.Devices[out.DeviceID].CapacityIncident.ID {
		t.Fatal("not atomic")
	}
	in.CollectedAt = now.Add(time.Millisecond)
	status(t, dc, server.URL+"/lab/agent/performance", "", j(t, in), 200)
	restored, e = loadStore(dir)
	if e != nil || len(restored.s.Notifications) != 1 {
		t.Fatal("duplicate", e)
	}
	res, e := c.Get(server.URL + "/lab/notifications")
	if e != nil {
		t.Fatal(e)
	}
	res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatal(res.StatusCode)
	}
	pw, e := read(dir, "admin-password")
	if e != nil {
		t.Fatal(e)
	}
	req, _ := http.NewRequest("GET", server.URL+"/lab/notifications", nil)
	req.SetBasicAuth("lab-admin", string(pw))
	res, e = c.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	var v []Notification
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&v) != nil || len(v) != 1 || !strings.Contains(v[0].ID, ":opened") || res.Header.Get("Cache-Control") != "no-store" {
		t.Fatal(res.StatusCode, v)
	}
}

func TestNotificationFullAtomicIngest(t *testing.T) {
	dir, a, server, c, tok := lab(t)
	out, dc, _ := device(t, dir, server, c, tok)
	a.s.mu.Lock()
	n := clone(a.s.s)
	n.Notifications = make([]Notification, notificationLimit)
	for i := range n.Notifications {
		n.Notifications[i] = Notification{ID: uuid(), Status: "pending"}
	}
	e := a.s.save(n)
	a.s.mu.Unlock()
	if e != nil {
		t.Fatal(e)
	}
	in := perfInput(out.DeviceID, time.Now().UTC())
	in.Samples[len(in.Samples)-1].Disk = 9700
	status(t, dc, server.URL+"/lab/agent/performance", "", j(t, in), 503)
	s, e := loadStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	d := s.s.Devices[out.DeviceID]
	if d.CapacityIncident != nil || d.Performance != nil || len(s.s.Notifications) != notificationLimit {
		t.Fatal("partial commit")
	}
}

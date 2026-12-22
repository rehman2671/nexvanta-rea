package channelhealth

import (
	"encoding/json"
	"testing"
	"time"
)

func TestCircuitOpensAndExponentialCooldown(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	s := State{}
	for i := 0; i < FailureThreshold; i++ {
		var a Attempt
		var ok bool
		var e error
		s, a, ok, e = Begin(s, "n", now)
		if e != nil || !ok {
			t.Fatal(s, a, ok, e)
		}
		s, e = Complete(s, a, Unavailable, now)
		if e != nil {
			t.Fatal(e)
		}
		if i < FailureThreshold-1 && s.Circuit != "closed" {
			t.Fatal(s)
		}
		now = now.Add(time.Second)
	}
	if s.Circuit != "open" || !s.NextProbeAt.Equal(now.Add(BaseCooldown-time.Second)) {
		t.Fatal(s)
	}
	if _, _, ok, e := Begin(s, "blocked", now); e != nil || ok {
		t.Fatal(ok, e)
	}
	now = s.NextProbeAt.Add(-time.Nanosecond)
	if _, _, ok, e := Begin(s, "early", now); e != nil || ok {
		t.Fatal(ok, e)
	}
	now = s.NextProbeAt
	var a Attempt
	var ok bool
	var e error
	s, a, ok, e = Begin(s, "probe", now)
	if e != nil || !ok || !a.Probe || s.Circuit != "half_open" {
		t.Fatal(s, a, ok, e)
	}
	s, e = Complete(s, a, Unavailable, now)
	if e != nil || s.Circuit != "open" || !s.NextProbeAt.Equal(now.Add(2*BaseCooldown)) {
		t.Fatal(s, e)
	}
}

func TestProbeSuccessClosesAndResets(t *testing.T) {
	now := time.Now().UTC()
	s := State{}
	var a Attempt
	var ok bool
	var e error
	for i := 0; i < FailureThreshold; i++ {
		s, a, ok, e = Begin(s, "n", now)
		if e != nil || !ok {
			t.Fatal(e)
		}
		s, e = Complete(s, a, Unavailable, now)
		if e != nil {
			t.Fatal(e)
		}
	}
	now = s.NextProbeAt
	s, a, ok, e = Begin(s, "probe", now)
	if e != nil || !ok {
		t.Fatal(e)
	}
	s, e = Complete(s, a, Accepted, now)
	if e != nil || s.Circuit != "closed" || s.ConsecutiveFailures != 0 || s.OpenCount != 0 || s.LastAcceptedAt.IsZero() {
		t.Fatal(s, e)
	}
	r := BuildReport(s, 2, 1, nil, now)
	if r.Status != "healthy" || r.Pending != 2 || r.Due != 1 {
		t.Fatal(r)
	}
}

func TestRejectedMeansReachableNotAvailable(t *testing.T) {
	now := time.Now().UTC()
	s := State{}
	var a Attempt
	var ok bool
	var e error
	for i := 0; i < 5; i++ {
		s, a, ok, e = Begin(s, "n", now)
		if e != nil || !ok {
			t.Fatal(e)
		}
		s, e = Complete(s, a, Rejected, now)
		if e != nil || s.Circuit != "closed" {
			t.Fatal(s, e)
		}
	}
	if r := BuildReport(s, 0, 0, nil, now); r.Status != "receiver_reachable_rejecting" {
		t.Fatal(r)
	}
}

func TestLeaseSerializesAndRejectsStaleCompletion(t *testing.T) {
	now := time.Now().UTC()
	s, a, ok, e := Begin(State{}, "one", now)
	if e != nil || !ok {
		t.Fatal(e)
	}
	if _, _, ok, e = Begin(s, "two", now.Add(time.Second)); e != nil || ok {
		t.Fatal(ok, e)
	}
	s, a2, ok, e := Begin(s, "two", now.Add(AttemptLease))
	if e != nil || !ok || a2.Revision == a.Revision {
		t.Fatal(s, a2, ok, e)
	}
	if _, e = Complete(s, a, Accepted, now.Add(AttemptLease)); e == nil {
		t.Fatal("stale completion accepted")
	}
	s, e = Complete(s, a2, Accepted, now.Add(AttemptLease))
	if e != nil || s.Circuit != "closed" {
		t.Fatal(s, e)
	}
}

func TestStatePersistsAndRejectsCorruption(t *testing.T) {
	now := time.Now().UTC()
	s, a, _, e := Begin(State{}, "n", now)
	if e != nil {
		t.Fatal(e)
	}
	s, e = Complete(s, a, Unavailable, now)
	if e != nil {
		t.Fatal(e)
	}
	b, e := json.Marshal(s)
	if e != nil {
		t.Fatal(e)
	}
	var restored State
	if e = json.Unmarshal(b, &restored); e != nil {
		t.Fatal(e)
	}
	if restored.ConsecutiveFailures != 1 || restored.LastOutcome != string(Unavailable) {
		t.Fatal(restored)
	}
	bad := restored
	bad.Circuit = "unknown"
	if _, _, _, e = Begin(bad, "n", now); e == nil {
		t.Fatal("invalid state accepted")
	}
}

func TestLocalRequestFailureDoesNotInventReceiverHealth(t *testing.T) {
	now := time.Now().UTC()
	s, a, ok, e := Begin(State{}, "n", now)
	if e != nil || !ok {
		t.Fatal(e)
	}
	s, e = Complete(s, a, NotSent, now)
	if e != nil || s.Circuit != "closed" || s.ConsecutiveFailures != 0 {
		t.Fatal(s, e)
	}
}

func TestCooldownIsBounded(t *testing.T) {
	if got := cooldown(20); got != MaxCooldown {
		t.Fatal(got)
	}
}

func TestReceiverBindingResetsOnlyOnIdentityChange(t *testing.T) {
	first := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	second := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	state, err := Bind(State{}, first)
	if err != nil {
		t.Fatal(err)
	}
	state.ConsecutiveFailures = 2
	same, err := Bind(state, first)
	if err != nil || same.ConsecutiveFailures != 2 {
		t.Fatal(same, err)
	}
	changed, err := Bind(state, second)
	if err != nil || changed.ConsecutiveFailures != 0 || changed.Circuit != "closed" || changed.ReceiverKey != second {
		t.Fatal(changed, err)
	}
	if _, err = Bind(State{}, "not-a-digest"); err == nil {
		t.Fatal("invalid receiver identity accepted")
	}
}

func TestExpiredLeaseIsVisibleAsRecoverable(t *testing.T) {
	now := time.Now().UTC()
	s, _, ok, err := Begin(State{}, "n", now)
	if err != nil || !ok {
		t.Fatal(err)
	}
	r := BuildReport(s, 1, 1, nil, now.Add(AttemptLease))
	if r.Status != "attempt_lease_expired" || r.InFlightNotification || !r.LeaseExpired {
		t.Fatal(r)
	}
}

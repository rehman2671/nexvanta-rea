package diagnosticgovernance

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func replayID(i int) string { return fmt.Sprintf("00000000-0000-0000-0000-%012x", i) }

func TestHistoricalCircuitReplay(t *testing.T) {
	now := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	fp, digest := strings.Repeat("a", 64), strings.Repeat("b", 64)
	s, err := ChangePolicy(State{Tenant: replayID(1)}, 0, true, fp, now)
	if err != nil {
		t.Fatal(err)
	}
	for i := 2; i <= 4; i++ {
		s, err = Reserve(s, 1, fp, digest, replayID(i), now)
		if err != nil {
			t.Fatal(err)
		}
		s, err = Finish(s, replayID(i), digest, "provider_unavailable", now)
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Reserve(s, 1, fp, digest, replayID(5), now); err == nil {
		t.Fatal("live circuit not enforced")
	}
	bad := s
	bad.Audit = append(append([]Reservation(nil), s.Audit...), Reservation{ID: replayID(5), PolicyRevision: 1, Fingerprint: fp, RequestDigest: digest, StartedAt: now, FinishedAt: now, Outcome: "accepted"})
	if Validate(bad, now) == nil {
		t.Fatal("historical circuit violation accepted")
	}
	s, err = Reserve(s, 1, fp, digest, replayID(5), now.Add(Cooldown))
	if err != nil {
		t.Fatal(err)
	}
	s, err = Finish(s, replayID(5), digest, "accepted", now.Add(Cooldown))
	if err != nil || Validate(s, now.Add(Cooldown)) != nil {
		t.Fatal("valid cooldown trial rejected", err)
	}
}

func TestHistoricalFingerprintConsistency(t *testing.T) {
	now := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	fp, other, digest := strings.Repeat("a", 64), strings.Repeat("b", 64), strings.Repeat("c", 64)
	s, err := ChangePolicy(State{Tenant: replayID(1)}, 0, true, fp, now)
	if err != nil {
		t.Fatal(err)
	}
	for i := 2; i <= 3; i++ {
		s, err = Reserve(s, 1, fp, digest, replayID(i), now)
		if err != nil {
			t.Fatal(err)
		}
		s, err = Finish(s, replayID(i), digest, "accepted", now)
		if err != nil {
			t.Fatal(err)
		}
	}
	s, err = ChangePolicy(s, 1, true, other, now)
	if err != nil || Validate(s, now) != nil {
		t.Fatal("legitimate configuration change rejected", err)
	}
	bad := s
	bad.Audit = append([]Reservation(nil), s.Audit...)
	bad.Audit[1].Fingerprint = other
	if Validate(bad, now) == nil {
		t.Fatal("conflicting historical configuration accepted")
	}
	bad = s
	bad.Audit = append([]Reservation(nil), s.Audit...)
	bad.Audit[1].StartedAt = now.Add(ApprovalLifetime)
	bad.Audit[1].FinishedAt = bad.Audit[1].StartedAt
	bad.Policy.ChangedAt = bad.Audit[1].FinishedAt
	if Validate(bad, bad.Policy.ChangedAt) == nil {
		t.Fatal("impossible historical approval duration accepted")
	}
}

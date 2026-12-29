package restartknowledge

import (
	"testing"
	"time"
)

func TestEligibleActionComparison(t *testing.T) {
	a := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	b := a.Add(-time.Minute)
	c := a.Add(49*time.Hour)
	for _, tc := range []struct {
		name, outcome, base, current string
		bc, ba, cc, ca, now time.Time
		want bool
	}{
		{"persistent", "signal_persists", "a", "b", b, b, c, c, c, true},
		{"unverified quiet", "no_current_signal_unverified", "a", "b", b, b, c, c, c, true},
		{"pending", "awaiting_post_action_window", "a", "b", b, b, c, c, c, false},
		{"same receipt", "signal_persists", "a", "a", b, b, c, c, c, false},
		{"missing receipt", "signal_persists", "", "b", b, b, c, c, c, false},
		{"baseline accepted after action", "signal_persists", "a", "b", b, a.Add(time.Second), c, c, c, false},
		{"baseline clock reversed", "signal_persists", "a", "b", b, b.Add(-time.Second), c, c, c, false},
		{"exactly 48h", "signal_persists", "a", "b", b, b, a.Add(48*time.Hour), c, c, false},
		{"current clock reversed", "signal_persists", "a", "b", b, b, c, c.Add(-time.Second), c, false},
		{"future acceptance", "signal_persists", "a", "b", b, b, c, c.Add(time.Second), c, false},
		{"zero timestamp", "signal_persists", "a", "b", time.Time{}, b, c, c, c, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := EligibleActionComparison(tc.outcome, tc.base, tc.current, a, tc.bc, tc.ba, tc.cc, tc.ca, tc.now); got != tc.want {
				t.Fatalf("got %t want %t", got, tc.want)
			}
		})
	}
}

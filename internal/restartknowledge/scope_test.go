package restartknowledge

import (
	"testing"
	"time"
)

func TestSameActionBaseline(t *testing.T) {
	a := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	b := a.Add(-time.Minute)
	id := ActionIdentity{4, 7, a, "receipt-a"}
	if !SameActionBaseline(id, id, b, b, a) {
		t.Fatal("valid baseline rejected")
	}
	for _, tc := range []struct {
		name string
		actual ActionIdentity
		collected, accepted, now time.Time
	}{
		{"revision", ActionIdentity{3, 7, a, "receipt-a"}, b, b, a},
		{"generation", ActionIdentity{4, 8, a, "receipt-a"}, b, b, a},
		{"action time", ActionIdentity{4, 7, b, "receipt-a"}, b, b, a},
		{"receipt", ActionIdentity{4, 7, a, "receipt-b"}, b, b, a},
		{"late acceptance", id, b, a.Add(time.Second), a},
		{"reversed clock", id, a, b, a},
		{"zero collection", id, time.Time{}, b, a},
		{"future action", id, b, b, b},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if SameActionBaseline(id, tc.actual, tc.collected, tc.accepted, tc.now) {
				t.Fatal("invalid baseline accepted")
			}
		})
	}
	for _, bad := range []ActionIdentity{{0, 7, a, "receipt-a"}, {33, 7, a, "receipt-a"}, {4, 0, a, "receipt-a"}, {4, 7, a, ""}} {
		if SameActionBaseline(bad, bad, b, b, a) {
			t.Fatal("invalid audit identity accepted", bad)
		}
	}
}

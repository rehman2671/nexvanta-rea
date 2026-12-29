package restartknowledge

import "time"

// ActionIdentity is the audited action and its immutable receipt reference.
type ActionIdentity struct {
	Revision   int
	Generation int64
	At         time.Time
	Receipt    string
}

// SameActionBaseline rejects mismatched audit identity and receipt timestamps
// before the historical payload can be interpreted.
func SameActionBaseline(expected, actual ActionIdentity, collected, accepted, now time.Time) bool {
	return expected.Revision >= 1 && expected.Revision <= 32 && expected.Generation >= 1 && expected.Receipt != "" &&
		expected.Revision == actual.Revision && expected.Generation == actual.Generation && expected.Receipt == actual.Receipt &&
		!expected.At.IsZero() && expected.At.Equal(actual.At) && !now.IsZero() && !expected.At.After(now) &&
		!collected.IsZero() && !accepted.IsZero() && !collected.After(accepted) && !accepted.After(expected.At)
}

package restartknowledge

import "time"

// EligibleActionComparison checks the immutable receipt boundary and the
// existing full-window maintenance result. It does not verify recovery.
func EligibleActionComparison(outcome, baselineReceipt, currentReceipt string, action, baselineCollected, baselineAccepted, currentCollected, currentAccepted, now time.Time) bool {
	if outcome != "signal_persists" && outcome != "no_current_signal_unverified" {
		return false
	}
	if baselineReceipt == "" || currentReceipt == "" || baselineReceipt == currentReceipt || action.IsZero() || baselineCollected.IsZero() || baselineAccepted.IsZero() || currentCollected.IsZero() || currentAccepted.IsZero() || now.IsZero() {
		return false
	}
	return !baselineCollected.After(baselineAccepted) && !baselineAccepted.After(action) && currentCollected.After(action.Add(48*time.Hour)) && !currentAccepted.Before(currentCollected) && !currentAccepted.After(now)
}

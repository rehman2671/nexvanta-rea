package main

import (
	"errors"
	"time"

	"eop.local/s1lab/internal/deliveryaudit"
)

// validateNotificationDeliveryQueue validates both the producer contract and
// the retained attempt ledger before the read-only operations report derives
// ordering or recovery guidance. It never repairs or dispatches queue entries.
func validateNotificationDeliveryQueue(q []Notification) error {
	if len(q) > notificationLimit {
		return errors.New("invalid notification queue size")
	}
	seen := make(map[string]bool, len(q))
	live := make([]deliveryaudit.Record, 0, len(q))
	now := time.Now().UTC()
	for _, n := range q {
		if n.ID == "" || n.IncidentID == "" || seen[n.ID] || !notificationPayloadValid(n) {
			return errors.New("invalid notification identity or payload")
		}
		seen[n.ID] = true
		switch n.Status {
		case "pending":
			if n.Attempts < 0 || n.Attempts >= notificationAttempts || n.NextAttempt.IsZero() {
				return errors.New("invalid pending notification retry state")
			}
		case "delivered", "failed":
			if n.NextAttempt.IsZero() == false {
				return errors.New("terminal notification has a retry time")
			}
		default:
			return errors.New("invalid notification status")
		}
		live = append(live, projectDeliveryRecord(n))
	}
	report := deliveryaudit.BuildArchive(deliveryaudit.Archive{}, live, deliveryaudit.ArchiveFilter{Page: 1}, now)
	if report.Status != "review_summary" || report.Invalid != 0 {
		return errors.New("invalid retained delivery audit")
	}
	return nil
}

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
	for _, n := range q {
		if n.ID == "" || n.IncidentID == "" || seen[n.ID] {
			return errors.New("invalid notification identity")
		}
		seen[n.ID] = true
		switch n.Status {
		case "pending":
			if n.Attempts < 0 || n.Attempts >= notificationAttempts || n.NextAttempt.IsZero() {
				return errors.New("invalid pending notification retry state")
			}
		case "delivered", "failed":
			if !n.NextAttempt.IsZero() {
				return errors.New("terminal notification has a retry time")
			}
		default:
			return errors.New("invalid notification status")
		}
	}
	return nil
}

// Audit validation is stricter than queue ordering validation and is used by
// the report projection. The worker separately checks the selected record's
// audit immediately before dispatch.
func validateNotificationDeliveryAudit(q []Notification) error {
	if len(q) > notificationLimit {
		return errors.New("invalid notification queue size")
	}
	live := make([]deliveryaudit.Record, 0, len(q))
	now := time.Now().UTC()
	for _, n := range q {
		live = append(live, projectDeliveryRecord(n))
	}
	report := deliveryaudit.BuildArchive(deliveryaudit.Archive{}, live, deliveryaudit.ArchiveFilter{Page: 1}, now)
	if report.Status != "review_summary" || report.Invalid != 0 {
		return errors.New("invalid retained delivery audit")
	}
	return nil
}

type retainedNotificationOutcome struct { Status, ResultClass string }

func notificationRetainedOutcome(n Notification, now time.Time) retainedNotificationOutcome {
	if n.CreatedAt.IsZero() || n.CreatedAt.After(now) {
		return retainedNotificationOutcome{Status: "delivery_state_unverified"}
	}
	class := notificationResultClass(n.LastResult)
	switch n.Status {
	case "pending":
		if n.NextAttempt.IsZero() || n.NextAttempt.Before(n.CreatedAt) || n.Attempts < 0 || n.Attempts >= notificationAttempts {
			return retainedNotificationOutcome{Status: "delivery_state_unverified", ResultClass: class}
		}
		if n.Attempts == 0 && n.LastResult != "" {
			return retainedNotificationOutcome{Status: "delivery_state_unverified", ResultClass: class}
		}
		if n.Attempts > 0 && class != "retryable_http" && class != "transport_error" && class != "local_error" {
			return retainedNotificationOutcome{Status: "delivery_state_unverified", ResultClass: class}
		}
		if n.NextAttempt.After(now) {
			return retainedNotificationOutcome{Status: "waiting_retry", ResultClass: class}
		}
		return retainedNotificationOutcome{Status: "ready_to_process", ResultClass: class}
	case "delivered":
		if !n.NextAttempt.IsZero() || n.Attempts < 1 || class != "receiver_accepted" {
			return retainedNotificationOutcome{Status: "delivery_state_unverified", ResultClass: class}
		}
		return retainedNotificationOutcome{Status: "delivered", ResultClass: class}
	case "failed":
		if !n.NextAttempt.IsZero() || n.Attempts < 1 {
			return retainedNotificationOutcome{Status: "delivery_state_unverified", ResultClass: class}
		}
		if (class == "retryable_http" || class == "transport_error") && n.Attempts < notificationAttempts {
			return retainedNotificationOutcome{Status: "delivery_state_unverified", ResultClass: class}
		}
		if class != "retryable_http" && class != "nonretryable_http" && class != "transport_error" && class != "local_error" {
			return retainedNotificationOutcome{Status: "delivery_state_unverified", ResultClass: class}
		}
		return retainedNotificationOutcome{Status: "failed", ResultClass: class}
	}
	return retainedNotificationOutcome{Status: "delivery_state_unverified", ResultClass: class}
}

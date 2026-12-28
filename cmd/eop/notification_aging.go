package main

import "time"

const notificationAgedSeconds int64 = 15 * 60
const notificationOverdueSeconds int64 = 5 * 60

// Review thresholds are lab guidance, not a receiver SLA or worker liveness test.
type NotificationAgingSummary struct {
	AgedThresholdSeconds    int64  `json:"aged_threshold_seconds"`
	OverdueThresholdSeconds int64  `json:"overdue_threshold_seconds"`
	MeasuredPending         int    `json:"measured_pending"`
	UnverifiedPending       int    `json:"unverified_pending"`
	AgedPending             int    `json:"aged_pending"`
	OverdueReady            int    `json:"overdue_ready"`
	AgedPredecessor         int    `json:"aged_waiting_predecessor"`
	OldestPendingSeconds    *int64 `json:"oldest_pending_seconds,omitempty"`
	MaxReadyDelaySeconds    *int64 `json:"max_ready_delay_seconds,omitempty"`
}

// Annotate only the report's private rows; never mutate retained state.
func makeNotificationAging(q []Notification, r *NotificationOperationsReport) *NotificationAgingSummary {
	if !r.QueueValid || len(q) > notificationLimit || len(q) != len(r.Rows) || r.AsOf.IsZero() {
		return nil
	}
	a := &NotificationAgingSummary{AgedThresholdSeconds: notificationAgedSeconds, OverdueThresholdSeconds: notificationOverdueSeconds}
	for i, n := range q {
		if n.Status != "pending" {
			continue
		}
		row := &r.Rows[i]
		outcome := retainedDeliveryOutcome(n, r.AsOf, DiagnosticDeliveryTrace{})
		if !row.PayloadValid || n.CreatedAt.IsZero() || n.CreatedAt.After(r.AsOf) || (outcome.Status != "ready_to_process" && outcome.Status != "waiting_retry") || (row.State != "waiting_predecessor" && row.State != outcome.Status) {
			a.UnverifiedPending++
			continue
		}
		age := int64(r.AsOf.Sub(n.CreatedAt) / time.Second)
		row.PendingAgeSeconds = &age
		a.MeasuredPending++
		if a.OldestPendingSeconds == nil || age > *a.OldestPendingSeconds {
			a.OldestPendingSeconds = &age
		}
		if age >= notificationAgedSeconds {
			a.AgedPending++
			if row.State == "waiting_predecessor" {
				a.AgedPredecessor++
			}
		}
		if row.State == "ready_to_process" {
			delay := int64(r.AsOf.Sub(n.NextAttempt) / time.Second)
			row.EligibleDelaySeconds = &delay
			if a.MaxReadyDelaySeconds == nil || delay > *a.MaxReadyDelaySeconds {
				a.MaxReadyDelaySeconds = &delay
			}
			if delay >= notificationOverdueSeconds {
				a.OverdueReady++
			}
		}
	}
	return a
}

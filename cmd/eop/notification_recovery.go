package main

// Recovery guidance is an assessment of retained records, never a retry command.
type NotificationRecoveryCategory struct {
	Code     string `json:"code"`
	Priority string `json:"priority"`
	Count    int    `json:"count"`
	Guidance string `json:"guidance"`
}

type NotificationRecoverySummary struct {
	Status     string                         `json:"status"`
	Available  bool                           `json:"available"`
	Categories []NotificationRecoveryCategory `json:"categories"`
	Limitation string                         `json:"limitation"`
}

// Order is a provisional review priority, not a risk score or delivery SLA.
func notificationRecoveryCategories() []NotificationRecoveryCategory {
	return []NotificationRecoveryCategory{
		{Code: "payload_review", Priority: "review", Guidance: "Compare the retained payload with its originating incident and source; do not replay malformed content."},
		{Code: "state_review", Priority: "review", Guidance: "Review persisted delivery bookkeeping and timestamps before any authorized recovery."},
		{Code: "retry_exhausted", Priority: "review", Guidance: "Review receiver availability and retryable HTTP or transport evidence. Automatic attempts are exhausted; do not assume replay is safe."},
		{Code: "receiver_rejection", Priority: "review", Guidance: "Review the receiver response and supported request contract; terminal HTTP results are not automatically retried."},
		{Code: "local_failure", Priority: "review", Guidance: "Review local request construction or encoding diagnostics; do not assume a receiver outage."},
		{Code: "overdue_eligible", Priority: "review", Guidance: "Check worker operation, queue processing and receiver availability; eligibility delay alone does not identify the cause."},
		{Code: "aged_predecessor", Priority: "review", Guidance: "Inspect the earlier pending notice for this incident. Enqueue age is not measured blocking duration."},
		{Code: "aged_pending", Priority: "review", Guidance: "Review the retained schedule and age of pending work; do not bypass retry ordering."},
		{Code: "waiting_predecessor", Priority: "observe", Guidance: "Allow earlier pending work to finish; do not bypass incident ordering."},
		{Code: "retry_scheduled", Priority: "observe", Guidance: "Observe the existing retry schedule; no manual resend is indicated by this record alone."},
		{Code: "ready", Priority: "observe", Guidance: "Eligible for processing under existing policy; not proof of dispatch."},
		{Code: "receiver_accepted", Priority: "observe", Guidance: "Receiver acceptance recorded; human receipt and remediation are not established."},
	}
}

func notificationRecoveryCode(n Notification, row NotificationOperationsRow, r *NotificationOperationsReport) string {
	if !row.PayloadValid {
		return "payload_review"
	}
	if n.CreatedAt.IsZero() || n.CreatedAt.After(r.AsOf) {
		return "state_review"
	}
	outcome := retainedDeliveryOutcome(n, r.AsOf, DiagnosticDeliveryTrace{})
	if outcome.Status == "delivery_state_unverified" {
		return "state_review"
	}
	switch n.Status {
	case "delivered":
		if row.State == "delivered" && outcome.Status == "delivered" {
			return "receiver_accepted"
		}
	case "failed":
		if row.State == "failed" && outcome.Status == "failed" {
			switch outcome.ResultClass {
			case "transport_error", "retryable_http":
				return "retry_exhausted"
			case "nonretryable_http":
				return "receiver_rejection"
			case "local_error":
				return "local_failure"
			}
		}
	case "pending":
		if row.PendingAgeSeconds == nil || *row.PendingAgeSeconds < 0 || (row.State != "waiting_predecessor" && row.State != outcome.Status) {
			return "state_review"
		}
		switch row.State {
		case "ready_to_process":
			if row.EligibleDelaySeconds == nil || *row.EligibleDelaySeconds < 0 {
				return "state_review"
			}
			if *row.EligibleDelaySeconds >= notificationOverdueSeconds {
				return "overdue_eligible"
			}
			if *row.PendingAgeSeconds >= notificationAgedSeconds {
				return "aged_pending"
			}
			return "ready"
		case "waiting_predecessor":
			if *row.PendingAgeSeconds >= notificationAgedSeconds {
				return "aged_predecessor"
			}
			return "waiting_predecessor"
		case "waiting_retry":
			if *row.PendingAgeSeconds >= notificationAgedSeconds {
				return "aged_pending"
			}
			return "retry_scheduled"
		}
	}
	return "state_review"
}

// Only report-local rows are annotated. Each retained notice has one category.
func makeNotificationRecovery(q []Notification, r *NotificationOperationsReport) *NotificationRecoverySummary {
	s := &NotificationRecoverySummary{Status: "unavailable", Categories: []NotificationRecoveryCategory{}, Limitation: "Retained V1 records only. Guidance is read-only and provisional; no receiver liveness, human receipt, safe replay or verified recovery is established. Queue integrity must be available."}
	if !r.QueueValid || len(q) > notificationLimit || len(q) != len(r.Rows) || r.AsOf.IsZero() {
		return s
	}
	counts := map[string]int{}
	for i, n := range q {
		code := notificationRecoveryCode(n, r.Rows[i], r)
		r.Rows[i].RecoveryCode = code
		counts[code]++
	}
	s.Available = true
	s.Status = "no_review_signal"
	for _, c := range notificationRecoveryCategories() {
		if c.Count = counts[c.Code]; c.Count == 0 {
			continue
		}
		s.Categories = append(s.Categories, c)
		if c.Priority == "review" {
			s.Status = "review_required"
		}
	}
	return s
}

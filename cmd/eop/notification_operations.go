package main

import (
	"strconv"
	"strings"
	"time"
)

type NotificationOperationsRow struct {
	Dependency *NotificationDependency `json:"dependency,omitempty"`
	BlocksPending int `json:"blocks_pending,omitempty"`
	RecoveryCode string `json:"recovery_code,omitempty"`
	Position     int        `json:"position"`
	ID           string     `json:"notification_id,omitempty"`
	State        string     `json:"state"`
	PayloadValid bool       `json:"payload_valid"`
	Attempts     int        `json:"attempts"`
	ResultClass  string     `json:"result_class"`
	NextAttempt  *time.Time `json:"next_attempt,omitempty"`
	PendingAgeSeconds *int64 `json:"pending_age_seconds,omitempty"`
	EligibleDelaySeconds *int64 `json:"eligible_delay_seconds,omitempty"`
}

type NotificationOperationsReport struct {
	Workbench NotificationEvidenceWorkbench `json:"workbench"`
	Priority NotificationPriorityReport `json:"priority"`
	Dependencies *NotificationDependencySummary `json:"dependencies,omitempty"`
	Recovery *NotificationRecoverySummary `json:"recovery,omitempty"`
	Aging *NotificationAgingSummary `json:"aging,omitempty"`
	AsOf               time.Time                   `json:"as_of"`
	Status             string                      `json:"status"`
	QueueValid         bool                        `json:"queue_valid"`
	Retained           int                         `json:"retained"`
	Limit              int                         `json:"limit"`
	Pending            int                         `json:"pending"`
	Delivered          int                         `json:"delivered"`
	Failed             int                         `json:"failed"`
	Unknown            int                         `json:"unknown"`
	InvalidPayloads    int                         `json:"invalid_payloads"`
	Ready              int                         `json:"ready_to_process"`
	WaitingRetry       int                         `json:"waiting_retry"`
	WaitingPredecessor int                         `json:"waiting_predecessor"`
	QueueBlocked       int                         `json:"queue_blocked"`
	NextEligibleAt     *time.Time                  `json:"next_eligible_at,omitempty"`
	Rows               []NotificationOperationsRow `json:"rows"`
	IncidentGroups []NotificationIncidentGroup `json:"incident_groups"`
	Review             []string                    `json:"review"`
	Limitation         string                      `json:"limitation"`
}

// Never echo an arbitrary retained result string in the operations summary.
func notificationResultClass(label string) string {
	switch label {
	case "":
		return "not_recorded"
	case "invalid_payload":
		return "invalid_payload"
	case "transport_error":
		return "transport_error"
	case "encode_error", "request_error":
		return "local_error"
	}
	if strings.HasPrefix(label, "http_") {
		code, err := strconv.Atoi(strings.TrimPrefix(label, "http_"))
		if err == nil && code >= 100 && code <= 599 && label == "http_"+strconv.Itoa(code) {
			if code >= 200 && code < 300 {
				return "receiver_accepted"
			}
			if code == 408 || code == 429 || code >= 500 {
				return "retryable_http"
			}
			return "nonretryable_http"
		}
	}
	return "unknown_result"
}

func makeNotificationOperations(q []Notification, now time.Time) NotificationOperationsReport {
	r := NotificationOperationsReport{AsOf: now, Status: "empty", Retained: len(q), Limit: notificationLimit, Rows: []NotificationOperationsRow{}, IncidentGroups: []NotificationIncidentGroup{}, Review: []string{}, Limitation: "Retained V1 lab outbox only, not delivery history or worker liveness. Ready means eligible for processing, not guaranteed HTTP dispatch or human receipt. Delivered entries can be pruned. No automatic retry or repair."}
	r.QueueValid = validateNotificationDeliveryQueue(q) == nil && validateNotificationDeliveryAudit(q) == nil
	if !r.QueueValid {
		r.Status = "invalid_queue"
		r.Review = append(r.Review, "Review retained queue identity, bounds and retry state before authorized correction and worker restart.")
	}
	if len(q) > notificationLimit {
		r.Recovery = makeNotificationRecovery(q, &r)
		r.Dependencies = makeNotificationDependencies(q, &r)
		r.Priority = makeNotificationPriority(r)
		r.Workbench = makeNotificationEvidenceWorkbench(r)
		return r
	}
	seenPending := map[string]bool{}
	for i, n := range q {
		row := NotificationOperationsRow{Position: i + 1, State: "unknown", PayloadValid: notificationPayloadValid(n), Attempts: n.Attempts, ResultClass: notificationResultClass(n.LastResult)}
		if row.PayloadValid {
			row.ID = n.ID
		} else {
			r.InvalidPayloads++
		}
		switch n.Status {
		case "pending":
			r.Pending++
			switch {
			case !r.QueueValid:
				row.State = "queue_blocked"
				r.QueueBlocked++
			case seenPending[n.IncidentID]:
				row.State = "waiting_predecessor"
				r.WaitingPredecessor++
			default:
				at := n.NextAttempt
				row.NextAttempt = &at
				if r.NextEligibleAt == nil || at.Before(*r.NextEligibleAt) {
					r.NextEligibleAt = &at
				}
				if at.After(now) {
					row.State = "waiting_retry"
					r.WaitingRetry++
				} else {
					row.State = "ready_to_process"
					r.Ready++
				}
			}
			seenPending[n.IncidentID] = true
		case "delivered":
			row.State = "delivered"
			r.Delivered++
		case "failed":
			row.State = "failed"
			r.Failed++
		default:
			r.Unknown++
		}
		r.Rows = append(r.Rows, row)
	}
	if r.QueueValid {
		switch {
		case len(q) == notificationLimit && r.Delivered == 0:
			r.Status = "capacity_exhausted"
		case r.Failed > 0 || r.InvalidPayloads > 0:
			r.Status = "attention_required"
		case r.Pending > 0:
			r.Status = "pending_work"
		case len(q) > 0:
			r.Status = "retained_only"
		}
	}
	if len(q) == notificationLimit && r.Delivered == 0 {
		r.Review = append(r.Review, "Outbox is full with no delivered entry available for pruning; review failed and pending records.")
	}
	if r.InvalidPayloads > 0 {
		r.Review = append(r.Review, "Review invalid payloads against their originating incident and source; do not infer delivery or a verified fix.")
	}
	if r.Failed > 0 {
		r.Review = append(r.Review, "Review terminal failures and receiver availability; failed entries are not automatically retried.")
	}
	if r.WaitingPredecessor > 0 {
		r.Review = append(r.Review, "Earlier pending notifications must finish before later notifications for the same incident.")
	}
	r.IncidentGroups = notificationIncidentGroups(q, r)
	r.Aging = makeNotificationAging(q, &r)
	r.Recovery = makeNotificationRecovery(q, &r)
	r.Dependencies = makeNotificationDependencies(q, &r)
	r.Priority = makeNotificationPriority(r)
	r.Workbench = makeNotificationEvidenceWorkbench(r)
	return r
}

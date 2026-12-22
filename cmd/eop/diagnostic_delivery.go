package main

import "time"

// A retained opening notice is not proof of operator receipt or remediation.
type DiagnosticDeliveryTrace struct {
	Status      string     `json:"status"`
	Attempts    int        `json:"attempts"`
	ResultClass string     `json:"result_class,omitempty"`
	NextAttempt *time.Time `json:"next_attempt,omitempty"`
	Limitation  string     `json:"limitation"`
}

type diagnosticDeliveryIndex struct {
	valid      bool
	byIncident map[string][]Notification
}

func newDiagnosticDeliveryIndex(q []Notification) *diagnosticDeliveryIndex {
	x := &diagnosticDeliveryIndex{valid: validateNotificationDeliveryQueue(q) == nil}
	if !x.valid {
		return x
	}
	x.byIncident = make(map[string][]Notification, len(q))
	for _, n := range q {
		x.byIncident[n.IncidentID] = append(x.byIncident[n.IncidentID], n)
	}
	return x
}

func (x *diagnosticDeliveryIndex) trace(v DiagnosticIncident, deviceID string, now time.Time) DiagnosticDeliveryTrace {
	r := DiagnosticDeliveryTrace{Status: "not_retained", Limitation: "Opening notification only; retained V1 outbox evidence, not complete delivery history, human receipt or verified remediation. Delivered records can be pruned."}
	if !x.valid {
		r.Status = "queue_unavailable"
		return r
	}
	if !uuidRE.MatchString(v.ID) || !uuidRE.MatchString(deviceID) || v.DeviceID != deviceID || v.OpenedAt.IsZero() || v.EvidenceAt.IsZero() || v.OpenedAt.After(now) || v.EvidenceAt.After(v.OpenedAt) || !((v.Rule == "REL-002" && v.Channel == "System" && v.Severity == "high" && (v.Source == sourceWindows || v.Source == sourceFixture)) || (v.Rule == "REL-003" && v.Channel == "Application" && v.Severity == "warning" && (v.Source == sourceApplication || v.Source == sourceFixture))) {
		r.Status = "incident_identity_unverified"
		return r
	}
	matches := x.byIncident[v.ID]
	if len(matches) == 0 {
		return r
	}
	if len(matches) != 1 {
		r.Status = "notification_conflict"
		return r
	}
	n := matches[0]
	if !notificationPayloadValid(n) || n.ID != v.ID+":opened" || n.DeviceID != v.DeviceID || n.Rule != v.Rule || n.Source != v.Source || n.Severity != v.Severity || !n.CreatedAt.Equal(v.OpenedAt) || !n.EvidenceAt.Equal(v.EvidenceAt) {
		r.Status = "notification_conflict"
		return r
	}
	return retainedDeliveryOutcome(n, now, r)
}

// Shared read-side verification of persisted V1 delivery bookkeeping.
func retainedDeliveryOutcome(n Notification, now time.Time, r DiagnosticDeliveryTrace) DiagnosticDeliveryTrace {
	class := notificationResultClass(n.LastResult)
	// Verify the worker's persisted result contract before displaying an outcome.
	valid := false
	switch n.Status {
	case "pending":
		valid = !n.NextAttempt.Before(n.CreatedAt) && ((n.Attempts == 0 && class == "not_recorded" && n.NextAttempt.Equal(n.CreatedAt)) || (n.Attempts > 0 && (class == "transport_error" || class == "retryable_http")))
	case "delivered":
		valid = n.Attempts > 0 && n.Attempts <= notificationAttempts && n.NextAttempt.IsZero() && class == "receiver_accepted"
	case "failed":
		valid = n.Attempts > 0 && n.Attempts <= notificationAttempts && n.NextAttempt.IsZero() && (class == "local_error" || class == "nonretryable_http" || ((class == "retryable_http" || class == "transport_error") && n.Attempts == notificationAttempts))
	}
	if !valid {
		r.Status = "delivery_state_unverified"
		return r
	}
	r.Attempts, r.ResultClass = n.Attempts, class
	r.Status = n.Status
	if n.Status == "pending" {
		at := n.NextAttempt
		r.NextAttempt = &at
		r.Status = "ready_to_process"
		if at.After(now) {
			r.Status = "waiting_retry"
		}
	}
	return r
}

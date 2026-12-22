package main

// A group represents retained notices for one incident and source, not an
// independently verified incident or a complete delivery history.
type NotificationIncidentGroup struct {
	IncidentID         string `json:"incident_id"`
	Source             string `json:"source"`
	Retained           int    `json:"retained"`
	Pending            int    `json:"pending"`
	Delivered          int    `json:"delivered"`
	Failed             int    `json:"failed"`
	Ready              int    `json:"ready_to_process"`
	WaitingRetry       int    `json:"waiting_retry"`
	WaitingPredecessor int    `json:"waiting_predecessor"`
}

func notificationIncidentGroups(q []Notification, r NotificationOperationsReport) []NotificationIncidentGroup {
	groups := []NotificationIncidentGroup{}
	if !r.QueueValid || len(q) > notificationLimit || len(q) != len(r.Rows) {
		return groups
	}
	type key struct{ id, source string }
	index := map[key]int{}
	for i, n := range q {
		row := r.Rows[i]
		if !row.PayloadValid {
			continue
		}
		k := key{n.IncidentID, n.Source}
		j, ok := index[k]
		if !ok {
			j = len(groups)
			index[k] = j
			groups = append(groups, NotificationIncidentGroup{IncidentID: n.IncidentID, Source: n.Source})
		}
		g := &groups[j]
		g.Retained++
		switch row.State {
		case "ready_to_process":
			g.Pending++
			g.Ready++
		case "waiting_retry":
			g.Pending++
			g.WaitingRetry++
		case "waiting_predecessor":
			g.Pending++
			g.WaitingPredecessor++
		case "delivered":
			g.Delivered++
		case "failed":
			g.Failed++
		}
	}
	return groups
}

// No raw identifiers or per-record details in the manager overview.
type NotificationManagerSummary struct {
	Priority NotificationPrioritySummary `json:"priority"`
	Dependencies *NotificationDependencySummary `json:"dependencies,omitempty"`
	Recovery *NotificationRecoverySummary `json:"recovery,omitempty"`
	Aging *NotificationAgingSummary `json:"aging,omitempty"`
	Status                  string `json:"status"`
	BreakdownAvailable      bool   `json:"breakdown_available"`
	IncidentGroupsAvailable bool   `json:"incident_groups_available"`
	Retained                int    `json:"retained"`
	Limit                   int    `json:"limit"`
	Pending                 int    `json:"pending"`
	Failed                  int    `json:"failed"`
	InvalidPayloads         int    `json:"invalid_payloads"`
	Ready                   int    `json:"ready_to_process"`
	WaitingRetry            int    `json:"waiting_retry"`
	WaitingPredecessor      int    `json:"waiting_predecessor"`
	QueueBlocked            int    `json:"queue_blocked"`
	IncidentGroups          int    `json:"incident_source_groups"`
	GroupsWithFailures      int    `json:"groups_with_failures"`
	GroupsWithPending       int    `json:"groups_with_pending"`
}

func notificationManagerSummary(r NotificationOperationsReport) NotificationManagerSummary {
	m := NotificationManagerSummary{Priority: r.Priority.Summary, Dependencies: r.Dependencies, Recovery: r.Recovery, Aging: r.Aging, Status: r.Status, Retained: r.Retained, Limit: r.Limit, BreakdownAvailable: r.Retained <= r.Limit, IncidentGroupsAvailable: r.QueueValid && r.Retained <= r.Limit}
	if !m.BreakdownAvailable {
		return m
	}
	m.Pending, m.Failed, m.InvalidPayloads = r.Pending, r.Failed, r.InvalidPayloads
	m.Ready, m.WaitingRetry, m.WaitingPredecessor, m.QueueBlocked = r.Ready, r.WaitingRetry, r.WaitingPredecessor, r.QueueBlocked
	if m.IncidentGroupsAvailable {
		m.IncidentGroups = len(r.IncidentGroups)
		for _, g := range r.IncidentGroups {
			if g.Failed > 0 {
				m.GroupsWithFailures++
			}
			if g.Pending > 0 {
				m.GroupsWithPending++
			}
		}
	}
	return m
}

func notificationManagerReview(m NotificationManagerSummary) []OperationsReview {
	out := []OperationsReview{}
	add := func(reason, unit string, count int) {
		if count > 0 {
			out = append(out, OperationsReview{Area: "Notifications", Source: "all sources", Reason: reason, Count: count, Unit: unit, Path: "/lab/notification-operations-report"})
		}
	}
	if m.Status == "invalid_queue" {
		add("Retained queue integrity requires review", "queues", 1)
	}
	if !m.BreakdownAvailable {
		return out
	}
	if m.Status == "capacity_exhausted" {
		add("Outbox full with no prunable delivered record", "queues", 1)
	}
	add("Terminal delivery failures", "notification records", m.Failed)
	add("Invalid notification payloads", "notification records", m.InvalidPayloads)
	add("Waiting for preceding notification", "notification records", m.WaitingPredecessor)
	add("Blocked by queue integrity", "notification records", m.QueueBlocked)
	if a := m.Aging; a != nil {
		add("Pending notices aged at least 15 minutes", "notification records", a.AgedPending)
		add("Eligible notices overdue at least 5 minutes", "notification records", a.OverdueReady)
		add("Aged notices waiting for predecessor", "notification records", a.AgedPredecessor)
		add("Pending timing evidence unverified", "notification records", a.UnverifiedPending)
	}
	return out
}

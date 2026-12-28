package main

// Queue positions are snapshot-local, not durable incident associations.
type NotificationDependency struct {
	HeadPosition     int    `json:"head_position"`
	PreviousPosition int    `json:"previous_pending_position"`
	PendingAhead     int    `json:"pending_ahead"`
	HeadState        string `json:"head_state"`
	HeadRecoveryCode string `json:"head_recovery_code"`
	SourceRelation   string `json:"source_relation"`
}

type NotificationDependencySummary struct {
	Available               bool   `json:"available"`
	Status                  string `json:"status"`
	BlockingHeads           int    `json:"blocking_heads"`
	BlockedNotices          int    `json:"blocked_notices"`
	HeadsNeedingReview      int    `json:"heads_needing_review"`
	BlockedBehindReview     int    `json:"blocked_behind_review"`
	CrossSourceBlocked      int    `json:"cross_source_blocked"`
	UnverifiedSourceBlocked int    `json:"unverified_source_blocked"`
	MaxBlockedPerHead       int    `json:"max_blocked_per_head"`
	Limitation              string `json:"limitation"`
}

// Mirror V1 worker ordering: the earliest pending record for the incident ID
// blocks every later pending record, even if the head's payload is invalid.
// Annotate only after all report rows and counts reconcile.
func makeNotificationDependencies(q []Notification, r *NotificationOperationsReport) *NotificationDependencySummary {
	s := &NotificationDependencySummary{Status: "unavailable", Limitation: "Retained V1 queue positions only; worker orders by incident ID, not source. Source relation compares payload-valid records, not verified incident association. Not measured blocking duration, worker liveness or permission to bypass ordering."}
	if !r.QueueValid || len(q) > notificationLimit || len(q) != len(r.Rows) || r.AsOf.IsZero() || r.Recovery == nil || !r.Recovery.Available {
		return s
	}
	type chain struct{ head, previous, count int }
	chains := map[string]chain{}
	links := make([]*NotificationDependency, len(q))
	followers := make([]int, len(q))
	priority := map[string]string{}
	for _, c := range notificationRecoveryCategories() {
		priority[c.Code] = c.Priority
	}
	pending, blocked, heads, reviewHeads, behindReview, crossSource, unverifiedSource, maxBlocked := 0, 0, 0, 0, 0, 0, 0, 0
	for i, n := range q {
		row := r.Rows[i]
		if row.Position != i+1 {
			return s
		}
		if n.Status != "pending" {
			if row.State != n.Status {
				return s
			}
			continue
		}
		pending++
		c, exists := chains[n.IncidentID]
		if !exists {
			want := "ready_to_process"
			if n.NextAttempt.After(r.AsOf) {
				want = "waiting_retry"
			}
			if row.State != want || priority[row.RecoveryCode] == "" || row.RecoveryCode == "receiver_accepted" {
				return s
			}
			chains[n.IncidentID] = chain{head: i, previous: i, count: 1}
			continue
		}
		if row.State != "waiting_predecessor" {
			return s
		}
		head := r.Rows[c.head]
		relation := "unverified"
		if head.PayloadValid && row.PayloadValid {
			relation = "same_source"
			if q[c.head].Source != n.Source {
				relation = "different_source"
				crossSource++
			}
		} else {
			unverifiedSource++
		}
		links[i] = &NotificationDependency{HeadPosition: c.head + 1, PreviousPosition: c.previous + 1, PendingAhead: c.count, HeadState: head.State, HeadRecoveryCode: head.RecoveryCode, SourceRelation: relation}
		blocked++
		followers[c.head]++
		if followers[c.head] == 1 {
			heads++
			if priority[head.RecoveryCode] == "review" {
				reviewHeads++
			}
		}
		if priority[head.RecoveryCode] == "review" {
			behindReview++
		}
		if followers[c.head] > maxBlocked {
			maxBlocked = followers[c.head]
		}
		c.previous, c.count = i, c.count+1
		chains[n.IncidentID] = c
	}
	if pending != r.Pending || blocked != r.WaitingPredecessor {
		return s
	}
	for i := range r.Rows {
		r.Rows[i].Dependency = links[i]
		r.Rows[i].BlocksPending = followers[i]
	}
	s.Available, s.Status = true, "assessed"
	s.BlockingHeads, s.BlockedNotices = heads, blocked
	s.HeadsNeedingReview, s.BlockedBehindReview = reviewHeads, behindReview
	s.CrossSourceBlocked, s.UnverifiedSourceBlocked, s.MaxBlockedPerHead = crossSource, unverifiedSource, maxBlocked
	return s
}

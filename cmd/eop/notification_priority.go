package main

import "sort"

const notificationPriorityLimit = 20

type NotificationPriorityItem struct {
	Position             int    `json:"position"`
	Tier                 string `json:"tier"`
	RecoveryCode         string `json:"recovery_code"`
	BlockedFollowers     int    `json:"blocked_followers"`
	ReviewFollowers      int    `json:"review_followers"`
	HeadPosition         int    `json:"head_position,omitempty"`
	PendingAgeSeconds    *int64 `json:"pending_age_seconds,omitempty"`
	EligibleDelaySeconds *int64 `json:"eligible_delay_seconds,omitempty"`
	Guidance             string `json:"guidance"`
}

// Manager totals intentionally exclude snapshot-local positions.
type NotificationPrioritySummary struct {
	Available         bool   `json:"available"`
	Status            string `json:"status"`
	BlockingReview    int    `json:"blocking_review"`
	IndependentReview int    `json:"independent_review"`
	DependentReview   int    `json:"dependent_review"`
	BlockingObserve   int    `json:"blocking_observe"`
	Total             int    `json:"total"`
	Shown             int    `json:"shown"`
	Omitted           int    `json:"omitted"`
	Limitation        string `json:"limitation"`
}

type NotificationPriorityReport struct {
	Summary NotificationPrioritySummary `json:"summary"`
	Items   []NotificationPriorityItem  `json:"items"`
}

// Rank review work, never change worker dispatch order or authorize replay.
func makeNotificationPriority(r NotificationOperationsReport) NotificationPriorityReport {
	out := NotificationPriorityReport{Summary: NotificationPrioritySummary{Status: "unavailable", Limitation: "Provisional retained-record review order, not dispatch order, risk score, worker liveness or authorization to resend. Dependent notices may be reviewed without bypassing their predecessor. Queue positions are snapshot-local."}, Items: []NotificationPriorityItem{}}
	if !r.QueueValid || r.AsOf.IsZero() || len(r.Rows) > notificationLimit || len(r.Rows) != r.Retained || r.Dependencies == nil || !r.Dependencies.Available || r.Recovery == nil || !r.Recovery.Available {
		return out
	}
	categories := map[string]NotificationRecoveryCategory{}
	order := map[string]int{}
	for i, c := range notificationRecoveryCategories() {
		categories[c.Code], order[c.Code] = c, i
	}
	followers := make([]int, len(r.Rows))
	reviewFollowers := make([]int, len(r.Rows))
	blocked := 0
	for i, row := range r.Rows {
		if row.Position != i+1 || categories[row.RecoveryCode].Code == "" || row.BlocksPending < 0 || (row.PendingAgeSeconds != nil && *row.PendingAgeSeconds < 0) || (row.EligibleDelaySeconds != nil && *row.EligibleDelaySeconds < 0) {
			return out
		}
		if row.Dependency == nil {
			if row.State == "waiting_predecessor" {
				return out
			}
			continue
		}
		h := row.Dependency.HeadPosition - 1
		if row.State != "waiting_predecessor" || h < 0 || h >= i || r.Rows[h].Dependency != nil || (r.Rows[h].State != "ready_to_process" && r.Rows[h].State != "waiting_retry") || row.BlocksPending != 0 {
			return out
		}
		blocked++
		followers[h]++
		if categories[row.RecoveryCode].Priority == "review" {
			reviewFollowers[h]++
		}
	}
	heads := 0
	for i, row := range r.Rows {
		if row.BlocksPending != followers[i] {
			return out
		}
		if followers[i] > 0 {
			heads++
		}
	}
	if heads != r.Dependencies.BlockingHeads || blocked != r.Dependencies.BlockedNotices || blocked != r.WaitingPredecessor {
		return out
	}
	s := &out.Summary
	for i, row := range r.Rows {
		c := categories[row.RecoveryCode]
		item := NotificationPriorityItem{Position: row.Position, RecoveryCode: c.Code, BlockedFollowers: followers[i], ReviewFollowers: reviewFollowers[i], PendingAgeSeconds: row.PendingAgeSeconds, EligibleDelaySeconds: row.EligibleDelaySeconds, Guidance: c.Guidance}
		switch {
		case followers[i] > 0 && (c.Priority == "review" || reviewFollowers[i] > 0):
			item.Tier = "blocking_review"
			s.BlockingReview++
		case c.Priority == "review" && row.Dependency == nil:
			item.Tier = "independent_review"
			s.IndependentReview++
		case c.Priority == "review" && row.Dependency != nil:
			item.Tier = "dependent_review"
			item.HeadPosition = row.Dependency.HeadPosition
			s.DependentReview++
		case followers[i] > 0:
			item.Tier = "blocking_observe"
			s.BlockingObserve++
		default:
			continue
		}
		out.Items = append(out.Items, item)
	}
	tiers := map[string]int{"blocking_review": 0, "independent_review": 1, "dependent_review": 2, "blocking_observe": 3}
	value := func(v *int64) int64 {
		if v == nil {
			return -1
		}
		return *v
	}
	sort.Slice(out.Items, func(i, j int) bool {
		a, b := out.Items[i], out.Items[j]
		if a.Tier != b.Tier {
			return tiers[a.Tier] < tiers[b.Tier]
		}
		if a.BlockedFollowers != b.BlockedFollowers {
			return a.BlockedFollowers > b.BlockedFollowers
		}
		if a.ReviewFollowers != b.ReviewFollowers {
			return a.ReviewFollowers > b.ReviewFollowers
		}
		if order[a.RecoveryCode] != order[b.RecoveryCode] {
			return order[a.RecoveryCode] < order[b.RecoveryCode]
		}
		if value(a.EligibleDelaySeconds) != value(b.EligibleDelaySeconds) {
			return value(a.EligibleDelaySeconds) > value(b.EligibleDelaySeconds)
		}
		if value(a.PendingAgeSeconds) != value(b.PendingAgeSeconds) {
			return value(a.PendingAgeSeconds) > value(b.PendingAgeSeconds)
		}
		return a.Position < b.Position
	})
	s.Total = len(out.Items)
	if len(out.Items) > notificationPriorityLimit {
		out.Items = out.Items[:notificationPriorityLimit]
	}
	s.Shown, s.Omitted = len(out.Items), s.Total-len(out.Items)
	s.Available, s.Status = true, "no_review_signal"
	if s.BlockingReview+s.IndependentReview+s.DependentReview > 0 {
		s.Status = "review_required"
	} else if s.BlockingObserve > 0 {
		s.Status = "observe_dependencies"
	}
	return out
}

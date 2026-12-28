package main

import (
	"sort"
	"time"
)

// RestartHistoryComparison compares eligible adjacent intervals within one
// bounded snapshot. It does not measure rates or establish log continuity.
type RestartHistoryComparison struct {
	Status string `json:"status"`
	WindowStart time.Time `json:"window_start"`
	Boundary time.Time `json:"boundary"`
	WindowEnd time.Time `json:"window_end"`
	Items []RestartHistoryItem `json:"items"`
	Limitation string `json:"limitation"`
}
type RestartHistoryItem struct {
	Code uint32 `json:"reported_bugcheck_code"`
	Earlier []RestartRecurrenceInterval `json:"earlier_intervals"`
	Recent []RestartRecurrenceInterval `json:"recent_intervals"`
	Crossing []RestartRecurrenceInterval `json:"boundary_crossing_intervals"`
}

func restartHistoryComparison(r *RestartInvestigationReport, collected time.Time) RestartHistoryComparison {
	h := RestartHistoryComparison{
		Status: "evidence_unavailable", Items: []RestartHistoryItem{},
		Limitation: "Compares observed adjacent intervals in one bounded snapshot only. Missing intervals do not imply health, improvement or complete log coverage. Boundary-crossing intervals are separate; no failure-rate or causal inference.",
	}
	if r == nil || collected.IsZero() || (r.SourceClass != "native" && r.SourceClass != "synthetic") ||
		len(r.UnassignedRecords) != 0 || (r.Status != "candidate_review" && r.Status != "repeated_unexpected_candidates") {
		return h
	}
	h.WindowEnd = collected.UTC()
	h.Boundary = h.WindowEnd.Add(-12 * time.Hour)
	h.WindowStart = h.WindowEnd.Add(-24 * time.Hour)
	h.Status = "no_eligible_intervals"
	groups := map[uint32]*RestartHistoryItem{}
	for _, v := range restartRecurrenceIntervals(r) {
		if v.EarlierAt.Before(h.WindowStart) || v.LaterAt.After(h.WindowEnd) { continue }
		g := groups[v.Code]
		if g == nil {
			g = &RestartHistoryItem{Code: v.Code, Earlier: []RestartRecurrenceInterval{}, Recent: []RestartRecurrenceInterval{}, Crossing: []RestartRecurrenceInterval{}}
			groups[v.Code] = g
		}
		switch {
		case v.LaterAt.Before(h.Boundary):
			g.Earlier = append(g.Earlier, v)
		case !v.EarlierAt.Before(h.Boundary):
			g.Recent = append(g.Recent, v)
		default:
			g.Crossing = append(g.Crossing, v)
		}
	}
	for _, g := range groups { h.Items = append(h.Items, *g) }
	sort.Slice(h.Items, func(i, j int) bool { return h.Items[i].Code < h.Items[j].Code })
	if len(h.Items) > 0 { h.Status = "bounded_interval_comparison" }
	return h
}

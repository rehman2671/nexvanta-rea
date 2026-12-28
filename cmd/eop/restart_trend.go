package main

// RestartSpacingComparison describes observed spacing ranges, not a failure
// rate, monotonic trend, or prediction. Crossing intervals are excluded.
type RestartSpacingComparison struct {
	Code uint32 `json:"reported_bugcheck_code"`
	Status string `json:"status"`
	EarlierCount int `json:"earlier_interval_count"`
	RecentCount int `json:"recent_interval_count"`
	EarlierMin int64 `json:"earlier_min_seconds"`
	EarlierMax int64 `json:"earlier_max_seconds"`
	RecentMin int64 `json:"recent_min_seconds"`
	RecentMax int64 `json:"recent_max_seconds"`
}
type RestartSpacingReview struct {
	Status string `json:"status"`
	Items []RestartSpacingComparison `json:"items"`
	Limitation string `json:"limitation"`
}

func restartSpacingReview(h RestartHistoryComparison) RestartSpacingReview {
	r := RestartSpacingReview{
		Status: "evidence_unavailable", Items: []RestartSpacingComparison{},
		Limitation: "Descriptive comparison of eligible intervals in the same snapshot; at least two intervals per half are required. Overlap or missing observations cannot establish stability, improvement, worsening, failure rate or future failure. See historical interval records for evidence.",
	}
	if h.Status == "no_eligible_intervals" { r.Status = "no_eligible_intervals"; return r }
	if h.Status != "bounded_interval_comparison" { return r }
	r.Status = "insufficient_comparable_intervals"
	rangeOf := func(v []RestartRecurrenceInterval, code uint32) (int64, int64, bool) {
		if len(v) < 2 { return 0, 0, false }
		lo, hi := v[0].GapSeconds, v[0].GapSeconds
		for _, x := range v {
			if x.Code != code || x.GapSeconds <= 0 { return 0, 0, false }
			if x.GapSeconds < lo { lo = x.GapSeconds }
			if x.GapSeconds > hi { hi = x.GapSeconds }
		}
		return lo, hi, true
	}
	for _, item := range h.Items {
		x := RestartSpacingComparison{Code: item.Code, Status: "insufficient_comparable_intervals", EarlierCount: len(item.Earlier), RecentCount: len(item.Recent)}
		a, b, okA := rangeOf(item.Earlier, item.Code)
		c, d, okB := rangeOf(item.Recent, item.Code)
		if item.Code != 0 && okA && okB {
			x.EarlierMin, x.EarlierMax, x.RecentMin, x.RecentMax = a, b, c, d
			switch {
			case d < a: x.Status = "recent_observed_gaps_shorter"
			case c > b: x.Status = "recent_observed_gaps_longer"
			default: x.Status = "observed_ranges_overlap"
			}
			r.Status = "bounded_spacing_comparison"
		}
		r.Items = append(r.Items, x)
	}
	return r
}

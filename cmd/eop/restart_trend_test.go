package main

import "testing"

func TestRestartSpacingReviewDescriptiveRanges(t *testing.T) {
	intervals:=func(code uint32,gaps ...int64)[]RestartRecurrenceInterval{out:=[]RestartRecurrenceInterval{};for _,g:=range gaps{out=append(out,RestartRecurrenceInterval{Code:code,GapSeconds:g})};return out}
	for _,tc:=range []struct{name string;earlier,recent []int64;want string}{
		{"shorter",[]int64{600,900},[]int64{200,300},"recent_observed_gaps_shorter"},
		{"longer",[]int64{200,300},[]int64{600,900},"recent_observed_gaps_longer"},
		{"overlap",[]int64{200,600},[]int64{300,900},"observed_ranges_overlap"},
		{"touching",[]int64{200,300},[]int64{300,900},"observed_ranges_overlap"},
		{"one interval",[]int64{600},[]int64{200,300},"insufficient_comparable_intervals"},
		{"empty",nil,[]int64{200,300},"insufficient_comparable_intervals"},
		{"invalid gap",[]int64{0,600},[]int64{200,300},"insufficient_comparable_intervals"},
	}{t.Run(tc.name,func(t *testing.T){
		h:=RestartHistoryComparison{Status:"bounded_interval_comparison",Items:[]RestartHistoryItem{{Code:159,Earlier:intervals(159,tc.earlier...),Recent:intervals(159,tc.recent...),Crossing:intervals(159,1,2,3)}}}
		r:=restartSpacingReview(h);if len(r.Items)!=1||r.Items[0].Status!=tc.want||r.Items[0].EarlierCount!=len(tc.earlier)||r.Items[0].RecentCount!=len(tc.recent){t.Fatal(r)}
		if tc.want=="insufficient_comparable_intervals"{if r.Status!=tc.want||r.Items[0].EarlierMin!=0||r.Items[0].RecentMax!=0{t.Fatal(r)}}else if r.Status!="bounded_spacing_comparison"{t.Fatal(r)}
	})}
	h:=RestartHistoryComparison{Status:"bounded_interval_comparison",Items:[]RestartHistoryItem{{Code:159,Earlier:intervals(159,500,600),Recent:intervals(292,100,200)}}}
	if r:=restartSpacingReview(h);r.Items[0].Status!="insufficient_comparable_intervals"{t.Fatal(r)}
	h.Status="evidence_unavailable";if r:=restartSpacingReview(h);r.Status!="evidence_unavailable"||len(r.Items)!=0{t.Fatal(r)}
	h.Status="no_eligible_intervals";if r:=restartSpacingReview(h);r.Status!=h.Status||len(r.Items)!=0{t.Fatal(r)}
}

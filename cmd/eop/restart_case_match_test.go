package main

import (
	"testing"
	"time"
)

func caseMatchFixture(t *testing.T) (Device, *RestartInvestigationReport, time.Time) {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Second)
	id := uuid()
	firstAt, secondAt := now.Add(-2*time.Hour), now.Add(-time.Hour)
	code := uint32(159)
	firstBoot, secondBoot := boot(1, firstAt), boot(3, secondAt)
	firstMarker, secondMarker := unclean(2, firstAt.Add(time.Minute)), unclean(4, secondAt.Add(time.Minute))
	firstMarker.Bugcheck, secondMarker.Bugcheck = &code, &code
	snapshot := ReliabilitySnapshot{id, sourceFixture, now, []ReliabilityEvent{firstBoot, firstMarker, secondBoot, secondMarker}, false}
	d := Device{ID: id, Reliability: &StoredReliability{snapshot, now}}
	r := &RestartInvestigationReport{
		Status: "candidate_review", SourceClass: "synthetic", UnassignedRecords: []uint64{},
		RecurrenceIntervals: []RestartRecurrenceInterval{{
			EarlierAt: firstAt, LaterAt: secondAt, EarlierRecord: 1, LaterRecord: 3,
			GapSeconds: int64(secondAt.Sub(firstAt) / time.Second), Code: code,
			EarlierSignatureRecords: []uint64{2}, LaterSignatureRecords: []uint64{4},
		}},
	}
	return d, r, now
}

func historicalCase(source string, closed time.Time, opening []uint64, recurrence uint64, code uint32, status string) RestartCase {
	return RestartCase{
		IncidentID: uuid(), Source: source, OpenedAt: closed.Add(-time.Hour), ClosedAt: closed,
		EvidenceAt: closed.Add(-time.Minute), OpeningRecords: opening, Codes: []uint32{code},
		ActionRevision: 3, ActionAt: closed.Add(-30 * time.Minute),
		Resolution: RestartResolutionReview{Status: status, RecurrenceRecord: recurrence},
	}
}

func TestRestartCaseMatchExactHistoricalEvidence(t *testing.T) {
	d, r, now := caseMatchFixture(t)
	closed := now.Add(-3 * time.Hour)
	history := RestartCaseHistory{DeviceID: d.ID, AsOf: now, Status: "retained_closed_cases", Cases: []RestartCase{
		historicalCase(sourceFixture, closed, []uint64{50, 51}, 55, 159, "selected_failure_observed"),
	}}
	out := matchRestartCasesWithHistory(d, r, now, history)
	if out.Status != "historical_matches_for_review" || len(out.Items) != 1 {
		t.Fatal(out)
	}
	item := out.Items[0]
	if item.Code != 159 || item.MatchingCases != 1 || len(item.Cases) != 1 ||
		item.Outcomes.SelectedFailure != 1 || item.Cases[0].Resolution.RecurrenceRecord != 55 ||
		len(item.CurrentBootRecords) != 2 || len(item.CurrentSignatureRecords) != 2 {
		t.Fatal(item)
	}
}

func TestRestartCaseMatchRejectsOverlapWrongSourceAndFutureCase(t *testing.T) {
	d, r, now := caseMatchFixture(t)
	earliest := d.Reliability.Snapshot.Events[0].At
	cases := []RestartCase{
		historicalCase(sourceFixture, now.Add(-3*time.Hour), []uint64{1, 51}, 55, 159, "selected_failure_observed"),
		historicalCase(sourceWindows, now.Add(-3*time.Hour), []uint64{50, 51}, 56, 159, "selected_failure_observed"),
		historicalCase(sourceFixture, earliest.Add(time.Minute), []uint64{50, 51}, 57, 159, "selected_failure_observed"),
		historicalCase(sourceFixture, now.Add(-3*time.Hour), []uint64{50, 51}, 2, 159, "selected_failure_observed"),
	}
	out := matchRestartCasesWithHistory(d, r, now, RestartCaseHistory{DeviceID: d.ID, AsOf: now, Status: "retained_closed_cases", Cases: cases})
	if out.Status != "no_matching_cases" || len(out.Items) != 1 || out.Items[0].MatchingCases != 0 {
		t.Fatal(out)
	}
}

func TestRestartCaseMatchFailsClosedOnInvalidCurrentEvidence(t *testing.T) {
	d, r, now := caseMatchFixture(t)
	history := RestartCaseHistory{DeviceID: d.ID, AsOf: now, Status: "retained_closed_cases", Cases: []RestartCase{
		historicalCase(sourceFixture, now.Add(-3*time.Hour), []uint64{50, 51}, 55, 159, "selected_failure_observed"),
	}}
	for _, tc := range []struct {
		name string
		change func(*Device, *RestartInvestigationReport)
	}{
		{"missing marker", func(_ *Device, r *RestartInvestigationReport) { r.RecurrenceIntervals[0].EarlierSignatureRecords[0] = 99 }},
		{"unassigned records", func(_ *Device, r *RestartInvestigationReport) { r.UnassignedRecords = []uint64{9} }},
		{"truncated snapshot", func(d *Device, _ *RestartInvestigationReport) { s := d.Reliability.Snapshot; s.Truncated = true; d.Reliability = &StoredReliability{s, d.Reliability.ReceivedAt} }},
		{"duplicate record", func(d *Device, _ *RestartInvestigationReport) { s := d.Reliability.Snapshot; s.Events = append(s.Events, s.Events[0]); d.Reliability = &StoredReliability{s, d.Reliability.ReceivedAt} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d2, r2, now2 := caseMatchFixture(t)
			tc.change(&d2, r2)
			history2 := RestartCaseHistory{DeviceID: d2.ID, AsOf: now2, Status: history.Status, Cases: history.Cases}
			out := matchRestartCasesWithHistory(d2, r2, now2, history2)
			if out.Status != "current_evidence_unavailable" || len(out.Items) != 0 {
				t.Fatal(out)
			}
		})
	}
	wrongHistory := history
	wrongHistory.DeviceID = uuid()
	if out := matchRestartCasesWithHistory(d, r, now, wrongHistory); out.Status != "history_unavailable" || len(out.Items) != 0 {
		t.Fatal("cross-device history accepted", out)
	}
	staleHistory := history
	staleHistory.AsOf = now.Add(-time.Second)
	if out := matchRestartCasesWithHistory(d, r, now, staleHistory); out.Status != "history_unavailable" || len(out.Items) != 0 {
		t.Fatal("stale history accepted", out)
	}
}

func TestRestartCaseMatchHistoryLimitsAndOutcomes(t *testing.T) {
	d, r, now := caseMatchFixture(t)
	cases := make([]RestartCase, 12)
	for i := range cases {
		status := "not_established"
		if i%3 == 0 { status = "quiet_window_recorded_unverified" }
		if i%3 == 1 { status = "quiet_window_stale_at_closure" }
		cases[i] = historicalCase(sourceFixture, now.Add(-3*time.Hour-time.Duration(i)*time.Minute), []uint64{uint64(100+i*2), uint64(101+i*2)}, uint64(200+i), 159, status)
	}
	out := matchRestartCasesWithHistory(d, r, now, RestartCaseHistory{DeviceID: d.ID, AsOf: now, Status: "retained_closed_cases", Cases: cases})
	if out.Status != "historical_matches_for_review" || len(out.Items) != 1 ||
		out.Items[0].MatchingCases != 12 || len(out.Items[0].Cases) != restartCaseMatchLimit ||
		out.Items[0].Outcomes.QuietUnverified != 4 || out.Items[0].Outcomes.QuietStale != 4 ||
		out.Items[0].Outcomes.NotEstablished != 4 {
		t.Fatal(out)
	}
}

func TestRestartCaseMatchAllowsSharedAdjacentEvidence(t *testing.T) {
	d, r, now := caseMatchFixture(t)
	snapshot := d.Reliability.Snapshot
	thirdAt := now.Add(-30 * time.Minute)
	code := uint32(159)
	thirdBoot := boot(5, thirdAt)
	thirdMarker := unclean(6, thirdAt.Add(time.Minute))
	thirdMarker.Bugcheck = &code
	snapshot.Events = append(snapshot.Events, thirdBoot, thirdMarker)
	d.Reliability = &StoredReliability{snapshot, now}
	secondAt := r.RecurrenceIntervals[0].LaterAt
	r.RecurrenceIntervals = append(r.RecurrenceIntervals, RestartRecurrenceInterval{
		EarlierAt: secondAt, LaterAt: thirdAt, EarlierRecord: 3, LaterRecord: 5,
		GapSeconds: int64(thirdAt.Sub(secondAt) / time.Second), Code: code,
		EarlierSignatureRecords: []uint64{4}, LaterSignatureRecords: []uint64{6},
	})
	history := RestartCaseHistory{DeviceID: d.ID, AsOf: now, Status: "retained_closed_cases", Cases: []RestartCase{
		historicalCase(sourceFixture, now.Add(-3*time.Hour), []uint64{50, 51}, 55, 159, "not_established"),
	}}
	out := matchRestartCasesWithHistory(d, r, now, history)
	if out.Status != "historical_matches_for_review" || len(out.Items) != 1 ||
		len(out.Items[0].CurrentBootRecords) != 3 || len(out.Items[0].CurrentSignatureRecords) != 3 ||
		out.Items[0].MatchingCases != 1 {
		t.Fatal(out)
	}
}

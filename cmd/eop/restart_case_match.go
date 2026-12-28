package main

import (
	"sort"
	"time"
)

const restartCaseMatchLimit = 10
const restartCaseMatchCodeLimit = 16

// RestartCaseMatch is an exact numeric-code overlap, not causal equivalence.
type RestartCaseMatch struct {
	Code uint32 `json:"reported_bugcheck_code"`
	EarliestCurrentEvidence time.Time `json:"earliest_current_evidence"`
	CurrentBootRecords []uint64 `json:"current_boot_records"`
	CurrentSignatureRecords []uint64 `json:"current_signature_records"`
	MatchingCases int `json:"matching_cases"`
	Outcomes RestartCaseOutcomes `json:"retained_outcomes"`
	Cases []RestartCase `json:"cases"`
}

// Outcome counts cover all eligible matches, not just the displayed case details.
// They are not success or failure rates.
type RestartCaseOutcomes struct {
	SelectedFailure int `json:"selected_failure_observed"`
	QuietUnverified int `json:"quiet_window_recorded_unverified"`
	QuietStale int `json:"quiet_window_stale_at_closure"`
	NotEstablished int `json:"not_established"`
}

func (o *RestartCaseOutcomes) add(status string) {
	switch status {
	case "selected_failure_observed":
		o.SelectedFailure++
	case "quiet_window_recorded_unverified":
		o.QuietUnverified++
	case "quiet_window_stale_at_closure":
		o.QuietStale++
	default:
		o.NotEstablished++
	}
}

type RestartCaseMatchReport struct {
	Status string `json:"status"`
	Total int `json:"total_codes"`
	Truncated bool `json:"truncated"`
	Items []RestartCaseMatch `json:"items"`
	Limitation string `json:"limitation"`
}

type restartCaseMatchGroup struct {
	code uint32
	boots map[uint64]bool
	signatures map[uint64]bool
	records map[uint64]bool
	earliest time.Time
}

func matchRestartCases(d Device, r *RestartInvestigationReport, now time.Time) RestartCaseMatchReport {
	if r != nil && (r.Status == "candidate_review" || r.Status == "repeated_unexpected_candidates") && len(r.RecurrenceIntervals) == 0 {
		return RestartCaseMatchReport{
			Status: "no_recurrence_review", Items: []RestartCaseMatch{},
			Limitation: "Same-device, same-source numeric code overlap with retained closed-unverified cases only. Closure must precede all current supporting observations and record IDs must not overlap. Historical observations are not verified fixes, causal matches or recommended actions. Outcome counts are not success rates. At most ten case details are displayed per code group and sixteen code groups are retained.",
		}
	}
	return matchRestartCasesWithHistory(d, r, now, makeRestartCaseHistory(d, now))
}

func matchRestartCasesWithHistory(d Device, r *RestartInvestigationReport, now time.Time, history RestartCaseHistory) RestartCaseMatchReport {
	out := RestartCaseMatchReport{
		Status: "current_evidence_unavailable",
		Items: []RestartCaseMatch{},
		Limitation: "Same-device, same-source numeric code overlap with retained closed-unverified cases only. Closure must precede all current supporting observations and record IDs must not overlap. Historical observations are not verified fixes, causal matches or recommended actions. Outcome counts are not success rates. At most ten case details are displayed per code.",
	}
	if d.Disabled || r == nil || d.Reliability == nil || len(r.UnassignedRecords) != 0 ||
		(r.Status != "candidate_review" && r.Status != "repeated_unexpected_candidates") || now.IsZero() {
		return out
	}
	if len(r.RecurrenceIntervals) == 0 {
		out.Status = "no_recurrence_review"
		return out
	}
	snapshot := d.Reliability.Snapshot
	source := ""
	switch r.SourceClass {
	case "native":
		source = sourceWindows
	case "synthetic":
		source = sourceFixture
	default:
		return out
	}
	if snapshot.Source != source || snapshot.DeviceID != d.ID || snapshot.Truncated ||
		snapshot.CollectedAt.IsZero() || snapshot.CollectedAt.After(now) ||
		now.Sub(snapshot.CollectedAt) > 15*time.Minute || len(snapshot.Events) > eventLimit {
		return out
	}
	if history.DeviceID != d.ID || history.AsOf.IsZero() || !history.AsOf.Equal(now) {
		out.Status = "history_unavailable"
		return out
	}
	switch history.Status {
	case "history_incomplete", "history_limit_exceeded":
		out.Status = "history_unavailable"
		return out
	case "no_retained_closed_cases":
		out.Status = "no_retained_cases"
		return out
	case "retained_closed_cases":
		if len(history.Cases) > diagnosticEpisodeLimit { out.Status = "history_unavailable"; return out }
	default:
		out.Status = "history_unavailable"
		return out
	}
	events := make(map[uint64]ReliabilityEvent, len(snapshot.Events))
	for _, e := range snapshot.Events {
		if e.RecordID == 0 || e.At.IsZero() || e.At.After(snapshot.CollectedAt) {
			return out
		}
		if _, exists := events[e.RecordID]; exists {
			return out
		}
		events[e.RecordID] = e
	}
	groups := map[uint32]*restartCaseMatchGroup{}
	recordOwner := map[uint64]uint32{}
	addRecord := func(g *restartCaseMatchGroup, id uint64, signature bool, expectedAt time.Time) bool {
		e, ok := events[id]
		if !ok || id == 0 || e.At.IsZero() || e.At.After(snapshot.CollectedAt) {
			return false
		}
		if owner, exists := recordOwner[id]; exists && owner != g.code {
			return false
		}
		recordOwner[id] = g.code
		kind := eventKind(e.Provider, e.EventID)
		if signature {
			if g.boots[id] || (kind != "unclean_marker" && kind != "bugcheck_marker") || e.Bugcheck == nil || *e.Bugcheck != g.code {
				return false
			}
			g.signatures[id] = true
		} else {
			if g.signatures[id] || kind != "boot_marker" || !e.At.Equal(expectedAt) {
				return false
			}
			g.boots[id] = true
		}
		g.records[id] = true
		if g.earliest.IsZero() || e.At.Before(g.earliest) {
			g.earliest = e.At
		}
		return true
	}
	for _, interval := range r.RecurrenceIntervals {
		if interval.Code == 0 || interval.EarlierAt.IsZero() || interval.LaterAt.IsZero() ||
			!interval.LaterAt.After(interval.EarlierAt) || interval.GapSeconds <= 0 ||
			interval.EarlierRecord == 0 || interval.LaterRecord == 0 || interval.EarlierRecord == interval.LaterRecord ||
			len(interval.EarlierSignatureRecords) == 0 || len(interval.LaterSignatureRecords) == 0 ||
			interval.GapSeconds != int64(interval.LaterAt.Sub(interval.EarlierAt)/time.Second) {
			return out
		}
		g := groups[interval.Code]
		if g == nil {
			g = &restartCaseMatchGroup{code: interval.Code, boots: map[uint64]bool{}, signatures: map[uint64]bool{}, records: map[uint64]bool{}}
			groups[interval.Code] = g
		}
		seenInterval := map[uint64]bool{}
		addIntervalRecord := func(id uint64, signature bool, expectedAt time.Time) bool {
			if seenInterval[id] {
				return false
			}
			seenInterval[id] = true
			return addRecord(g, id, signature, expectedAt)
		}
		if !addIntervalRecord(interval.EarlierRecord, false, interval.EarlierAt) ||
			!addIntervalRecord(interval.LaterRecord, false, interval.LaterAt) {
			return out
		}
		for _, id := range interval.EarlierSignatureRecords {
			if !addIntervalRecord(id, true, time.Time{}) {
				return out
			}
		}
		for _, id := range interval.LaterSignatureRecords {
			if !addIntervalRecord(id, true, time.Time{}) {
				return out
			}
		}
	}
	codes := make([]uint32, 0, len(groups))
	for code, g := range groups {
		if len(g.boots) < 2 || len(g.signatures) < 2 || g.earliest.IsZero() {
			return out
		}
		codes = append(codes, code)
	}
	sort.Slice(codes, func(i, j int) bool { return codes[i] < codes[j] })
	out.Total = len(codes)
	out.Truncated = out.Total > restartCaseMatchCodeLimit
	anyMatch := false
	for _, code := range codes {
		g := groups[code]
		row := RestartCaseMatch{
			Code: code, EarliestCurrentEvidence: g.earliest,
			CurrentBootRecords: make([]uint64, 0, len(g.boots)),
			CurrentSignatureRecords: make([]uint64, 0, len(g.signatures)),
			Cases: []RestartCase{},
		}
		for id := range g.boots {
			row.CurrentBootRecords = append(row.CurrentBootRecords, id)
		}
		for id := range g.signatures {
			row.CurrentSignatureRecords = append(row.CurrentSignatureRecords, id)
		}
		sort.Slice(row.CurrentBootRecords, func(i, j int) bool { return row.CurrentBootRecords[i] < row.CurrentBootRecords[j] })
		sort.Slice(row.CurrentSignatureRecords, func(i, j int) bool { return row.CurrentSignatureRecords[i] < row.CurrentSignatureRecords[j] })
		for _, c := range history.Cases {
			if c.Source != source || c.ClosedAt.IsZero() || !c.ClosedAt.Before(g.earliest) {
				continue
			}
			overlap := g.records[c.Resolution.RecurrenceRecord]
			for _, id := range c.OpeningRecords {
				if g.records[id] {
					overlap = true
					break
				}
			}
			if overlap {
				continue
			}
			for _, historicalCode := range c.Codes {
				if historicalCode == code {
					row.MatchingCases++
					row.Outcomes.add(c.Resolution.Status)
					if len(row.Cases) < restartCaseMatchLimit {
						row.Cases = append(row.Cases, c)
					}
					break
				}
			}
		}
		sort.Slice(row.Cases, func(i, j int) bool {
			if !row.Cases[i].ClosedAt.Equal(row.Cases[j].ClosedAt) {
				return row.Cases[i].ClosedAt.After(row.Cases[j].ClosedAt)
			}
			return row.Cases[i].IncidentID < row.Cases[j].IncidentID
		})
		if row.MatchingCases > 0 { anyMatch = true }
		if len(out.Items) < restartCaseMatchCodeLimit { out.Items = append(out.Items, row) }
	}
	if out.Total == 0 {
		out.Status = "no_recurrence_review"
		return out
	}
	out.Status = "no_matching_cases"
	if anyMatch { out.Status = "historical_matches_for_review" }
	return out
}

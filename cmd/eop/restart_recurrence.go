package main

import (
	"sort"
	"time"
)

// RestartRecurrenceInterval measures spacing between observed boot anchors,
// never uptime, failure onset, or predicted time to the next failure.
type RestartRecurrenceInterval struct {
	EarlierAt time.Time `json:"earlier_boot_at"`
	LaterAt time.Time `json:"later_boot_at"`
	EarlierRecord uint64 `json:"earlier_boot_record"`
	LaterRecord uint64 `json:"later_boot_record"`
	GapSeconds int64 `json:"gap_seconds"`
	Code uint32 `json:"reported_bugcheck_code"`
	EarlierSignatureRecords []uint64 `json:"earlier_signature_records"`
	LaterSignatureRecords []uint64 `json:"later_signature_records"`
}

// Only complete candidate associations are eligible. Keep different failure
// signatures separate; do not bridge ambiguous or unassigned boot evidence.
func restartRecurrenceIntervals(r *RestartInvestigationReport) []RestartRecurrenceInterval {
	out := []RestartRecurrenceInterval{}
	if r == nil || len(r.UnassignedRecords) != 0 || (r.Status != "candidate_review" && r.Status != "repeated_unexpected_candidates") {
		return out
	}
	boots := append([]RestartBootDossier(nil), r.Boots...)
	sort.SliceStable(boots, func(i, j int) bool { return boots[i].At.Before(boots[j].At) })
	// A record may identify only one boot anchor or one signature observation.
	// Count globally so non-adjacent duplicates cannot generate multiple intervals.
	uses := map[uint64]int{}
	for _, b := range boots {
		for _, id := range b.BootRecords { uses[id]++ }
		for _, s := range b.Signatures { for _, id := range s.RecordIDs { uses[id]++ } }
	}
	eligible := func(b RestartBootDossier) bool {
		if b.At.IsZero() || b.Classification != "bugcheck_associated" || b.SignatureStatus != "single_reported_code" || len(b.Signatures) != 1 || len(b.BootRecords) != 1 { return false }
		anchor, sig := b.BootRecords[0], b.Signatures[0]
		if anchor == 0 || uses[anchor] != 1 || sig.Code == 0 || len(sig.RecordIDs) == 0 { return false }
		seen := map[uint64]bool{}
		for _, id := range sig.RecordIDs {
			if id == 0 || seen[id] || uses[id] != 1 || !restartIntersects([]uint64{id}, b.BugcheckRecords) { return false }
			seen[id] = true
		}
		return true
	}
	for i := 1; i < len(boots); i++ {
		a, b := boots[i-1], boots[i]
		if !eligible(a) || !eligible(b) || a.Signatures[0].Code != b.Signatures[0].Code || !b.At.After(a.At) { continue }
		// Tied anchors have no reliable ordering, even if a neighboring pair is distinct.
		if (i >= 2 && boots[i-2].At.Equal(a.At)) || (i+1 < len(boots) && boots[i+1].At.Equal(b.At)) { continue }
		out = append(out, RestartRecurrenceInterval{
			EarlierAt: a.At, LaterAt: b.At, EarlierRecord: a.BootRecords[0], LaterRecord: b.BootRecords[0],
			GapSeconds: int64(b.At.Sub(a.At) / time.Second), Code: a.Signatures[0].Code,
			EarlierSignatureRecords: append([]uint64(nil), a.Signatures[0].RecordIDs...),
			LaterSignatureRecords: append([]uint64(nil), b.Signatures[0].RecordIDs...),
		})
	}
	return out
}

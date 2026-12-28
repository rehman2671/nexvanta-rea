package main

import (
	"testing"
	"time"
)

func TestRestartRecurrenceEvidenceIntegrity(t *testing.T) {
	n := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	makeBoot := func(id, marker uint64, mins int) RestartBootDossier {
		return RestartBootDossier{At: n.Add(time.Duration(mins)*time.Minute), Classification: "bugcheck_associated", BootRecords: []uint64{id}, BugcheckRecords: []uint64{marker}, SignatureStatus: "single_reported_code", Signatures: []RestartSignatureReview{{Code: 0x9f, RecordIDs: []uint64{marker}}}}
	}
	r := &RestartInvestigationReport{Status: "candidate_review", Boots: []RestartBootDossier{makeBoot(1, 11, 0), makeBoot(2, 12, 10), makeBoot(3, 13, 30)}}
	x := restartRecurrenceIntervals(r)
	if len(x) != 2 || x[0].Code != 0x9f || x[0].GapSeconds != 600 || x[1].GapSeconds != 1200 || x[0].EarlierSignatureRecords[0] != 11 || x[0].LaterSignatureRecords[0] != 12 { t.Fatal(x) }
	x[0].EarlierSignatureRecords[0] = 999
	if r.Boots[0].Signatures[0].RecordIDs[0] != 11 { t.Fatal("aliased evidence") }
	for _, tc := range []struct{name string; change func([]RestartBootDossier)}{
		{"nonadjacent duplicate anchor", func(b []RestartBootDossier) { b[2].BootRecords[0] = 1 }},
		{"nonadjacent duplicate signature", func(b []RestartBootDossier) { b[2].Signatures[0].RecordIDs[0] = 11; b[2].BugcheckRecords[0] = 11 }},
		{"unlinked marker", func(b []RestartBootDossier) { b[1].BugcheckRecords[0] = 99 }},
		{"missing marker", func(b []RestartBootDossier) { b[1].Signatures[0].RecordIDs = nil }},
		{"duplicate marker", func(b []RestartBootDossier) { b[1].Signatures[0].RecordIDs = []uint64{12, 12} }},
		{"anchor reused as signature", func(b []RestartBootDossier) { b[1].Signatures[0].RecordIDs[0] = 2; b[1].BugcheckRecords[0] = 2 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r.Boots = []RestartBootDossier{makeBoot(1, 11, 0), makeBoot(2, 12, 10), makeBoot(3, 13, 30)}
			tc.change(r.Boots)
			if got := restartRecurrenceIntervals(r); len(got) != 0 { t.Fatal(got) }
		})
	}
}

func TestRestartRecurrenceFromSystemEvents(t *testing.T) {
	n := time.Now().UTC()
	id := uuid()
	a, b := n.Add(-2*time.Hour), n.Add(-10*time.Minute)
	code := uint32(159)
	first, second := unclean(2, a), unclean(4, b)
	first.Bugcheck = &code
	second.Bugcheck = &code
	s := &StoredReliability{ReliabilitySnapshot{id, sourceFixture, n, []ReliabilityEvent{boot(1, a), first, boot(3, b), second}, false}, n}
	r := makeUnifiedDiagnostics(Device{ID: id, Reliability: s}, n).RestartInvestigation
	if r == nil || len(r.RecurrenceIntervals) != 1 { t.Fatal(r) }
	x := r.RecurrenceIntervals[0]
	if x.GapSeconds != 6600 || x.Code != code || x.EarlierRecord != 1 || x.LaterRecord != 3 || len(x.EarlierSignatureRecords) != 1 || x.EarlierSignatureRecords[0] != 2 || len(x.LaterSignatureRecords) != 1 || x.LaterSignatureRecords[0] != 4 { t.Fatal(x) }
}

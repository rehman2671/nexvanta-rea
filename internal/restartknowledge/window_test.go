package restartknowledge

import (
	"testing"
	"time"
)

func TestSelectWindow(t *testing.T) {
	start := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	good := Candidate{end, "bugcheck_associated", "single_reported_code", []uint64{1}, []Signature{{159, 1, []uint64{2}}}}
	for _, tc := range []struct {
		name  string
		extra Candidate
		ok    bool
		count int
	}{
		{"conflict", Candidate{At: end, Classification: "conflicting_restart_evidence"}, false, 0},
		{"ambiguous", Candidate{At: end, Classification: "ambiguous_boot_anchors"}, false, 0},
		{"multiple codes", Candidate{At: end, Classification: "bugcheck_associated", SignatureStatus: "multiple_reported_codes_unresolved"}, false, 0},
		{"missing code", Candidate{At: end, Classification: "bugcheck_associated", SignatureStatus: "numeric_code_unavailable"}, false, 0},
		{"before window", Candidate{At: start, Classification: "conflicting_restart_evidence"}, true, 1},
		{"after window", Candidate{At: end.Add(time.Second), Classification: "conflicting_restart_evidence"}, true, 1},
		{"generic unclean", Candidate{At: end, Classification: "unclean_associated"}, true, 1},
		{"missing time", Candidate{}, false, 0},
		{"duplicate anchor", good, false, 0},
		{"anchor mismatch", Candidate{end, "bugcheck_associated", "single_reported_code", []uint64{3}, []Signature{{159, 4, []uint64{5}}}}, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, ok := SelectWindow([]Candidate{good, tc.extra}, start, end)
			if ok != tc.ok || len(r) != tc.count || r == nil {
				t.Fatal(ok, r)
			}
		})
	}
	r, ok := SelectWindow([]Candidate{good}, start, end)
	if !ok || len(r) != 1 {
		t.Fatal(ok, r)
	}
	r[0].EvidenceRecords[0] = 99
	if good.Signatures[0].EvidenceRecords[0] != 2 {
		t.Fatal("source mutated")
	}
	if _, ok = SelectWindow(nil, end, start); ok {
		t.Fatal("invalid window")
	}
}

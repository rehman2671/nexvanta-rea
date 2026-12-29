package restartknowledge

import "testing"

func TestCompare(t *testing.T) {
	base := []Signature{{159, 1, []uint64{2, 3}}}
	for _, tc := range []struct {
		name    string
		current []Signature
		status  string
		count   int
	}{
		{"match", []Signature{{159, 4, []uint64{5}}}, "later_same_numeric_code_observed", 1},
		{"different code", []Signature{{292, 4, []uint64{5}}}, "no_matching_observation_unverified", 0},
		{"empty", nil, "no_matching_observation_unverified", 0},
		{"anchor overlap", []Signature{{159, 1, []uint64{5}}}, "record_identity_overlap_unresolved", 0},
		{"marker overlap", []Signature{{159, 4, []uint64{3}}}, "record_identity_overlap_unresolved", 0},
		{"cross role overlap", []Signature{{292, 3, []uint64{5}}}, "record_identity_overlap_unresolved", 0},
		{"overlap after match", []Signature{{159, 4, []uint64{5}}, {292, 6, []uint64{2}}}, "record_identity_overlap_unresolved", 0},
		{"duplicate marker", []Signature{{159, 4, []uint64{5}}, {159, 6, []uint64{5}}}, "comparison_unavailable", 0},
		{"anchor also marker", []Signature{{159, 4, []uint64{4}}}, "comparison_unavailable", 0},
		{"unsorted evidence", []Signature{{159, 4, []uint64{6, 5}}}, "comparison_unavailable", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, m := Compare(base, tc.current)
			if s != tc.status || len(m) != tc.count || m == nil {
				t.Fatal(s, m)
			}
		})
	}
	current := []Signature{{159, 4, []uint64{5}}}
	_, m := Compare(base, current)
	m[0].EvidenceRecords[0] = 99
	if current[0].EvidenceRecords[0] != 5 {
		t.Fatal("mutated source")
	}
	if s, _ := Compare(nil, current); s != "comparison_unavailable" {
		t.Fatal(s)
	}
}

func TestValidBounds(t *testing.T) {
	rows := []Signature{}
	for i := 0; i < MaxSignatures; i++ {
		rows = append(rows, Signature{159, uint64(2*i + 1), []uint64{uint64(2*i + 2)}})
	}
	if !Valid(rows) {
		t.Fatal("valid boundary rejected")
	}
	if Valid(append(rows, Signature{159, 1000, []uint64{1001}})) {
		t.Fatal("overflow accepted")
	}
	for _, r := range [][]Signature{{{0, 1, []uint64{2}}}, {{159, 0, []uint64{2}}}, {{159, 1, nil}}, {{159, 1, []uint64{0}}}, {{159, 1, []uint64{2, 2}}}} {
		if Valid(r) {
			t.Fatal(r)
		}
	}
}

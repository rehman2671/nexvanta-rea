package restartknowledge

// MaxSignatures bounds both the number of boot observations and the number
// of supporting record IDs per observation.
const MaxSignatures = 32

type Signature struct {
	Code            uint32   `json:"code"`
	BootRecord      uint64   `json:"boot_record"`
	EvidenceRecords []uint64 `json:"evidence_records"`
}

// Valid checks structural identity only; it cannot attest log authenticity.
// A Windows System record cannot be both a boot anchor and a bugcheck marker,
// nor can one marker independently support two different boot observations.
func Valid(rows []Signature) bool {
	if len(rows) > MaxSignatures {
		return false
	}
	seen := map[uint64]bool{}
	for _, s := range rows {
		if s.Code == 0 || s.BootRecord == 0 || seen[s.BootRecord] || len(s.EvidenceRecords) == 0 || len(s.EvidenceRecords) > MaxSignatures {
			return false
		}
		seen[s.BootRecord] = true
		for i, id := range s.EvidenceRecords {
			if id == 0 || seen[id] || (i > 0 && id <= s.EvidenceRecords[i-1]) {
				return false
			}
			seen[id] = true
		}
	}
	return true
}

// Compare assumes the caller has already checked endpoint, source, freshness
// and post-review timestamps. Record ID overlap across windows may indicate
// a repeated observation or a log reset; do not assert a later match then.
func Compare(baseline, current []Signature) (string, []Signature) {
	out := []Signature{}
	if len(baseline) == 0 || !Valid(baseline) || !Valid(current) {
		return "comparison_unavailable", out
	}
	codes := map[uint32]bool{}
	ids := map[uint64]bool{}
	for _, s := range baseline {
		codes[s.Code] = true
		ids[s.BootRecord] = true
		for _, id := range s.EvidenceRecords {
			ids[id] = true
		}
	}
	for _, s := range current {
		if ids[s.BootRecord] {
			return "record_identity_overlap_unresolved", []Signature{}
		}
		for _, id := range s.EvidenceRecords {
			if ids[id] {
				return "record_identity_overlap_unresolved", []Signature{}
			}
		}
		if codes[s.Code] {
			s.EvidenceRecords = append([]uint64{}, s.EvidenceRecords...)
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return "no_matching_observation_unverified", out
	}
	return "later_same_numeric_code_observed", out
}

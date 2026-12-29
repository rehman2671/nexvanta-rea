package restartknowledge

import "time"

// Candidate is a bounded boot association, not a confirmed failure.
type Candidate struct {
	At              time.Time
	Classification  string
	SignatureStatus string
	BootRecords     []uint64
	Signatures      []Signature
}

// SelectWindow refuses incomplete numeric evidence instead of silently
// omitting unresolved bugchecks and reporting an apparent negative match.
// Generic unclean and planned markers do not supply numeric codes.
func SelectWindow(candidates []Candidate, after, before time.Time) ([]Signature, bool) {
	empty := []Signature{}
	if after.IsZero() || before.IsZero() || !before.After(after) {
		return empty, false
	}
	out := []Signature{}
	for _, c := range candidates {
		if c.At.IsZero() {
			return empty, false
		}
		if !c.At.After(after) || c.At.After(before) {
			continue
		}
		switch c.Classification {
		case "conflicting_restart_evidence", "ambiguous_boot_anchors":
			return empty, false
		case "bugcheck_associated":
			if c.SignatureStatus != "single_reported_code" || len(c.BootRecords) != 1 || len(c.Signatures) != 1 || len(out) >= MaxSignatures {
				return empty, false
			}
			s := c.Signatures[0]
			if s.BootRecord != c.BootRecords[0] {
				return empty, false
			}
			s.EvidenceRecords = append([]uint64{}, s.EvidenceRecords...)
			out = append(out, s)
		}
	}
	if !Valid(out) {
		return empty, false
	}
	return out, true
}

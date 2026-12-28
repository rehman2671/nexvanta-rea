package main

import "sort"

// RestartEvidenceQuality describes the limits of the current dossier, not the
// probability of a root cause. Missing checks are not proof of absent data.
type RestartEvidenceQuality struct {
	Status string `json:"status"`
	SourceClass string `json:"source_class"`
	BootRecords []uint64 `json:"observed_boot_records"`
	SignatureRecords []uint64 `json:"reported_signature_records"`
	ConflictRecords []uint64 `json:"conflicting_records"`
	UnassignedRecords []uint64 `json:"unassigned_records"`
	UnverifiedChecks []string `json:"unverified_checks"`
	RootCauseStatus string `json:"root_cause_status"`
}

func restartEvidenceQuality(r *RestartInvestigationReport) RestartEvidenceQuality {
	q := RestartEvidenceQuality{
		Status: "evidence_unavailable", SourceClass: "unknown",
		BootRecords: []uint64{}, SignatureRecords: []uint64{}, ConflictRecords: []uint64{},
		UnassignedRecords: []uint64{}, UnverifiedChecks: []string{"Independent boot identity and failure onset"},
		RootCauseStatus: "unverified",
	}
	if r == nil { return q }
	q.SourceClass = r.SourceClass
	if r.SourceClass != "native" && r.SourceClass != "synthetic" { return q }
	if r.Status != "candidate_review" && r.Status != "repeated_unexpected_candidates" && r.Status != "association_incomplete" { return q }
	bootIDs, signatureIDs, conflictIDs, unassignedIDs := map[uint64]bool{}, map[uint64]bool{}, map[uint64]bool{}, map[uint64]bool{}
	checks := map[string]bool{q.UnverifiedChecks[0]: true}
	add := func(dst map[uint64]bool, ids []uint64) {
		for _, id := range ids { if id != 0 { dst[id] = true } }
	}
	add(unassignedIDs, r.UnassignedRecords)
	conflict := false
	for _, b := range r.Boots {
		add(bootIDs, b.BootRecords)
		for _, s := range b.Signatures {
			if s.Code != 0 {
				for _, id := range s.RecordIDs {
					if restartIntersects([]uint64{id}, b.BugcheckRecords) { add(signatureIDs, []uint64{id}) }
				}
			}
		}
		for _, check := range b.MissingEvidence { if check != "" { checks[check] = true } }
		if b.Classification == "conflicting_restart_evidence" || b.Classification == "ambiguous_boot_anchors" || b.SignatureStatus == "multiple_reported_codes_unresolved" {
			conflict = true
			add(conflictIDs, b.BootRecords)
			add(conflictIDs, b.UncleanRecords)
			add(conflictIDs, b.BugcheckRecords)
			add(conflictIDs, b.InitiatedRecords)
			checks["Resolve conflicting restart observations before attributing cause"] = true
		}
	}
	sorted := func(ids map[uint64]bool) []uint64 {
		out := []uint64{}
		for id := range ids { out = append(out, id) }
		sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
		return out
	}
	q.BootRecords, q.SignatureRecords = sorted(bootIDs), sorted(signatureIDs)
	q.ConflictRecords, q.UnassignedRecords = sorted(conflictIDs), sorted(unassignedIDs)
	if len(r.UnassignedRecords) > 0 || r.Status == "association_incomplete" {
		q.Status = "association_incomplete"
		checks["Resolve unassigned restart markers"] = true
	} else if conflict {
		q.Status = "conflicting_observations"
	} else if len(q.BootRecords) > 0 {
		q.Status = "bounded_observations"
	} else {
		q.Status = "no_eligible_boot_observations"
	}
	q.UnverifiedChecks = []string{}
	for check := range checks { q.UnverifiedChecks = append(q.UnverifiedChecks, check) }
	sort.Strings(q.UnverifiedChecks)
	return q
}

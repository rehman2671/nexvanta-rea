package main

import "sort"

// RestartReviewTask is a bounded evidence-review prompt, not remediation
// advice, a causal ranking, or a claim that a restart cause is known.
type RestartReviewTask struct {
	Kind string `json:"kind"`
	BootRecords []uint64 `json:"boot_records"`
	EvidenceRecords []uint64 `json:"evidence_records"`
	Check string `json:"check"`
}

const restartReviewLimit = 32

func restartReviewRecords(groups ...[]uint64) []uint64 {
	out := []uint64{}
	seen := map[uint64]bool{}
	for _, group := range groups {
		for _, id := range group {
			if id != 0 && !seen[id] { out = append(out, id); seen[id] = true }
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func collectRestartReviewTasks(r *RestartInvestigationReport) []RestartReviewTask {
	out := []RestartReviewTask{}
	if r == nil { return out }
	// Association ambiguity is a hard gate: do not prioritize downstream markers.
	if len(r.UnassignedRecords) > 0 {
		return append(out, RestartReviewTask{
			Kind: "resolve_association", BootRecords: []uint64{},
			EvidenceRecords: restartReviewRecords(r.UnassignedRecords),
			Check: "Resolve unassigned markers and boot boundaries before prioritizing failure evidence.",
		})
	}
	for _, b := range r.Boots {
		if b.Classification == "conflicting_restart_evidence" || b.Classification == "ambiguous_boot_anchors" || b.SignatureStatus == "multiple_reported_codes_unresolved" {
			out = append(out, RestartReviewTask{
				Kind: "resolve_conflict", BootRecords: restartReviewRecords(b.BootRecords),
				EvidenceRecords: restartReviewRecords(b.UncleanRecords, b.BugcheckRecords, b.InitiatedRecords),
				Check: "Reconcile original event records and boot identity before interpreting failure markers.",
			})
		}
	}
	for _, p := range r.RepeatedSignatures {
		evidence := []uint64{}
		for _, b := range r.Boots {
			if b.Classification == "bugcheck_associated" && b.SignatureStatus == "single_reported_code" && len(b.Signatures) == 1 && b.Signatures[0].Code == p.Code && restartIntersects(b.BootRecords, p.BootRecords) {
				evidence = append(evidence, b.Signatures[0].RecordIDs...)
			}
		}
		out = append(out, RestartReviewTask{
			Kind: "compare_repeated_signature", BootRecords: restartReviewRecords(p.BootRecords),
			EvidenceRecords: restartReviewRecords(evidence), Check: p.NextCheck,
		})
	}
	for _, b := range r.Boots {
		anchors := restartReviewRecords(b.BootRecords)
		switch {
		case b.Classification == "bugcheck_associated" && b.SignatureStatus == "single_reported_code" && len(b.Signatures) == 1:
			out = append(out, RestartReviewTask{Kind: "inspect_stop_code", BootRecords: anchors, EvidenceRecords: restartReviewRecords(b.Signatures[0].RecordIDs), Check: b.Signatures[0].NextCheck})
		case b.Classification == "bugcheck_associated" && b.SignatureStatus == "numeric_code_unavailable":
			out = append(out, RestartReviewTask{Kind: "obtain_stop_code", BootRecords: anchors, EvidenceRecords: restartReviewRecords(b.BugcheckRecords), Check: b.NextCheck})
		case b.Classification == "unclean_associated":
			out = append(out, RestartReviewTask{Kind: "inspect_unclean_shutdown", BootRecords: anchors, EvidenceRecords: restartReviewRecords(b.UncleanRecords), Check: b.NextCheck})
		case b.Classification == "restart_intent_observed":
			out = append(out, RestartReviewTask{Kind: "verify_restart_intent", BootRecords: anchors, EvidenceRecords: restartReviewRecords(b.InitiatedRecords), Check: b.NextCheck})
		}
	}
	return out
}

func buildRestartReviewQueue(r *RestartInvestigationReport) []RestartReviewTask {
	out := collectRestartReviewTasks(r)
	if len(out) > restartReviewLimit { return out[:restartReviewLimit] }
	return out
}

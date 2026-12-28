package main

// RestartRecommendation is a read-only evidence request, not an execution command.
type RestartRecommendation struct {
	Code uint32 `json:"reported_bugcheck_code"`
	Name string `json:"signature_name"`
	ReviewArea string `json:"review_area"`
	BootRecords []uint64 `json:"boot_records"`
	SignatureRecords []uint64 `json:"signature_records"`
	RequestedEvidence []string `json:"requested_evidence"`
	NextCheck string `json:"next_check"`
	Reference string `json:"reference,omitempty"`
	Limitation string `json:"limitation"`
}

const restartRecommendationLimit = 16

func restartRecommendations(r *RestartInvestigationReport) []RestartRecommendation {
	out := []RestartRecommendation{}
	if r == nil || len(r.UnassignedRecords) != 0 ||
		(r.Status != "candidate_review" && r.Status != "repeated_unexpected_candidates") {
		return out
	}
	for _, pattern := range r.RepeatedSignatures {
		if pattern.Code == 0 || pattern.CandidateCount < 2 || len(out) >= restartRecommendationLimit { continue }
		sig := lookupRestartSignature(pattern.Code)
		boots, signatures := []uint64{}, []uint64{}
		for _, b := range r.Boots {
			if b.Classification != "bugcheck_associated" || b.SignatureStatus != "single_reported_code" ||
				len(b.Signatures) != 1 || b.Signatures[0].Code != pattern.Code ||
				!restartIntersects(b.BootRecords, pattern.BootRecords) { continue }
			boots = restartReviewRecords(append(boots, b.BootRecords...))
			signatures = restartReviewRecords(append(signatures, b.Signatures[0].RecordIDs...))
		}
		if len(boots) < 2 || len(signatures) < 2 { continue }
		evidence := []string{"Original system event records and authorized crash dump metadata"}
		switch sig.Area {
		case "driver_power_transition":
			evidence = append(evidence, "Dump power request and device stack details", "Sleep/resume and driver change history")
		case "hardware_error_reporting":
			evidence = append(evidence, "WHEA error record", "Independent hardware and firmware evidence")
		case "graphics_timeout":
			evidence = append(evidence, "Graphics dump context and display driver version", "Independent GPU temperature and power evidence")
		case "memory_management":
			evidence = append(evidence, "Bugcheck parameters and dump details", "Approved memory diagnostic results")
		case "kernel_latency":
			evidence = append(evidence, "Dump stack and DPC/interrupt timing", "Verified driver history")
		case "kernel_exception":
			evidence = append(evidence, "Exception parameters and authorized dump stack")
		default:
			evidence = append(evidence, "Official stop-code documentation for the reported numeric value")
		}
		out = append(out, RestartRecommendation{
			Code: pattern.Code, Name: sig.Name, ReviewArea: sig.Area,
			BootRecords: boots, SignatureRecords: signatures, RequestedEvidence: evidence,
			NextCheck: sig.NextCheck, Reference: sig.Reference,
			Limitation: "Requested evidence is not collected or verified by this report; a repeated code does not establish cause. No automatic action.",
		})
	}
	return out
}

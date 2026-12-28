package main

import (
	"strings"
	"testing"
)

func TestRestartRecommendationsOnlyRepeatedUnambiguousSignatures(t *testing.T) {
	for _, tc := range []struct{ code uint32; area, evidence string }{
		{0x9f, "driver_power_transition", "Sleep/resume"},
		{0x124, "hardware_error_reporting", "WHEA"},
		{0x116, "graphics_timeout", "Graphics dump"},
		{0x1a, "memory_management", "Approved memory"},
		{0x133, "kernel_latency", "DPC/interrupt"},
		{0x7e, "kernel_exception", "Exception parameters"},
		{0xfedcba, "unclassified", "Official stop-code"},
	} {
		r := &RestartInvestigationReport{Status: "candidate_review", RepeatedSignatures: []RestartSignaturePattern{{
			Code: tc.code, CandidateCount: 2, BootRecords: []uint64{1, 2},
		}}, Boots: []RestartBootDossier{
			{Classification: "bugcheck_associated", BootRecords: []uint64{1}, SignatureStatus: "single_reported_code", Signatures: []RestartSignatureReview{{Code: tc.code, RecordIDs: []uint64{101}}}},
			{Classification: "bugcheck_associated", BootRecords: []uint64{2}, SignatureStatus: "single_reported_code", Signatures: []RestartSignatureReview{{Code: tc.code, RecordIDs: []uint64{102}}}},
		}}
		got := restartRecommendations(r)
		if len(got) != 1 || got[0].Code != tc.code || got[0].ReviewArea != tc.area ||
			!strings.Contains(strings.Join(got[0].RequestedEvidence, " "), tc.evidence) ||
			len(got[0].BootRecords) != 2 || len(got[0].SignatureRecords) != 2 ||
			got[0].NextCheck == "" || got[0].Limitation == "" {
			t.Fatal(tc, got)
		}
		if (tc.area == "unclassified") != (got[0].Reference == "") { t.Fatal("unexpected reference", got) }
		r.UnassignedRecords = []uint64{9}
		if len(restartRecommendations(r)) != 0 { t.Fatal("incomplete evidence") }
		r.UnassignedRecords = nil
		r.Boots[1].SignatureStatus = "multiple_reported_codes_unresolved"
		if len(restartRecommendations(r)) != 0 { t.Fatal("ambiguous evidence") }
	}
	if len(restartRecommendations(nil)) != 0 { t.Fatal("nil report") }
}

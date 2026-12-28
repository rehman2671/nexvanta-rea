package main

import (
	"testing"
	"time"
)

func TestRestartReviewQueueAssociationGateAndPriority(t *testing.T) {
	r := &RestartInvestigationReport{
		Status: "candidate_review",
		Boots: []RestartBootDossier{
			{At: time.Unix(100, 0), Classification: "bugcheck_associated", BootRecords: []uint64{8}, BugcheckRecords: []uint64{18}, SignatureStatus: "single_reported_code", Signatures: []RestartSignatureReview{{Code: 0x9f, RecordIDs: []uint64{18}, NextCheck: "Review the original dump."}}, NextCheck: "Inspect marker."},
			{At: time.Unix(200, 0), Classification: "ambiguous_boot_anchors", BootRecords: []uint64{9}, UncleanRecords: []uint64{19}, BugcheckRecords: []uint64{20}, NextCheck: "Resolve ambiguity."},
		},
		RepeatedSignatures: []RestartSignaturePattern{{Code: 0x9f, BootRecords: []uint64{8}, NextCheck: "Compare signatures."}},
	}
	q := buildRestartReviewQueue(r)
	if len(q) != 3 || q[0].Kind != "resolve_conflict" || q[1].Kind != "compare_repeated_signature" || q[2].Kind != "inspect_stop_code" { t.Fatal(q) }
	if len(q[0].BootRecords) != 1 || q[0].BootRecords[0] != 9 || len(q[0].EvidenceRecords) != 2 || q[0].EvidenceRecords[0] != 19 || q[0].EvidenceRecords[1] != 20 { t.Fatal(q[0]) }
	r.UnassignedRecords = []uint64{7, 3, 7}
	q = buildRestartReviewQueue(r)
	if len(q) != 1 || q[0].Kind != "resolve_association" || len(q[0].EvidenceRecords) != 2 || q[0].EvidenceRecords[0] != 3 || q[0].EvidenceRecords[1] != 7 { t.Fatal(q) }
}

func TestRestartReviewQueueBounded(t *testing.T) {
	r := &RestartInvestigationReport{Status: "candidate_review"}
	for i := 0; i < restartReviewLimit+10; i++ {
		r.Boots = append(r.Boots, RestartBootDossier{At: time.Unix(int64(i+1), 0), Classification: "restart_intent_observed", BootRecords: []uint64{uint64(i+1)}, InitiatedRecords: []uint64{uint64(i+101)}, NextCheck: "Verify restart intent."})
	}
	if got := buildRestartReviewQueue(r); len(got) != restartReviewLimit { t.Fatal(len(got)) }
	if got := collectRestartReviewTasks(r); len(got) != restartReviewLimit+10 { t.Fatal(len(got)) }
}

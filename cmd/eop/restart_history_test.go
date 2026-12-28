package main

import (
	"testing"
	"time"
)

func TestRestartHistoryComparisonBoundariesAndFailClosed(t *testing.T) {
	n := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	b := func(id uint64, minutes int, code uint32) RestartBootDossier {
		return RestartBootDossier{At: n.Add(time.Duration(minutes)*time.Minute), Classification: "bugcheck_associated",
			BootRecords: []uint64{id}, BugcheckRecords: []uint64{id+100}, SignatureStatus: "single_reported_code",
			Signatures: []RestartSignatureReview{{Code: code, RecordIDs: []uint64{id+100}}}}
	}
	r := &RestartInvestigationReport{Status: "candidate_review", SourceClass: "synthetic", Boots: []RestartBootDossier{
		b(5,-600,0x9f), b(1,-1440,0x9f), b(2,-900,0x9f), b(3,-720,0x9f), b(4,-660,0x9f),
		b(6,-500,0x1a), b(7,-400,0x1a), b(8,0,0x1a), b(9,10,0x1a),
	}}
	h := restartHistoryComparison(r,n)
	if h.Status!="bounded_interval_comparison"||len(h.Items)!=2||!h.WindowStart.Equal(n.Add(-24*time.Hour))||!h.Boundary.Equal(n.Add(-12*time.Hour))||!h.WindowEnd.Equal(n){t.Fatal(h)}
	a,c:=h.Items[0],h.Items[1]
	if a.Code!=0x1a||len(a.Earlier)!=0||len(a.Crossing)!=0||len(a.Recent)!=2||a.Recent[1].LaterRecord!=8{t.Fatal(a)}
	if c.Code!=0x9f||len(c.Earlier)!=1||len(c.Crossing)!=1||len(c.Recent)!=2||c.Crossing[0].LaterRecord!=3||c.Earlier[0].EarlierRecord!=1||c.Recent[0].EarlierSignatureRecords[0]!=103{t.Fatal(c)}
	r.UnassignedRecords=[]uint64{99};if h:=restartHistoryComparison(r,n);h.Status!="evidence_unavailable"||len(h.Items)!=0{t.Fatal(h)}
	r.UnassignedRecords=nil;r.SourceClass="unknown";if h:=restartHistoryComparison(r,n);h.Status!="evidence_unavailable"{t.Fatal(h)}
	r.SourceClass="native";r.Status="evidence_unavailable";if h:=restartHistoryComparison(r,n);h.Status!="evidence_unavailable"{t.Fatal(h)}
	r.Status="candidate_review";r.Boots=[]RestartBootDossier{b(1,-30,0x9f)};if h:=restartHistoryComparison(r,n);h.Status!="no_eligible_intervals"||len(h.Items)!=0{t.Fatal(h)}
	if h:=restartHistoryComparison(nil,n);h.Status!="evidence_unavailable"{t.Fatal(h)}
	if h:=restartHistoryComparison(r,time.Time{});h.Status!="evidence_unavailable"{t.Fatal(h)}
}

package main

import "testing"

func TestRestartInvestigationPlan(t *testing.T){
 r:=&RestartInvestigationReport{SourceClass:"synthetic",Summary:RestartExecutiveSummary{SourceClass:"synthetic",Status:"bounded_recurrence_review",UnverifiedChecks:[]string{"identity","identity",""},Items:[]RestartSummaryItem{{Code:159,IntervalCount:2,BootRecords:[]uint64{1,3},SignatureRecords:[]uint64{2,4},RequestedEvidence:[]string{"dump","dump",""},NextCheck:"review stack"},{Code:292,IntervalCount:1,BootRecords:[]uint64{5,7},SignatureRecords:[]uint64{6,8}}}},CaseMatches:RestartCaseMatchReport{Status:"historical_matches_for_review",Items:[]RestartCaseMatch{{Code:159,CurrentBootRecords:[]uint64{1,3},CurrentSignatureRecords:[]uint64{2,4},MatchingCases:2,Outcomes:RestartCaseOutcomes{SelectedFailure:1,NotEstablished:1}}}}}
 p:=restartInvestigationPlan(r)
 if p.Status!="bounded_investigation_plan"||len(p.Items)!=2||p.Items[0].Code!=159||len(p.EvidenceChecks)!=1||len(p.Items[0].CurrentChecks)!=1||len(p.Items[0].HistoricalChecks)!=2||p.Items[0].HistoricalChecks[0].CaseCount!=1||len(p.Items[1].HistoricalChecks)!=0{t.Fatal(p)}
 p.Items[0].BootRecords[0]=99;p.Items[0].CurrentChecks[0]="changed";p.EvidenceChecks[0]="changed"
 if r.Summary.Items[0].BootRecords[0]!=1||r.Summary.Items[0].RequestedEvidence[0]!="dump"||r.Summary.UnverifiedChecks[0]!="identity"{t.Fatal("aliased report")}
 h:=&r.CaseMatches.Items[0];h.CurrentSignatureRecords=[]uint64{2,9}
 if p:=restartInvestigationPlan(r);len(p.Items[0].HistoricalChecks)!=0{t.Fatal(p)}
 h.CurrentSignatureRecords=[]uint64{2,4};h.MatchingCases=3
 if p:=restartInvestigationPlan(r);len(p.Items[0].HistoricalChecks)!=0{t.Fatal(p)}
 h.MatchingCases=2;r.CaseMatches.Items=append(r.CaseMatches.Items,*h)
 if p:=restartInvestigationPlan(r);len(p.Items[0].HistoricalChecks)!=0{t.Fatal(p)}
 r.Summary.ConflictRecords=[]uint64{9}
 if p:=restartInvestigationPlan(r);p.Status!="evidence_review_only"||len(p.Items)!=0||len(p.EvidenceChecks)!=1{t.Fatal(p)}
 r.Summary.ConflictRecords=nil;r.Summary.Status="association_incomplete"
 if p:=restartInvestigationPlan(r);p.Status!="evidence_review_only"||len(p.Items)!=0{t.Fatal(p)}
 r.Summary.Status="bounded_recurrence_review";r.Summary.SourceClass="native"
 if p:=restartInvestigationPlan(r);p.Status!="evidence_unavailable"||len(p.Items)!=0||len(p.EvidenceChecks)!=0{t.Fatal(p)}
 if p:=restartInvestigationPlan(nil);p.Status!="evidence_unavailable"||len(p.Items)!=0{t.Fatal(p)}
}

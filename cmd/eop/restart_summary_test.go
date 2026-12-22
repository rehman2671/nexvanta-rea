package main

import "testing"

func TestRestartExecutiveSummary(t *testing.T){
 makeReport:=func()*RestartInvestigationReport{
  return &RestartInvestigationReport{Status:"candidate_review",SourceClass:"synthetic",EvidenceQuality:RestartEvidenceQuality{Status:"bounded_observations",SourceClass:"synthetic",BootRecords:[]uint64{1,2,3,4},SignatureRecords:[]uint64{11,12,13,14},UnverifiedChecks:[]string{"Independent boot identity"}},History:RestartHistoryComparison{Status:"bounded_interval_comparison"},Spacing:RestartSpacingReview{Status:"bounded_spacing_comparison",Items:[]RestartSpacingComparison{{Code:292,Status:"observed_ranges_overlap"},{Code:159,Status:"recent_observed_gaps_shorter"}}},ReviewItems:[]RestartReviewItem{{Code:159,IntervalCount:2,BootRecords:[]uint64{1,2,3},SignatureRecords:[]uint64{11,12,13},NextCheck:"Review driver stack"},{Code:292,IntervalCount:1,BootRecords:[]uint64{3,4},SignatureRecords:[]uint64{13,14},NextCheck:"Review WHEA record"}},Recommendations:[]RestartRecommendation{{Code:292,RequestedEvidence:[]string{"WHEA record"}},{Code:159,RequestedEvidence:[]string{"Driver stack"}}}}
 }
 r:=makeReport();s:=restartExecutiveSummary(r)
 if s.Status!="bounded_recurrence_review"||s.RootCauseStatus!="unverified"||s.BootRecordCount!=4||s.SignatureRecordCount!=4||len(s.Items)!=2||s.Items[0].Code!=159||s.Items[0].SpacingStatus!="recent_observed_gaps_shorter"||s.Items[0].RequestedEvidence[0]!="Driver stack"||s.Items[1].RequestedEvidence[0]!="WHEA record"{t.Fatal(s)}
 s.Items[0].BootRecords[0]=99;s.Items[0].RequestedEvidence[0]="changed";s.UnverifiedChecks[0]="changed"
 if r.ReviewItems[0].BootRecords[0]!=1||r.Recommendations[1].RequestedEvidence[0]!="Driver stack"||r.EvidenceQuality.UnverifiedChecks[0]!="Independent boot identity"{t.Fatal("aliased evidence")}
 for _,tc:=range []struct{name,want string;change func(*RestartInvestigationReport)}{
  {"unknown source","evidence_unavailable",func(r *RestartInvestigationReport){r.SourceClass="unknown"}},
  {"mixed source","evidence_unavailable",func(r *RestartInvestigationReport){r.EvidenceQuality.SourceClass="native"}},
  {"stale dossier","evidence_unavailable",func(r *RestartInvestigationReport){r.Status="stale_or_future_snapshot"}},
  {"unassigned","association_incomplete",func(r *RestartInvestigationReport){r.UnassignedRecords=[]uint64{9};r.EvidenceQuality.UnassignedRecords=[]uint64{9}}},
  {"conflict","conflicting_observations",func(r *RestartInvestigationReport){r.EvidenceQuality.ConflictRecords=[]uint64{9}}},
  {"no review items","observations_without_recurrence_review",func(r *RestartInvestigationReport){r.ReviewItems=nil}},
  {"no boots","no_eligible_boot_observations",func(r *RestartInvestigationReport){r.EvidenceQuality.Status="no_eligible_boot_observations";r.EvidenceQuality.BootRecords=nil}},
 }{t.Run(tc.name,func(t *testing.T){r:=makeReport();tc.change(r);s:=restartExecutiveSummary(r);if s.Status!=tc.want||len(s.Items)!=0||s.RootCauseStatus!="unverified"{t.Fatal(s)}})}
 if s:=restartExecutiveSummary(nil);s.Status!="evidence_unavailable"||len(s.Items)!=0{t.Fatal(s)}
}

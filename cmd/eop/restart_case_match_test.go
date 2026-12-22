package main

import (
 "testing"
 "fmt"
 "time"
)

func TestMatchRestartCases(t *testing.T){
 n:=time.Date(2026,12,15,0,0,0,0,time.UTC);code:=uint32(159)
 a,b:=n.Add(-2*time.Hour),n.Add(-time.Hour)
 d:=Device{ID:"device",Reliability:&StoredReliability{Snapshot:ReliabilitySnapshot{DeviceID:"device",Source:sourceFixture,CollectedAt:n,Events:[]ReliabilityEvent{
  {Provider:"Microsoft-Windows-Kernel-General",EventID:12,RecordID:1,At:a},
  {Provider:"Microsoft-Windows-Kernel-Power",EventID:41,RecordID:2,At:a.Add(-time.Second),Bugcheck:&code},
  {Provider:"Microsoft-Windows-Kernel-General",EventID:12,RecordID:3,At:b},
  {Provider:"Microsoft-Windows-Kernel-Power",EventID:41,RecordID:4,At:b,Bugcheck:&code},
 }}}}
 r:=&RestartInvestigationReport{SourceClass:"synthetic",Summary:RestartExecutiveSummary{SourceClass:"synthetic",Status:"bounded_recurrence_review",Items:[]RestartSummaryItem{{Code:code,BootRecords:[]uint64{1,3},SignatureRecords:[]uint64{2,4}}}}}
 past:=RestartCase{IncidentID:"past",Source:sourceFixture,ClosedAt:n.Add(-3*time.Hour),Codes:[]uint32{code},OpeningRecords:[]uint64{10},Resolution:RestartResolutionReview{Status:"selected_failure_observed",RecurrenceRecord:11}}
 wrong:=past;wrong.Source=sourceWindows
 later:=past;later.ClosedAt=a.Add(-time.Second)
 reused:=past;reused.OpeningRecords=[]uint64{2}
 recurrence:=past;recurrence.Resolution.RecurrenceRecord=4
 mismatch:=past;mismatch.Codes=[]uint32{292}
 history:=RestartCaseHistory{Status:"retained_closed_cases",Cases:[]RestartCase{wrong,later,reused,recurrence,mismatch,past}}
 got:=matchRestartCasesWithHistory(d,r,n,history)
 if got.Status!="historical_matches_for_review"||len(got.Items)!=1||got.Items[0].MatchingCases!=1||got.Items[0].Cases[0].IncidentID!="past"||!got.Items[0].EarliestCurrentEvidence.Equal(a.Add(-time.Second))||got.Items[0].Cases[0].Resolution.Status!="selected_failure_observed"||got.Items[0].Outcomes.SelectedFailure!=1||len(got.Items[0].HistoricalChecks)!=1||got.Items[0].HistoricalChecks[0].CaseCount!=1{t.Fatal(got)}
 got.Items[0].CurrentBootRecords[0]=99;if r.Summary.Items[0].BootRecords[0]!=1{t.Fatal("aliased current evidence")}
 history.Cases=append([]RestartCase(nil),history.Cases[:5]...);if got:=matchRestartCasesWithHistory(d,r,n,history);got.Status!="no_matching_cases"||got.Items[0].Outcomes!=(RestartCaseOutcomes{})||len(got.Items[0].HistoricalChecks)!=0{t.Fatal(got)}
 history.Status="history_incomplete";if got:=matchRestartCasesWithHistory(d,r,n,history);got.Status!="history_unavailable"{t.Fatal(got)}
 history.Status="retained_closed_cases";history.Cases=[]RestartCase{past}
 for i:=0;i<12;i++{
  next:=past;next.IncidentID=fmt.Sprintf("case-%d",i)
  next.Resolution.Status=[]string{"quiet_window_recorded_unverified","quiet_window_stale_at_closure","not_established","future_unknown"}[i%4]
  history.Cases=append(history.Cases,next)
 }
 if got:=matchRestartCasesWithHistory(d,r,n,history);got.Items[0].MatchingCases!=13||len(got.Items[0].Cases)!=restartCaseMatchLimit||got.Items[0].Outcomes!=(RestartCaseOutcomes{SelectedFailure:1,QuietUnverified:3,QuietStale:3,NotEstablished:6})||len(got.Items[0].HistoricalChecks)!=4||got.Items[0].HistoricalChecks[3].CaseCount!=6{t.Fatal(got)}
 d.Reliability.Snapshot.Truncated=true;if got:=matchRestartCasesWithHistory(d,r,n,history);got.Status!="current_evidence_unavailable"{t.Fatal(got)}
 d.Reliability.Snapshot.Truncated=false;r.Summary.Items[0].SignatureRecords=[]uint64{2,3};if got:=matchRestartCasesWithHistory(d,r,n,history);got.Status!="current_evidence_unavailable"{t.Fatal(got)}
 r.Summary.Status="conflicting_observations";if got:=matchRestartCasesWithHistory(d,r,n,history);got.Status!="current_evidence_unavailable"{t.Fatal(got)}
}

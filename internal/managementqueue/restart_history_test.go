package managementqueue

import (
 "bytes"
 "strings"
 "testing"
 "time"
)

func TestRestartHistorySummary(t *testing.T){
 n:=time.Date(2026,12,10,0,0,0,0,time.UTC)
 first,second:=n.Add(time.Hour),n.Add(2*time.Hour)
 row:=func(rev int,outcome string,at *time.Time) historyEvidence{
  return historyEvidence{HistoryRow:HistoryRow{Revision:rev,ActionAt:n,BaselineGeneration:intPtr(1),Outcome:outcome,ObservedAt:at,EvaluationGeneration:intPtr(2)},baseline:true,evidence:true,distinct:true}
 }
 rows:=[]historyEvidence{
  row(3,"no_current_signal_unverified",&first),row(3,"signal_persists",&second),
  row(6,"signal_persists",&first),row(6,"no_current_signal_unverified",&second),
  row(9,"no_current_signal_unverified",&first),row(9,"signal_persists",&first),
  {HistoryRow:HistoryRow{Revision:12,ActionAt:n,BaselineGeneration:intPtr(1),Outcome:"no_recorded_eligible_observation"},baseline:true},
  {HistoryRow:HistoryRow{Revision:15,ActionAt:n,Outcome:"legacy_baseline_unavailable"}},
 }
 h,e:=makeHistory(dev(1),"reliability",IncidentCursor{"native","EW-RESTART"},false,rows)
 if e!=nil||h.RestartSummary==nil{t.Fatal(h,e)}
 s:=h.RestartSummary
 if s.Actions!=5||s.Persistent!=3||s.NoSignal!=3||s.Both!=3||s.LaterPersistent!=1||s.Pending!=1||s.Legacy!=1||h.Enabled{t.Fatal(s)}
 if h.RestartGuidance==nil||h.RestartGuidance.Status!="disabled_history_only"||len(h.RestartGuidance.Checks)!=0{t.Fatal(h.RestartGuidance)}
 var b bytes.Buffer
 if e=dashboardTemplate.Execute(&b,dashboardData{View:"history",Kind:"reliability",Device:h.Device,History:&h});e!=nil||!strings.Contains(b.String(),"Restart maintenance outcome summary")||!strings.Contains(b.String(),"Later persistent observation: 1"){t.Fatal(e,b.String())}
 h,e=makeHistory(dev(1),"reliability",IncidentCursor{"native","EW-RESTART"},true,rows)
 if e!=nil||h.RestartGuidance==nil||h.RestartGuidance.Total!=5||h.RestartGuidance.Checks[0].Kind!="review_later_persistence"||h.RestartGuidance.Checks[0].Revision!=3{t.Fatal(h,e)}
 b.Reset()
 if e=dashboardTemplate.Execute(&b,dashboardData{View:"history",Kind:"reliability",Device:h.Device,History:&h});e!=nil||!strings.Contains(b.String(),"Historical troubleshooting checks")||!strings.Contains(b.String(),"Action revision 3"){t.Fatal(e,b.String())}
 h,e=makeHistory(dev(1),"reliability",IncidentCursor{"synthetic","EW-CPU"},true,nil)
 if e!=nil||h.RestartSummary!=nil||h.RestartGuidance!=nil{t.Fatal(h,e)}
 h,e=makeHistory(dev(1),"reliability",IncidentCursor{"synthetic","EW-RESTART"},true,nil)
 if e!=nil||h.RestartSummary==nil||h.RestartSummary.Actions!=0{t.Fatal(h,e)}
}

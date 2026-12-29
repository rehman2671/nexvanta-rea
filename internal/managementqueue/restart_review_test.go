package managementqueue

import (
 "encoding/json"
 "strings"
 "testing"
 "time"
)

func TestCombinedRestartReview(t *testing.T){
 n:=time.Date(2026,12,11,0,0,0,0,time.UTC)
 key:=IncidentCursor{"native","EW-RESTART"}
 h,e:=makeHistory(dev(1),"reliability",key,true,[]historyEvidence{{HistoryRow:HistoryRow{Revision:3,ActionAt:n,Outcome:"legacy_baseline_unavailable"}}});if e!=nil{t.Fatal(e)}
 other:=Incident{IncidentCursor:IncidentCursor{"synthetic","EW-RESTART"},Stage:"investigating",Revision:4,OpenedAt:n,State:"evaluated_recently",Observation:"present_at_evaluation",Reassessment:"not_requested"}
 target:=other;target.IncidentCursor=key;target.State="report_stale";target.Observation="unavailable"
 p,e:=makeIncidentPage(dev(1),"reliability",true,nil,[]Incident{target,other});if e!=nil{t.Fatal(e)}
 out,e:=makeRestartReview(p,h)
 if e!=nil||out.Current==nil||out.Current.Source!="native"||out.CurrentCheck.Kind!="current_evidence_unavailable"||out.RootCause!="unknown"||out.History.RestartGuidance==nil||out.History.RestartGuidance.Total!=1{t.Fatal(out,e)}
 b,e:=json.Marshal(out);if e!=nil{t.Fatal(e)}
 for _,bad:=range []string{"baseline_receipt","evidence_receipt","tenant_id","actor","assignee"}{if strings.Contains(string(b),bad){t.Fatal(bad)}}
 p.Rows=p.Rows[1:]
 out,e=makeRestartReview(p,h);if e!=nil||out.Current!=nil||out.CurrentCheck.Kind!="incident_not_retained"{t.Fatal(out,e)}
 p.Device=dev(2);if _,e=makeRestartReview(p,h);e==nil{t.Fatal("cross-device combination accepted")}
 p.Device=dev(1);p.Enabled=false;if _,e=makeRestartReview(p,h);e==nil{t.Fatal("inconsistent endpoint state accepted")}
}

func TestRestartReviewQuery(t *testing.T){
 q:="device="+dev(1)+"&kind=reliability&source=native&issue=EW-RESTART"
 if v,e:=parseInvestigation(RestartReviewPath,q);e!=nil||v.issue.Source!="native"{t.Fatal(v,e)}
 for _,bad:=range []string{q+"&tenant_id=foreign",q+"&source=synthetic",strings.Replace(q,"EW-RESTART","EW-CPU",1),strings.Replace(q,"native","unknown",1)}{if _,e:=parseInvestigation(RestartReviewPath,bad);e==nil{t.Fatal(bad)}}
}

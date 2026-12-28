package main

import (
 "bytes"
 "encoding/json"
 "strings"
 "testing"
 "time"
)

func TestRestartCaseMatchIntegration(t *testing.T){
 n:=time.Now().UTC();id:=uuid();code:=uint32(159)
 opened:=n.Add(-5*time.Hour);closed:=n.Add(-3*time.Hour)
 v:=DiagnosticIncident{ID:uuid(),DeviceID:id,Rule:"REL-002",Channel:"System",Source:sourceFixture,Status:"open",OpenedAt:opened,EvidenceAt:opened,Evidence:[]ReliabilityEvent{boot(10,opened),unclean(11,opened)}}
 v.Evidence[1].Bugcheck=&code
 for i,action:=range []string{"acknowledge","investigate","record_action","close_unverified"}{
  at:=opened.Add(time.Duration(i)*time.Minute);if i==3{at=closed}
  next,status:=transitionLifecycle(v,LifecycleRequest{ExpectedRevision:v.Revision,Action:action,Note:"private operator note"},at);if status!=200{t.Fatal(status)};v=next
 }
 a,b:=n.Add(-2*time.Hour),n.Add(-time.Hour)
 x,y:=unclean(2,a),unclean(4,b);x.Bugcheck=&code;y.Bugcheck=&code
 d:=Device{ID:id,DiagnosticIncidents:[]DiagnosticIncident{v},Reliability:&StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,[]ReliabilityEvent{boot(1,a),x,boot(3,b),y},false},n}}
 u:=makeUnifiedDiagnostics(d,n);r:=u.RestartInvestigation
 if r==nil||r.CaseMatches.Status!="historical_matches_for_review"||len(r.CaseMatches.Items)!=1||r.CaseMatches.Items[0].MatchingCases!=1||r.CaseMatches.Items[0].Cases[0].IncidentID!=v.ID{t.Fatal(r)}
 raw,err:=json.Marshal(r);if err!=nil||!bytes.Contains(raw,[]byte("historical_case_matches"))||bytes.Contains(raw,[]byte("private operator note")){t.Fatal(err,string(raw))}
 var html bytes.Buffer
 if err:=unifiedDiagnosticTemplate.Execute(&html,u);err!=nil||!strings.Contains(html.String(),"Historical same-code case matches")||!strings.Contains(html.String(),v.ID){t.Fatal(err,html.String())}
 d.Reliability.Snapshot.Truncated=true;r=makeUnifiedDiagnostics(d,n).RestartInvestigation
 if r==nil||r.CaseMatches.Status!="current_evidence_unavailable"||len(r.CaseMatches.Items)!=0{t.Fatal(r)}
}

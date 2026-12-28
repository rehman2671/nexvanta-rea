package main

import (
 "bytes"
 "encoding/json"
 "strings"
 "testing"
 "time"
)

func TestRestartActiveRecoveryIntegration(t *testing.T){
 n:=time.Now().UTC()
 id:=uuid()
 v:=DiagnosticIncident{ID:uuid(),DeviceID:id,Rule:"REL-002",Channel:"System",Source:sourceFixture,Status:"open",OpenedAt:n.Add(-time.Hour)}
 for i,action:=range []string{"acknowledge","investigate","record_action"}{
  next,status:=transitionLifecycle(v,LifecycleRequest{ExpectedRevision:v.Revision,Action:action,Note:"private recovery note"},v.OpenedAt.Add(time.Duration(i+1)*time.Minute))
  if status!=200{t.Fatal(status)};v=next
 }
 code:=uint32(159)
 v.Recovery.Status="recurrence_observed"
 v.Recovery.LastReceived=n.Add(-time.Minute)
 v.Recovery.Recurrence=&ReliabilityEvent{Provider:"Microsoft-Windows-Kernel-Power",EventID:41,RecordID:99,At:n.Add(-2*time.Minute),Bugcheck:&code}
 u:=makeUnifiedDiagnostics(Device{ID:id,DiagnosticIncidents:[]DiagnosticIncident{v}},n)
 r:=u.RestartInvestigation
 if r==nil||len(r.Progress.Items)!=1{t.Fatal(r)}
 if r.CaseMatches.Status!="current_evidence_unavailable"||r.CaseMatches.Total!=0{t.Fatal(r.CaseMatches)}
 if r.EvidenceQuality.Status!="evidence_unavailable"||r.EvidenceQuality.RootCauseStatus!="unverified"||len(r.Recommendations)!=0{t.Fatal(r.EvidenceQuality,r.Recommendations)}
 a:=r.Progress.Items[0].Recovery
 if a.Status!="selected_failure_observed"||a.RecurrenceRecord!=99||a.Verified{t.Fatal(a)}
 decision:=r.Progress.Items[0].Decision
 if decision.Code!="review_subsequent_failure"||decision.ActionRevision!=3||decision.RecurrenceRecord!=99{t.Fatal(decision)}
 raw,err:=json.Marshal(r);if err!=nil||!bytes.Contains(raw,[]byte("active_recovery"))||!bytes.Contains(raw,[]byte("recovery_decision"))||!bytes.Contains(raw,[]byte("evidence_quality"))||!bytes.Contains(raw,[]byte("evidence_recommendations"))||bytes.Contains(raw,[]byte("private recovery note")){t.Fatal(err,string(raw))}
 var html bytes.Buffer
 if err:=unifiedDiagnosticTemplate.Execute(&html,u);err!=nil||!strings.Contains(html.String(),"Active recovery:")||!strings.Contains(html.String(),"selected_failure_observed")||!strings.Contains(html.String(),"Recovery decision support:")||!strings.Contains(html.String(),"review_subsequent_failure")||!strings.Contains(html.String(),"Historical same-code case matches")||!strings.Contains(html.String(),"Evidence quality")||!strings.Contains(html.String(),"Evidence requests for repeated signatures")||strings.Contains(html.String(),"private recovery note"){t.Fatal(err,html.String())}
}

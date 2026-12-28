package main

import (
 "bytes"
 "encoding/json"
 "strings"
 "testing"
 "time"
)

func TestRestartProgressIntegration(t *testing.T){
 n:=time.Now().UTC()
 id:=uuid()
 v:=DiagnosticIncident{ID:uuid(),DeviceID:id,Rule:"REL-002",Channel:"System",Source:sourceFixture,Status:"open",OpenedAt:n.Add(-time.Hour)}
 for i,action:=range []string{"acknowledge","investigate","record_action"}{
  next,status:=transitionLifecycle(v,LifecycleRequest{ExpectedRevision:v.Revision,Action:action,Note:"private progress note"},v.OpenedAt.Add(time.Duration(i+1)*time.Minute))
  if status!=200{t.Fatal(status)};v=next
 }
 u:=makeUnifiedDiagnostics(Device{ID:id,DiagnosticIncidents:[]DiagnosticIncident{v}},n)
 r:=u.RestartInvestigation
 if r==nil||r.Progress.Status!="active_incident_review"||len(r.Progress.Items)!=1||r.Progress.Items[0].Stage!="awaiting_verification"||r.Progress.Items[0].ReportedActions!=1{t.Fatal(r)}
 raw,err:=json.Marshal(r);if err!=nil||!bytes.Contains(raw,[]byte("investigation_progress"))||bytes.Contains(raw,[]byte("private progress note")){t.Fatal(err,string(raw))}
 var html bytes.Buffer
 if err:=unifiedDiagnosticTemplate.Execute(&html,u);err!=nil||!strings.Contains(html.String(),"Retained investigation progress")||strings.Contains(html.String(),"private progress note"){t.Fatal(err,html.String())}
}

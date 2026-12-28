package main

import (
 "bytes"
 "encoding/json"
 "strings"
 "testing"
 "time"
)

func TestRestartInvestigationPlanIntegration(t *testing.T){
 n:=time.Now().UTC()
 id:=uuid()
 code:=uint32(159)
 a,b:=n.Add(-2*time.Hour),n.Add(-time.Hour)
 first,second:=unclean(2,a),unclean(4,b)
 first.Bugcheck=&code;second.Bugcheck=&code
 stored:=&StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,[]ReliabilityEvent{boot(1,a),first,boot(3,b),second},false},n}
 u:=makeUnifiedDiagnostics(Device{ID:id,Reliability:stored},n)
 r:=u.RestartInvestigation
 if r==nil||r.Plan.Status!="bounded_investigation_plan"||len(r.Plan.Items)!=1||r.Plan.Items[0].Code!=code||len(r.Plan.Items[0].CurrentChecks)==0||len(r.Plan.Items[0].HistoricalChecks)!=0{t.Fatal(r)}
 raw,err:=json.Marshal(r);if err!=nil||!bytes.Contains(raw,[]byte("investigation_plan")){t.Fatal(err,string(raw))}
 var html bytes.Buffer
 if err:=unifiedDiagnosticTemplate.Execute(&html,u);err!=nil||!strings.Contains(html.String(),"Investigation evidence checklist"){t.Fatal(err,html.String())}
 stored.Snapshot.Truncated=true
 r=makeUnifiedDiagnostics(Device{ID:id,Reliability:stored},n).RestartInvestigation
 if r==nil||r.Plan.Status!="evidence_unavailable"||len(r.Plan.Items)!=0{t.Fatal(r)}
}

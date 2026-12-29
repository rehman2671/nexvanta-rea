package main

import (
 "bytes"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)

func TestMaintenanceFindingWorkflow(t *testing.T){
 n:=time.Now().UTC()
 s,id,task:=maintenanceFixture(t,n)
 for _,in:=range []MaintenanceRequest{{0,"assign","team-1",""},{1,"start","",""}}{
  var code int;s,_,code=applyMaintenance(s,id,task,in,n);if code!=200{t.Fatal(code)}
 }
 invalid:="restart_evidence_reviewed"
 in:=MaintenanceRequest{2,"record_action","","inspection_reported"}
 if _,_,code:=applyMaintenanceFinding(s,id,task,in,&invalid,n);code!=422{t.Fatal(code)}
 kind:="resource_evidence_reviewed"
 if _,_,code:=applyMaintenanceFinding(s,id,task,MaintenanceRequest{2,"resume","",""},&kind,n);code!=422{t.Fatal(code)}
 old:=s
 s,v,code:=applyMaintenanceFinding(s,id,task,in,&kind,n)
 if code!=200||v.History[2].Finding==nil||v.History[2].Finding.Stream!="performance"||v.History[2].Finding.Source!="synthetic"||v.History[2].Finding.SampleAt==nil||old.Devices[id].MaintenanceTasks[0].Revision!=2{t.Fatal(code,v)}
 if _,_,code=applyMaintenanceFinding(s,id,task,in,&kind,n);code!=409{t.Fatal(code)}
 s,v,code=applyMaintenance(s,id,task,MaintenanceRequest{3,"resume","",""},n)
 if code!=200{t.Fatal(code)}
 attempts,ok:=knowledgeAttempts(v,n)
 if !ok||len(attempts)!=1||attempts[0].Finding==nil||attempts[0].Verified{t.Fatal(attempts)}
 report:=makeEndpointKnowledge(s,id,n)
 row:=knowledgeRow(report,"EW-CPU")
 if row.Feedback==nil||row.Feedback.Findings==nil||row.Feedback.Findings.Status!="review_available"||row.Feedback.Findings.WithFinding!=1||len(row.Feedback.Findings.Categories)!=1||row.Feedback.Findings.Categories[0].Kind!=kind||row.Feedback.Findings.Categories[0].Inconclusive!=1{t.Fatal(row.Feedback)}
 var b bytes.Buffer
 if e:=endpointKnowledgeTemplate.Execute(&b,report);e!=nil||!strings.Contains(b.String(),"resource_evidence_reviewed")||!strings.Contains(b.String(),"Operator-reported finding")||!strings.Contains(b.String(),"Reviewed finding context"){t.Fatal(e,b.String())}
 d:=s.Devices[id];d.Performance.Snapshot.Source=performanceWindows
 if f:=captureTechnicianFinding(d,v,kind,n);f!=nil{t.Fatal(f)}
 gap:="evidence_gap_reported"
 if f:=captureTechnicianFinding(d,v,gap,n);f==nil||f.CollectedAt!=nil{t.Fatal(f)}
 v.History[2].Finding.Source="native"
 if _,ok=knowledgeAttempts(v,n);ok{t.Fatal("mismatched stored source accepted")}
}

func TestMaintenanceFindingDecode(t *testing.T){
 base:="{\"expected_revision\":2,\"action\":\"record_action\",\"assignee\":\"\",\"disposition\":\"inspection_reported\""
 for _,tc:=range []struct{suffix string;ok bool}{
  {"}",true},{",\"finding\":\"resource_evidence_reviewed\"}",true},{",\"finding\":null}",false},{",\"finding\":\"x\",\"finding\":\"y\"}",false},{",\"record_ids\":[1]}",false},
 }{
  req:=httptest.NewRequest("POST","/",strings.NewReader(base+tc.suffix));req.Header.Set("Content-Type","application/json")
  var in MaintenanceFindingRequest
  if ok:=decode(httptest.NewRecorder(),req,&in);ok!=tc.ok{t.Fatal(tc,ok)}
 }
}

package main

import (
 "encoding/json"
 "net/http"
 "strings"
 "testing"
 "time"

 "eop.local/s1lab/internal/evidencerequest"
)

func TestEndpointEvidenceRequestHTTP(t *testing.T){
 dir,a,srv,c,tok:=lab(t)
 dev,dc,_:=device(t,dir,srv,c,tok)
 // Enrollment tokens are single-use. Seed a second device identity in the
 // isolated test store instead of attempting to reuse the enrollment token.
 otherID:=uuid()
 a.s.mu.Lock();state:=clone(a.s.s);state.Devices[otherID]=Device{ID:otherID};seedErr:=a.s.saveRaw(state);a.s.mu.Unlock();if seedErr!=nil{t.Fatal(seedErr)}
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 call:=func(method,path,body string,auth,browser bool,want int,out any){
  t.Helper()
  req,e:=http.NewRequest(method,srv.URL+path,strings.NewReader(body));if e!=nil{t.Fatal(e)}
  if method=="POST"{req.Header.Set("Content-Type","application/json")}
  if auth{req.SetBasicAuth("lab-admin",string(pw))}
  if browser{req.Header.Set("Origin","https://example.invalid")}
  res,e:=c.Do(req);if e!=nil{t.Fatal(e)};defer res.Body.Close()
  if res.StatusCode!=want{t.Fatal(method,path,res.StatusCode,want)}
  if out!=nil{if e=json.NewDecoder(res.Body).Decode(out);e!=nil{t.Fatal(e)}}
 }
 base:="/lab/endpoint-evidence/"+dev.DeviceID
 // A missing performance stream can be requested, but a request is not
 // a command sent to the agent. Existing authenticated ingestion is reused.
 body:=`{"source":"synthetic","stream":"performance","hypothesis":"coverage_gap"}`
 call("GET",base,"",false,false,401,nil)
 call("POST",base,body,false,false,401,nil)
 call("POST",base,body,true,true,403,nil)
 call("POST",base,`{"source":"native","stream":"dump","hypothesis":"coverage_gap"}`,true,false,409,nil)
 var v evidencerequest.Request
 old:=earlyWarningFixture(time.Now().UTC().Add(-time.Second),dev.DeviceID)
 call("POST",base,body,true,false,201,&v)
 if v.ID!=1||v.DeviceID!=dev.DeviceID||v.Status!="awaiting_snapshot"{t.Fatal(v)}
 call("POST",base,body,true,false,409,nil)
 transition:=base+"/1/transition"
 finish:=`{"expected_revision":1,"action":"reassess"}`
 call("POST",transition,finish,true,false,409,nil)
 call("POST","/lab/endpoint-evidence/"+otherID+"/1/transition",finish,true,false,404,nil)
 status(t,dc,srv.URL+"/lab/agent/performance","",j(t,old.Performance.Snapshot),200)
 call("POST",transition,finish,true,false,409,nil)
 fresh:=earlyWarningFixture(time.Now().UTC(),dev.DeviceID)
 status(t,dc,srv.URL+"/lab/agent/performance","",j(t,fresh.Performance.Snapshot),200)
 var report EndpointEvidenceReport
 call("GET",base,"",true,false,200,&report)
 if len(report.Records)!=1||report.Records[0].Readiness!="eligible_at_snapshot"||report.Records[0].Revision!=1{t.Fatal(report)}
 call("GET","/lab/endpoint-evidence-report/"+dev.DeviceID,"",true,false,200,nil)
 call("POST",transition,`{"expected_revision":2,"action":"reassess"}`,true,false,409,nil)
 call("POST",transition,finish,true,false,200,&v)
 if v.Revision!=2||v.Status!="reassessed"||v.Evidence==nil||v.Evidence.Hypothesis!="not_applicable"||!v.Evidence.Collected.After(v.OpenedAt){t.Fatal(v)}
 call("POST",transition,finish,true,false,409,nil)
 restored,e:=loadStore(dir);if e!=nil{t.Fatal(e)}
 if !evidencerequest.Validate(restored.s.EndpointEvidence,time.Now().UTC())||restored.s.EndpointEvidence.Records[0].Status!="reassessed"{t.Fatal("request not persisted")}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 if a.s.s.EndpointEvidence.Sequence!=1||len(a.s.s.EndpointEvidence.Records)!=1{t.Fatal("unexpected request creation")}
}
func TestEndpointEvidenceOptionsAndSource(t *testing.T){
 n:=time.Now().UTC();id:=uuid();d:=earlyWarningFixture(n,id)
 u:=makeUnifiedDiagnostics(d,n)
 found:=false
 for _,o:=range evidenceRequestOptions(d,u){
  if o.Hypothesis=="current_capacity_review"&&o.Stream=="performance"&&o.Source=="synthetic"{found=true}
  if o.Stream=="dump"{t.Fatal("unsupported request")}
 }
 if !found{t.Fatal("missing supported capacity refresh")}
 r:=evidencerequest.Request{DeviceID:id,Stream:"performance",Source:"native",Hypothesis:"current_capacity_review",OpenedAt:n.Add(-time.Second)}
 if _,ok:=evidenceObservation(d,u,r,n);ok{t.Fatal("wrong source")}
 r.Source="synthetic"
 if o,ok:=evidenceObservation(d,u,r,n);!ok||o.Hypothesis!="present"{t.Fatal(o,ok)}
 d.Disabled=true;u=makeUnifiedDiagnostics(d,n)
 if len(evidenceRequestOptions(d,u))!=0{t.Fatal("disabled device request options")}
 if _,ok:=evidenceObservation(d,u,r,n);ok{t.Fatal("disabled device reassessment")}
}

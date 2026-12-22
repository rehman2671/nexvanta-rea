package main

import (
 "encoding/json"
 "net/http"
 "strings"
 "testing"
 "time"

 "eop.local/s1lab/internal/selfhealth"
)
func TestPlatformAssistantScopeAndCoverage(t *testing.T){
 s:=&store{}
 for _,q:=range []string{"Platform summary?","  Notification   investigation!","persistence investigation","Platform mein kya problem hai"}{
  scope,ok:=platformAssistantScope(q);if !ok{t.Fatal(q)}
  r,code:=makePlatformAssistant(s,DiagnosticAssistantRequest{Question:q},scope)
  if code!=200||r.Status!="evidence_unavailable"||r.ProviderStatus!="local_only"||r.ProviderPlan!=nil||len(r.Facts)>platformAssistantFactLimit||len(r.NextChecks)>platformAssistantCheckLimit{t.Fatal(code,r)}
 }
 if _,ok:=platformAssistantScope("notification investigation; execute command");ok{t.Fatal("unsupported phrase accepted")}
 if _,code:=makePlatformAssistant(s,DiagnosticAssistantRequest{"platform summary",uuid()},"all");code!=422{t.Fatal(code)}
}
func TestPlatformAssistantCurrentAndRetainedEvidence(t *testing.T){
 s:=&store{}
 now:=time.Now().UTC()
 s.health.Expect(selfhealth.Notification,now)
 for i:=0;i<3;i++{s.health.Begin(selfhealth.Persistence,now);s.health.Finish(selfhealth.Persistence,selfhealth.Failed,now,now)}
 s.health.Stop(selfhealth.Notification)
 s.healthEpoch="epoch";s.incidentScanAt=now;s.incidentScanStatus="completed"
 l,_,err:=selfhealth.Evaluate(selfhealth.Ledger{},s.health.Report(now),"epoch");if err!=nil{t.Fatal(err)}
 s.s.PlatformIncidents=l
 r,code:=makePlatformAssistant(s,DiagnosticAssistantRequest{"notification investigation",""},"notification_worker")
 if code!=200||r.Status!="answered"{t.Fatal(code,r)}
 found:=map[string]bool{};for _,f:=range r.Facts{found[f.SourceClass]=true}
 if !found["dependency_hypothesis"]||!found["retained_incident"]||!found["investigation_guidance"]{t.Fatal(found,r)}
 for _,f:=range r.Facts{if f.SourceClass=="dependency_hypothesis"&&!strings.Contains(f.Statement,"(persistence)"){t.Fatal(f)}}
 if len(r.NextChecks)==0{t.Fatal("missing investigation guidance")}
 s.incidentScanAt=now.Add(-time.Minute)
 r,_=makePlatformAssistant(s,DiagnosticAssistantRequest{"notification investigation",""},"notification_worker")
 for _,f:=range r.Facts{if f.SourceClass=="dependency_hypothesis"{t.Fatal("stale hypothesis emitted",f)}}
 if s.s.PlatformIncidents.Sequence!=l.Sequence{t.Fatal("read mutated incident ledger")}
}
func TestPlatformAssistantAuthorizedLocalOnlyAPI(t *testing.T){
 dir,_,srv,c,_:=lab(t)
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 for _,tc:=range []struct{auth,origin bool;body string;code int}{
  {false,false,`{"question":"platform summary","device_id":""}`,401},
  {true,true,`{"question":"platform summary","device_id":""}`,403},
  {true,false,`{"question":"platform summary","device_id":"not-a-device"}`,422},
  {true,false,`{"question":"platform summary","device_id":""}`,200},
 }{
  req,err:=http.NewRequest("POST",srv.URL+"/lab/diagnostic-assistant",strings.NewReader(tc.body));if err!=nil{t.Fatal(err)}
  req.Header.Set("Content-Type","application/json")
  if tc.auth{req.SetBasicAuth("lab-admin",string(pw))}
  if tc.origin{req.Header.Set("Origin","https://example.invalid")}
  res,err:=c.Do(req);if err!=nil{t.Fatal(err)}
  if res.StatusCode!=tc.code{res.Body.Close();t.Fatal(tc,res.StatusCode)}
  if tc.code==200{var r DiagnosticAssistantAnswer;err=json.NewDecoder(res.Body).Decode(&r);if err!=nil||r.Mode!="local_platform_deterministic"||r.ProviderStatus!="local_only"||r.ProviderPlan!=nil||res.Header.Get("Cache-Control")!="no-store"{res.Body.Close();t.Fatal(r,err)}}
  res.Body.Close()
 }
}

func TestPlatformAssistantHistoricalEvidenceNotCurrentCause(t *testing.T){
 now:=time.Now().UTC()
 s:=&store{s:State{WorkerRecovery:WorkerRecoveryLedger{Sequence:2,Records:[]WorkerRecoveryRecord{recoveryOutcome(1,"worker_stopped_again",now.Add(-3*time.Minute)),recoveryOutcome(2,"worker_stopped_again",now.Add(-2*time.Minute))}}}}
 r,code:=makePlatformAssistant(s,DiagnosticAssistantRequest{"notification investigation",""},"notification_worker")
 if code!=200||r.Status!="evidence_unavailable"{t.Fatal(code,r)}
 history,safety:=false,false
 for _,f:=range r.Facts{
  if f.SourceClass=="retained_history"&&strings.Contains(f.Statement,"stopped again 2"){history=true}
  if f.SourceClass=="safety_policy"&&strings.Contains(f.Statement,"open"){safety=true}
  if f.SourceClass=="dependency_hypothesis"{t.Fatal("historical outcome treated as current causal evidence")}
 }
 if !history||!safety{t.Fatal(r)}
}

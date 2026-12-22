package main

import (
 "encoding/json"
 "net/http"
 "testing"
 "time"

 "eop.local/s1lab/internal/selfhealth"
)
func TestRemediationKnowledgeIndependentSourceValidation(t *testing.T){
 now:=time.Now().UTC();var registry selfhealth.Registry
 s:=State{WorkerRecovery:WorkerRecoveryLedger{Sequence:2,Records:[]WorkerRecoveryRecord{recoveryOutcome(1,"worker_stopped_again",now.Add(-3*time.Minute)),recoveryOutcome(2,"worker_stopped_again",now.Add(-2*time.Minute))}},PlatformPreventive:selfhealth.PreventiveLedger{Sequence:1,Active:[]selfhealth.PreventiveTask{{ID:1,Revision:1,Component:"persistence",Rule:"latency_growth",Stage:"proposed",OpenedAt:now.Add(-time.Hour),WindowEnd:now.Add(-time.Hour).Truncate(time.Minute),Baseline:10,Recent:200}}}}
 r:=makeRemediationKnowledge(s,registry.Risk(now))
 if r.Workers.Stopped!=2||r.Circuit.Status!="open"||len(r.Maintenance.Groups)!=1{t.Fatal(r)}
 s.WorkerRecovery.Records[0].StopToken="invalid"
 r=makeRemediationKnowledge(s,registry.Risk(now))
 if r.Workers.Status!="invalid_history"||r.Workers.Stopped!=0||r.Maintenance.Status!="retained_review"{t.Fatal(r)}
}
func TestRemediationKnowledgeAuthorization(t *testing.T){
 dir,a,server,client,_:=lab(t)
 password,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 a.s.mu.Lock();before:=a.s.s.WorkerRecovery.Sequence;a.s.mu.Unlock()
 for _,path:=range []string{"/lab/platform-remediation-knowledge","/lab/platform-remediation-knowledge-report"}{
  res,err:=client.Get(server.URL+path);if err!=nil{t.Fatal(err)};res.Body.Close()
  if res.StatusCode!=http.StatusUnauthorized{t.Fatal(path,res.StatusCode)}
  req,err:=http.NewRequest(http.MethodGet,server.URL+path,nil);if err!=nil{t.Fatal(err)}
  req.SetBasicAuth("lab-admin",string(password));res,err=client.Do(req);if err!=nil{t.Fatal(err)}
  if res.StatusCode!=http.StatusOK||res.Header.Get("Cache-Control")!="no-store"{res.Body.Close();t.Fatal(path,res.StatusCode)}
  if path=="/lab/platform-remediation-knowledge"{var v RemediationKnowledgeReport;err=json.NewDecoder(res.Body).Decode(&v);res.Body.Close();if err!=nil||v.Workers.Status!="no_retained_evidence"||v.Maintenance.Status!="no_retained_evidence"{t.Fatal(v,err)}}else{res.Body.Close()}
 }
 a.s.mu.Lock();defer a.s.mu.Unlock()
 if a.s.s.WorkerRecovery.Sequence!=before{t.Fatal("report changed audit")}
}

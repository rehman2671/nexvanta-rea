package main

import (
 "bytes"
 "encoding/json"
 "net/http"
 "testing"
 "time"

 "eop.local/s1lab/internal/selfhealth"
)
func TestPlaybookProposalHTTPAndRetainedSelection(t *testing.T){
 dir,a,server,client,_:=lab(t)
 now:=time.Now().UTC()
 a.s.mu.Lock()
 state:=clone(a.s.s)
 state.PlatformPreventive=selfhealth.PreventiveLedger{Sequence:1,Active:[]selfhealth.PreventiveTask{{ID:1,Revision:2,Component:"persistence",Rule:"latency_growth",Stage:"assigned",Assignee:"ops",OpenedAt:now.Add(-time.Hour),WindowEnd:now.Add(-time.Hour).Truncate(time.Minute),Baseline:10,Recent:200}}}
 err:=a.s.saveRaw(state);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 password,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 post:=func(path,body string,auth,browser bool)int{
  req,err:=http.NewRequest(http.MethodPost,server.URL+path,bytes.NewBufferString(body));if err!=nil{t.Fatal(err)}
  req.Header.Set("Content-Type","application/json")
  if auth{req.SetBasicAuth("lab-admin",string(password))}
  if browser{req.Header.Set("Origin","https://example.invalid")}
  res,err:=client.Do(req);if err!=nil{t.Fatal(err)};defer res.Body.Close();return res.StatusCode
 }
 proposal:="/lab/platform-playbooks/proposals"
 valid:=`{"task_id":1,"task_revision":2,"action":"record_action","playbook_id":"persistence-review-v1"}`
 if code:=post(proposal,valid,false,false);code!=401{t.Fatal(code)}
 if code:=post(proposal,valid,true,true);code!=403{t.Fatal(code)}
 if code:=post(proposal,`{"task_id":1,"task_revision":2,"action":"record_action","playbook_id":"ingestion-review-v1"}`,true,false);code!=409{t.Fatal(code)}
 if code:=post(proposal,valid,true,false);code!=201{t.Fatal(code)}
 if code:=post(proposal,valid,true,false);code!=409{t.Fatal(code)}
 transition:="/lab/platform-actions/1/transition"
 if code:=post(transition,`{"expected_revision":1,"action":"apply"}`,true,false);code!=409{t.Fatal(code)}
 if code:=post(transition,`{"expected_revision":1,"action":"approve"}`,true,false);code!=200{t.Fatal(code)}
 if code:=post(transition,`{"expected_revision":2,"action":"apply"}`,true,false);code!=200{t.Fatal(code)}
 for _,path:=range []string{"/lab/platform-playbooks","/lab/platform-playbooks-report"}{
  res,err:=client.Get(server.URL+path);if err!=nil{t.Fatal(err)};res.Body.Close()
  if res.StatusCode!=401{t.Fatal(path,res.StatusCode)}
  req,err:=http.NewRequest(http.MethodGet,server.URL+path,nil);if err!=nil{t.Fatal(err)}
  req.SetBasicAuth("lab-admin",string(password))
  res,err=client.Do(req);if err!=nil{t.Fatal(err)}
  if res.StatusCode!=200||res.Header.Get("Cache-Control")!="no-store"{res.Body.Close();t.Fatal(path,res.StatusCode,res.Header)}
  if path=="/lab/platform-playbooks"{
   var v selfhealth.PlaybookReport;err=json.NewDecoder(res.Body).Decode(&v);res.Body.Close()
   if err!=nil||len(v.Catalog)!=6||len(v.Evidence)!=1||v.Evidence[0].PlaybookID!="persistence-review-v1"||v.Evidence[0].Outcome!="awaiting_assessment"{t.Fatal(v,err)}
  }else{res.Body.Close()}
 }
 restored,err:=loadStore(a.s.dir);if err!=nil{t.Fatal(err)}
 if len(restored.s.PlatformActions.History)!=1||restored.s.PlatformActions.History[0].PlaybookID!="persistence-review-v1"||restored.s.PlatformPreventive.Active[0].Revision!=3{t.Fatal("selection and workflow not persisted")}
}

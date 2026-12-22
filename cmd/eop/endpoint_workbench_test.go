package main

import (
 "encoding/json"
 "io"
 "net/http"
 "strings"
 "testing"
 "time"
)

func TestEndpointWorkbenchReferencesAndDirectReview(t *testing.T){
 n:=time.Now().UTC()
 id:=uuid()
 sys,app:=changeInputs(id,n)
 d:=Device{ID:id,Reliability:sys,Application:app}
 s:=State{Devices:map[string]Device{id:d}}
 r:=makeEndpointWorkbench(s,id,n)
 if r.RootCause!="unknown"||r.Attention==nil||r.Attention.ID!=id||len(r.Coverage)!=6||len(r.Hypotheses)==0||r.RejectedHypotheses!=0{t.Fatal(r)}
 found:=false
 for _,h:=range r.Hypotheses{
  if h.Code=="application_fault_review"{found=true}
  for _,refs:=range [][]int{h.Supporting,h.CounterEvidence}{for _,i:=range refs{
   if i<0||i>=len(r.Findings)||r.Findings[i].SourceClass!=h.SourceClass{t.Fatal(h)}
  }}
 }
 if !found{t.Fatal("application investigation absent")}
 for i,e:=range r.Timeline.Events{if e.At.After(n)||(i>0&&e.At.Before(r.Timeline.Events[i-1].At)){t.Fatal(r.Timeline)}}
 // A bad reference cannot be promoted even if the hypothesis itself looks plausible.
 u:=makeUnifiedDiagnostics(d,n)
 u.Hypotheses=append(u.Hypotheses,UnifiedDiagnosticHypothesis{SourceClass:"native",Supporting:[]int{len(u.Findings)}})
 _,rejected:=workbenchHypotheses(u);if rejected!=1{t.Fatal(rejected)}
 d.Disabled=true;s.Devices[id]=d
 r=makeEndpointWorkbench(s,id,n)
 if r.Status!="device_disabled"||r.Attention!=nil||len(r.Hypotheses)!=0||len(r.Timeline.Events)!=0{t.Fatal(r)}
}
func TestEndpointWorkbenchAuthenticatedReadOnly(t *testing.T){
 dir,a,srv,c,tok:=lab(t)
 out,dc,_:=device(t,dir,srv,c,tok)
 sys,app:=changeInputs(out.DeviceID,time.Now().UTC())
 status(t,dc,srv.URL+"/lab/agent/reliability","",j(t,sys.Snapshot),200)
 status(t,dc,srv.URL+"/lab/agent/application","",j(t,app.Snapshot),200)
 pw,e:=read(dir,"admin-password");if e!=nil{t.Fatal(e)}
 a.s.mu.Lock();before,e:=json.Marshal(a.s.s);a.s.mu.Unlock();if e!=nil{t.Fatal(e)}
 for _,path:=range []string{"/lab/endpoint-workbench/","/lab/endpoint-workbench-report/"}{
  res,e:=c.Get(srv.URL+path+out.DeviceID);if e!=nil{t.Fatal(e)};res.Body.Close();if res.StatusCode!=401{t.Fatal(res.StatusCode)}
  req,e:=http.NewRequest("GET",srv.URL+path+out.DeviceID,nil);if e!=nil{t.Fatal(e)};req.SetBasicAuth("lab-admin",string(pw))
  res,e=c.Do(req);if e!=nil{t.Fatal(e)}
  body,e:=io.ReadAll(res.Body);res.Body.Close()
  if e!=nil||res.StatusCode!=200||res.Header.Get("Cache-Control")!="no-store"{t.Fatal(res.StatusCode,e)}
  if strings.Contains(path,"-report"){
   if !strings.Contains(string(body),"Endpoint investigation workbench")||!strings.Contains(string(body),"application_fault_review")||!strings.Contains(string(body),"finding-"){t.Fatal(string(body))}
  }else{
   var r EndpointWorkbench
   if json.Unmarshal(body,&r)!=nil||r.DeviceID!=out.DeviceID||r.RootCause!="unknown"||len(r.Hypotheses)==0||r.RejectedHypotheses!=0{t.Fatal(string(body))}
  }
  req,e=http.NewRequest("GET",srv.URL+path+uuid(),nil);if e!=nil{t.Fatal(e)};req.SetBasicAuth("lab-admin",string(pw))
  res,e=c.Do(req);if e!=nil{t.Fatal(e)};res.Body.Close();if res.StatusCode!=404{t.Fatal(res.StatusCode)}
 }
 a.s.mu.Lock();after,e:=json.Marshal(a.s.s);a.s.mu.Unlock();if e!=nil||string(before)!=string(after){t.Fatal("report changed state",e)}
}

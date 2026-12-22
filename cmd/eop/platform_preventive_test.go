package main

import (
 "bytes"
 "encoding/json"
 "net/http"
 "testing"
 "time"

 "eop.local/s1lab/internal/selfhealth"
)
func TestPlatformPreventivePersistenceAndWorkflow(t *testing.T){
 dir,a,server,client,_:=lab(t)
 // Seed a qualifying observation via the real completion registry.
 end:=time.Now().UTC().Truncate(time.Minute)
 for i:=4;i>=1;i--{
  at:=end.Add(-time.Duration(i)*time.Minute+10*time.Second)
  duration:=10*time.Millisecond;if i<=2{duration=200*time.Millisecond}
  a.s.health.Begin(selfhealth.Persistence,at.Add(-duration))
  a.s.health.Finish(selfhealth.Persistence,selfhealth.OK,at.Add(-duration),at)
 }
 // Avoid a wall-clock boundary race by using the same observed report time.
 report:=a.s.health.Risk(end)
 a.s.mu.Lock()
 next,changed,err:=selfhealth.OpenPreventive(a.s.s.PlatformPreventive,report)
 if err!=nil||!changed{a.s.mu.Unlock();t.Fatal(changed,err)}
 state:=clone(a.s.s);state.PlatformPreventive=next
 err=a.s.saveRaw(state);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 password,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 for _,path:=range []string{"/lab/platform-preventive","/lab/platform-preventive-report"}{
  res,err:=client.Get(server.URL+path);if err!=nil{t.Fatal(err)};res.Body.Close()
  if res.StatusCode!=http.StatusUnauthorized{t.Fatal(path,res.StatusCode)}
  req,err:=http.NewRequest(http.MethodGet,server.URL+path,nil);if err!=nil{t.Fatal(err)}
  req.SetBasicAuth("lab-admin",string(password));res,err=client.Do(req);if err!=nil{t.Fatal(err)}
  if res.StatusCode!=http.StatusOK||res.Header.Get("Cache-Control")!="no-store"{res.Body.Close();t.Fatal(path,res.StatusCode)}
  if path=="/lab/platform-preventive"{var v PlatformPreventiveReport;err=json.NewDecoder(res.Body).Decode(&v);res.Body.Close();if err!=nil||len(v.Active)!=1{t.Fatal(v,err)}}else{res.Body.Close()}
 }
 postPath:=func(path string,auth,browser bool,body string)int{
  req,err:=http.NewRequest(http.MethodPost,server.URL+path,bytes.NewBufferString(body));if err!=nil{t.Fatal(err)}
  req.Header.Set("Content-Type","application/json")
  if auth{req.SetBasicAuth("lab-admin",string(password))};if browser{req.Header.Set("Origin","https://example.invalid")}
  res,err:=client.Do(req);if err!=nil{t.Fatal(err)};res.Body.Close();return res.StatusCode
 }
 post:=func(auth,browser bool,body string)int{return postPath("/lab/platform-preventive/1/workflow",auth,browser,body)}
 assign:=`{"expected_revision":1,"action":"assign","assignee":"ops"}`
 if code:=post(false,false,assign);code!=401{t.Fatal(code)}
 if code:=post(true,true,assign);code!=403{t.Fatal(code)}
 if code:=post(true,false,assign);code!=200{t.Fatal(code)}
 if code:=post(true,false,assign);code!=409{t.Fatal(code)}
 if code:=post(true,false,`{"expected_revision":2,"action":"record_action","assignee":""}`);code!=409{t.Fatal(code)}
 propose:="/lab/platform-actions";transition:=propose+"/1/transition"
 if code:=postPath(propose,false,false,`{"task_id":1,"task_revision":2,"action":"record_action"}`);code!=401{t.Fatal(code)}
 if code:=postPath(propose,true,false,`{"task_id":1,"task_revision":2,"action":"record_action"}`);code!=201{t.Fatal(code)}
 if code:=postPath(transition,true,false,`{"expected_revision":1,"action":"apply"}`);code!=409{t.Fatal(code)}
 if code:=postPath(transition,true,false,`{"expected_revision":1,"action":"approve"}`);code!=200{t.Fatal(code)}
 if code:=postPath(transition,true,false,`{"expected_revision":2,"action":"apply"}`);code!=200{t.Fatal(code)}
 if code:=postPath(transition,true,false,`{"expected_revision":2,"action":"apply"}`);code!=409{t.Fatal(code)}
 if code:=postPath(propose,true,false,`{"task_id":1,"task_revision":3,"action":"close"}`);code!=409{t.Fatal(code)}
 restored,err:=loadStore(a.s.dir);if err!=nil{t.Fatal(err)}
 if len(restored.s.PlatformActions.History)!=1||restored.s.PlatformActions.History[0].Status!="applied"{t.Fatal(restored.s.PlatformActions)}
 if len(restored.s.PlatformPreventive.Active)!=1||restored.s.PlatformPreventive.Active[0].Revision!=3||restored.s.PlatformPreventive.Active[0].Stage!="awaiting_reassessment"{t.Fatal(restored.s.PlatformPreventive)}
}

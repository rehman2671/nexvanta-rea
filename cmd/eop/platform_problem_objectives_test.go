package main

import (
 "encoding/json"
 "net/http"
 "strings"
 "testing"
 "time"

 "eop.local/s1lab/internal/problemmanagement"
)
func TestObjectiveAuthorizationAndPersistedRead(t *testing.T){
 dir,a,srv,c,_:=lab(t)
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 now:=time.Now().UTC().Add(-2*time.Hour)
 v:=problemmanagement.Objective{Component:"persistence",Rule:"repeated_failure",Owner:"ops",CaseID:1,TaskID:1,IncidentID:1,TaskRestoredAt:now.Add(-time.Minute),Start:problemmanagement.Sample{At:now,Epoch:"fixture",Completed:5,GoodStreak:3,LastFinished:now}}
 l,err:=problemmanagement.StartObjective(problemmanagement.Objectives{},v,now);if err!=nil{t.Fatal(err)}
 a.s.mu.Lock();state:=clone(a.s.s);state.ProblemObjectives=l;err=a.s.saveRaw(state);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 call:=func(method,path,body string,auth,browser bool,want int,out any){
  t.Helper();req,e:=http.NewRequest(method,srv.URL+path,strings.NewReader(body));if e!=nil{t.Fatal(e)}
  if method=="POST"{req.Header.Set("Content-Type","application/json")}
  if auth{req.SetBasicAuth("lab-admin",string(pw))}
  if browser{req.Header.Set("Origin","https://example.invalid")}
  res,e:=c.Do(req);if e!=nil{t.Fatal(e)};defer res.Body.Close()
  if res.StatusCode!=want{t.Fatal(path,res.StatusCode,want)}
  if out!=nil{if e=json.NewDecoder(res.Body).Decode(out);e!=nil{t.Fatal(e)}}
 }
 base:="/lab/platform-objectives"
 call("GET",base,"",false,false,401,nil)
 call("POST",base,`{"case_id":1,"owner":"ops"}`,false,false,401,nil)
 call("POST",base,`{"case_id":1,"owner":"ops"}`,true,true,403,nil)
 call("POST",base,`{"case_id":1,"owner":"ops"}`,true,false,409,nil)
 call("POST",base+"/1/finish",`{"expected_revision":2}`,true,false,409,nil)
 call("POST",base+"/1/finish",`{"expected_revision":1}`,true,false,409,nil)
 var report ObjectiveReport
 call("GET",base,"",true,false,200,&report)
 call("GET","/lab/platform-objectives-report","",true,false,200,nil)
 if len(report.Ledger.Records)!=1||report.Ledger.Records[0].Revision!=1||report.Ledger.Records[0].Status!="observing"{t.Fatal(report)}
 restored,err:=loadStore(dir);if err!=nil{t.Fatal(err)}
 if !problemmanagement.ValidateObjectives(restored.s.ProblemObjectives,time.Now().UTC())||len(restored.s.ProblemObjectives.Records)!=1{t.Fatal("objective persistence failed")}
}

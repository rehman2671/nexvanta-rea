package main

import (
 "encoding/json"
 "net/http"
 "strings"
 "testing"
 "time"

 "eop.local/s1lab/internal/problemmanagement"
)

func TestPlatformManagementReportAuthorizationAndReadOnly(t *testing.T){
 dir,a,srv,c,_:=lab(t)
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 now:=time.Now().UTC().Add(-2*time.Hour)
 v:=problemmanagement.Objective{Component:"persistence",Rule:"repeated_failure",Owner:"ops",CaseID:1,TaskID:1,IncidentID:1,TaskRestoredAt:now.Add(-time.Minute),Start:problemmanagement.Sample{At:now,Epoch:"fixture",Completed:5,GoodStreak:3,LastFinished:now}}
 l,err:=problemmanagement.StartObjective(problemmanagement.Objectives{},v,now);if err!=nil{t.Fatal(err)}
 a.s.mu.Lock();state:=clone(a.s.s);state.ProblemObjectives=l;err=a.s.saveRaw(state);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 for _,path:=range []string{"/lab/platform-management","/lab/platform-management-report"}{
  for _,auth:=range []bool{false,true}{
   req,e:=http.NewRequest("GET",srv.URL+path,nil);if e!=nil{t.Fatal(e)}
   if auth{req.SetBasicAuth("lab-admin",string(pw))}
   res,e:=c.Do(req);if e!=nil{t.Fatal(e)}
   if !auth{res.Body.Close();if res.StatusCode!=401{t.Fatal(res.StatusCode)};continue}
   if res.StatusCode!=200||res.Header.Get("Cache-Control")!="no-store"{res.Body.Close();t.Fatal(res.StatusCode,res.Header)}
   if !strings.HasSuffix(path,"-report"){
    var p PlatformManagementReport;e=json.NewDecoder(res.Body).Decode(&p);res.Body.Close()
    if e!=nil||p.Totals.Outcomes==nil||p.Totals.Outcomes.Observing!=1||p.Totals.Outcomes.WaitingForEvidence!=1||p.Totals.Outcomes.Compared!=0||len(p.Review)!=1||p.Review[0].Reason!="window_elapsed"||p.ObjectiveScan!="not_observed"{t.Fatal(p,e)}
   }else{res.Body.Close()}
  }
 }
 a.s.mu.Lock()
 _,risk:=a.s.health.Snapshot()
 bad:=&store{s:clone(a.s.s)}
 bad.s.ProblemObjectives.Sequence++
 p:=makePlatformManagementReport(bad,risk)
 if p.ObjectiveStatus!="invalid_source"||p.Totals.Outcomes!=nil||p.Totals.Incidents==nil||p.Cases==nil{a.s.mu.Unlock();t.Fatal(p)}
 if a.s.s.ProblemObjectives.Records[0].Status!="observing"||a.s.s.ProblemObjectives.Records[0].Revision!=1{a.s.mu.Unlock();t.Fatal("report changed objective")}
 a.s.mu.Unlock()
 restored,err:=loadStore(dir);if err!=nil{t.Fatal(err)}
 if restored.s.ProblemObjectives.Records[0].Revision!=1||restored.s.ProblemObjectives.Records[0].Status!="observing"{t.Fatal("report advanced persisted objective")}
}

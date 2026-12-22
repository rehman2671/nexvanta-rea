package main

import (
 "encoding/json"
 "fmt"
 "net/http"
 "strings"
 "testing"
)

func TestExecutiveScorecardHTTPAndScopeIsolation(t *testing.T){
 dir,a,srv,c,_:=lab(t)
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 for _,path:=range []string{"/lab/executive-scorecard","/lab/executive-scorecard-report","/lab/platform-management-report","/lab/management-report"}{
  for _,auth:=range []bool{false,true}{
   req,e:=http.NewRequest("GET",srv.URL+path,nil);if e!=nil{t.Fatal(e)}
   if auth{req.SetBasicAuth("lab-admin",string(pw))}
   res,e:=c.Do(req);if e!=nil{t.Fatal(e)}
   if !auth{res.Body.Close();if res.StatusCode!=401{t.Fatal(res.StatusCode)};continue}
   if res.StatusCode!=200||res.Header.Get("Cache-Control")!="no-store"{res.Body.Close();t.Fatal(res.StatusCode,res.Header)}
   if !strings.HasSuffix(path,"-report"){
    var p ExecutiveReport;e=json.NewDecoder(res.Body).Decode(&p);res.Body.Close()
    if e!=nil||p.Status!="review_summary"||len(p.Metrics)==0||p.Registered!=0{t.Fatal(p,e)}
   }else{res.Body.Close()}
  }
 }
 a.s.mu.Lock();defer a.s.mu.Unlock()
 _,risk:=a.s.health.Snapshot()
 bad:=&store{s:clone(a.s.s)}
 bad.s.ProblemObjectives.Sequence++
 p:=makeExecutiveReport(bad,risk)
 foundUnavailable,foundFleet:=false,false
 for _,v:=range p.Metrics{
  if v.Scope=="platform"&&v.Key=="objective evidence"&&v.Count==nil&&v.Status=="unavailable"{foundUnavailable=true}
  if v.Scope=="endpoint presence"&&v.Key=="enabled"&&v.Count!=nil&&*v.Count==0{foundFleet=true}
 }
 if !foundUnavailable||!foundFleet{t.Fatal(p)}
 oversized:=&store{s:clone(a.s.s)}
 oversized.s.Devices=map[string]Device{}
 for i:=0;i<=fleetMaxDevices;i++{oversized.s.Devices[fmt.Sprint(i)]=Device{}}
 p=makeExecutiveReport(oversized,risk)
 if p.FleetStatus!="scan_limit_exceeded"||p.Status!="review_summary"{t.Fatal(p)}
 for _,v:=range p.Metrics{if strings.HasPrefix(v.Scope,"endpoint")&&(v.Status!="unavailable"||v.Count!=nil){t.Fatal(v)}}
 if a.s.s.ProblemObjectives.Sequence!=0{t.Fatal("report mutated objective ledger")}
}

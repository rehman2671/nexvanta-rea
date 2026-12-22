package main

import (
 "encoding/json"
 "net/http"
 "testing"
 "time"

 "eop.local/s1lab/internal/diagnosticsession"
 "eop.local/s1lab/internal/selfhealth"
)

func TestPlatformProblemReviewHTTP(t *testing.T){
 dir,a,srv,c,_:=lab(t)
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 now:=time.Now().UTC();first:=now.Add(-3*time.Hour);recovered:=first.Add(time.Hour);later:=recovered.Add(time.Hour)
 state:=State{PlatformIncidents:selfhealth.Ledger{Sequence:2,History:[]selfhealth.Incident{{ID:1,Component:"persistence",Rule:"repeated_failure",OpenedAt:first,RecoveredAt:&recovered,OpeningEpoch:"fixture"}},Active:[]selfhealth.Incident{{ID:2,Component:"persistence",Rule:"repeated_failure",OpenedAt:later,OpeningEpoch:"fixture"}}}}
 state.PlatformPreventive=selfhealth.PreventiveLedger{Sequence:1,Active:[]selfhealth.PreventiveTask{{ID:1,Revision:1,Component:"persistence",Rule:"latency_growth",Stage:"proposed",OpenedAt:first,WindowEnd:first.Truncate(time.Minute),Baseline:10,Recent:200}}}
 at:=later.Add(time.Minute)
 l,_,err:=diagnosticsession.Open(diagnosticsession.Ledger{},"persistence",diagnosticsession.Capture{At:at,Status:"answered",Answer:"Cause unknown.",Limitation:"Synthetic evidence."});if err!=nil{t.Fatal(err)}
 at=at.Add(time.Second)
 l,_,err=diagnosticsession.AttachCase(l,1,1,diagnosticsession.CaseLink{IncidentID:2,Component:"persistence",IncidentRule:"repeated_failure",IncidentOpenedAt:later,TaskID:1,TaskRule:"latency_growth",TaskOpenedAt:&first,LinkedAt:at},at);if err!=nil{t.Fatal(err)}
 a.s.mu.Lock()
 next:=clone(a.s.s);next.PlatformIncidents=state.PlatformIncidents;next.PlatformPreventive=state.PlatformPreventive;next.DiagnosticSessions=l
 err=a.s.saveRaw(next);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 for _,path:=range []string{"/lab/platform-problems","/lab/platform-problems-report"}{
  for _,auth:=range []bool{false,true}{
   req,e:=http.NewRequest("GET",srv.URL+path,nil);if e!=nil{t.Fatal(e)}
   if auth{req.SetBasicAuth("lab-admin",string(pw))}
   res,e:=c.Do(req);if e!=nil{t.Fatal(e)}
   if !auth{res.Body.Close();if res.StatusCode!=401{t.Fatal(res.StatusCode)};continue}
   if res.StatusCode!=200||res.Header.Get("Cache-Control")!="no-store"{res.Body.Close();t.Fatal(res.StatusCode,res.Header)}
   if path=="/lab/platform-problems"{
    var p PlatformProblemReport;e=json.NewDecoder(res.Body).Decode(&p);res.Body.Close()
    if e!=nil||len(p.Families)!=1||p.TaskStatus!="validated"{t.Fatal(p,e)}
    f:=p.Families[0]
    if f.Retained!=2||len(f.Recurrences)!=1||f.Recurrences[0].PriorIncidentID!=1||len(f.CorrectiveLinks)!=1||f.CorrectiveLinks[0].Status!="proposed"{t.Fatal(f)}
   }else{res.Body.Close()}
  }
 }
 risk:=a.s.health.Risk(time.Now().UTC())
 bad:=clone(next);bad.PlatformPreventive.Active[0].Revision=99
 p:=makePlatformProblems(bad,risk)
 if p.TaskStatus!="invalid_source"||len(p.Families)!=1||p.Families[0].CorrectiveLinks[0].Status!="invalid_source"{t.Fatal(p)}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 if a.s.s.DiagnosticSessions.Sessions[0].Revision!=2||a.s.s.PlatformIncidents.Sequence!=2||a.s.s.PlatformPreventive.Active[0].Revision!=1{t.Fatal("read-only report mutated persisted state")}
}

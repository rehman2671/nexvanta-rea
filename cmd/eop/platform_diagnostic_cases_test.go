package main

import (
 "encoding/json"
 "net/http"
 "strings"
 "testing"
 "time"

 "eop.local/s1lab/internal/diagnosticsession"
 "eop.local/s1lab/internal/selfhealth"
)
func TestDiagnosticCaseHTTPContinuity(t *testing.T){
 dir,a,srv,c,_:=lab(t)
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 now:=time.Now().UTC()
 a.s.mu.Lock()
 state:=clone(a.s.s)
 state.PlatformIncidents=selfhealth.Ledger{Sequence:1,Active:[]selfhealth.Incident{{ID:1,Component:"persistence",Rule:"repeated_failure",OpenedAt:now.Add(-time.Hour),OpeningEpoch:"epoch"}}}
 state.PlatformPreventive=selfhealth.PreventiveLedger{Sequence:1,Active:[]selfhealth.PreventiveTask{{ID:1,Revision:1,Component:"persistence",Rule:"latency_growth",Stage:"proposed",OpenedAt:now.Add(-time.Hour),WindowEnd:now.Add(-time.Hour).Truncate(time.Minute),Baseline:10,Recent:200}}}
 err=a.s.saveRaw(state);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 call:=func(method,path,body string,auth,browser bool,want int,out any){
  t.Helper()
  req,err:=http.NewRequest(method,srv.URL+path,strings.NewReader(body));if err!=nil{t.Fatal(err)}
  if method==http.MethodPost{req.Header.Set("Content-Type","application/json")}
  if auth{req.SetBasicAuth("lab-admin",string(pw))}
  if browser{req.Header.Set("Origin","https://example.invalid")}
  res,err:=c.Do(req);if err!=nil{t.Fatal(err)};defer res.Body.Close()
  if res.StatusCode!=want{t.Fatal(method,path,res.StatusCode,want)}
  if out!=nil{if err:=json.NewDecoder(res.Body).Decode(out);err!=nil{t.Fatal(err)}}
 }
 base:="/lab/diagnostic-sessions"
 var session diagnosticsession.Session
 call("POST",base,`{"scope":"persistence"}`,true,false,201,&session)
 link:=base+"/1/case";assessment:=base+"/1/assessment";transition:=base+"/1/transition"
 body:=`{"expected_revision":1,"incident_id":1,"task_id":1}`
 call("POST",link,body,false,false,401,nil)
 call("POST",link,body,true,true,403,nil)
 call("POST",link,`{"expected_revision":1,"incident_id":99,"task_id":1}`,true,false,409,nil)
 call("POST",link,body,true,false,200,&session)
 if session.Case==nil||session.Case.Link.TaskID!=1||session.Revision!=2{t.Fatal(session)}
 call("POST",link,body,true,false,409,nil)
 call("POST",assessment,`{"expected_revision":2,"classification":"unknown","rationale":"Need evidence"}`,true,false,409,nil)
 call("POST",transition,`{"expected_revision":2,"action":"capture","note":""}`,true,false,200,&session)
 call("POST",assessment,`{"expected_revision":3,"classification":"confirmed","rationale":"Not independently proven"}`,true,false,409,nil)
 call("POST",assessment,`{"expected_revision":3,"classification":"suspected_dependency","rationale":"Review persistence observations"}`,true,false,200,&session)
 call("POST",transition,`{"expected_revision":4,"action":"close","note":""}`,true,false,200,&session)
 var dossier DiagnosticDossier
 call("GET",base+"/1/dossier","",false,false,401,nil)
 call("GET",base+"/1/dossier","",true,false,200,&dossier)
 call("GET","/lab/diagnostic-dossier-report/1","",true,false,200,nil)
 if dossier.Session.ClosedAt==nil||dossier.IncidentStatus!="retained_active"||dossier.TaskStatus!="proposed"||len(dossier.Assessments)!=1||dossier.Assessments[0].CaptureStatus!="retained"||len(dossier.Milestones)<7{t.Fatal(dossier)}
 for i:=1;i<len(dossier.Milestones);i++{if dossier.Milestones[i].At.Before(dossier.Milestones[i-1].At){t.Fatal("timeline out of order")}}
 restored,err:=loadStore(a.s.dir);if err!=nil{t.Fatal(err)}
 if len(restored.s.DiagnosticSessions.Sessions)!=1||restored.s.DiagnosticSessions.Sessions[0].Revision!=5||len(restored.s.PlatformIncidents.Active)!=1||restored.s.PlatformPreventive.Active[0].Stage!="proposed"{t.Fatal("case or independent source state changed unexpectedly")}
 // Read projections must retain the linked identity even when sources vanish.
 missing:=clone(restored.s);missing.PlatformIncidents.Active=nil;missing.PlatformPreventive.Active=nil
 missing.PlatformIncidents.Evicted=1;missing.PlatformPreventive.Evicted=1
 projected:=makeDiagnosticDossier(missing,restored.s.DiagnosticSessions.Sessions[0],a.s.health.Risk(time.Now().UTC()))
 if projected.IncidentStatus!="not_retained"||projected.TaskStatus!="not_retained"||projected.IncidentEvicted!=1||projected.TaskEvicted!=1||projected.Session.Case.Link.IncidentID!=1||len(projected.Actions)!=0{t.Fatal(projected)}
}

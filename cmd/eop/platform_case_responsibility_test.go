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
func TestCaseResponsibilityReviewedCloseHTTP(t *testing.T){
 dir,a,srv,c,_:=lab(t)
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 now:=time.Now().UTC();n:=now.Add(-time.Minute)
 capture:=func(at time.Time)diagnosticsession.Capture{return diagnosticsession.Capture{At:at,Status:"answered",Answer:"Cause unknown.",Limitation:"Synthetic test evidence."}}
 l,_,err:=diagnosticsession.Open(diagnosticsession.Ledger{},"persistence",capture(n));if err!=nil{t.Fatal(err)}
 n=n.Add(time.Second);opened:=n.Add(-time.Minute)
 l,v,err:=diagnosticsession.AttachCase(l,1,1,diagnosticsession.CaseLink{IncidentID:1,Component:"persistence",IncidentRule:"repeated_failure",IncidentOpenedAt:opened,LinkedAt:n},n);if err!=nil{t.Fatal(err)}
 n=n.Add(time.Second);l,v,err=diagnosticsession.ApplyCaseOperation(l,1,diagnosticsession.CaseOperation{ExpectedRevision:v.Revision,Action:"assign",Owner:"ops"},n);if err!=nil{t.Fatal(err)}
 recovered:=n.Add(time.Second);fresh:=capture(recovered.Add(time.Second))
 l,v,err=diagnosticsession.Apply(l,1,diagnosticsession.Change{ExpectedRevision:v.Revision,Action:"capture"},&fresh,fresh.At);if err!=nil{t.Fatal(err)}
 l,v,err=diagnosticsession.RecordAssessment(l,1,diagnosticsession.AssessmentRequest{ExpectedRevision:v.Revision,Classification:"unknown",Rationale:"Cause remains unknown"},fresh.At.Add(time.Second));if err!=nil{t.Fatal(err)}
 a.s.mu.Lock()
 state:=clone(a.s.s);state.DiagnosticSessions=l
 state.PlatformIncidents=selfhealth.Ledger{Sequence:1,History:[]selfhealth.Incident{{ID:1,Component:"persistence",Rule:"repeated_failure",OpenedAt:opened,OpeningEpoch:"fixture",RecoveredAt:&recovered}}}
 err=a.s.saveRaw(state);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 call:=func(path,body string,auth,browser bool,want int,out any){
  t.Helper()
  req,e:=http.NewRequest("POST",srv.URL+path,strings.NewReader(body));if e!=nil{t.Fatal(e)}
  req.Header.Set("Content-Type","application/json")
  if auth{req.SetBasicAuth("lab-admin",string(pw))}
  if browser{req.Header.Set("Origin","https://example.invalid")}
  res,e:=c.Do(req);if e!=nil{t.Fatal(e)};defer res.Body.Close()
  if res.StatusCode!=want{t.Fatal(path,res.StatusCode,want)}
  if out!=nil{if e=json.NewDecoder(res.Body).Decode(out);e!=nil{t.Fatal(e)}}
 }
 base:="/lab/diagnostic-sessions/1"
 acceptance:=`{"expected_revision":5,"action":"owner_accepted","label":"ops"}`
 call(base+"/responsibility",acceptance,false,false,401,nil)
 call(base+"/responsibility",acceptance,true,true,403,nil)
 call(base+"/responsibility",acceptance,true,false,200,&v)
 if v.Revision!=6||!diagnosticsession.ReviewResponsibility(v).OwnerAccepted{t.Fatal(v)}
 call(base+"/responsibility",acceptance,true,false,409,nil)
 preflight:=func(want string){
  t.Helper();req,e:=http.NewRequest("GET",srv.URL+base+"/closure-review",nil);if e!=nil{t.Fatal(e)};req.SetBasicAuth("lab-admin",string(pw));res,e:=c.Do(req);if e!=nil{t.Fatal(e)};defer res.Body.Close();var v CaseClosurePreflight
  if res.StatusCode!=200||json.NewDecoder(res.Body).Decode(&v)!=nil||v.Status!=want{t.Fatal(res.StatusCode,v)}
 }
 closeBody:=`{"expected_revision":6,"confirm":true}`
 preflight("requirements_not_met")
 call(base+"/reviewed-close",closeBody,true,false,409,nil)
 a.s.mu.Lock()
 for j:=0;j<2;j++{at:=time.Now().UTC();a.s.health.Begin(selfhealth.Persistence,at);a.s.health.Finish(selfhealth.Persistence,selfhealth.OK,at,at)}
 a.s.incidentScanAt=time.Now().UTC();a.s.incidentScanStatus="completed"
 a.s.mu.Unlock()
 preflight("eligible_at_snapshot")
 call(base+"/reviewed-close",`{"expected_revision":6,"confirm":false}`,true,false,409,nil)
 call(base+"/reviewed-close",closeBody,true,false,200,&v)
 if v.Revision!=7||v.ClosedAt==nil||v.Case.Closure==nil{t.Fatal(v)}
 preflight("reviewed_closed")
 call(base+"/reviewed-close",closeBody,true,false,409,nil)
 restored,err:=loadStore(dir);if err!=nil{t.Fatal(err)}
 if !diagnosticsession.Validate(restored.s.DiagnosticSessions,time.Now().UTC())||restored.s.DiagnosticSessions.Sessions[0].Case.Closure==nil||len(restored.s.PlatformIncidents.History)!=1||restored.s.PlatformPreventive.Sequence!=0{t.Fatal("closure audit not retained or independent source mutated")}
}

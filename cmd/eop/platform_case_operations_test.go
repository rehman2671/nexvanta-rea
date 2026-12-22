package main

import (
 "encoding/json"
 "net/http"
 "strings"
 "testing"
 "time"

 "eop.local/s1lab/internal/diagnosticsession"
)

func TestCaseOperationsHTTP(t *testing.T){
 dir,a,srv,c,_:=lab(t)
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 // A synthetic retained case fixture exercises the operation API without
 // needing to wait for a real investigation deadline or dispatch a notice.
 n:=time.Now().UTC().Add(-5*time.Hour)
 capture:=diagnosticsession.Capture{At:n,Status:"answered",Answer:"Cause unknown.",Limitation:"Synthetic test evidence."}
 l,_,err:=diagnosticsession.Open(diagnosticsession.Ledger{},"persistence",capture);if err!=nil{t.Fatal(err)}
 n=n.Add(time.Second)
 l,_,err=diagnosticsession.AttachCase(l,1,1,diagnosticsession.CaseLink{IncidentID:1,Component:"persistence",IncidentRule:"repeated_failure",IncidentOpenedAt:n.Add(-time.Minute),LinkedAt:n},n);if err!=nil{t.Fatal(err)}
 a.s.mu.Lock();state:=clone(a.s.s);state.DiagnosticSessions=l;err=a.s.saveRaw(state);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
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
 base:="/lab/diagnostic-sessions/1/operations"
 escalation:=`{"expected_revision":2,"action":"record_escalation","owner":"","milestone":"ownership"}`
 call("POST",base,escalation,false,false,401,nil)
 call("POST",base,escalation,true,true,403,nil)
 call("POST",base,escalation,true,false,200,nil)
 call("POST",base,escalation,true,false,409,nil)
 call("POST",base,`{"expected_revision":3,"action":"record_escalation","owner":"","milestone":"ownership"}`,true,false,409,nil)
 call("POST",base,`{"expected_revision":3,"action":"assign","owner":"ops","milestone":""}`,true,false,200,nil)
 var report CaseQueueReport
 call("GET","/lab/diagnostic-case-queue","",false,false,401,nil)
 call("GET","/lab/diagnostic-case-queue","",true,false,200,&report)
 call("GET","/lab/diagnostic-case-queue-report","",true,false,200,nil)
 if len(report.Rows)!=1||report.Rows[0].Owner!="ops"||report.Rows[0].Revision!=4||report.Rows[0].Overdue!=2||report.Rows[0].Requirements[0].EscalatedAt==nil{t.Fatal(report)}
 restored,err:=loadStore(a.s.dir);if err!=nil{t.Fatal(err)}
 rows,ok:=diagnosticsession.CaseQueue(restored.s.DiagnosticSessions,time.Now().UTC())
 if !ok||len(rows)!=1||rows[0].Owner!="ops"||rows[0].Requirements[0].EscalatedAt==nil{t.Fatal(rows,ok)}
 if len(restored.s.Notifications)!=0||restored.s.PlatformIncidents.Sequence!=0||restored.s.PlatformPreventive.Sequence!=0{t.Fatal("case operation modified independent workflow")}
}

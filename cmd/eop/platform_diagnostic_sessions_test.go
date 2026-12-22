package main

import (
 "encoding/json"
 "net/http"
 "strings"
 "testing"

 "eop.local/s1lab/internal/diagnosticsession"
)

func TestDiagnosticSessionHTTPWorkflow(t *testing.T){
 dir,a,srv,c,_:=lab(t)
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 call:=func(method,path,body string,auth,browser bool,want int,out any){
  t.Helper()
  req,err:=http.NewRequest(method,srv.URL+path,strings.NewReader(body));if err!=nil{t.Fatal(err)}
  if method==http.MethodPost{req.Header.Set("Content-Type","application/json")}
  if auth{req.SetBasicAuth("lab-admin",string(pw))}
  if browser{req.Header.Set("Origin","https://example.invalid")}
  res,err:=c.Do(req);if err!=nil{t.Fatal(err)};defer res.Body.Close()
  if res.StatusCode!=want{t.Fatal(method,path,res.StatusCode,want)}
  if out!=nil{if err:=json.NewDecoder(res.Body).Decode(out);err!=nil{t.Fatal(err)}}
  if want==200&&res.Header.Get("Cache-Control")!="no-store"{t.Fatal(res.Header)}
 }
 base:="/lab/diagnostic-sessions"
 open:=`{"scope":"notification_worker"}`
 call("POST",base,open,false,false,401,nil)
 call("POST",base,open,true,true,403,nil)
 call("POST",base,`{"scope":"not-a-scope"}`,true,false,422,nil)
 call("POST",base,`{"scope":"all","facts":[]}`,true,false,400,nil)
 var s diagnosticsession.Session
 call("POST",base,open,true,false,201,&s)
 if s.ID!=1||s.Revision!=1||len(s.Captures)!=1{t.Fatal(s)}
 transition:=base+"/1/transition"
 call("POST",transition,`{"expected_revision":1,"action":"note","note":"Reviewed delivery audit"}`,true,false,200,&s)
 if s.Revision!=2||len(s.Notes)!=1{t.Fatal(s)}
 call("POST",transition,`{"expected_revision":1,"action":"capture","note":""}`,true,false,409,nil)
 call("POST",transition,`{"expected_revision":2,"action":"capture","note":""}`,true,false,200,&s)
 if len(s.Captures)!=2||s.Revision!=3{t.Fatal(s)}
 var detail DiagnosticSessionDetail
 call("GET",base+"/1","",false,false,401,nil)
 call("GET",base+"/1","",true,false,200,&detail)
 if detail.Comparison.Status!="compared"||detail.Session.Revision!=3{t.Fatal(detail)}
 call("GET","/lab/diagnostic-sessions-report","",true,false,200,nil)
 call("GET","/lab/diagnostic-session-report/1","",true,false,200,nil)
 call("POST",transition,`{"expected_revision":3,"action":"close","note":""}`,true,false,200,&s)
 if s.ClosedAt==nil||s.Revision!=4{t.Fatal(s)}
 call("POST",transition,`{"expected_revision":4,"action":"capture","note":""}`,true,false,409,nil)
 restored,err:=loadStore(a.s.dir);if err!=nil{t.Fatal(err)}
 if len(restored.s.DiagnosticSessions.Sessions)!=1||restored.s.DiagnosticSessions.Sessions[0].Revision!=4||len(restored.s.DiagnosticSessions.Sessions[0].Notes)!=1{t.Fatal("session continuity not retained")}
 if restored.s.PlatformIncidents.Sequence!=0||restored.s.PlatformActions.Sequence!=0{t.Fatal("session mutation changed incident or action state")}
}

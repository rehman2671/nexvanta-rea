package main

import (
 "encoding/json"
 "io"
 "net/http"
 "testing"
 "time"
)

func TestDiagnosticExportAuthorization(t *testing.T){
 dir,_,srv,c,tok:=lab(t)
 out,dc,_:=device(t,dir,srv,c,tok)
 n:=time.Now().UTC()
 s,a:=changeInputs(out.DeviceID,n)
 status(t,dc,srv.URL+"/lab/agent/reliability","",j(t,s.Snapshot),200)
 status(t,dc,srv.URL+"/lab/agent/application","",j(t,a.Snapshot),200)
 pw,e:=read(dir,"admin-password");if e!=nil{t.Fatal(e)}
 path:=srv.URL+"/lab/unified-diagnostics-export/"
 for _,tc:=range []struct{id,user,password string;want int}{
  {out.DeviceID,"","",401},
  {out.DeviceID,"lab-admin","wrong-password",401},
  {uuid(),"lab-admin",string(pw),404},
  {out.DeviceID,"lab-admin",string(pw),200},
 }{
  req,e:=http.NewRequest("GET",path+tc.id,nil);if e!=nil{t.Fatal(e)}
  if tc.user!=""{req.SetBasicAuth(tc.user,tc.password)}
  resp,e:=c.Do(req);if e!=nil{t.Fatal(e)}
  body,e:=io.ReadAll(resp.Body);resp.Body.Close()
  if e!=nil||resp.StatusCode!=tc.want{t.Fatal(resp.StatusCode,e)}
  if tc.want!=200{
   if resp.Header.Get("Content-Disposition")!=""{t.Fatal("attachment on denial")}
   continue
  }
  if resp.Header.Get("Cache-Control")!="no-store"||resp.Header.Get("Content-Disposition")!=`attachment; filename="nexvanta-diagnostics.json"`{t.Fatal(resp.Header)}
  var exported DiagnosticExport
  if e=json.Unmarshal(body,&exported);e!=nil||exported.Version!="nexvanta-diagnostics-export.1"||exported.Report.DeviceID!=out.DeviceID||exported.Report.RootCause!="unknown"||!diagnosticHas(exported.Report,"repeated_application_signature")||exported.Report.RestartInvestigation==nil||exported.Report.RestartInvestigation.Summary.RootCauseStatus!="unverified"{t.Fatal(e,string(body))}
 }
}

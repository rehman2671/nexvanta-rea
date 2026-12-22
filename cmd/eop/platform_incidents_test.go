package main

import (
 "encoding/json"
 "net/http"
 "path/filepath"
 "testing"
 "time"

 "eop.local/s1lab/internal/selfhealth"
)
func TestPlatformIncidentPersistenceAndAuthorization(t *testing.T){
 dir,a,server,client,_:=lab(t)
 for i:=0;i<3;i++{a.s.observeCycle(selfhealth.Persistence,func()selfhealth.Outcome{return selfhealth.Failed})}
 before:=a.s.health.Report(time.Now()).Rows[selfhealth.Persistence].Completed
 if err:=scanPlatformIncidents(a.s);err!=nil{t.Fatal(err)}
 if err:=scanPlatformIncidents(a.s);err!=nil{t.Fatal(err)}
 if a.s.health.Report(time.Now()).Rows[selfhealth.Persistence].Completed!=before{t.Fatal("bookkeeping counted as successful work")}
 restored,err:=loadStore(a.s.dir);if err!=nil{t.Fatal(err)}
 if len(restored.s.PlatformIncidents.Active)!=1||restored.s.PlatformIncidents.Sequence!=1{t.Fatal(restored.s.PlatformIncidents)}
 password,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 for _,path:=range []string{"/lab/platform-incidents","/lab/platform-incidents-report"}{
  res,err:=client.Get(server.URL+path);if err!=nil{t.Fatal(err)};res.Body.Close()
  if res.StatusCode!=http.StatusUnauthorized{t.Fatal(path,res.StatusCode)}
  req,err:=http.NewRequest(http.MethodGet,server.URL+path,nil);if err!=nil{t.Fatal(err)}
  req.SetBasicAuth("lab-admin",string(password))
  res,err=client.Do(req);if err!=nil{t.Fatal(err)}
  if res.StatusCode!=http.StatusOK||res.Header.Get("Cache-Control")!="no-store"{res.Body.Close();t.Fatal(path,res.StatusCode,res.Header)}
  if path=="/lab/platform-incidents"{
   var v PlatformIncidentReport
   err=json.NewDecoder(res.Body).Decode(&v);res.Body.Close()
   if err!=nil||v.ScanStatus!="completed"||len(v.Incidents.Active)!=1{t.Fatal(v,err)}
  }else{res.Body.Close()}
 }
 for i:=0;i<2;i++{
  a.s.mu.Lock();err=a.s.save(clone(a.s.s));a.s.mu.Unlock()
  if err!=nil{t.Fatal(err)}
  if err=scanPlatformIncidents(a.s);err!=nil{t.Fatal(err)}
  if i==0&&len(a.s.s.PlatformIncidents.Active)!=1{t.Fatal("premature recovery")}
 }
 restored,err=loadStore(a.s.dir);if err!=nil{t.Fatal(err)}
 if len(restored.s.PlatformIncidents.Active)!=0||len(restored.s.PlatformIncidents.History)!=1{t.Fatal(restored.s.PlatformIncidents)}
}
func TestPlatformIncidentSaveFailureDoesNotCommit(t *testing.T){
 s:=&store{dir:filepath.Join(t.TempDir(),"missing")}
 s.health.Expect(selfhealth.Notification,time.Now());s.health.Stop(selfhealth.Notification)
 if err:=scanPlatformIncidents(s);err==nil{t.Fatal("expected persistence failure")}
 if len(s.s.PlatformIncidents.Active)!=0||s.incidentScanStatus!="scan_failed"{t.Fatal(s.s.PlatformIncidents,s.incidentScanStatus)}
}

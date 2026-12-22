package main

import (
 "encoding/json"
 "net/http"
 "testing"
 "time"

 "eop.local/s1lab/internal/selfhealth"
)
func TestPlatformCorrelationAuthorizationAndSnapshot(t *testing.T){
 dir,a,server,client,_:=lab(t)
 now:=time.Now()
 a.s.health.Expect(selfhealth.Notification,now)
 for i:=0;i<3;i++{a.s.observeCycle(selfhealth.Persistence,func()selfhealth.Outcome{return selfhealth.Failed})}
 a.s.health.Stop(selfhealth.Notification)
 if err:=scanPlatformIncidents(a.s);err!=nil{t.Fatal(err)}
 path:="/lab/platform-correlation"
 res,err:=client.Get(server.URL+path);if err!=nil{t.Fatal(err)};res.Body.Close()
 if res.StatusCode!=http.StatusUnauthorized{t.Fatal(res.StatusCode)}
 password,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 get:=func() selfhealth.CorrelationReport {
  req,err:=http.NewRequest(http.MethodGet,server.URL+path,nil);if err!=nil{t.Fatal(err)}
  req.SetBasicAuth("lab-admin",string(password))
  res,err:=client.Do(req);if err!=nil{t.Fatal(err)}
  defer res.Body.Close()
  if res.StatusCode!=http.StatusOK||res.Header.Get("Cache-Control")!="no-store"{t.Fatal(res.StatusCode,res.Header)}
  var v selfhealth.CorrelationReport
  if err=json.NewDecoder(res.Body).Decode(&v);err!=nil{t.Fatal(err)}
  return v
 }
 v:=get()
 if v.Status!="review_summary"||len(v.Links)!=1||v.Links[0].Classification!="co_detected_order_unknown"||len(v.Queue)!=2||v.Queue[0].Component!="persistence"{t.Fatal(v)}
 a.s.mu.Lock()
 sequence:=a.s.s.PlatformIncidents.Sequence
 a.s.incidentScanAt=time.Now().Add(-time.Minute)
 a.s.mu.Unlock()
 if v=get();v.Status!="scan_unavailable"||len(v.Links)!=0{t.Fatal(v)}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 if a.s.s.PlatformIncidents.Sequence!=sequence||len(a.s.s.PlatformIncidents.Active)!=2{t.Fatal("report mutated ledger")}
}

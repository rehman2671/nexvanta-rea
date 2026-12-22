package main

import (
 "encoding/json"
 "io"
 "net/http"
 "strings"
 "testing"
 "time"
 "eop.local/s1lab/internal/selfhealth"
)
func TestPlatformRiskAuthorizationAndObservedWindows(t *testing.T){
 dir,a,server,client,_:=lab(t)
 end:=time.Now().UTC().Truncate(time.Minute)
 for i:=4;i>=1;i--{
  at:=end.Add(-time.Duration(i)*time.Minute+10*time.Second)
  d:=10*time.Millisecond
  if i<=2{d=200*time.Millisecond}
  a.s.health.Begin(selfhealth.Persistence,at.Add(-d))
  a.s.health.Finish(selfhealth.Persistence,selfhealth.OK,at.Add(-d),at)
 }
 password,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 for _,path:=range []string{"/lab/platform-risk","/lab/platform-risk-report"}{
  res,err:=client.Get(server.URL+path);if err!=nil{t.Fatal(err)};res.Body.Close();if res.StatusCode!=http.StatusUnauthorized{t.Fatal(path,res.StatusCode)}
  req,err:=http.NewRequest(http.MethodGet,server.URL+path,nil);if err!=nil{t.Fatal(err)}
  req.SetBasicAuth("lab-admin",string(password))
  res,err=client.Do(req);if err!=nil{t.Fatal(err)}
  if res.StatusCode!=http.StatusOK||res.Header.Get("Cache-Control")!="no-store"{res.Body.Close();t.Fatal(path,res.StatusCode,res.Header)}
  if strings.HasSuffix(path,"-report"){body,err:=io.ReadAll(res.Body);res.Body.Close();if err!=nil||!strings.Contains(string(body),"Platform preventive risk"){t.Fatal(err,string(body))}}else{
   var v selfhealth.RiskReport;err=json.NewDecoder(res.Body).Decode(&v);res.Body.Close()
   if err!=nil||len(v.Rows)!=6{t.Fatal(v,err)}
   if v.WindowEnd.Equal(end)&&v.Rows[selfhealth.Persistence].LatencyStatus!="latency_growth"{t.Fatal(v)}
  }
 }
}

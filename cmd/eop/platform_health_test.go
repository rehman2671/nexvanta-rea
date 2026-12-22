package main

import (
 "encoding/json"
 "errors"
 "net/http"
 "net/http/httptest"
 "path/filepath"
 "testing"
 "time"

 "eop.local/s1lab/internal/selfhealth"
)
func TestPlatformStorageFailureObserved(t *testing.T){
 s:=&store{dir:filepath.Join(t.TempDir(),"missing")}
 if err:=s.save(State{});err==nil{t.Fatal("expected missing-directory error")}
 row:=s.health.Report(time.Now()).Rows[selfhealth.Persistence]
 if row.Failures!=1||row.Completed!=1||row.Active!=0||row.Status!="last_cycle_failed"{t.Fatal(row)}
}
func TestPlatformIngestionOutcomeClassification(t *testing.T){
 a:=&app{s:&store{}}
 for _,code:=range []int{200,400,401,503}{
  req:=httptest.NewRequest(http.MethodPost,"/lab/agent/performance",nil)
  w:=httptest.NewRecorder()
  a.serveObservedIngestion(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.WriteHeader(code)}),w,req)
  if w.Code!=code{t.Fatal(w.Code)}
 }
 w:=httptest.NewRecorder()
 a.serveObservedIngestion(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.WriteHeader(500)}),w,httptest.NewRequest(http.MethodGet,"/lab/platform-health",nil))
 row:=a.s.health.Report(time.Now()).Rows[selfhealth.Ingestion]
 if row.Completed!=4||row.Rejected!=2||row.Failures!=1||row.Active!=0{t.Fatal(row)}
}
func TestPlatformHealthAuthorization(t *testing.T){
 dir,a,server,client,_:=lab(t)
 a.s.health.Expect(selfhealth.Backlog,time.Now())
 a.s.observeCycle(selfhealth.Backlog,func()selfhealth.Outcome{return selfhealth.Blocked})
 password,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 for _,path:=range []string{"/lab/platform-health","/lab/platform-health-report"}{
  res,err:=client.Get(server.URL+path);if err!=nil{t.Fatal(err)};res.Body.Close();if res.StatusCode!=http.StatusUnauthorized{t.Fatal(path,res.StatusCode)}
  req,err:=http.NewRequest(http.MethodGet,server.URL+path,nil);if err!=nil{t.Fatal(err)}
  req.SetBasicAuth("lab-admin",string(password))
  res,err=client.Do(req);if err!=nil{t.Fatal(err)}
  if res.StatusCode!=http.StatusOK||res.Header.Get("Cache-Control")!="no-store"{res.Body.Close();t.Fatal(path,res.StatusCode,res.Header)}
  if path=="/lab/platform-health"{
   var report selfhealth.Report
   err=json.NewDecoder(res.Body).Decode(&report);res.Body.Close()
   if err!=nil||len(report.Rows)!=6||report.Rows[selfhealth.Backlog].Status!="blocked"||report.Rows[selfhealth.Notification].Status!="not_configured"{t.Fatal(report,err)}
  }else{res.Body.Close()}
 }
}
func TestObservedCyclePanicIsCounted(t *testing.T){
 s:=&store{}
 func(){defer func(){if recover()==nil{t.Fatal("panic suppressed")}}();s.observeCycle(selfhealth.Ingestion,func()selfhealth.Outcome{panic(errors.New("test"))})}()
 row:=s.health.Report(time.Now()).Rows[selfhealth.Ingestion]
 if row.Active!=0||row.Failures!=1{t.Fatal(row)}
}

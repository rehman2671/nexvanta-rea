package managementqueue

import (
 "context"
 "database/sql"
 "errors"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)

func TestInvestigationHTTPContract(t *testing.T){
 if _,e:=NewInvestigationHandler(nil);e==nil{t.Fatal("missing resolver accepted")}
 calls,releases:=0,0
 h,e:=NewInvestigationHandler(func(_ context.Context,r *http.Request)(*sql.DB,func(),error){
  calls++
  if _,ok:=r.Context().Deadline();!ok{t.Fatal("missing request deadline")}
  return nil,func(){releases++},errors.New("private resolver error")
 });if e!=nil{t.Fatal(e)}
 base:=IncidentsPath+"?device="+dev(1)+"&kind=reliability"
 hist:=HistoryPath+"?device="+dev(1)+"&kind=security&source=synthetic&issue=CVE-2099-90001"
 for _,tc:=range []struct{method,path,body string;status int}{
  {"POST",base,"",405},{"GET","/other","",404},{"GET",base,"payload",400},
  {"GET",base+"&tenant_id=foreign","",400},{"GET",base+"&kind=security","",400},
  {"GET",base+"&after_source=native&after_issue=EW-APP","",400},
  {"GET",IncidentsPath+"?device="+dev(1)+"&kind=security&after_source=native","",400},
  {"GET",base+"&"+strings.Repeat("x",513),"",400},
  {"GET",HistoryPath+"?device="+dev(1)+"&kind=security&source=native","",400},
  {"GET",hist+"&after_issue=CVE-2099-90002","",400},
  {"GET",hist+"&source=native","",400},{"GET",hist+"&role=manager","",400},
  {"GET",strings.Replace(hist,"CVE-2099-90001","EW-RESTART",1),"",400},
 }{
  w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest(tc.method,tc.path,strings.NewReader(tc.body)))
  if w.Code!=tc.status||w.Header().Get("Cache-Control")!="no-store"||w.Header().Get("X-Content-Type-Options")!="nosniff"{t.Fatal(tc,w.Code,w.Body.String())}
 }
 if calls!=0||releases!=0{t.Fatal("invalid input acquired session")}
 restart:=RestartReviewPath+"?device="+dev(1)+"&kind=reliability&source=native&issue=EW-RESTART"
 for _,path:=range []string{base,hist,restart}{
  w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET",path,nil))
  if w.Code!=401||strings.Contains(w.Body.String(),"private"){t.Fatal(w.Code,w.Body.String())}
 }
 if calls!=3||releases!=3{t.Fatal("resolver resources leaked",calls,releases)}
}
func TestInvestigationHTTPDeniedDatabase(t *testing.T){
 for _,path:=range []string{IncidentsPath+"?device="+dev(1)+"&kind=reliability",HistoryPath+"?device="+dev(1)+"&kind=reliability&source=native&issue=EW-RESTART",RestartReviewPath+"?device="+dev(1)+"&kind=reliability&source=native&issue=EW-RESTART"}{
  f:=&fixture{allowed:false}
  released:=0
  h,e:=NewInvestigationHandler(func(context.Context,*http.Request)(*sql.DB,func(),error){
   db:=sql.OpenDB(connector{f});return db,func(){released++;db.Close()},nil
  });if e!=nil{t.Fatal(e)}
  w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET",path,nil))
  if w.Code!=503||released!=1||f.queries!=1||!f.rolledback||strings.Contains(w.Body.String(),"manager"){t.Fatal(w.Code,w.Body.String(),released,f)}
 }
}

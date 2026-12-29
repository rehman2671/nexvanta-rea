package managementqueue

import (
 "bytes"
 "context"
 "database/sql"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)

func TestCrossSignalDashboard(t *testing.T){
 n:=time.Date(2026,12,12,0,0,0,0,time.UTC)
 row:=func(source,issue string)Incident{return Incident{IncidentCursor:IncidentCursor{source,issue},Stage:"investigating",Revision:2,OpenedAt:n,State:"evaluated_recently",Observation:"present_at_evaluation",Reassessment:"not_requested"}}
 p,e:=makeIncidentPage(dev(1),"reliability",true,nil,[]Incident{row("native","EW-CPU"),row("native","EW-RESTART"),row("synthetic","EW-APP")});if e!=nil{t.Fatal(e)}
 r,e:=makeCrossSignalReview(p,"native");if e!=nil||r.Overview.Present!=2||r.Overview.Unavailable!=2{t.Fatal(r,e)}
 var b bytes.Buffer
 if e=dashboardTemplate.Execute(&b,dashboardData{View:"cross-signal",Kind:"reliability",Device:p.Device,CrossSignals:&r});e!=nil{t.Fatal(e)}
 for _,s:=range []string{"Cross-signal investigation","Present warnings: 2","not_retained","resource sample times","does not establish simultaneous events","Open assistant"}{if !strings.Contains(b.String(),s){t.Fatal(s,b.String())}}
 q:=strings.SplitN(crossSignalLink(p.Device,"native"),"?",2)[1]
 if v,e:=parseDashboard(q);e!=nil||v.issue.Source!="native"{t.Fatal(v,e)}
 for _,bad:=range []string{q+"&tenant_id=x",q+"&source=synthetic",q+"&issue=EW-CPU",strings.Replace(q,"native","mixed",1)}{if _,e=parseDashboard(bad);e==nil{t.Fatal(bad)}}
 r,e=makeCrossSignalReview(p,"synthetic");if e!=nil||r.Overview.Present!=1{t.Fatal(r,e)}
 p.Enabled=false;r,e=makeCrossSignalReview(p,"native");if e!=nil||r.Overview.Status!="disabled"||len(r.Overview.Rows)!=0{t.Fatal(r,e)}
}

func TestCrossSignalDeniedDatabase(t *testing.T){
 f:=&fixture{allowed:false};releases:=0
 h,e:=NewDashboardHandler(func(context.Context,*http.Request)(*sql.DB,func(),error){db:=sql.OpenDB(connector{f});return db,func(){releases++;db.Close()},nil});if e!=nil{t.Fatal(e)}
 w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET",crossSignalLink(dev(1),"native"),nil))
 if w.Code!=503||releases!=1||f.queries!=1||!f.rolledback{t.Fatal(w.Code,releases,f)}
}

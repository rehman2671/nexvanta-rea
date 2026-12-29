package managementqueue

import (
 "bytes"
 "context"
 "database/sql"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"

 "eop.local/s1lab/internal/restartknowledge"
)

func TestTenantAssistantDashboard(t *testing.T){
 r:=RestartReview{Device:dev(1),Source:"native",Enabled:true,CurrentCheck:restartknowledge.CurrentReviewCheck{Kind:"review_current_signal"},History:History{RestartGuidance:&restartknowledge.HistoryGuidance{Status:"review_available",Checks:[]restartknowledge.HistoryCheck{{Kind:"review_later_persistence",Revision:3,Check:"private arbitrary text"}}}}}
 answer:=makeTenantRestartAnswer(r,"next-checks")
 if answer.Status!="answered"||len(answer.Checks)!=2{t.Fatal(answer)}
 var b bytes.Buffer
 if e:=dashboardTemplate.Execute(&b,dashboardData{View:"restart-assistant",Kind:"reliability",Device:r.Device,AssistantSource:r.Source,Assistant:&answer});e!=nil{t.Fatal(e)}
 for _,want:=range []string{"Diagnostic Assistant","Why does this endpoint restart?","What should I check next?","Root cause remains unknown","question=next-checks","Open evidence and maintenance history"}{if !strings.Contains(b.String(),want){t.Fatal(want,b.String())}}
 if strings.Contains(b.String(),"private arbitrary text"){t.Fatal("untrusted evidence echoed")}
 q:=strings.SplitN(tenantAssistantLink(r.Device,r.Source,"next-checks"),"?",2)[1]
 if v,e:=parseDashboard(q);e!=nil||v.question!="next-checks"{t.Fatal(v,e)}
 for _,bad:=range []string{q+"&question=why-restart",q+"&tenant_id=x",strings.Replace(q,"next-checks","execute",1),strings.Replace(q,"EW-RESTART","EW-CPU",1)}{if _,e:=parseDashboard(bad);e==nil{t.Fatal(bad)}}
}

func TestTenantAssistantDeniedDatabase(t *testing.T){
 f:=&fixture{allowed:false}
 releases:=0
 h,e:=NewDashboardHandler(func(context.Context,*http.Request)(*sql.DB,func(),error){
  db:=sql.OpenDB(connector{f});return db,func(){releases++;db.Close()},nil
 });if e!=nil{t.Fatal(e)}
 w:=httptest.NewRecorder()
 h.ServeHTTP(w,httptest.NewRequest("GET",tenantAssistantLink(dev(1),"native","why-restart"),nil))
 if w.Code!=503||releases!=1||f.queries!=1||!f.rolledback||w.Header().Get("Cache-Control")!="no-store"{t.Fatal(w.Code,releases,f)}
}

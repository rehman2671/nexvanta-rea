package main

import (
 "encoding/json"
 "io"
 "net/http"
 "strings"
 "testing"
 "time"
)
func TestRestartCaseHistoryAuthorized(t *testing.T){
 dir,a,s,c,token:=lab(t)
 out,_,_:=device(t,dir,s,c,token)
 n:=time.Now().UTC();opened:=n.Add(-2*time.Hour);code:=uint32(159)
 v:=DiagnosticIncident{ID:uuid(),DeviceID:out.DeviceID,Rule:"REL-002",Channel:"System",Source:sourceFixture,Status:"open",OpenedAt:opened,EvidenceAt:opened,Evidence:[]ReliabilityEvent{{Provider:"Microsoft-Windows-Kernel-Power",EventID:41,RecordID:1,At:opened.Add(-time.Minute),Bugcheck:&code},{Provider:"Microsoft-Windows-Kernel-General",EventID:12,RecordID:2,At:opened.Add(-time.Minute)}}}
 for i,action:=range []string{"acknowledge","investigate","record_action","close_unverified"}{next,status:=transitionLifecycle(v,LifecycleRequest{ExpectedRevision:v.Revision,Action:action,Note:"private operator note"},opened.Add(time.Duration(i)*time.Minute));if status!=200{t.Fatal(status)};v=next}
 a.s.mu.Lock();st:=clone(a.s.s);d:=st.Devices[out.DeviceID];d.DiagnosticIncidents=[]DiagnosticIncident{v};st.Devices[d.ID]=d;err:=a.s.save(st);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 for _,path:=range []string{"/lab/restart-case-history/","/lab/restart-case-history-report/"}{
  for _,tc:=range []struct{id string;auth bool;want int}{{d.ID,false,401},{uuid(),true,404},{d.ID,true,200}}{
   req,err:=http.NewRequest("GET",s.URL+path+tc.id,nil);if err!=nil{t.Fatal(err)}
   if tc.auth{req.SetBasicAuth("lab-admin",string(pw))}
   resp,err:=c.Do(req);if err!=nil{t.Fatal(err)}
   body,err:=io.ReadAll(resp.Body);resp.Body.Close()
   if err!=nil||resp.StatusCode!=tc.want||resp.Header.Get("Cache-Control")!="no-store"{t.Fatal(err,resp.StatusCode)}
   if tc.want!=200{continue}
   if strings.Contains(string(body),"private operator note"){t.Fatal("operator note exposed")}
   if strings.Contains(path,"-report"){if !strings.Contains(string(body),v.ID){t.Fatal(string(body))};continue}
   var report RestartCaseHistory
   if err:=json.Unmarshal(body,&report);err!=nil||len(report.Cases)!=1||report.Cases[0].IncidentID!=v.ID||report.Cases[0].Verified{t.Fatal(err,report)}
  }
 }
}

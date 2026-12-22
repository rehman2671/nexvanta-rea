package main

import (
 "encoding/json"
 "io"
 "net/http"
 "strings"
 "testing"
 "time"
)

func TestNotificationOperationsHTTP(t *testing.T) {
 dir,a,server,c,_:=lab(t)
 n:=time.Now().UTC()
 item:=payloadCapacityNotice("00000000-0000-4000-8000-000000000002","opened",n)
 item.Status="failed";item.LastResult="private-result";item.NextAttempt=time.Time{};item.Attempts=1
 a.s.mu.Lock()
 next:=clone(a.s.s);pending:=payloadCapacityNotice("00000000-0000-4000-8000-000000000003","opened",n.Add(-20*time.Minute));follower:=payloadCapacityNotice(pending.IncidentID,"severity_increased",n);next.Notifications=[]Notification{item,pending,follower}
 err:=a.s.save(next);a.s.mu.Unlock()
 if err!=nil{t.Fatal(err)}
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 for _,path:=range []string{"/lab/notification-operations","/lab/notification-operations-report"}{
  resp,err:=c.Get(server.URL+path);if err!=nil{t.Fatal(err)}
  resp.Body.Close();if resp.StatusCode!=401{t.Fatal(resp.StatusCode)}
  req,_:=http.NewRequest("GET",server.URL+path,nil);req.SetBasicAuth("lab-admin",string(pw))
  resp,err=c.Do(req);if err!=nil{t.Fatal(err)}
  body,err:=io.ReadAll(resp.Body);resp.Body.Close()
  if err!=nil||resp.StatusCode!=200||resp.Header.Get("Cache-Control")!="no-store"||strings.Contains(string(body),"private-result"){t.Fatal(resp.StatusCode,err,string(body))}
  if strings.HasSuffix(path,"-report"){
   if !strings.Contains(string(body),"Notification operations")||!strings.Contains(string(body),"attention_required")||!strings.Contains(string(body),"Aged pending 1")||!strings.Contains(string(body),"Overdue eligible 1")||!strings.Contains(string(body),"Notification recovery guidance")||!strings.Contains(string(body),"state_review")||!strings.Contains(string(body),"overdue_eligible")||!strings.Contains(string(body),"Notification dependency chains")||!strings.Contains(string(body),"Blocked notices 1")||!strings.Contains(string(body),"#notice-2")||!strings.Contains(string(body),"Notification recovery priority")||!strings.Contains(string(body),"Blocking review 1")||!strings.Contains(string(body),"Recovery evidence workbench")||!strings.Contains(string(body),"Followers 1")||!strings.Contains(string(body),"Review followers omitted 0"){t.Fatal(string(body))}
  }else{
   var r NotificationOperationsReport
   if json.Unmarshal(body,&r)!=nil||r.Failed!=1||r.Status!="attention_required"||len(r.Rows)!=3||r.Rows[0].ResultClass!="unknown_result"||r.Aging==nil||r.Aging.AgedPending!=1||r.Aging.OverdueReady!=1||r.Rows[1].PendingAgeSeconds==nil||r.Recovery==nil||!r.Recovery.Available||r.Recovery.Status!="review_required"||len(r.Recovery.Categories)!=3||r.Rows[0].RecoveryCode!="state_review"||r.Rows[1].RecoveryCode!="overdue_eligible"||r.Dependencies==nil||!r.Dependencies.Available||r.Dependencies.BlockedNotices!=1||r.Rows[1].BlocksPending!=1||r.Rows[2].Dependency==nil||r.Rows[2].Dependency.HeadPosition!=2||!r.Priority.Summary.Available||r.Priority.Summary.Total!=2||r.Priority.Summary.BlockingReview!=1||len(r.Priority.Items)!=2||r.Priority.Items[0].Position!=2||!r.Workbench.Available||len(r.Workbench.Cases)!=2||r.Workbench.Cases[0].Record.Position!=2||len(r.Workbench.Cases[0].Followers)!=1||r.Workbench.Cases[0].Followers[0].Position!=3||r.Workbench.Cases[0].ReviewFollowersShown!=0||r.Workbench.Cases[0].ReviewFollowersOmitted!=0{t.Fatal(string(body))}
  }
 }
}

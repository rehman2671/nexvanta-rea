package main

import (
 "encoding/json"
 "net/http"
 "strings"
 "testing"
 "time"
)
func TestNotificationBacklogPersistenceAndAuthorization(t *testing.T){
 dir,a,server,client,_:=lab(t)
 now:=time.Now().UTC()
 a.s.mu.Lock()
 next:=clone(a.s.s)
 next.Notifications=[]Notification{{ID:uuid(),IncidentID:uuid(),Status:"pending",Severity:"high",CreatedAt:now.Add(-6*time.Minute),NextAttempt:now}}
 err:=a.s.save(next);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 if err=sampleBacklog(a.s);err!=nil{t.Fatal(err)}
 if err=sampleBacklog(a.s);err!=nil{t.Fatal(err)}
 restored,err:=loadStore(a.s.dir);if err!=nil{t.Fatal(err)}
 if len(restored.s.NotificationBacklog)!=1||restored.s.NotificationBacklog[0].HighDelayed!=1{t.Fatal(restored.s.NotificationBacklog)}
 password,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 for _,path:=range []string{"/lab/notification-backlog","/lab/notification-backlog-report"}{
  resp,err:=client.Get(server.URL+path);if err!=nil{t.Fatal(err)};resp.Body.Close()
  if resp.StatusCode!=http.StatusUnauthorized{t.Fatal(path,resp.StatusCode)}
  req,err:=http.NewRequest(http.MethodGet,server.URL+path,nil);if err!=nil{t.Fatal(err)}
  req.SetBasicAuth("lab-admin",string(password))
  resp,err=client.Do(req);if err!=nil{t.Fatal(err)}
  if resp.StatusCode!=http.StatusOK||resp.Header.Get("Cache-Control")!="no-store"{resp.Body.Close();t.Fatal(path,resp.StatusCode,resp.Header)}
  if !strings.HasSuffix(path,"-report"){
   var r BacklogReport;err=json.NewDecoder(resp.Body).Decode(&r);resp.Body.Close()
   if err!=nil||r.Current.HighDelayed!=1||r.Current.Ready!=1||len(r.Samples)!=1||r.Trend!="insufficient_evidence"{t.Fatal(r,err)}
  }else{resp.Body.Close()}
 }
 a.s.mu.Lock();defer a.s.mu.Unlock()
 if len(a.s.s.NotificationBacklog)!=1{t.Fatal("read mutated sample history")}
}

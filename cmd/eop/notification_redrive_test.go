package main

import (
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)
func TestNotificationRedriveAndAuditPersistence(t *testing.T){
 n:=time.Now().UTC();s:=notifyStore(t,n);id:=s.s.Notifications[0].ID;calls:=0
 receiver:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  calls++;var body map[string]any
  if json.NewDecoder(r.Body).Decode(&body)!=nil||body["notification_id"]!=id||r.Header.Get("Idempotency-Key")!=id||body["delivery_audit"]!=nil{t.Error(body)}
  if calls==1{w.WriteHeader(400)}else{w.WriteHeader(204)}
 }));defer receiver.Close()
 target:=receiver.URL+"/notifications";c,e:=notificationClient(target);if e!=nil{t.Fatal(e)}
 if ok,e:=deliverOne(context.Background(),s,c,target,n);!ok||e!=nil{t.Fatal(ok,e)}
 old:=s.s.Notifications[0]
 if old.Status!="failed"||old.DeliveryAudit.Revision!=1||len(old.DeliveryAudit.History)!=1{t.Fatal(old)}
 if _,_,code:=applyNotificationRedrive(s.s,id,NotificationRedriveRequest{0,"operator_retry"},n);code!=409{t.Fatal(code)}
 next,v,code:=applyNotificationRedrive(s.s,id,NotificationRedriveRequest{1,"receiver_restored"},n.Add(time.Second))
 if code!=200||v.ID!=id||v.Attempts!=0||v.DeliveryAudit.Redrives!=1||old.Status!="failed"||s.s.Notifications[0].Status!="failed"{t.Fatal(code,v)}
 if e=s.save(next);e!=nil{t.Fatal(e)}
 s,e=loadStore(s.dir);if e!=nil{t.Fatal(e)}
 if ok,e:=deliverOne(context.Background(),s,c,target,n.Add(time.Second));!ok||e!=nil{t.Fatal(ok,e)}
 v=s.s.Notifications[0]
 if v.Status!="delivered"||v.DeliveryAudit.Revision!=3||len(v.DeliveryAudit.History)!=3||calls!=2{t.Fatal(v,calls)}
}
func TestNotificationRedriveOrderingGuard(t *testing.T){
 n:=time.Now().UTC();id:=uuid()+":opened"
 v:=Notification{ID:id,IncidentID:uuid(),Status:"failed",Attempts:1,CreatedAt:n}
 s:=State{Notifications:[]Notification{v,{ID:uuid(),IncidentID:v.IncidentID,Status:"delivered"}}}
 if _,_,code:=applyNotificationRedrive(s,id,NotificationRedriveRequest{0,"operator_retry"},n);code!=409{t.Fatal(code)}
 s.Notifications=s.Notifications[:1]
 next,_,code:=applyNotificationRedrive(s,id,NotificationRedriveRequest{0,"operator_retry"},n)
 if code!=200||next.Notifications[0].Status!="pending"||s.Notifications[0].Status!="failed"{t.Fatal(code)}
}
func TestNotificationRedriveAuthorizedAPI(t *testing.T){
 dir,a,s,c,_:=lab(t);pw,e:=read(dir,"admin-password");if e!=nil{t.Fatal(e)}
 n:=time.Now().UTC();id:=uuid()+":opened"
 a.s.mu.Lock();next:=clone(a.s.s);next.Notifications=[]Notification{{ID:id,IncidentID:uuid(),Status:"failed",Attempts:1,CreatedAt:n}};e=a.s.save(next);a.s.mu.Unlock();if e!=nil{t.Fatal(e)}
 for _,tc:=range []struct{auth,origin bool;code int}{{false,false,401},{true,true,403},{true,false,200},{true,false,409}}{
  req,_:=http.NewRequest("POST",s.URL+"/lab/notifications/"+id+"/redrive",strings.NewReader(`{"expected_revision":0,"reason":"operator_retry"}`));req.Header.Set("Content-Type","application/json")
  if tc.auth{req.SetBasicAuth("lab-admin",string(pw))};if tc.origin{req.Header.Set("Origin","https://example.invalid")}
  res,e:=c.Do(req);if e!=nil{t.Fatal(e)};res.Body.Close();if res.StatusCode!=tc.code{t.Fatal(res.StatusCode,tc)}
 }
 restored,e:=loadStore(dir);if e!=nil||restored.s.Notifications[0].DeliveryAudit.Redrives!=1||restored.s.Notifications[0].Status!="pending"{t.Fatal(e)}
}

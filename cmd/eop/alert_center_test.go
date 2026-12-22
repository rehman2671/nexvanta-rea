package main

import (
 "bytes"
 "encoding/json"
 "net/http"
 "strings"
 "testing"
 "time"
 "eop.local/s1lab/internal/alertcenter"
)
func TestAlertCenterClassificationAndFilters(t *testing.T){
 n:=time.Now().UTC();id:=uuid()
 q:=[]Notification{}
 for i,rule:=range []string{"","REL-002",fleetIncidentRule,"HW-THERMAL",securitySLARule,"future-rule"}{
  item:=Notification{ID:uuid(),IncidentID:uuid(),DeviceID:id,Rule:rule,Source:sourceFixture,Kind:"opened",Severity:"warning",Status:"pending",CreatedAt:n,NextAttempt:n}
  if i==3{item.Kind="hardware_ack_overdue";item.HardwareSLADueAt=&n}
  q=append(q,item)
 }
 for i,want:=range []string{"capacity","reliability","fleet","hardware","security","unknown"}{if x:=projectAlert(q[i]);x.Domain!=want{t.Fatal(x)}}
 f,ok:=parseAlertFilter("domain=hardware&status=pending&severity=warning&page=1")
 if !ok{t.Fatal(f)}
 r:=makeAlertCenter(q,f,n)
 if r.Retained!=6||r.Pending!=6||r.Matched!=1||r.Rows[0].DetailPath!="/lab/hardware-sla-report"||r.Rows[0].DueAt==nil{t.Fatal(r)}
 for _,raw:=range []string{"domain=hardware&domain=security","page=0","page=01","page=7","source=x","severity=critical","domain=%ZZ"}{if _,ok=parseAlertFilter(raw);ok{t.Fatal(raw)}}
 var out bytes.Buffer
 if e:=alertCenterTemplate.Execute(&out,r);e!=nil||!strings.Contains(out.String(),"Nexvanta Alert Center")||!strings.Contains(out.String(),"hardware_ack_overdue"){t.Fatal(e)}
 if r=makeAlertCenter(q,alertcenter.Filter{Page:1},n);r.Matched!=6{t.Fatal(r)}
}
func TestAlertCenterAuthorizationAndReadOnly(t *testing.T){
 dir,a,s,c,_:=lab(t);pw,e:=read(dir,"admin-password");if e!=nil{t.Fatal(e)}
 n:=time.Now().UTC()
 a.s.mu.Lock();next:=clone(a.s.s);next.Notifications=[]Notification{{ID:uuid(),IncidentID:uuid(),DeviceID:uuid(),Rule:"HW-STORAGE",Source:sourceFixture,Kind:"opened",Severity:"high",Status:"pending",CreatedAt:n,NextAttempt:n}};e=a.s.save(next);a.s.mu.Unlock();if e!=nil{t.Fatal(e)}
 for _,path:=range []string{"/lab/alert-center","/lab/alert-center-report","/lab/alert-center?page=0"}{
  res,e:=c.Get(s.URL+path);if e!=nil{t.Fatal(e)};res.Body.Close();if res.StatusCode!=401{t.Fatal(res.StatusCode)}
  req,_:=http.NewRequest("GET",s.URL+path,nil);req.SetBasicAuth("lab-admin",string(pw));res,e=c.Do(req);if e!=nil{t.Fatal(e)}
  want:=200;if strings.Contains(path,"page=0"){want=400}
  if res.StatusCode!=want||res.Header.Get("Cache-Control")!="no-store"{res.Body.Close();t.Fatal(res.StatusCode)}
  if path=="/lab/alert-center"{var r AlertCenterReport;if json.NewDecoder(res.Body).Decode(&r)!=nil||r.Pending!=1||r.Rows[0].Domain!="hardware"{res.Body.Close();t.Fatal(r)}}
  res.Body.Close()
 }
 restored,e:=loadStore(dir);if e!=nil||len(restored.s.Notifications)!=1||restored.s.Notifications[0].Attempts!=0||restored.s.Notifications[0].Status!="pending"{t.Fatal(e)}
}

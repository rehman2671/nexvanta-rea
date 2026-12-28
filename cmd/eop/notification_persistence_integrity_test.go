package main

import (
 "context"
 "io"
 "net/http"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
 "time"
)

func TestNotificationIdentityConflict(t *testing.T) {
 n:=time.Date(2026,12,15,0,0,0,0,time.UTC)
 due:=n.Add(-time.Hour)
 id:="00000000-0000-4000-8000-000000000002"
 base:=Notification{ID:id+":sla_ack_overdue",IncidentID:id,Source:advisoryCurated,Kind:"sla_ack_overdue",Severity:"high",EvidenceAt:n,CreatedAt:n,Status:"pending",NextAttempt:n,Rule:securitySLARule,SecuritySLADueAt:&due,SecurityCVE:"CVE-2026-1234",SecurityMatched:2}
 for _,tc:=range []struct{name string;change func(*Notification)}{
  {"incident",func(v *Notification){v.IncidentID="other"}},
  {"device",func(v *Notification){v.DeviceID="other"}},
  {"source",func(v *Notification){v.Source=sourceWindows}},
  {"kind",func(v *Notification){v.Kind="warning_cleared"}},
  {"severity",func(v *Notification){v.Severity="warning"}},
  {"usage",func(v *Notification){v.UsageBP++}},
  {"forecast",func(v *Notification){v.ForecastStatus="threshold_reached"}},
  {"evidence time",func(v *Notification){v.EvidenceAt=n.Add(time.Second)}},
  {"rule",func(v *Notification){v.Rule="other"}},
  {"CVE",func(v *Notification){v.SecurityCVE="CVE-2026-1235"}},
  {"security count",func(v *Notification){v.SecurityMatched++}},
  {"fleet count",func(v *Notification){v.FleetAffected++}},
  {"SLA due",func(v *Notification){t:=due.Add(time.Second);v.SecuritySLADueAt=&t}},
  {"SLA due absent",func(v *Notification){v.SecuritySLADueAt=nil}},
 }{t.Run(tc.name,func(t *testing.T){
  s:=State{Notifications:[]Notification{base}};v:=base;tc.change(&v)
  if sameNotificationEvent(base,v){t.Fatal("conflict comparator missed field")}
  if err:=appendNotification(&s,v);err==nil||!reflect.DeepEqual(s.Notifications,[]Notification{base}){t.Fatal("conflicting event accepted or queue changed",err)}
 })}
 t.Run("exact replay preserves delivered state",func(t *testing.T){
  stored:=base;stored.Status="delivered";stored.Attempts=2;stored.LastResult="http_204";stored.NextAttempt=time.Time{}
  s:=State{Notifications:[]Notification{stored}}
  replay:=base;replay.CreatedAt=n.Add(time.Minute);replay.NextAttempt=replay.CreatedAt;replay.EvidenceAt=n.In(time.FixedZone("offset",3600));d:=due.In(time.FixedZone("offset",3600));replay.SecuritySLADueAt=&d
  if err:=appendNotification(&s,replay);err!=nil||!reflect.DeepEqual(s.Notifications,[]Notification{stored}){t.Fatal(err,s.Notifications)}
 })
}

func TestNotificationPersistenceReplay(t *testing.T) {
 n:=time.Date(2026,12,15,0,0,0,0,time.UTC)
 dir:=t.TempDir()
 s:=&store{dir:dir}
 base:=payloadCapacityNotice("00000000-0000-4000-8000-000000000002","opened",n)
 next:=State{Tenant:"test-tenant",Site:"test-site",Devices:map[string]Device{},Notifications:[]Notification{base}}
 if err:=s.save(next);err!=nil{t.Fatal(err)}
 calls:=[]string{}
 c:=&http.Client{Transport:deliveryIntegrityTransport(func(r *http.Request)(*http.Response,error){calls=append(calls,r.Header.Get("Idempotency-Key"));return &http.Response{StatusCode:204,Body:io.NopCloser(strings.NewReader(""))},nil})}
 s.dir=filepath.Join(dir,"missing")
 if ok,err:=deliverOne(context.Background(),s,c,"http://127.0.0.1:8444/notifications",n);ok||err==nil||len(calls)!=0||s.s.Notifications[0].Status!="pending"||s.s.Notifications[0].Attempts!=0{t.Fatal(ok,err,s.s.Notifications,calls)}
 restored,err:=loadStore(dir);if err!=nil{t.Fatal(err)}
 if restored.s.Notifications[0].Status!="pending"||restored.s.Notifications[0].Attempts!=0{t.Fatal(restored.s.Notifications)}
 if ok,err:=deliverOne(context.Background(),restored,c,"http://127.0.0.1:8444/notifications",n.Add(time.Second));!ok||err!=nil{t.Fatal(ok,err)}
 restored,err=loadStore(dir);if err!=nil{t.Fatal(err)}
 if got:=restored.s.Notifications[0];got.Status!="delivered"||got.Attempts!=1||!got.NextAttempt.IsZero(){t.Fatal(got)}
 if ok,err:=deliverOne(context.Background(),restored,c,"http://127.0.0.1:8444/notifications",n.Add(time.Minute));ok||err!=nil{t.Fatal(ok,err)}
 if !reflect.DeepEqual(calls,[]string{base.ID,base.ID}){t.Fatal(calls)}
}

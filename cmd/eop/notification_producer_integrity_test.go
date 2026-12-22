package main

import (
 "reflect"
 "testing"
 "time"
)

func TestNotificationProducerIntegrity(t *testing.T) {
 n:=time.Date(2026,12,15,0,0,0,0,time.UTC)
 base:=payloadCapacityNotice("00000000-0000-4000-8000-000000000002","opened",n)
 for _,tc:=range []struct{name string;mutate func(*Notification)}{
  {"invalid payload",func(v *Notification){v.Source="unknown"}},
  {"false threshold",func(v *Notification){v.UsageBP=9400}},
  {"unknown rule",func(v *Notification){v.Rule="unknown"}},
  {"already delivered",func(v *Notification){v.Status="delivered"}},
  {"nonzero attempts",func(v *Notification){v.Attempts=1}},
  {"prior result",func(v *Notification){v.LastResult="http_204"}},
  {"missing retry",func(v *Notification){v.NextAttempt=time.Time{}}},
  {"different retry time",func(v *Notification){v.NextAttempt=n.Add(time.Second)}},
 }{t.Run(tc.name,func(t *testing.T){
  item:=base;tc.mutate(&item)
  s:=State{Notifications:[]Notification{payloadCapacityNotice("00000000-0000-4000-8000-000000000003","opened",n)}}
  s.Notifications[0].Status="delivered"
  for len(s.Notifications)<notificationLimit{s.Notifications=append(s.Notifications,Notification{ID:"filler",Status:"pending"})}
  before:=append([]Notification(nil),s.Notifications...)
  if err:=appendNotification(&s,item);err==nil||!reflect.DeepEqual(before,s.Notifications){t.Fatal("invalid producer item accepted or queue mutated",err)}
 })}
 s:=State{}
 if err:=appendNotification(&s,base);err!=nil||len(s.Notifications)!=1{t.Fatal(err,s.Notifications)}
 replay:=base;replay.CreatedAt=n.Add(time.Minute);replay.NextAttempt=replay.CreatedAt
 if err:=appendNotification(&s,replay);err!=nil||!reflect.DeepEqual(s.Notifications,[]Notification{base}){t.Fatal(err,s.Notifications)}
}

func TestCapacityProducerAtomicBoundary(t *testing.T) {
 n:=time.Date(2026,12,15,0,0,0,0,time.UTC)
 id:="00000000-0000-4000-8000-000000000001"
 s:=&store{dir:t.TempDir()}
 if err:=s.save(State{Tenant:"test-tenant",Site:"test-site",Devices:map[string]Device{id:{ID:id}}});err!=nil{t.Fatal(err)}
 before:=s.s.Devices[id]
 after:=before
 after.CapacityIncident=&CapacityIncident{ID:"00000000-0000-4000-8000-000000000002",DeviceID:id,Source:sourceFixture,Severity:"high",LastStatus:"threshold_reached",LastUsageBP:9400,LastEvidenceAt:n}
 next:=clone(s.s);next.Devices[id]=after
 if err:=queueIncidentTransition(&next,before,after,n);err==nil{t.Fatal("invalid transition accepted")}
 restored,err:=loadStore(s.dir)
 if err!=nil||restored.s.Devices[id].CapacityIncident!=nil||len(restored.s.Notifications)!=0||s.s.Devices[id].CapacityIncident!=nil||len(next.Notifications)!=0{t.Fatal("partial commit",err)}
 after.CapacityIncident.LastUsageBP=9700
 next=clone(s.s);next.Devices[id]=after
 if err:=queueIncidentTransition(&next,before,after,n);err!=nil{t.Fatal(err)}
 if err:=s.save(next);err!=nil{t.Fatal(err)}
 restored,err=loadStore(s.dir)
 if err!=nil||restored.s.Devices[id].CapacityIncident==nil||len(restored.s.Notifications)!=1||restored.s.Notifications[0].IncidentID!=restored.s.Devices[id].CapacityIncident.ID{t.Fatal("valid commit missing",err)}
}

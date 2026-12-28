package main

import (
 "fmt"
 "reflect"
 "testing"

 "eop.local/s1lab/internal/deliveryaudit"
 "time"
)

func TestCapacityNotificationEscalationRetention(t *testing.T) {
 n:=time.Date(2026,12,15,0,10,0,0,time.UTC)
 id:="00000000-0000-4000-8000-000000000001"
 update:=func(d Device,at time.Time,bp int,projected bool)Device{
  p:=PerformanceSample{at,1000,2000,bp}
  d.Performance=&StoredPerformance{Snapshot:PerformanceSnapshot{DeviceID:id,Source:sourceFixture,CollectedAt:at,Samples:[]PerformanceSample{p}},ReceivedAt:at}
  d.CapacityHistory=nil
  if projected{for i:=72;i>=0;i--{d.CapacityHistory=append(d.CapacityHistory,PerformanceSample{at.Add(-time.Duration(i)*time.Hour),1000,2000,bp-20*i})}}
  return evaluateCapacityIncident(d,at)
 }
 for _,initialHigh:=range []bool{false,true}{t.Run(fmt.Sprintf("initial_high_%t",initialHigh),func(t *testing.T){
  d:=Device{ID:id};state:=State{}
  enqueue:=func(before,after Device,at time.Time){t.Helper();if err:=queueIncidentTransition(&state,before,after,at);err!=nil{t.Fatal(err)}}
  bp:=8800;if initialHigh{bp=9700}
  opened:=update(d,n,bp,!initialHigh)
  if opened.CapacityIncident==nil{t.Fatal("no opening")}
  enqueue(d,opened,n)
  high:=update(opened,n.Add(time.Minute),9700,false)
  enqueue(opened,high,n.Add(time.Minute))
  want:=2;if initialHigh{want=1}
  if high.CapacityIncident==nil||high.CapacityIncident.Severity!="high"||len(state.Notifications)!=want{t.Fatal(high.CapacityIncident,state.Notifications)}
  // Evict the delivered escalation (or high opening) using the real bounded queue.
  state.Notifications[want-1].Status="delivered"
  state.Notifications[want-1].LastResult="http_204"
  state.Notifications[want-1].NextAttempt=time.Time{}
  audit,err:=deliveryaudit.RecordAttempt(state.Notifications[want-1].DeliveryAudit,state.Notifications[want-1].Attempts,"delivered","http_204",n.Add(time.Minute))
  if err!=nil{t.Fatal(err)}
  state.Notifications[want-1].DeliveryAudit=audit
  state.Notifications[want-1].Attempts=1
  removed:=state.Notifications[want-1].ID
  for len(state.Notifications)<notificationLimit{state.Notifications=append(state.Notifications,Notification{ID:fmt.Sprintf("filler-%d",len(state.Notifications)),Status:"pending"})}
  if err:=appendNotification(&state,payloadCapacityNotice("00000000-0000-4000-8000-000000000003","opened",n.Add(2*time.Minute)));err!=nil{t.Fatal(err)}
  for _,item:=range state.Notifications{if item.ID==removed{t.Fatal("not pruned")}}
  lower:=update(high,n.Add(2*time.Minute),8800,true)
  if lower.CapacityIncident==nil||lower.CapacityIncident.LastStatus!="projected_threshold"||lower.CapacityIncident.LastUsageBP!=8800{t.Fatal(lower.CapacityIncident)}
  enqueue(high,lower,n.Add(2*time.Minute))
  again:=update(lower,n.Add(3*time.Minute),9700,false)
  if again.CapacityIncident==nil||again.CapacityIncident.ID!=high.CapacityIncident.ID{t.Fatal(again.CapacityIncident)}
  // A full queue or an archived notification identity must reject the new transition.
  before:=append([]Notification(nil),state.Notifications...)
  if err:=queueIncidentTransition(&state,lower,again,n.Add(3*time.Minute));err==nil||!reflect.DeepEqual(before,state.Notifications){t.Fatal("unsafe escalation was accepted or queue mutated",err)}
  if lower.CapacityIncident.Severity!="warning"||again.CapacityIncident.Severity!="high"||len(state.Notifications)!=notificationLimit{t.Fatal(lower.CapacityIncident,again.CapacityIncident)}
  for _,item:=range state.Notifications{if item.ID==removed{t.Fatal("notification recreated")}}
 })}
}

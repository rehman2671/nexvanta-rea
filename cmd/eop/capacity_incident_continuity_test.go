package main

import (
 "testing"
 "time"
)

func TestCapacityIncidentInterveningSamples(t *testing.T) {
 n:=time.Date(2026,12,15,0,10,0,0,time.UTC)
 id:="00000000-0000-4000-8000-000000000001"
 sample:=func(at time.Time,bp int)PerformanceSample{return PerformanceSample{at,1000,2000,bp}}
 update:=func(d Device,at time.Time,samples []PerformanceSample,full bool)Device{
  d.Performance=&StoredPerformance{Snapshot:PerformanceSnapshot{DeviceID:id,Source:sourceFixture,CollectedAt:at,Samples:samples},ReceivedAt:at}
  d.CapacityHistory=nil
  if full{for i:=73;i>=0;i--{d.CapacityHistory=append(d.CapacityHistory,sample(n.Add(-time.Duration(i)*time.Hour),8500))}}
  return evaluateCapacityIncident(d,at)
 }
 for _,tc:=range []struct{name string;middle int;cleared bool}{
  {"above clearance threshold",9001,false},
  {"above warning threshold",9700,false},
  {"at clearance threshold",9000,true},
  {"all low",8500,true},
 }{t.Run(tc.name,func(t *testing.T){
  opened:=update(Device{ID:id},n,[]PerformanceSample{sample(n,9700)},false)
  if opened.CapacityIncident==nil{t.Fatal("no incident")}
  originalID:=opened.CapacityIncident.ID
  a:=n.Add(time.Minute);b:=n.Add(2*time.Minute)
  low:=update(opened,a,[]PerformanceSample{sample(a,8500)},true)
  if low.CapacityIncident==nil||!low.CapacityIncident.RecoverySince.Equal(a){t.Fatal(low.CapacityIncident)}
  before:=*low.CapacityIncident
  next:=update(low,b,[]PerformanceSample{sample(a,8500),sample(a.Add(30*time.Second),tc.middle),sample(b,8500)},true)
  if *low.CapacityIncident!=before{t.Fatal("mutated previous incident")}
  if tc.cleared{if next.CapacityIncident!=nil||len(next.CapacityIncidentHistory)!=1||next.CapacityIncidentHistory[0].ID!=originalID{t.Fatal(next)};return}
  if next.CapacityIncident==nil||next.CapacityIncident.ID!=originalID||!next.CapacityIncident.RecoverySince.Equal(b)||len(next.CapacityIncidentHistory)!=0{t.Fatal(next)}
  replay:=evaluateCapacityIncident(next,b.Add(time.Second));if replay.CapacityIncident==nil||*replay.CapacityIncident!=*next.CapacityIncident{t.Fatal("replay advanced recovery")}
  c:=b.Add(time.Minute)
  cleared:=update(next,c,[]PerformanceSample{sample(b,8500),sample(c,8500)},true)
  if cleared.CapacityIncident!=nil||len(cleared.CapacityIncidentHistory)!=1||cleared.CapacityIncidentHistory[0].ID!=originalID{t.Fatal(cleared)}
 })}
}

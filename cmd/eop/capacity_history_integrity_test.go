package main

import (
 "testing"
 "time"
)

func TestCapacityHistoryIntegrity(t *testing.T) {
 n:=time.Date(2026,12,15,0,0,0,0,time.UTC)
 id:="00000000-0000-4000-8000-000000000001"
 first:=PerformanceSample{n.Add(-time.Minute),1000,2000,9600}
 latest:=PerformanceSample{n,1000,2000,9700}
 p:=&StoredPerformance{Snapshot:PerformanceSnapshot{DeviceID:id,Source:sourceFixture,CollectedAt:n,Samples:[]PerformanceSample{first,latest}},ReceivedAt:n}
 for _,tc:=range []struct{name string;bad PerformanceSample}{
  {"zero timestamp",PerformanceSample{time.Time{},1000,2000,9000}},
  {"negative CPU",PerformanceSample{n.Add(-time.Hour),-1,2000,9000}},
  {"CPU overflow",PerformanceSample{n.Add(-time.Hour),10001,2000,9000}},
  {"negative RAM",PerformanceSample{n.Add(-time.Hour),1000,-1,9000}},
  {"RAM overflow",PerformanceSample{n.Add(-time.Hour),1000,10001,9000}},
  {"disk overflow",PerformanceSample{n.Add(-time.Hour),1000,2000,10001}},
 }{t.Run(tc.name,func(t *testing.T){
  if _,err:=mergeCapacityHistory([]PerformanceSample{tc.bad},[]PerformanceSample{latest},n);err==nil{t.Fatal("invalid history merged")}
  if r:=capacityForecast(id,p,[]PerformanceSample{tc.bad},n);r.Status!="invalid_history"||r.Warning||r.DaysToThreshold!=nil{t.Fatal(r)}
 })}
 conflict:=first;conflict.Disk++
 t.Run("earlier current sample conflict",func(t *testing.T){
  if r:=capacityForecast(id,p,[]PerformanceSample{conflict},n);r.Status!="invalid_history"||r.Warning||r.DaysToThreshold!=nil{t.Fatal(r)}
 })
 t.Run("identical replay and expired history",func(t *testing.T){
  expired:=PerformanceSample{n.Add(-15*24*time.Hour),1000,2000,9000}
  h:=[]PerformanceSample{expired,first,latest}
  if r:=capacityForecast(id,p,h,n);!r.Warning||r.Status!="threshold_reached"||r.Observations!=2{t.Fatal(r)}
  if h[0]!=expired||h[1]!=first||h[2]!=latest{t.Fatal("mutated input")}
 })
 t.Run("valid rising trend",func(t *testing.T){
  h:=[]PerformanceSample{}
  for i:=0;i<=72;i++{h=append(h,PerformanceSample{n.Add(time.Duration(i-72)*time.Hour),1000,2000,7360+20*i})}
  v:=*p;v.Snapshot.Samples=[]PerformanceSample{h[72]}
  r:=capacityForecast(id,&v,h,n)
  if !r.Warning||r.Status!="projected_threshold"||r.DaysToThreshold==nil||*r.DaysToThreshold<1.45||*r.DaysToThreshold>1.47||r.Observations!=73{t.Fatal(r)}
 })
}

package main

import (
 "testing"
 "time"
)

func TestResourceEvidenceIntegrity(t *testing.T) {
 n:=time.Date(2026,12,15,0,0,0,0,time.UTC)
 id:="00000000-0000-4000-8000-000000000001"
 at:=n.Add(-10*time.Minute)
 s:=PerformanceSnapshot{DeviceID:id,Source:sourceFixture,CollectedAt:n,Samples:[]PerformanceSample{{n.Add(-11*time.Minute),9000,9200,8000},{n.Add(-time.Minute),4000,6000,9700}}}
 sys:=&StoredReliability{Snapshot:ReliabilitySnapshot{DeviceID:id,Source:sourceFixture,CollectedAt:n,Events:[]ReliabilityEvent{{Provider:"Microsoft-Windows-Kernel-General",EventID:12,RecordID:1,At:at},{Provider:"Microsoft-Windows-Kernel-Power",EventID:41,RecordID:2,At:at}}},ReceivedAt:n}
 p:=&StoredPerformance{Snapshot:s,ReceivedAt:n}
 if r:=makePerformanceReport(id,p,sys,n);r.Status!="available"||len(r.PreBoot)!=1||len(r.PreBoot[0].Samples)!=1{t.Fatal(r)}
 if r:=capacityForecast(id,p,nil,n);!r.Warning||r.Status!="threshold_reached"{t.Fatal(r)}
 for _,tc:=range []struct{name string;mutate func(*PerformanceSnapshot)}{
  {"CPU overflow",func(s *PerformanceSnapshot){s.Samples[0].CPU=10001}},
  {"negative RAM",func(s *PerformanceSnapshot){s.Samples[0].RAM=-1}},
  {"disk overflow",func(s *PerformanceSnapshot){s.Samples[1].Disk=10001}},
  {"duplicate time",func(s *PerformanceSnapshot){s.Samples[1].At=s.Samples[0].At}},
  {"future sample",func(s *PerformanceSnapshot){s.Samples[1].At=n.Add(time.Second)}},
  {"outside window",func(s *PerformanceSnapshot){s.Samples[0].At=n.Add(-31*time.Minute)}},
  {"unsupported source",func(s *PerformanceSnapshot){s.Source="unknown"}},
  {"zero collection time",func(s *PerformanceSnapshot){s.CollectedAt=time.Time{}}},
  {"empty samples",func(s *PerformanceSnapshot){s.Samples=nil}},
 }{t.Run(tc.name,func(t *testing.T){
  v:=s;v.Samples=append([]PerformanceSample(nil),s.Samples...);tc.mutate(&v)
  p:=&StoredPerformance{Snapshot:v,ReceivedAt:n}
  report:=makePerformanceReport(id,p,sys,n)
  forecast:=capacityForecast(id,p,nil,n)
  if report.Status!="invalid_resource_evidence"||len(report.Samples)!=0||len(report.PreBoot)!=0||forecast.Status!="invalid_resource_evidence"||forecast.Warning||forecast.CurrentBP!=nil{t.Fatal(report,forecast)}
 })}
 // Valid stale samples remain descriptive, not current pre-boot evidence.
 if r:=makePerformanceReport(id,p,sys,n.Add(time.Hour));r.Status!="stale_or_future_snapshot"||len(r.Samples)!=2||len(r.PreBoot)!=0{t.Fatal(r)}
}

func TestResourceCorrelationIsolation(t *testing.T) {
 n:=time.Date(2026,12,15,0,0,0,0,time.UTC)
 id:="00000000-0000-4000-8000-000000000001"
 at:=n.Add(-10*time.Minute)
 p:=&StoredPerformance{Snapshot:PerformanceSnapshot{DeviceID:id,Source:performanceWindows,CollectedAt:n,Samples:[]PerformanceSample{{n.Add(-11*time.Minute),9000,9200,8000},{n.Add(-time.Minute),4000,6000,9700}}},ReceivedAt:n}
 base:=ReliabilitySnapshot{DeviceID:id,Source:sourceWindows,CollectedAt:n,Events:[]ReliabilityEvent{{Provider:"Microsoft-Windows-Kernel-General",EventID:12,RecordID:1,At:at},{Provider:"Microsoft-Windows-Kernel-Power",EventID:41,RecordID:2,At:at}}}
 if r:=makePerformanceReport(id,p,&StoredReliability{Snapshot:base,ReceivedAt:n},n);len(r.PreBoot)!=1{t.Fatal(r)}
 for _,tc:=range []struct{name string;mutate func(*ReliabilitySnapshot)}{
  {"unknown source",func(s *ReliabilitySnapshot){s.Source="unknown"}},
  {"unassigned failure",func(s *ReliabilitySnapshot){s.Events=append(s.Events,ReliabilityEvent{Provider:"Microsoft-Windows-Kernel-Power",EventID:41,RecordID:3,At:n.Add(-time.Hour)})}},
  {"duplicate identity",func(s *ReliabilitySnapshot){s.Events[1].RecordID=1}},
 }{t.Run(tc.name,func(t *testing.T){s:=base;s.Events=append([]ReliabilityEvent(nil),base.Events...);tc.mutate(&s);r:=makePerformanceReport(id,p,&StoredReliability{Snapshot:s,ReceivedAt:n},n);if r.Status!="available"||len(r.Samples)!=2||len(r.PreBoot)!=0{t.Fatal(r)}})}
}

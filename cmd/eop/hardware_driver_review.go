package main

import (
 "sort"
 "time"
)

const hardwarePressureThreshold=9000
const hardwarePressureGap=2*time.Minute
const hardwarePressureMinSpan=2*time.Minute
const hardwarePressureMinSamples=3

type HardwareDriverReview struct{
 Status string `json:"status"`
 Sources []HardwareDriverSource `json:"sources"`
 MissingEvidence []string `json:"missing_evidence"`
 Limitation string `json:"limitation"`
}
type HardwareDriverSource struct{
 SourceClass string `json:"source_class"`
 Inventory *InventorySnapshot `json:"inventory,omitempty"`
 DriverStatus string `json:"driver_status"`
 DriverChanges *DriverObservationInterval `json:"driver_changes,omitempty"`
 ResourcePressure []HardwarePressureRun `json:"resource_pressure"`
 BootContext []DriverBootContext `json:"boot_context"`
}
type DriverObservationInterval struct{
 PreviousAt,LatestAt time.Time
 Groups []DriverVersionGroup
 Limitation string
}
type DriverVersionGroup struct{
 INF string `json:"inf"`
 Added []string `json:"newly_observed_versions"`
 Removed []string `json:"no_longer_observed_versions"`
}
type DriverBootContext struct{
 At time.Time `json:"boot_observed_at"`
 BootRecords []uint64 `json:"boot_records"`
 Relation string `json:"relation"`
 Interpretation string `json:"interpretation"`
}
type HardwarePressureRun struct{
 Metric string `json:"metric"`
 From time.Time `json:"from"`
 To time.Time `json:"to"`
 Samples int `json:"samples"`
 PeakBP int `json:"peak_bp"`
 NextCheck string `json:"next_check"`
}

// Select only the most recent qualifying run per metric. A low sample or
// sampling gap splits runs; a single high reading never qualifies.
func hardwarePressureRuns(samples []PerformanceSample)[]HardwarePressureRun{
 out:=[]HardwarePressureRun{}
 for _,m:=range []struct{name,next string;value func(PerformanceSample)int}{
  {"cpu","Review workload and process attribution before changing CPU capacity.",func(s PerformanceSample)int{return s.CPU}},
  {"ram","Review memory commit, paging and workload; high use is not defective RAM.",func(s PerformanceSample)int{return s.RAM}},
  {"os_volume","Review approved storage cleanup and capacity; occupancy is not disk health or I/O latency.",func(s PerformanceSample)int{return s.Disk}},
 }{
  var current,best HardwarePressureRun
  retain:=func(){if current.Samples>=hardwarePressureMinSamples&&current.To.Sub(current.From)>=hardwarePressureMinSpan{best=current}}
  for _,s:=range samples{
   v:=m.value(s)
   if v<hardwarePressureThreshold{retain();current=HardwarePressureRun{};continue}
   if current.Samples>0&&(!s.At.After(current.To)||s.At.Sub(current.To)>hardwarePressureGap){retain();current=HardwarePressureRun{}}
   if current.Samples==0{current=HardwarePressureRun{Metric:m.name,From:s.At,NextCheck:m.next}}
   current.To=s.At;current.Samples++
   if v>current.PeakBP{current.PeakBP=v}
  }
  retain()
  if best.Samples>0{out=append(out,best)}
 }
 return out
}
func driverObservationGroups(r DriverReport)[]DriverVersionGroup{
 groups:=map[string]*DriverVersionGroup{}
 get:=func(inf string)*DriverVersionGroup{
  if groups[inf]==nil{groups[inf]=&DriverVersionGroup{INF:inf,Added:[]string{},Removed:[]string{}}}
  return groups[inf]
 }
 for _,v:=range r.Added{g:=get(v.INF);g.Added=append(g.Added,v.Version)}
 for _,v:=range r.Removed{g:=get(v.INF);g.Removed=append(g.Removed,v.Version)}
 out:=[]DriverVersionGroup{}
 for _,g:=range groups{sort.Strings(g.Added);sort.Strings(g.Removed);out=append(out,*g)}
 sort.Slice(out,func(i,j int)bool{return out[i].INF<out[j].INF})
 return out
}
func makeHardwareDriverReview(d Device,u UnifiedDiagnosticReport,now time.Time)*HardwareDriverReview{
 if d.Disabled{return nil}
 r:=&HardwareDriverReview{Status:"evidence_unavailable",Sources:[]HardwareDriverSource{},
  MissingEvidence:[]string{"Physical disk SMART/NVMe health and I/O latency","CPU/GPU thermal and power sensors","WHEA error details and authorized crash dump stack","Stable hardware and driver-to-device identity"},
  Limitation:"Read-only review of client-reported observations. High samples do not prove continuous pressure or hardware failure. Driver tuple differences do not establish installation time, upgrade, regression or a faulting component. No causal attribution or automated remediation."}
 coverage:=map[string]string{}
 for _,c:=range u.Coverage{coverage[c.Stream]=c.Status}
 for _,source:=range []string{"native","synthetic"}{
  x:=HardwareDriverSource{SourceClass:source,DriverStatus:"evidence_unavailable",ResourcePressure:[]HardwarePressureRun{},BootContext:[]DriverBootContext{}}
  eligible:=false
  if coverage["inventory"]==source&&d.Inventory!=nil{
   inventory:=d.Inventory.Snapshot
   x.Inventory=&inventory;eligible=true
  }
  if coverage["performance"]==source&&d.Performance!=nil{
   x.ResourcePressure=hardwarePressureRuns(d.Performance.Snapshot.Samples);eligible=true
  }
  if coverage["drivers"]==source&&d.Drivers!=nil{
   eligible=true
   dr:=makeDriverReport(d,now)
   x.DriverStatus=dr.ChangeStatus
   if dr.ChangeStatus=="tuple_difference_observed"&&dr.PreviousAt!=nil&&dr.Latest!=nil{
    x.DriverChanges=&DriverObservationInterval{PreviousAt:*dr.PreviousAt,LatestAt:dr.Latest.Snapshot.CollectedAt,Groups:driverObservationGroups(dr),Limitation:"Local INF grouping only; multiple versions can coexist. No inferred installation, removal or upgrade direction."}
    if u.RestartInvestigation!=nil&&u.RestartInvestigation.SourceClass==source&&len(u.RestartInvestigation.UnassignedRecords)==0{
     for _,b:=range u.RestartInvestigation.Boots{
      if b.Classification!="bugcheck_associated"&&b.Classification!="unclean_associated"{continue}
      v:=DriverBootContext{At:b.At,BootRecords:append([]uint64{},b.BootRecords...)}
      switch{
      case b.At.Before(x.DriverChanges.PreviousAt):
       v.Relation="boot_before_both_snapshots";v.Interpretation="Boot observation predates the comparison interval; these differences do not establish a prior driver change."
      case b.At.After(x.DriverChanges.LatestAt):
       v.Relation="difference_observed_before_boot";v.Interpretation="Different tuples were observed before this boot observation, not necessarily before failure onset."
      default:
       v.Relation="boot_within_or_at_interval";v.Interpretation="Observation interval overlaps the boot; change order cannot be established."
      }
      x.BootContext=append(x.BootContext,v)
     }
    }
   }
  }
  if eligible{
   if r.Status=="evidence_unavailable"{r.Status="eligible_context"}
   if x.DriverChanges!=nil||len(x.ResourcePressure)>0{r.Status="review_findings"}
   r.Sources=append(r.Sources,x)
  }
 }
 return r
}

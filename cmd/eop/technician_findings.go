package main

import (
 "time"

 "eop.local/s1lab/internal/restartknowledge"
)

// Legacy clients still submit the original four required fields. New clients
// may report one fixed finding category on record_action only.
type MaintenanceFindingRequest struct {
 MaintenanceRequest
 Finding *string `json:"finding,omitempty"`
}

func captureTechnicianFinding(d Device,t MaintenanceTask,kind string,now time.Time)*restartknowledge.TechnicianFinding{
 if d.Disabled{return nil}
 rule,source:=t.Opening.Rule,t.Opening.SourceClass
 stream:=restartknowledge.FindingStream(rule,kind)
 if stream==""{return nil}
 f:=&restartknowledge.TechnicianFinding{Kind:kind,Source:source}
 stamp:=func(at time.Time)*time.Time{v:=at.UTC();return &v}
 if stream!="gap"{
  q:=managementDeviceCoverage(d,now)
  f.Stream=stream
  records:=func(events []ReliabilityEvent,accept func(ReliabilityEvent)bool){
   rows:=orderedEvents(events)
   for i:=len(rows)-1;i>=0&&len(f.Records)<restartknowledge.FindingRecordLimit;i--{
    if accept(rows[i]){f.Records=append(f.Records,rows[i].RecordID)}
   }
  }
  switch stream{
  case "performance":
   if q[0]!=source||d.Performance==nil||len(d.Performance.Snapshot.Samples)==0{return nil}
   p:=d.Performance.Snapshot
   f.CollectedAt=stamp(p.CollectedAt);f.SampleAt=stamp(p.Samples[len(p.Samples)-1].At)
  case "system":
   if q[1]!=source||d.Reliability==nil{return nil}
   p:=d.Reliability.Snapshot;f.CollectedAt=stamp(p.CollectedAt)
   records(p.Events,func(e ReliabilityEvent)bool{switch eventKind(e.Provider,e.EventID){case "boot_marker","unclean_marker","unclean_shutdown_marker","bugcheck_marker","initiated_marker":return true};return false})
  case "application":
   if q[2]!=source||d.Application==nil{return nil}
   p:=d.Application.Snapshot;f.CollectedAt=stamp(p.CollectedAt)
   records(p.Events,func(e ReliabilityEvent)bool{return applicationKind(e.Provider,e.EventID)!=""})
  }
 }
 if !restartknowledge.ValidFinding(f,rule,source,"record_action",now){return nil}
 return f
}

package main

import (
 "time"
 "eop.local/s1lab/internal/hardwarecorrelation"
)

const hardwareMaintenanceLimit=6 // three rules, at most two source classes
func hardwareMaintenanceRule(code string)string{
 switch code{
 case "storage_provider_and_io_markers":return "HW-STORAGE"
 case "thermal_and_cpu_pressure":return "HW-THERMAL"
 case "whea_and_unexpected_boot":return "HW-WHEA"
 }
 return ""
}
func hardwareMaintenanceStream(rule,stream string)bool{
 switch rule{
 case "HW-STORAGE":return stream=="storage"||stream=="system"
 case "HW-THERMAL":return stream=="thermal"||stream=="performance"
 case "HW-WHEA":return stream=="system"
 }
 return false
}

// Invoked only in accepted v1 telemetry transactions. No side effects on
// report reads, no separate write, and no external action or notification.
func retainHardwareMaintenance(d Device,stream string,now time.Time)Device{
 if d.Disabled{return d}
 if stream!="storage"&&stream!="system"&&stream!="thermal"&&stream!="performance"{return d}
 report:=makeUnifiedDiagnostics(d,now).HardwareCorrelation
 if report==nil{return d}
 count:=0
 for _,t:=range d.MaintenanceTasks{if t.HardwareOpening!=nil{count++}}
 for _,f:=range report.Findings{
  rule:=hardwareMaintenanceRule(f.Code)
  if !hardwareMaintenanceStream(rule,stream){continue}
  if f.Source!="native"&&f.Source!="synthetic"{continue}
  duplicate:=false
  for _,t:=range d.MaintenanceTasks{if t.Opening.Rule==rule&&t.Opening.SourceClass==f.Source{duplicate=true;break}}
  if duplicate||count>=hardwareMaintenanceLimit||len(d.MaintenanceTasks)>=maintenanceTaskLimit+hardwareMaintenanceLimit{continue}
  start,end:=f.Evidence[0].At,f.Evidence[1].At
  if end.Before(start){start,end=end,start}
  // Record IDs and snapshot ordinals are different namespaces. Preserve
  // them in the typed pair, not in EarlyWarningSignal.Records.
  opening:=EarlyWarningSignal{Rule:rule,SourceClass:f.Source,At:end,WindowStart:start,Recent:2,Recommendation:f.NextCheck}
  evidence:=f
  d.MaintenanceTasks=append(append([]MaintenanceTask{},d.MaintenanceTasks...),MaintenanceTask{ID:uuid(),Opening:opening,HardwareOpening:&evidence,OpenedAt:now.UTC(),Stage:"proposed",History:[]MaintenanceEvent{}})
  count++
 }
 return d
}

func hardwareMaintenanceCurrent(t MaintenanceTask,r *hardwarecorrelation.Report)bool{
 if r==nil||t.HardwareOpening==nil{return false}
 for _,f:=range r.Findings{if hardwareMaintenanceRule(f.Code)==t.Opening.Rule&&f.Source==t.Opening.SourceClass{return true}}
 return false
}

func hardwareMaintenanceReassessment(d Device,t MaintenanceTask,now time.Time)string{
 if t.Stage!="awaiting_reassessment"{return "not_awaiting"}
 if d.Disabled||t.ActionAt==nil||t.ActionAt.IsZero()||t.ActionAt.After(now)||t.HardwareOpening==nil||hardwareMaintenanceRule(t.HardwareOpening.Code)!=t.Opening.Rule||t.HardwareOpening.Source!=t.Opening.SourceClass{return "evidence_unavailable"}
 at:=*t.ActionAt
 u:=makeUnifiedDiagnostics(d,now)
 source:=t.Opening.SourceClass
 fresh:=func(collected,received time.Time)bool{return collected.After(at)&&received.After(at)&&!collected.After(now)&&!received.After(now)}
 systemReady:=func()string{
  if d.Reliability==nil||u.HardwareEvents==nil||u.HardwareEvents.SourceClass!=source||u.HardwareEvents.Status=="evidence_unavailable"{return "evidence_unavailable"}
  s:=d.Reliability
  if !fresh(s.Snapshot.CollectedAt,s.ReceivedAt){return "awaiting_post_action_observation"}
  // Entire retained System window must be after action, including the
  // corrected-event group count used by the WHEA correlation rule.
  if s.Snapshot.CollectedAt.Sub(at)<=48*time.Hour{return "awaiting_post_action_window"}
  return ""
 }
 switch t.Opening.Rule{
 case "HW-STORAGE":
  s:=u.StorageHealth
  if s==nil||d.StorageHealth==nil||s.Status!="observations_available"||s.Truncated||hardwareSensorClass(s.Source,storageHealthSource)!=source{return "evidence_unavailable"}
  if !fresh(s.CollectedAt,d.StorageHealth.ReceivedAt){return "awaiting_post_action_observation"}
  if why:=systemReady();why!=""{return why}
 case "HW-THERMAL":
  s:=u.ThermalHealth
  if s==nil||d.ThermalHealth==nil||s.Status!="observations_available"||s.Truncated||hardwareSensorClass(s.Source,thermalSource)!=source||d.Performance==nil{return "evidence_unavailable"}
  eligible:=false
  for _,c:=range u.Coverage{if c.Stream=="performance"&&c.Status==source{eligible=true}}
  if !eligible{return "evidence_unavailable"}
  p:=d.Performance
  if !fresh(s.CollectedAt,d.ThermalHealth.ReceivedAt)||!fresh(p.Snapshot.CollectedAt,p.ReceivedAt){return "awaiting_post_action_observation"}
  // Require every retained sample to follow action; a run ending after
  // action may otherwise include pre-action pressure.
  if len(p.Snapshot.Samples)==0||!p.Snapshot.Samples[0].At.After(at){return "awaiting_post_action_window"}
 case "HW-WHEA":
  if why:=systemReady();why!=""{return why}
  b:=u.RestartInvestigation
  if b==nil||b.SourceClass!=source||len(b.UnassignedRecords)>0{return "insufficient_post_action_coverage"}
  for _,x:=range b.Boots{if x.Classification=="ambiguous_boot_anchors"||x.Classification=="conflicting_restart_evidence"{return "insufficient_post_action_coverage"}}
 default:return "evidence_unavailable"
 }
 if r:=u.HardwareCorrelation;r!=nil{
  for _,f:=range r.Findings{
   if hardwareMaintenanceRule(f.Code)==t.Opening.Rule&&f.Source==source&&f.Evidence[0].At.After(at)&&f.Evidence[1].At.After(at){return "signal_persists"}
  }
 }
 // A missing pair can reflect unsupported sensors, bounded log coverage
 // or closest-pair selection. Do not certify even a negative reassessment.
 return "insufficient_post_action_coverage"
}

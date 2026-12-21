package main

import (
 "sort"
 "time"
)

const hardwareEventWindow=24*time.Hour
const hardwareBootWindow=30*time.Minute

type HardwareEventReview struct {
 Status string `json:"status"`
 SourceClass string `json:"source_class"`
 Groups []HardwareEventGroup `json:"groups"`
 BootContext []HardwareEventBootContext `json:"boot_context"`
 Limitation string `json:"limitation"`
}
type HardwareEventGroup struct {
 Code string `json:"code"`
 Priority string `json:"review_priority"`
 Records []HardwareEventRecord `json:"records"`
 NextCheck string `json:"next_check"`
}
type HardwareEventRecord struct {
 Provider string `json:"provider"`
 EventID int `json:"event_id"`
 RecordID uint64 `json:"record_id"`
 At time.Time `json:"at"`
}
type HardwareEventBootContext struct {
 BootAt time.Time `json:"boot_observed_at"`
 BootRecords []uint64 `json:"boot_records"`
 EventRecord uint64 `json:"event_record_id"`
 GapSeconds int64 `json:"gap_seconds"`
}
func hardwareEventCode(e ReliabilityEvent)string {
 switch eventKind(e.Provider,e.EventID){
 case "hardware_error_marker":
  if e.EventID==18{return "whea_18_review"}
  return "whea_corrected_marker_review"
 case "storage_error_marker":
  if e.EventID==7{return "storage_device_error_review"}
  return "storage_io_review"
 }
 return ""
}
func makeHardwareEventReview(d Device,u UnifiedDiagnosticReport,now time.Time)*HardwareEventReview{
 if d.Disabled{return nil}
 r:=&HardwareEventReview{Status:"evidence_unavailable",SourceClass:"unknown",Groups:[]HardwareEventGroup{},BootContext:[]HardwareEventBootContext{},
  Limitation:"Selected System log markers only. Counts are records, not independent hardware faults. No physical sensor, SMART, WHEA payload, component identity or predicted failure time. Older agents may omit these event kinds; absence is not evidence of health. Temporal proximity to a boot is not failure onset or causation."}
 for _,c:=range u.Coverage{if c.Stream=="system"{r.SourceClass=c.Status;break}}
 if d.Reliability==nil||(r.SourceClass!="native"&&r.SourceClass!="synthetic"){return r}
 s:=d.Reliability.Snapshot
 if s.Truncated||s.CollectedAt.IsZero()||s.CollectedAt.After(now)||now.Sub(s.CollectedAt)>15*time.Minute{return r}
 groups:=map[string][]HardwareEventRecord{}
 seen:=map[uint64]bool{}
 for _,e:=range orderedEvents(s.Events){
  if e.At.Before(s.CollectedAt.Add(-hardwareEventWindow))||e.At.After(s.CollectedAt)||seen[e.RecordID]{continue}
  code:=hardwareEventCode(e)
  if code==""{continue}
  seen[e.RecordID]=true
  groups[code]=append(groups[code],HardwareEventRecord{e.Provider,e.EventID,e.RecordID,e.At})
 }
 r.Status="no_selected_markers_observed"
 for _,g:=range []struct{code,next string}{
  {"whea_18_review","Review authorized WHEA error details, firmware and independent hardware diagnostics; identify the affected component before remediation."},
  {"storage_device_error_review","Verify backups and review approved storage device and controller diagnostics."},
  {"whea_corrected_marker_review","Review repeated WHEA records, error-source details and firmware history; corrected events are not proof of impending failure."},
  {"storage_io_review","Review storage path, controller, workload and I/O evidence; retries and errors do not identify a failing physical disk."},
 }{
  records:=groups[g.code];if len(records)==0{continue}
  priority:="review"
  if g.code=="whea_18_review"||g.code=="storage_device_error_review"{priority="priority_review"}else if len(records)>=3{priority="repeated_marker_review"}
  r.Groups=append(r.Groups,HardwareEventGroup{g.code,priority,records,g.next})
  r.Status="review_markers_available"
 }
 // Only link to one eligible boot, and never arbitrarily select among
 // overlapping candidates. Ambiguous anchors and unmatched restart markers
 // suppress context rather than creating a misleading association.
 b:=u.RestartInvestigation
 if b==nil||b.SourceClass!=r.SourceClass||len(b.UnassignedRecords)>0{return r}
 for _,g:=range r.Groups{
  for _,e:=range g.Records{
   matches:=[]RestartBootDossier{}
   for _,boot:=range b.Boots{
    if boot.At.After(e.At)&&boot.At.Sub(e.At)<=hardwareBootWindow{matches=append(matches,boot)}
   }
   if len(matches)!=1{continue}
   boot:=matches[0]
   if len(boot.BootRecords)!=1||(boot.Classification!="bugcheck_associated"&&boot.Classification!="unclean_associated"){continue}
   r.BootContext=append(r.BootContext,HardwareEventBootContext{boot.At,append([]uint64{},boot.BootRecords...),e.RecordID,int64(boot.At.Sub(e.At)/time.Second)})
  }
 }
 sort.Slice(r.BootContext,func(i,j int)bool{
  a,b:=r.BootContext[i],r.BootContext[j]
  if a.BootAt.Equal(b.BootAt){return a.EventRecord<b.EventRecord}
  return a.BootAt.Before(b.BootAt)
 })
 return r
}

package main

import "eop.local/s1lab/internal/restartknowledge"

// UnifiedTemporalReport exposes a source-isolated review of the retained
// unexpected boot candidates, without assigning a cause or failure onset.
type UnifiedTemporalReport struct {
 SourceClass string `json:"source_class"`
 restartknowledge.TemporalTimeline
}

func makeTemporalEvidence(d Device,r *RestartInvestigationReport,q [6]string)*UnifiedTemporalReport{
 if d.Disabled{return nil}
 out:=&UnifiedTemporalReport{SourceClass:q[1],TemporalTimeline:restartknowledge.BuildTemporalTimeline(nil,nil,nil,false,false)}
 out.RecurringContext=nil
 out.Status="system_evidence_unavailable"
 if r==nil||(q[1]!="native"&&q[1]!="synthetic")||r.SourceClass!=q[1]||d.Reliability==nil{return out}
 if len(r.UnassignedRecords)>0||r.Status=="association_incomplete"{out.Status="association_unresolved";return out}
 if r.Status!="candidate_review"&&r.Status!="repeated_unexpected_candidates"{return out}
 boots:=[]restartknowledge.TimedRecord{}
 for _,b:=range r.Boots{
  if b.Classification=="ambiguous_boot_anchors"||b.Classification=="conflicting_restart_evidence"{out.Status="association_unresolved";return out}
  if b.Classification!="bugcheck_associated"&&b.Classification!="unclean_associated"{continue}
  if len(b.BootRecords)!=1{out.Status="association_unresolved";return out}
  boots=append(boots,restartknowledge.TimedRecord{At:b.At,Record:b.BootRecords[0]})
 }
 resourceEligible:=q[0]==q[1]&&d.Performance!=nil
 applicationEligible:=q[2]==q[1]&&d.Application!=nil
 samples:=[]restartknowledge.TimedResource{}
 apps:=[]restartknowledge.TimedRecord{}
 if resourceEligible{for _,s:=range d.Performance.Snapshot.Samples{samples=append(samples,restartknowledge.TimedResource{At:s.At,CPU:s.CPU,RAM:s.RAM})}}
 if applicationEligible{for _,e:=range d.Application.Snapshot.Events{if applicationKind(e.Provider,e.EventID)=="crash_marker"{apps=append(apps,restartknowledge.TimedRecord{At:e.At,Record:e.RecordID})}}}
 out.TemporalTimeline=restartknowledge.BuildTemporalTimeline(boots,apps,samples,resourceEligible,applicationEligible)
 return out
}

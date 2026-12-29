package main

import (
 "time"

 "eop.local/s1lab/internal/restartknowledge"
)

// Only the authorized lab knowledge report uses this bounded comparison.
// No raw peer identifiers, event records or history payload are returned.
func peerSignatureInput(d Device,id string,now time.Time)(restartknowledge.PeerSignatureInput,bool){
 out:=restartknowledge.PeerSignatureInput{Device:id}
 if d.Disabled||d.ID!=id||!uuidRE.MatchString(id)||d.Reliability==nil{return out,false}
 q:=managementDeviceCoverage(d,now)
 if q[1]!="native"&&q[1]!="synthetic"{return out,false}
 out.Source=q[1]
 report:=makeRestartInvestigation(d,UnifiedDiagnosticReport{Coverage:[]UnifiedDiagnosticCoverage{{Stream:"system",Status:q[1]}}},now)
 at:=d.Reliability.Snapshot.CollectedAt
 rows,ok:=restartBaselineRows(report,at.Add(-24*time.Hour-time.Nanosecond),at)
 if !ok{return out,false}
 for _,r:=range rows{out.Codes=append(out.Codes,r.Code)}
 out.Configuration=peerConfiguration(d,q,out.Source)
 // Count only reviewed assertions from a unique valid restart task. No
 // assumption is made that its findings concerned a current stop code.
 if len(d.MaintenanceTasks)>maintenanceTaskLimit{return out,true}
 var task *MaintenanceTask
 for i:=range d.MaintenanceTasks{
  t:=&d.MaintenanceTasks[i]
  if t.Opening.Rule!="EW-RESTART"||t.Opening.SourceClass!=out.Source{continue}
  if task!=nil{return out,true}
  task=t
 }
 if task==nil{return out,true}
 attempts,ok:=knowledgeAttempts(*task,now)
 if !ok{return out,true}
 out.HistoryAvailable=true
 for _,a:=range attempts{
  if a.Finding==nil{continue}
  out.ReviewedFinding=true
  if a.Outcome=="signal_persists"{out.PersistentFinding=true}
  if a.Finding.Kind=="evidence_gap_reported"{out.GapFinding=true}
 }
 return out,true
}

func makePeerSignatureReview(s State,id string,now time.Time)*restartknowledge.PeerSignatureReview{
 d,ok:=s.Devices[id]
 if !ok||d.Disabled{return nil}
 if len(s.Devices)>restartknowledge.PeerSignatureLimit{
  out:=restartknowledge.EmptyPeerSignatureReview("scan_limit_exceeded");return &out
 }
 target,ok:=peerSignatureInput(d,id,now)
 if !ok{out:=restartknowledge.EmptyPeerSignatureReview("target_evidence_unavailable");return &out}
 if len(target.Codes)==0{out:=restartknowledge.ComparePeerSignatures(target,nil,0);return &out}
 peers:=[]restartknowledge.PeerSignatureInput{}
 excluded:=0
 for pid,p:=range s.Devices{
  if pid==id{continue}
  row,ok:=peerSignatureInput(p,pid,now)
  if !ok{excluded++;continue}
  peers=append(peers,row)
 }
 out:=restartknowledge.ComparePeerSignatures(target,peers,excluded)
 return &out
}

// No driver INF tuple comparison: aliases are machine-local. The existing
// coverage gate checks each snapshot independently and matches the System source.
func peerConfiguration(d Device,q [6]string,source string)*restartknowledge.PeerConfiguration{
 out:=&restartknowledge.PeerConfiguration{}
 if d.Disabled||(source!="native"&&source!="synthetic"){return out}
 if q[3]==source&&d.Inventory!=nil{
  v:=d.Inventory.Snapshot
  out.Inventory=&restartknowledge.ResourceProfile{CPUs:v.VisibleLogicalCPUs,RAM:v.OSVisibleRAMBytes,Volume:v.OSVolumeCallerTotalBytes}
 }
 if q[5]==source&&d.Software!=nil{
  for _,v:=range d.Software.Snapshot.Software{out.Software=append(out.Software,restartknowledge.SoftwareRegistration{Name:v.Name,Publisher:v.Publisher,Version:v.Version})}
 }
 out.DriverAvailable=q[4]==source&&d.Drivers!=nil
 return out
}

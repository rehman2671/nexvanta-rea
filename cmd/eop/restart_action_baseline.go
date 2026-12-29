package main

import (
 "time"
 "eop.local/s1lab/internal/restartknowledge"
)

const restartBaselineLimit = restartknowledge.MaxSignatures

type RestartBaselineSignature = restartknowledge.Signature

type RestartActionBaseline struct {
 SourceClass string `json:"source_class"`
 CollectedAt time.Time `json:"collected_at"`
 ReceivedAt time.Time `json:"received_at"`
 Signatures []RestartBaselineSignature `json:"signatures"`
}

// Reuse the existing dossier, never derive a code from generic Event 41.
// An overflowing or inconsistent baseline is unavailable, not partial.
func restartBaselineRows(r *RestartInvestigationReport,after,before time.Time) ([]RestartBaselineSignature,bool) {
 out:=[]RestartBaselineSignature{}
 if r==nil||len(r.UnassignedRecords)!=0||(r.Status!="candidate_review"&&r.Status!="repeated_unexpected_candidates"){return out,false}
 candidates:=make([]restartknowledge.Candidate,0,len(r.Boots))
 for _,boot:=range r.Boots{
  c:=restartknowledge.Candidate{At:boot.At,Classification:boot.Classification,SignatureStatus:boot.SignatureStatus,BootRecords:boot.BootRecords}
  if len(boot.BootRecords)==1{
   for _,s:=range boot.Signatures{
    c.Signatures=append(c.Signatures,restartknowledge.Signature{Code:s.Code,BootRecord:boot.BootRecords[0],EvidenceRecords:s.RecordIDs})
   }
  }
  candidates=append(candidates,c)
 }
 return restartknowledge.SelectWindow(candidates,after,before)
}

func captureRestartActionBaseline(d Device,t MaintenanceTask,now time.Time)*RestartActionBaseline{
 if d.Disabled||d.Reliability==nil||t.Opening.Rule!="EW-RESTART"{return nil}
 q:=managementDeviceCoverage(d,now)
 if q[1]!=t.Opening.SourceClass||(q[1]!="native"&&q[1]!="synthetic"){return nil}
 r:=makeRestartInvestigation(d,UnifiedDiagnosticReport{Coverage:[]UnifiedDiagnosticCoverage{{Stream:"system",Status:q[1]}}},now)
 p:=d.Reliability
 rows,ok:=restartBaselineRows(r,p.Snapshot.CollectedAt.Add(-24*time.Hour-time.Nanosecond),p.Snapshot.CollectedAt)
 if !ok||len(rows)==0{return nil}
 b:=&RestartActionBaseline{SourceClass:q[1],CollectedAt:p.Snapshot.CollectedAt.UTC(),ReceivedAt:p.ReceivedAt.UTC(),Signatures:rows}
 if !validRestartActionBaseline(b,t.Opening.Rule,t.Opening.SourceClass,"record_action",now){return nil}
 return b
}

// A missing baseline is permitted for older state and unavailable capture.
// A supplied baseline must belong to the exact recorded action and source.
func validRestartActionBaseline(b *RestartActionBaseline,rule,source,action string,at time.Time)bool{
 if b==nil{return true}
 if rule!="EW-RESTART"||action!="record_action"||b.SourceClass!=source||(source!="native"&&source!="synthetic")||b.CollectedAt.IsZero()||b.ReceivedAt.IsZero()||b.CollectedAt.After(at)||b.ReceivedAt.After(at)||b.ReceivedAt.Before(b.CollectedAt)||len(b.Signatures)==0||len(b.Signatures)>restartBaselineLimit{return false}
 return restartknowledge.Valid(b.Signatures)
}

func compareRestartActionBaseline(d Device,r *RestartInvestigationReport,b *RestartActionBaseline,reviewed,now time.Time)(string,[]RestartBaselineSignature){
 empty:=[]RestartBaselineSignature{}
 if b==nil{return "baseline_unavailable",empty}
 if d.Disabled||r==nil||r.SourceClass!=b.SourceClass||d.Reliability==nil{return "comparison_unavailable",empty}
 p:=d.Reliability
 if p.Snapshot.DeviceID!=d.ID||managementDeviceCoverage(d,now)[1]!=b.SourceClass||reviewed.Before(b.ReceivedAt)||!p.Snapshot.CollectedAt.After(reviewed)||!p.ReceivedAt.After(reviewed)||p.Snapshot.CollectedAt.After(now)||p.ReceivedAt.After(now){return "comparison_unavailable",empty}
 rows,ok:=restartBaselineRows(r,reviewed,p.Snapshot.CollectedAt)
 if !ok{return "comparison_unavailable",empty}
 return restartknowledge.Compare(b.Signatures,rows)
}

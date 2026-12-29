package main

import (
 "time"

 "eop.local/s1lab/internal/restartknowledge"
)

// RestartMaintenanceContext links retained same-rule operator assertions to
// current boot observations. It never claims the historical action had the
// same stop code, that the action was executed, or that it repaired anything.
type RestartMaintenanceContext struct {
 Status string `json:"status"`
 TaskID string `json:"task_id,omitempty"`
 SourceClass string `json:"source_class"`
 Attempts []RestartMaintenanceAttempt `json:"attempts"`
 Feedback *restartknowledge.DiagnosticFeedback `json:"review_feedback,omitempty"`
 Limitation string `json:"limitation"`
}

type RestartMaintenanceAttempt struct {
 MaintenanceAttemptSummary
 Baseline *RestartActionBaseline `json:"signature_baseline,omitempty"`
 SignatureComparison string `json:"signature_comparison"`
 LaterSameCode []RestartBaselineSignature `json:"later_same_code_observations"`
 LaterBootRecords []uint64 `json:"later_unexpected_boot_records"`
}

func makeRestartMaintenanceContext(d Device,r *RestartInvestigationReport,now time.Time) *RestartMaintenanceContext {
 if d.Disabled||r==nil{return nil}
 out:=&RestartMaintenanceContext{
  Status:"history_not_available_in_input",
  SourceClass:r.SourceClass,
  Attempts:[]RestartMaintenanceAttempt{},
  Limitation:"Same endpoint, EW-RESTART warning rule and source only. New lab actions may retain a bounded stop-code baseline; older actions and unavailable evidence have no baseline. Numeric equality is not a shared cause. Operator-reported actions and outcomes are unverified. Later boot observations do not establish failure onset, recurrence of the same signature, action effectiveness or cause.",
 }
 if r.SourceClass!="native"&&r.SourceClass!="synthetic"{
  out.Status="source_unavailable";return out
 }
 if len(d.MaintenanceTasks)>maintenanceTaskLimit{out.Status="history_invalid";return out}
 var match *MaintenanceTask
 for i:=range d.MaintenanceTasks{
  t:=&d.MaintenanceTasks[i]
  if t.Opening.Rule!="EW-RESTART"||t.Opening.SourceClass!=r.SourceClass{continue}
  if match!=nil{out.Status="history_invalid";return out}
  match=t
 }
 if match==nil{return out}
 attempts,valid:=knowledgeAttempts(*match,now)
 if !valid{out.Status="history_invalid";return out}
 out.TaskID=match.ID
 out.Status="no_reviewed_attempt"
 var signals []EarlyWarningSignal
 if len(attempts)>0 {signals,_,_=earlyWarningSignals(d,now)}
 out.Feedback=makeReviewedFeedback(*match,attempts,signals,now)
 if len(attempts)==0{return out}
 out.Status="retained_rule_history"
 for _,a:=range attempts{
  item:=RestartMaintenanceAttempt{MaintenanceAttemptSummary:a,LaterBootRecords:[]uint64{},LaterSameCode:[]RestartBaselineSignature{},Baseline:match.History[a.ActionRevision-1].RestartBaseline}
  item.SignatureComparison,item.LaterSameCode=compareRestartActionBaseline(d,r,item.Baseline,a.ReviewedAt,now)
  // Only unambiguous boot candidates in the eligible current dossier.
  // Global unassigned markers suppress temporal comparisons entirely.
  if len(r.UnassignedRecords)==0&&(r.Status=="candidate_review"||r.Status=="repeated_unexpected_candidates"){
   for _,b:=range r.Boots{
    if len(b.BootRecords)!=1||!b.At.After(a.ReviewedAt)||b.At.After(now){continue}
    if b.Classification!="bugcheck_associated"&&b.Classification!="unclean_associated"{continue}
    item.LaterBootRecords=append(item.LaterBootRecords,b.BootRecords...)
   }
   item.LaterBootRecords=restartReviewRecords(item.LaterBootRecords)
  }
  out.Attempts=append(out.Attempts,item)
 }
 return out
}

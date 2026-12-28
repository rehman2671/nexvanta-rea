package main

import (
 "sort"
 "time"
)

// RestartInvestigationReport is an additive read-only dossier; it never
// changes warning thresholds, lifecycle, security state or root-cause claims.
type RestartInvestigationReport struct {
 Status string `json:"status"`
 SourceClass string `json:"source_class"`
 RootCause string `json:"root_cause"`
 Unexpected24h int `json:"unexpected_candidates_24h"`
 UnassignedRecords []uint64 `json:"unassigned_records"`
 Boots []RestartBootDossier `json:"boots"`
 SignatureKnowledgeVersion string `json:"signature_knowledge_version"`
 RepeatedSignatures []RestartSignaturePattern `json:"repeated_signatures"`
 RecurrenceIntervals []RestartRecurrenceInterval `json:"recurrence_intervals"`
 ReviewQueue []RestartReviewTask `json:"review_queue"`
 ReviewQueueTotal int `json:"review_queue_total"`
 ReviewQueueTruncated bool `json:"review_queue_truncated"`
 Progress RestartProgress `json:"investigation_progress"`
 CaseMatches RestartCaseMatchReport `json:"historical_case_matches"`
 History RestartHistoryComparison `json:"historical_interval_comparison"`
 Spacing RestartSpacingReview `json:"spacing_review"`
 EvidenceQuality RestartEvidenceQuality `json:"evidence_quality"`
 Recommendations []RestartRecommendation `json:"evidence_recommendations"`
 ReviewItems []RestartReviewItem `json:"review_items"`
 Summary RestartExecutiveSummary `json:"executive_summary"`
 Plan RestartInvestigationPlan `json:"investigation_plan"`
 MaintenanceContext *RestartMaintenanceContext `json:"maintenance_context,omitempty"`
 Limitation string `json:"limitation"`
}
type RestartBootDossier struct{
 At time.Time `json:"boot_observed_at"`
 Classification string `json:"classification"`
 BootRecords []uint64 `json:"boot_records"`
 UncleanRecords []uint64 `json:"unclean_records"`
 BugcheckRecords []uint64 `json:"bugcheck_records"`
 InitiatedRecords []uint64 `json:"initiated_records"`
 BugcheckCodes []uint32 `json:"reported_bugcheck_codes"`
 FailureMode string `json:"failure_mode_review"`
 SignatureStatus string `json:"signature_status"`
 Signatures []RestartSignatureReview `json:"signatures"`
 UpdateContext *RestartUpdateContext `json:"update_context,omitempty"`
 Context []UnifiedDiagnosticFinding `json:"context"`
 MissingEvidence []string `json:"missing_evidence"`
 NextCheck string `json:"next_check"`
}
func restartIntersects(a,b []uint64)bool{
 for _,x:=range a{for _,y:=range b{if x==y{return true}}}
 return false
}
func makeRestartInvestigation(d Device,u UnifiedDiagnosticReport,now time.Time)*RestartInvestigationReport{
 if d.Disabled{return nil}
 r:=&RestartInvestigationReport{Status:"evidence_unavailable",SourceClass:"unknown",RootCause:"unknown",Boots:[]RestartBootDossier{},UnassignedRecords:[]uint64{},SignatureKnowledgeVersion:restartSignatureVersion,RepeatedSignatures:[]RestartSignaturePattern{},RecurrenceIntervals:[]RestartRecurrenceInterval{},ReviewQueue:[]RestartReviewTask{},
  Limitation:"Bounded candidate associations, not confirmed reboot counts or root cause. Boot observation is not failure onset. Context is not causal evidence; no inference of security compromise, power failure or hardware fault. No automated remediation."}
 defer func(){r.Progress=makeRestartProgress(d,now);r.CaseMatches=matchRestartCases(d,r,now);collected:=time.Time{};if d.Reliability!=nil{collected=d.Reliability.Snapshot.CollectedAt};r.History=restartHistoryComparison(r,collected);r.Spacing=restartSpacingReview(r.History);r.EvidenceQuality=restartEvidenceQuality(r);r.Recommendations=restartRecommendations(r);r.ReviewItems=restartReviewItems(r);r.Summary=restartExecutiveSummary(r);r.Plan=restartInvestigationPlan(r)}()
 for _,c:=range u.Coverage{if c.Stream=="system"{r.SourceClass=c.Status;break}}
 if (r.SourceClass!="native"&&r.SourceClass!="synthetic")||d.Reliability==nil{return r}
 snapshot:=d.Reliability.Snapshot
 c:=correlateBoots(snapshot.Events,snapshot.CollectedAt,now,snapshot.Truncated)
 r.UnassignedRecords=append(r.UnassignedRecords,c.Unassigned...)
 if c.Status!="candidate_associations"{r.Status=c.Status;return r}
 r.Status="candidate_review"
 r.Unexpected24h=c.Unexpected24h
 if len(c.Unassigned)>0{r.Status="association_incomplete"}else if c.RepeatedPattern{r.Status="repeated_unexpected_candidates"}
 for _,boot:=range c.Candidates{
  if boot.At.Before(snapshot.CollectedAt.Add(-24*time.Hour))||boot.At.After(snapshot.CollectedAt){continue}
  x:=RestartBootDossier{At:boot.At,Classification:boot.Classification,BootRecords:boot.BootRecords,UncleanRecords:boot.UncleanRecords,BugcheckRecords:boot.BugcheckRecords,InitiatedRecords:boot.InitiatedRecords,
   BugcheckCodes:[]uint32{},Context:[]UnifiedDiagnosticFinding{},MissingEvidence:[]string{"Independent boot identity and failure onset"},
   FailureMode:"No uniquely supported failure mode.",NextCheck:"Review boot boundaries and authorized system logs."}
  switch boot.Classification{
  case "bugcheck_associated":
   x.FailureMode="OS bugcheck marker associated with this boot candidate; failing component unknown."
   x.MissingEvidence=append(x.MissingEvidence,"Authorized crash dump metadata and stack evidence","Driver and hardware failure timeline")
   x.NextCheck="Compare reported bugcheck codes with authorized dump analysis; verify driver and hardware evidence."
  case "unclean_associated":
   x.FailureMode="Unclean shutdown marker associated; power loss, forced reset and crash remain alternatives."
   x.MissingEvidence=append(x.MissingEvidence,"Independent power, UPS and thermal logs","Authorized crash evidence")
   x.NextCheck="Check power and thermal evidence and whether a crash dump was created."
  case "restart_intent_observed":
   x.FailureMode="Restart intent observed; successful planned restart not established."
   x.MissingEvidence=append(x.MissingEvidence,"Approved maintenance and restart completion record")
   x.NextCheck="Compare restart intent with authorized maintenance records."
  case "conflicting_restart_evidence","ambiguous_boot_anchors":
   x.FailureMode="Conflicting or ambiguous evidence; do not classify this as an unexpected restart."
   x.NextCheck="Resolve conflicting markers and boot identity before drawing conclusions."
  }
  // Only unambiguous candidate associations get boot-specific context.
  if boot.Classification=="bugcheck_associated"||boot.Classification=="unclean_associated"{
   codes:=map[uint32]bool{}
   for _,e:=range snapshot.Events{
    if e.Bugcheck!=nil&&*e.Bugcheck!=0&&restartIntersects([]uint64{e.RecordID},boot.BugcheckRecords){codes[*e.Bugcheck]=true}
   }
   for v:=range codes{x.BugcheckCodes=append(x.BugcheckCodes,v)}
   sort.Slice(x.BugcheckCodes,func(i,j int)bool{return x.BugcheckCodes[i]<x.BugcheckCodes[j]})
   for _,f:=range u.Findings{
    if f.SourceClass!=r.SourceClass{continue}
    // Only direct boot anchor matching for resource observations; never
    // attach global driver/software differences or unrelated application events.
    if f.Code=="resource_pressure_before_boot_observation"&&restartIntersects(f.SystemRecords,boot.BootRecords){
     x.Context=append(x.Context,f)
    }
   }
  }
  x.SignatureStatus,x.Signatures=reviewRestartSignatures(x,snapshot.Events)
 r.Boots=append(r.Boots,x)
 }
 enrichRestartPatterns(r,d.Reliability,now)
 r.RecurrenceIntervals=restartRecurrenceIntervals(r)
 tasks:=collectRestartReviewTasks(r)
 r.ReviewQueueTotal=len(tasks)
 r.ReviewQueueTruncated=r.ReviewQueueTotal>restartReviewLimit
 r.ReviewQueue=buildRestartReviewQueue(r)
 return r
}

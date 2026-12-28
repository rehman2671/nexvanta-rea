package main

// RestartExecutiveSummary is a read-only projection of the existing dossier.
// Its review order is inherited; it does not establish severity or causation.
type RestartExecutiveSummary struct {
 Version string `json:"version"`
 Status string `json:"status"`
 SourceClass string `json:"source_class"`
 EvidenceStatus string `json:"evidence_status"`
 RootCauseStatus string `json:"root_cause_status"`
 BootRecordCount int `json:"observed_boot_record_count"`
 SignatureRecordCount int `json:"reported_signature_record_count"`
 ConflictRecords []uint64 `json:"conflicting_records"`
 UnassignedRecords []uint64 `json:"unassigned_records"`
 UnverifiedChecks []string `json:"unverified_checks"`
 HistoryStatus string `json:"history_status"`
 SpacingStatus string `json:"spacing_status"`
 Items []RestartSummaryItem `json:"review_items"`
 Limitation string `json:"limitation"`
}

type RestartSummaryItem struct {
 Code uint32 `json:"reported_bugcheck_code"`
 IntervalCount int `json:"interval_count"`
 BootRecords []uint64 `json:"boot_records"`
 SignatureRecords []uint64 `json:"signature_records"`
 SpacingStatus string `json:"spacing_status"`
 NextCheck string `json:"next_check"`
 RequestedEvidence []string `json:"requested_evidence"`
}

func restartExecutiveSummary(r *RestartInvestigationReport) RestartExecutiveSummary {
 s:=RestartExecutiveSummary{Version:"restart-summary.1",Status:"evidence_unavailable",SourceClass:"unknown",EvidenceStatus:"evidence_unavailable",RootCauseStatus:"unverified",ConflictRecords:[]uint64{},UnassignedRecords:[]uint64{},UnverifiedChecks:[]string{},HistoryStatus:"not_assessed",SpacingStatus:"not_assessed",Items:[]RestartSummaryItem{},Limitation:"Summary of bounded observations and unverified evidence checks; counts are record counts, not confirmed restarts. Review order and spacing do not establish cause, severity, failure rate or prediction. No automatic action."}
 if r==nil{return s}
 q:=r.EvidenceQuality
 s.SourceClass=r.SourceClass
 if (r.SourceClass!="native"&&r.SourceClass!="synthetic")||q.SourceClass!=r.SourceClass{return s}
 if r.Status!="candidate_review"&&r.Status!="repeated_unexpected_candidates"&&r.Status!="association_incomplete"{return s}
 s.EvidenceStatus=q.Status
 s.BootRecordCount=len(q.BootRecords)
 s.SignatureRecordCount=len(q.SignatureRecords)
 s.ConflictRecords=append(s.ConflictRecords,q.ConflictRecords...)
 s.UnassignedRecords=append(s.UnassignedRecords,q.UnassignedRecords...)
 s.UnverifiedChecks=append(s.UnverifiedChecks,q.UnverifiedChecks...)
 // Withhold consolidated review rows when global evidence is incomplete or
 // conflicting. Detailed dossier sections remain available for investigation.
 if r.Status=="association_incomplete"||len(r.UnassignedRecords)>0||len(q.UnassignedRecords)>0||q.Status=="association_incomplete"{s.Status="association_incomplete";return s}
 if len(q.ConflictRecords)>0||q.Status=="conflicting_observations"{s.Status="conflicting_observations";return s}
 if q.Status=="no_eligible_boot_observations"{s.Status=q.Status;return s}
 if q.Status!="bounded_observations"||len(q.BootRecords)==0{return s}
 s.Status="observations_without_recurrence_review"
 s.HistoryStatus=r.History.Status
 s.SpacingStatus=r.Spacing.Status
 recommendations:=map[uint32]RestartRecommendation{}
 for _,v:=range r.Recommendations{recommendations[v.Code]=v}
 spacing:=map[uint32]string{}
 for _,v:=range r.Spacing.Items{spacing[v.Code]=v.Status}
 for _,v:=range r.ReviewItems{
  if v.Code==0||v.IntervalCount<1||len(v.BootRecords)<2||len(v.SignatureRecords)<2{continue}
  item:=RestartSummaryItem{Code:v.Code,IntervalCount:v.IntervalCount,BootRecords:append([]uint64(nil),v.BootRecords...),SignatureRecords:append([]uint64(nil),v.SignatureRecords...),SpacingStatus:"not_assessed",NextCheck:v.NextCheck,RequestedEvidence:[]string{}}
  if value,ok:=spacing[v.Code];ok{item.SpacingStatus=value}
  if rec,ok:=recommendations[v.Code];ok{item.RequestedEvidence=append(item.RequestedEvidence,rec.RequestedEvidence...)}
  s.Items=append(s.Items,item)
 }
 if len(s.Items)>0{s.Status="bounded_recurrence_review"}
 return s
}

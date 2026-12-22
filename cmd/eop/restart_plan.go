package main

// RestartInvestigationPlan is a read-only checklist, not an execution queue.
type RestartInvestigationPlan struct {
 Status string `json:"status"`
 EvidenceChecks []string `json:"unverified_evidence_checks"`
 Items []RestartPlanItem `json:"items"`
 Limitation string `json:"limitation"`
}
type RestartPlanItem struct {
 Code uint32 `json:"reported_bugcheck_code"`
 BootRecords []uint64 `json:"boot_records"`
 SignatureRecords []uint64 `json:"signature_records"`
 CurrentChecks []string `json:"current_evidence_checks"`
 NextCheck string `json:"next_check"`
 HistoricalChecks []RestartHistoricalCheck `json:"historical_evidence_checks"`
}

func restartInvestigationPlan(r *RestartInvestigationReport) RestartInvestigationPlan {
 p:=RestartInvestigationPlan{Status:"evidence_unavailable",EvidenceChecks:[]string{},Items:[]RestartPlanItem{},Limitation:"Read-only investigation checklist. Checks are unverified evidence requests, not completed tasks, repair instructions, severity, or causal claims. No automatic action."}
 if r==nil{return p}
 s:=r.Summary
 if (r.SourceClass!="native"&&r.SourceClass!="synthetic")||s.SourceClass!=r.SourceClass{return p}
 switch s.Status {
 case "association_incomplete","conflicting_observations","no_eligible_boot_observations","observations_without_recurrence_review","bounded_recurrence_review":
 default:return p
 }
 unique:=func(values []string)[]string{out:=[]string{};seen:=map[string]bool{};for _,v:=range values{if v!=""&&!seen[v]{out=append(out,v);seen[v]=true}};return out}
 p.EvidenceChecks=unique(s.UnverifiedChecks)
 p.Status="evidence_review_only"
 if s.Status!="bounded_recurrence_review"||len(s.ConflictRecords)>0||len(s.UnassignedRecords)>0||len(r.UnassignedRecords)>0{return p}
 sameIDs:=func(a,b []uint64)bool{if len(a)!=len(b){return false};for i,id:=range a{if id!=b[i]{return false}};return true}
 currentCounts:=map[uint32]int{};historyCounts:=map[uint32]int{};history:=map[uint32]RestartCaseMatch{}
 for _,v:=range s.Items{currentCounts[v.Code]++}
 if r.CaseMatches.Status=="historical_matches_for_review"{for _,v:=range r.CaseMatches.Items{historyCounts[v.Code]++;history[v.Code]=v}}
 for _,v:=range s.Items{
  if v.Code==0||currentCounts[v.Code]!=1||v.IntervalCount<1||len(v.BootRecords)<2||len(v.SignatureRecords)<2{continue}
  row:=RestartPlanItem{Code:v.Code,BootRecords:append([]uint64(nil),v.BootRecords...),SignatureRecords:append([]uint64(nil),v.SignatureRecords...),CurrentChecks:unique(v.RequestedEvidence),NextCheck:v.NextCheck,HistoricalChecks:[]RestartHistoricalCheck{}}
  if h,ok:=history[v.Code];ok&&historyCounts[v.Code]==1&&sameIDs(h.CurrentBootRecords,v.BootRecords)&&sameIDs(h.CurrentSignatureRecords,v.SignatureRecords){row.HistoricalChecks=restartHistoricalChecks(h.MatchingCases,h.Outcomes)}
  p.Items=append(p.Items,row)
 }
 if len(p.Items)>0{p.Status="bounded_investigation_plan"}
 return p
}

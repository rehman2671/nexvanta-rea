package restartknowledge

import "time"

// FindingReviewInput joins a reported finding to its validated reviewed action.
// A finding describes an assertion, not an independently verified inspection.
type FindingReviewInput struct {
 Attempt ReviewedAttempt
 Finding *TechnicianFinding
}

type FindingOutcome struct {
 Kind string `json:"kind"`
 Reviewed int `json:"reviewed"`
 Persistent int `json:"persistent"`
 QuietUnverified int `json:"quiet_unverified"`
 Inconclusive int `json:"inconclusive"`
 LatestRevision int `json:"latest_action_revision"`
 FollowUp string `json:"follow_up"`
}

type FindingReview struct {
 Status string `json:"status"`
 Reviewed int `json:"reviewed"`
 WithFinding int `json:"with_finding"`
 WithoutFinding int `json:"without_finding"`
 Categories []FindingOutcome `json:"categories"`
 Limitation string `json:"limitation"`
}

// ReviewFindings is scoped to a single endpoint/rule/source by its caller.
// Counts are reviewed actions, not distinct evidence or measured efficacy.
func ReviewFindings(enabled bool, rule, source string, rows []FindingReviewInput, now time.Time) FindingReview {
 out:=FindingReview{Status:"invalid_history",Categories:[]FindingOutcome{},Limitation:"Operator-reported finding categories and reviewed rule outcomes only. Repeated categories may reuse evidence. Counts are not independent failures, confirmed inspections, successful repairs or treatment recommendations."}
 if !enabled{out.Status="disabled_history_only";return out}
 if FindingStream(rule,"evidence_gap_reported")==""||(source!="native"&&source!="synthetic")||len(rows)>32||now.IsZero(){return out}
 attempts:=make([]ReviewedAttempt,0,len(rows))
 for _,r:=range rows{
  attempts=append(attempts,r.Attempt)
  if !ValidFinding(r.Finding,rule,source,"record_action",r.Attempt.ActionAt){return out}
 }
 if ReviewFeedback(true,attempts,nil,now).Status=="invalid_history"{return out}
 groups:=map[string]FindingOutcome{}
 for _,r:=range rows{
  if r.Finding==nil{out.WithoutFinding++;continue}
  out.WithFinding++
  k:=r.Finding.Kind;g:=groups[k];g.Kind=k;g.Reviewed++;g.LatestRevision=r.Attempt.Revision
  switch r.Attempt.Outcome{case "signal_persists":g.Persistent++;case "no_current_signal_unverified":g.QuietUnverified++;default:g.Inconclusive++}
  groups[k]=g
 }
 out.Reviewed=len(rows);out.Status="no_reported_findings"
 if out.Reviewed==0{out.Status="no_reviewed_attempt"}
 for _,k:=range []string{"evidence_gap_reported","restart_evidence_reviewed","resource_evidence_reviewed","application_evidence_reviewed"}{
  g,ok:=groups[k];if !ok{continue}
  switch{
  case k=="evidence_gap_reported":g.FollowUp="Review the previously reported evidence gap and obtain eligible evidence if still missing."
  case g.Persistent>0:g.FollowUp="Compare previously reported finding context with current evidence before repeating maintenance."
  case g.Inconclusive>0:g.FollowUp="Review missing post-action evidence before interpreting these reported findings."
  default:g.FollowUp="Review the earlier unverified no-signal outcome and its coverage; do not infer resolution."
  }
  out.Categories=append(out.Categories,g)
 }
 if out.WithFinding>0{out.Status="review_available"}
 return out
}

package restartknowledge

import "time"

const FeedbackLimit = 8

type ReviewedAttempt struct {
 Revision int
 ActionAt time.Time
 ReviewedAt time.Time
 Disposition string
 Outcome string
}

type DispositionFeedback struct {
 Disposition string `json:"disposition"`
 Reviewed int `json:"reviewed"`
 Persistent int `json:"persistent"`
 QuietUnverified int `json:"quiet_unverified"`
 Inconclusive int `json:"inconclusive"`
}

type FeedbackCheck struct {
 Kind string `json:"kind"`
 Revision int `json:"action_revision"`
 Check string `json:"check"`
}

type DiagnosticFeedback struct {
 Status string `json:"status"`
 Reviewed int `json:"reviewed"`
 Dispositions []DispositionFeedback `json:"dispositions"`
 Findings *FindingReview `json:"finding_review,omitempty"`
 Total int `json:"total_checks"`
 Truncated bool `json:"truncated"`
 Checks []FeedbackCheck `json:"checks"`
 Limitation string `json:"limitation"`
}

// ReviewFeedback consumes validated reviewed actions from one endpoint, rule
// and source. A currentSignal is the timestamp of a qualifying same-scope
// warning, not the time a report was opened or a technician's assertion.
func ReviewFeedback(enabled bool, attempts []ReviewedAttempt, currentSignal *time.Time, now time.Time) DiagnosticFeedback {
 out:=DiagnosticFeedback{Status:"invalid_history",Dispositions:[]DispositionFeedback{},Checks:[]FeedbackCheck{},Limitation:"Retained operator-reported actions and rule outcomes only. Counts are not effectiveness rates. A later warning is not a proven recurrence, shared cause, or verified repair. No automatic action or model training."}
 if !enabled{out.Status="disabled_history_only";return out}
 if now.IsZero()||len(attempts)>32||(currentSignal!=nil&&(currentSignal.IsZero()||currentSignal.After(now))){return out}
 labels:=[]string{"inspection_reported","maintenance_attempt_reported","investigation_inconclusive"}
 groups:=map[string]DispositionFeedback{}
 prevRevision:=0
 var previousReview time.Time
 for _,a:=range attempts{
  if a.Revision<1||a.Revision>32||a.Revision<=prevRevision||a.ActionAt.IsZero()||a.ReviewedAt.IsZero()||a.ActionAt.Before(previousReview)||a.ReviewedAt.Before(a.ActionAt)||a.ReviewedAt.After(now){return out}
  switch a.Disposition{case "inspection_reported","maintenance_attempt_reported","investigation_inconclusive":default:return out}
  g:=groups[a.Disposition];g.Disposition=a.Disposition;g.Reviewed++
  switch a.Outcome{
  case "signal_persists":g.Persistent++
  case "no_current_signal_unverified":g.QuietUnverified++
  case "evidence_unavailable","awaiting_post_action_observation","awaiting_post_action_window","insufficient_post_action_coverage":g.Inconclusive++
  default:return out
  }
  groups[a.Disposition]=g;prevRevision=a.Revision;previousReview=a.ReviewedAt
 }
 out.Reviewed=len(attempts)
 if out.Reviewed==0{out.Status="no_reviewed_attempt";return out}
 for _,label:=range labels{if g,ok:=groups[label];ok{out.Dispositions=append(out.Dispositions,g)}}
 var lanes [3][]FeedbackCheck
 for i:=len(attempts)-1;i>=0;i--{
  a:=attempts[i]
  c:=FeedbackCheck{Revision:a.Revision}
  switch a.Outcome{
  case "no_current_signal_unverified":
   if currentSignal!=nil&&currentSignal.After(a.ReviewedAt){c.Kind="later_signal_after_quiet";c.Check="Compare the later qualifying warning with the earlier unverified no-signal review and its coverage.";lanes[0]=append(lanes[0],c)}
  case "signal_persists":c.Kind="persistent_after_reported_action";c.Check="Review the reported action and persistent evidence before repeating maintenance.";lanes[1]=append(lanes[1],c)
  default:c.Kind="inconclusive_review";c.Check="Obtain eligible post-action evidence before interpreting the reported outcome.";lanes[2]=append(lanes[2],c)
  }
 }
 for _,lane:=range lanes{out.Checks=append(out.Checks,lane...)}
 out.Total=len(out.Checks);out.Status="review_available"
 if out.Total==0{out.Status="no_additional_checks"}
 if out.Total>FeedbackLimit{out.Truncated=true;out.Checks=out.Checks[:FeedbackLimit]}
 return out
}

package main

// RestartRecoveryDecision is an advisory evidence request, not a lifecycle action.
type RestartRecoveryDecision struct {
 Code string `json:"code"`
 Request string `json:"requested_review"`
 ActionRevision int `json:"action_revision,omitempty"`
 RecurrenceRecord uint64 `json:"recurrence_record_id,omitempty"`
}

func restartRecoveryDecision(row RestartProgressItem) RestartRecoveryDecision {
 d:=RestartRecoveryDecision{Code:"not_applicable",Request:"Use the current investigation stage review."}
 if row.Stage!="awaiting_verification" {return d}
 d=RestartRecoveryDecision{Code:"validate_recovery_evidence",Request:"Validate the reported action identity and retained observations before interpreting recovery."}
 if row.LastActionRevision<=0||row.LastActionRevision!=row.Revision||row.UpdatedAt.IsZero(){return d}
 d.ActionRevision=row.LastActionRevision
 r:=row.Recovery
 if r.Verified{return d}
 switch r.Status {
 case "awaiting_observations":
  if r.Freshness!="unknown"||r.LastReceived!=nil||r.Samples!=0||r.RecurrenceRecord!=0{return d}
  d.Code="collect_post_action_observations";d.Request="Obtain authorized post-action system observations before assessing recovery."
 case "selected_failure_observed":
  if r.RecurrenceRecord==0||r.LastReceived==nil||!r.LastReceived.After(row.UpdatedAt)||r.Samples!=0||(r.Freshness!="within_receipt_window"&&r.Freshness!="stale"){return d}
  d.Code="review_subsequent_failure";d.Request="Review the retained failure record and independent evidence; consider further investigation through the authorized lifecycle."
  if r.Freshness=="stale"{d.Request+=" Obtain fresh observations for current context."}
  d.RecurrenceRecord=r.RecurrenceRecord
 case "observing","quiet_window_recorded_unverified","insufficient_evidence","stale_observations":
  if r.LastReceived==nil||!r.LastReceived.After(row.UpdatedAt)||r.RecurrenceRecord!=0||r.Samples<0||r.Samples>recoveryMinSamples{return d}
  if r.Status=="stale_observations"{
   if r.Freshness!="stale"{return d}
   d.Code="refresh_observations";d.Request="Obtain fresh authorized observations; stale evidence does not establish current recovery."
   return d
  }
  if r.Freshness!="within_receipt_window"{return d}
  switch r.Status {
  case "observing":
   if r.Samples==0{return d}
   d.Code="continue_observation";d.Request="Continue authorized observations until the existing coverage requirements are met."
  case "quiet_window_recorded_unverified":
   if r.Samples!=recoveryMinSamples{return d}
   d.Code="review_independent_recovery_evidence";d.Request="Review independent recovery evidence and observation coverage; a quiet window is not a verified repair."
  case "insufficient_evidence":
   if r.Samples!=0{return d}
   d.Code="resolve_observation_gaps";d.Request="Review source, timing and coverage gaps before gathering additional authorized observations."
  }
 }
 return d
}

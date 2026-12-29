package restartknowledge

// CurrentReviewCheck describes a current rule observation, not a diagnosis.
type CurrentReviewCheck struct {
 Kind string `json:"kind"`
 Check string `json:"check"`
}

// CurrentReview uses only validated management incident state. No historical
// outcome can override a missing or stale current evaluation.
func CurrentReview(enabled, present bool, state, observation, reassessment string) CurrentReviewCheck {
 if !enabled { return CurrentReviewCheck{"disabled_history_only", "Current assessment is suppressed for a disabled endpoint."} }
 if !present { return CurrentReviewCheck{"incident_not_retained", "Obtain authorized current evidence; missing incident history is not proof of health."} }
 if state!="evaluated_recently" || observation=="unavailable" || observation=="evidence_unavailable" {
  return CurrentReviewCheck{"current_evidence_unavailable", "Obtain a fresh eligible evaluation before interpreting current restart evidence."}
 }
 switch reassessment {
 case "awaiting_post_action_evidence", "awaiting_post_action_window", "awaiting_new_evaluation", "insufficient_post_action_coverage", "evaluation_unavailable", "evidence_unavailable", "legacy_baseline_unavailable":
  return CurrentReviewCheck{"reassessment_incomplete", "Review the missing baseline or post-action observation coverage before interpreting maintenance effectiveness."}
 }
 switch observation {
 case "present_at_evaluation": return CurrentReviewCheck{"review_current_signal", "Review authorized current boot and crash evidence alongside historical actions; root cause remains unknown."}
 case "no_signal_at_evaluation_unverified": return CurrentReviewCheck{"no_current_signal_unverified", "Review observation coverage; absence of a current warning is not a verified repair."}
 default: return CurrentReviewCheck{"current_evidence_unavailable", "Obtain a fresh eligible evaluation before interpreting current restart evidence."}
 }
}

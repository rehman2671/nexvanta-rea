package restartknowledge

import "testing"

func TestCurrentReview(t *testing.T) {
 for _, tc := range []struct {
  name string
  enabled, present bool
  state, observation, reassessment, want string
 }{
  {"disabled",false,true,"evaluated_recently","present_at_evaluation","not_requested","disabled_history_only"},
  {"missing",true,false,"","","","incident_not_retained"},
  {"stale",true,true,"report_stale","present_at_evaluation","not_requested","current_evidence_unavailable"},
  {"unavailable",true,true,"evaluated_recently","evidence_unavailable","not_requested","current_evidence_unavailable"},
  {"waiting",true,true,"evaluated_recently","present_at_evaluation","awaiting_post_action_window","reassessment_incomplete"},
  {"present",true,true,"evaluated_recently","present_at_evaluation","signal_persists","review_current_signal"},
  {"quiet",true,true,"evaluated_recently","no_signal_at_evaluation_unverified","no_current_signal_unverified","no_current_signal_unverified"},
  {"unknown",true,true,"evaluated_recently","unknown","not_requested","current_evidence_unavailable"},
 } {t.Run(tc.name,func(t *testing.T){r:=CurrentReview(tc.enabled,tc.present,tc.state,tc.observation,tc.reassessment);if r.Kind!=tc.want||r.Check==""{t.Fatal(r)}})}
}

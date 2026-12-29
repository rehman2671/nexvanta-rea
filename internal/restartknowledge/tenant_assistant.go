package restartknowledge

// Fixed question IDs are safe to include in read-only navigation URLs.
func ValidTenantQuestion(q string) bool {
 switch q {case "why-restart", "maintenance-history", "next-checks":return true};return false
}

type TenantAnswer struct {
 Question string
 Status string
 Answer string
 Checks []string
}

// AnswerTenantRestart uses validated, same-snapshot rule evidence only.
// The input kinds are allowlisted; no raw event or arbitrary text is echoed.
func AnswerTenantRestart(q string, enabled bool, current, history string, kinds []string) TenantAnswer {
 out:=TenantAnswer{Question:q,Status:"unsupported_question",Checks:[]string{}}
 if !ValidTenantQuestion(q){out.Question="";out.Answer="Select a supported question.";return out}
 if !enabled{out.Status="disabled_history_only";out.Answer="Endpoint disabled. Current assessment and troubleshooting recommendations are suppressed.";return out}
 out.Status="evidence_unavailable"
 var currentText,check string
 switch current {
 case "review_current_signal":currentText="A restart warning was present at the retained evaluation. Root cause remains unknown.";check="Review authorized boot and crash evidence."
 case "no_current_signal_unverified":currentText="No qualifying restart warning was observed at the retained evaluation. This is not a verified repair.";check="Review observation coverage."
 case "reassessment_incomplete":currentText="Maintenance reassessment is incomplete. Repair effectiveness is unknown.";check="Obtain eligible baseline or post-action coverage."
 case "current_evidence_unavailable","incident_not_retained":currentText="Eligible current restart evidence is unavailable. Root cause remains unknown.";check="Obtain a fresh authorized evaluation."
 default:out.Answer="Current evidence state is invalid or unavailable.";return out
 }
 if q=="why-restart"{out.Answer=currentText;out.Checks=append(out.Checks,check);if current=="review_current_signal"||current=="no_current_signal_unverified"{out.Status="answered"};return out}
 seen:=map[string]bool{}
 if len(kinds)>8 {out.Answer="Historical guidance is unavailable.";return out}
 for _,kind:=range kinds{switch kind{case "review_later_persistence","review_persistent_signal","obtain_missing_observation":seen[kind]=true;default:out.Answer="Historical guidance is unavailable.";return out}}
 if history!="review_available"&&len(kinds)!=0{out.Answer="Historical guidance is unavailable.";return out}
 if history=="review_available"&&len(kinds)==0{out.Answer="Historical guidance is unavailable.";return out}
 if q=="next-checks"{out.Checks=append(out.Checks,check)}
 switch history {
 case "review_available":
  out.Status="answered";out.Answer="Retained maintenance outcomes support historical evidence review, not a confirmed repair or shared root cause."
  if seen["review_later_persistence"]{out.Checks=append(out.Checks,"Compare the earlier unverified no-signal observation with later persistent evidence.")}
  if seen["review_persistent_signal"]{out.Checks=append(out.Checks,"Review prior reported actions and persistent signals before repeating maintenance.")}
  if seen["obtain_missing_observation"]{out.Checks=append(out.Checks,"Collect missing eligible historical or post-action evidence.")}
 case "no_retained_history":out.Answer="No retained maintenance observations are available; this does not prove no maintenance occurred."
 case "no_additional_checks":out.Status="answered";out.Answer="Retained history provides no additional investigation check. No repair is verified."
 default:out.Answer="Historical guidance is unavailable."
 }
 if q=="next-checks"{out.Answer=currentText+" "+out.Answer;if current=="current_evidence_unavailable"||current=="incident_not_retained"||current=="reassessment_incomplete"{out.Status="evidence_unavailable"}}
 return out
}

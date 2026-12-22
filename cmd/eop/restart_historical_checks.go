package main

// RestartHistoricalCheck requests evidence for human review, never a repair.
// CaseCount is an outcome count for this code, not a success probability.
type RestartHistoricalCheck struct {
 Code string `json:"check_code"`
 CaseCount int `json:"matching_case_count"`
 Request string `json:"requested_check"`
}

func restartHistoricalChecks(total int, o RestartCaseOutcomes) []RestartHistoricalCheck {
 out:=[]RestartHistoricalCheck{}
 if total<=0{return out}
 // Validate the partition without overflowing integer addition.
 remaining:=total
 for _,n:=range []int{o.SelectedFailure,o.QuietUnverified,o.QuietStale,o.NotEstablished}{
  if n<0||n>remaining{return out};remaining-=n
 }
 if remaining!=0{return out}
 add:=func(code string,count int,request string){
  if count>0{out=append(out,RestartHistoricalCheck{Code:code,CaseCount:count,Request:request})}
 }
 add("review_post_action_failure",o.SelectedFailure,"Compare authorized post-action failure records with current evidence; do not assume a prior action was effective or ineffective for the same cause.")
 add("verify_quiet_window_coverage",o.QuietUnverified,"Review retained observation coverage and independent post-action evidence before interpreting a quiet window as recovery.")
 add("refresh_stale_observations",o.QuietStale,"Obtain fresh authorized observations before using stale historical recovery evidence in the current investigation.")
 add("resolve_missing_outcome_evidence",o.NotEstablished,"Locate missing or inconclusive post-action evidence before comparing historical investigation outcomes.")
 return out
}

package main

import "testing"

func TestRestartHistoricalChecks(t *testing.T){
 got:=restartHistoricalChecks(13,RestartCaseOutcomes{SelectedFailure:1,QuietUnverified:3,QuietStale:3,NotEstablished:6})
 want:=[]string{"review_post_action_failure","verify_quiet_window_coverage","refresh_stale_observations","resolve_missing_outcome_evidence"}
 counts:=[]int{1,3,3,6}
 if len(got)!=len(want){t.Fatal(got)}
 for i,v:=range got{if v.Code!=want[i]||v.CaseCount!=counts[i]||v.Request==""{t.Fatal(v)}}
 got=restartHistoricalChecks(2,RestartCaseOutcomes{QuietStale:2})
 if len(got)!=1||got[0].Code!=want[2]||got[0].CaseCount!=2{t.Fatal(got)}
 for _,tc:=range []struct{total int;outcomes RestartCaseOutcomes}{
  {0,RestartCaseOutcomes{}},
  {-1,RestartCaseOutcomes{}},
  {2,RestartCaseOutcomes{SelectedFailure:1}},
  {1,RestartCaseOutcomes{SelectedFailure:2}},
  {1,RestartCaseOutcomes{SelectedFailure:-1,QuietStale:2}},
  {1,RestartCaseOutcomes{SelectedFailure:1,QuietStale:1}},
 }{if v:=restartHistoricalChecks(tc.total,tc.outcomes);v==nil||len(v)!=0{t.Fatal(tc,v)}}
}

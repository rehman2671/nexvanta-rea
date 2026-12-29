package restartknowledge

import (
 "testing"
 "time"
)

func TestReviewHistory(t *testing.T){
 a:=time.Date(2026,12,10,0,0,0,0,time.UTC);b:=a.Add(time.Hour)
 rows:=[]ActionObservation{{3,"no_current_signal_unverified",&a},{3,"signal_persists",&b},{6,"signal_persists",&a},{6,"no_current_signal_unverified",&b},{9,"no_current_signal_unverified",&a},{9,"signal_persists",&a},{12,"no_recorded_eligible_observation",nil},{15,"legacy_baseline_unavailable",nil},{18,"no_current_signal_unverified",&b}}
 r:=ReviewHistory(true,rows)
 if r.Status!="review_available"||r.Total!=5||r.Truncated||len(r.Checks)!=5{t.Fatal(r)}
 for i,w:=range []struct{rev int;kind string}{{3,"review_later_persistence"},{9,"review_persistent_signal"},{6,"review_persistent_signal"},{15,"obtain_missing_observation"},{12,"obtain_missing_observation"}}{if r.Checks[i].Revision!=w.rev||r.Checks[i].Kind!=w.kind{t.Fatal(r)}}
 for _,tc:=range []struct{name string;enabled bool;rows []ActionObservation;status string}{
  {"disabled",false,rows,"disabled_history_only"},
  {"empty",true,nil,"no_retained_history"},
  {"quiet only",true,rows[8:],"no_additional_checks"},
  {"duplicate",true,[]ActionObservation{rows[0],rows[0]},"invalid_history"},
  {"unknown",true,[]ActionObservation{{1,"verified_fix",nil}},"invalid_history"},
  {"mixed pending",true,[]ActionObservation{rows[0],{3,"legacy_baseline_unavailable",nil}},"invalid_history"},
  {"missing time",true,[]ActionObservation{{1,"signal_persists",nil}},"invalid_history"},
  {"invalid revision",true,[]ActionObservation{{33,"legacy_baseline_unavailable",nil}},"invalid_history"},
 }{t.Run(tc.name,func(t *testing.T){v:=ReviewHistory(tc.enabled,tc.rows);if v.Status!=tc.status||v.Total!=0||len(v.Checks)!=0||v.Checks==nil{t.Fatal(v)}})}
}

func TestReviewHistoryLimit(t *testing.T){
 rows:=[]ActionObservation{};for i:=1;i<=10;i++{rows=append(rows,ActionObservation{i,"legacy_baseline_unavailable",nil})}
 r:=ReviewHistory(true,rows);if !r.Truncated||r.Total!=10||len(r.Checks)!=HistoryCheckLimit||r.Checks[0].Revision!=10||r.Checks[7].Revision!=3{t.Fatal(r)}
}

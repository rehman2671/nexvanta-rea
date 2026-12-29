package restartknowledge

import (
 "testing"
 "time"
)

func TestReviewFeedback(t *testing.T){
 n:=time.Date(2026,12,13,0,0,0,0,time.UTC)
 rows:=[]ReviewedAttempt{{3,n.Add(-6*time.Hour),n.Add(-5*time.Hour),"inspection_reported","no_current_signal_unverified"},{5,n.Add(-4*time.Hour),n.Add(-3*time.Hour),"maintenance_attempt_reported","signal_persists"},{7,n.Add(-2*time.Hour),n.Add(-time.Hour),"maintenance_attempt_reported","awaiting_post_action_window"}}
 r:=ReviewFeedback(true,rows,&n,n)
 if r.Status!="review_available"||r.Reviewed!=3||len(r.Dispositions)!=2||r.Dispositions[0].QuietUnverified!=1||r.Dispositions[1].Persistent!=1||r.Dispositions[1].Inconclusive!=1||r.Total!=3{t.Fatal(r)}
 for i,k:=range []string{"later_signal_after_quiet","persistent_after_reported_action","inconclusive_review"}{if r.Checks[i].Kind!=k{t.Fatal(r)}}
 future:=n.Add(time.Second);tie:=rows[0].ReviewedAt
 for _,tc:=range []struct{name string;enabled bool;rows []ReviewedAttempt;signal *time.Time;want string;count int}{
  {"disabled",false,rows,&n,"disabled_history_only",0},
  {"empty",true,nil,nil,"no_reviewed_attempt",0},
  {"quiet only",true,rows[:1],nil,"no_additional_checks",0},
  {"strict tie",true,rows[:1],&tie,"no_additional_checks",0},
  {"future signal",true,rows,&future,"invalid_history",0},
  {"duplicate revision",true,[]ReviewedAttempt{rows[0],rows[0]},nil,"invalid_history",0},
  {"out of order",true,[]ReviewedAttempt{rows[1],rows[0]},nil,"invalid_history",0},
  {"overlapping review",true,[]ReviewedAttempt{rows[0],{5,rows[0].ActionAt,n,"inspection_reported","signal_persists"}},nil,"invalid_history",0},
  {"unknown outcome",true,[]ReviewedAttempt{{3,n,n,"inspection_reported","fixed"}},nil,"invalid_history",0},
  {"unknown disposition",true,[]ReviewedAttempt{{3,n,n,"secret","signal_persists"}},nil,"invalid_history",0},
  {"future review",true,[]ReviewedAttempt{{3,n,future,"inspection_reported","signal_persists"}},nil,"invalid_history",0},
  {"overflow",true,make([]ReviewedAttempt,33),nil,"invalid_history",0},
 }{t.Run(tc.name,func(t *testing.T){v:=ReviewFeedback(tc.enabled,tc.rows,tc.signal,n);if v.Status!=tc.want||v.Total!=tc.count||len(v.Checks)!=tc.count||v.Checks==nil||v.Dispositions==nil{t.Fatal(v)};if tc.want=="invalid_history"&&(v.Reviewed!=0||len(v.Dispositions)!=0){t.Fatal(v)}})}
}

func TestFeedbackLimit(t *testing.T){
 n:=time.Date(2026,12,13,0,0,0,0,time.UTC)
 rows:=[]ReviewedAttempt{}
 for i:=1;i<=10;i++{rows=append(rows,ReviewedAttempt{i,n,n,"inspection_reported","signal_persists"})}
 r:=ReviewFeedback(true,rows,nil,n)
 if !r.Truncated||r.Total!=10||len(r.Checks)!=8||r.Checks[0].Revision!=10||r.Checks[7].Revision!=3||r.Dispositions[0].Reviewed!=10||rows[0].Revision!=1{t.Fatal(r)}
}

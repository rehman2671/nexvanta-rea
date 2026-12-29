package restartknowledge

import (
 "testing"
 "time"
)

func TestReviewFindings(t *testing.T){
 n:=time.Date(2026,12,13,0,0,0,0,time.UTC)
 a:=func(rev int,outcome string)ReviewedAttempt{return ReviewedAttempt{Revision:rev,ActionAt:n,ReviewedAt:n,Disposition:"inspection_reported",Outcome:outcome}}
 gap:=&TechnicianFinding{Kind:"evidence_gap_reported",Source:"synthetic"}
 resource:=&TechnicianFinding{Kind:"resource_evidence_reviewed",Source:"synthetic",Stream:"performance",CollectedAt:&n,SampleAt:&n}
 rows:=[]FindingReviewInput{{a(3,"signal_persists"),resource},{a(5,"no_current_signal_unverified"),resource},{a(7,"evidence_unavailable"),gap},{a(9,"signal_persists"),nil}}
 r:=ReviewFindings(true,"EW-CPU","synthetic",rows,n)
 if r.Status!="review_available"||r.Reviewed!=4||r.WithFinding!=3||r.WithoutFinding!=1||len(r.Categories)!=2{t.Fatal(r)}
 if r.Categories[0].Kind!="evidence_gap_reported"||r.Categories[0].Inconclusive!=1||r.Categories[1].Reviewed!=2||r.Categories[1].Persistent!=1||r.Categories[1].QuietUnverified!=1||r.Categories[1].LatestRevision!=5{t.Fatal(r)}
 wrongSource:=*resource;wrongSource.Source="native"
 wrongKind:=*resource;wrongKind.Kind="restart_evidence_reviewed"
 future:=n.Add(time.Second);badTime:=*resource;badTime.CollectedAt=&future
 for _,tc:=range []struct{name string;enabled bool;rule,source string;rows []FindingReviewInput;want string}{
  {"disabled",false,"EW-CPU","synthetic",rows,"disabled_history_only"},
  {"empty",true,"EW-CPU","synthetic",nil,"no_reviewed_attempt"},
  {"legacy",true,"EW-CPU","synthetic",rows[3:],"no_reported_findings"},
  {"source mismatch",true,"EW-CPU","synthetic",[]FindingReviewInput{{a(3,"signal_persists"),&wrongSource}},"invalid_history"},
  {"rule mismatch",true,"EW-CPU","synthetic",[]FindingReviewInput{{a(3,"signal_persists"),&wrongKind}},"invalid_history"},
  {"future snapshot",true,"EW-CPU","synthetic",[]FindingReviewInput{{a(3,"signal_persists"),&badTime}},"invalid_history"},
  {"duplicate revision",true,"EW-CPU","synthetic",[]FindingReviewInput{rows[0],rows[0]},"invalid_history"},
  {"bad outcome",true,"EW-CPU","synthetic",[]FindingReviewInput{{a(3,"verified_fix"),resource}},"invalid_history"},
  {"invalid source",true,"EW-CPU","mixed",nil,"invalid_history"},
  {"overflow",true,"EW-CPU","synthetic",make([]FindingReviewInput,33),"invalid_history"},
 }{t.Run(tc.name,func(t *testing.T){v:=ReviewFindings(tc.enabled,tc.rule,tc.source,tc.rows,n);if v.Status!=tc.want||v.Categories==nil||len(v.Categories)!=0{t.Fatal(v)};if tc.want=="invalid_history"&&(v.Reviewed!=0||v.WithFinding!=0||v.WithoutFinding!=0){t.Fatal(v)};if tc.name=="legacy"&&(v.Reviewed!=1||v.WithoutFinding!=1){t.Fatal(v)}})}
}

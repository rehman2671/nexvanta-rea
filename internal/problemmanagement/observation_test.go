package problemmanagement

import("testing";"time")
func TestObjectiveObservation(t *testing.T){
 n:=time.Now().UTC();start:=Sample{n,"epoch",10,4,0,n};v:=Objective{Component:"persistence",Rule:"repeated_failure",Owner:"ops",CaseID:1,TaskID:2,IncidentID:3,TaskRestoredAt:n.Add(-time.Minute),Start:start}
 l,e:=StartObjective(Objectives{},v,n);if e!=nil{t.Fatal(e)}
 if _,e=StartObjective(l,v,n);e==nil{t.Fatal("duplicate active family")}
 end:=Sample{n.Add(time.Hour),"epoch",14,8,0,n.Add(time.Hour)}
 early:=end;early.At=n.Add(time.Minute);early.LastFinished=early.At
 if _,e=FinishObjective(l,1,1,early,true);e==nil{t.Fatal("early")}
 if _,e=FinishObjective(l,1,2,end,true);e==nil{t.Fatal("stale revision")}
 for _,tc:=range []struct{sample Sample;clear bool;want string}{{end,true,"sampled_improvement"},{end,false,"not_verified"}}{if tc.want==""{continue};next,e:=FinishObjective(l,1,1,tc.sample,tc.clear);if e!=nil||next.Records[0].Status!=tc.want||next.Records[0].EndSourceClear!=tc.clear||!ValidateObjectives(next,end.At)||l.Records[0].Status!="observing"{t.Fatal(next,e)}}
 for _,mutate:=range []func(*Sample){func(s *Sample){s.Epoch="new"},func(s *Sample){s.IncidentEvicted++},func(s *Sample){s.GoodStreak=2},func(s *Sample){s.Completed=10;s.GoodStreak=4}}{bad:=end;mutate(&bad);next,e:=FinishObjective(l,1,1,bad,true);if e!=nil||next.Records[0].Status!="not_verified"{t.Fatal(next,e)}}
 next,e:=FinishObjective(l,1,1,end,true);if e!=nil{t.Fatal(e)};next.Records[0].EndSourceClear=false;if ValidateObjectives(next,end.At){t.Fatal("inconsistent terminal evidence accepted")}
}

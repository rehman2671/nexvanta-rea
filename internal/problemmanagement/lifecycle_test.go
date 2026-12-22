package problemmanagement

import("testing";"time")
func lifecycleFixture(t *testing.T)(Objectives,Objective,time.Time){
 t.Helper();n:=time.Now().UTC();v:=Objective{Component:"persistence",Rule:"repeated_failure",Owner:"ops",CaseID:1,TaskID:2,IncidentID:3,TaskRestoredAt:n.Add(-time.Minute),Start:Sample{n,"epoch",10,4,0,n}}
 l,e:=StartObjective(Objectives{},v,n);if e!=nil{t.Fatal(e)};return l,v,n
}
func TestObjectiveStopAndRetention(t *testing.T){
 l,v,n:=lifecycleFixture(t)
 if _,e:=StopObjective(l,1,1,"interrupted","observation_timeout",n.Add(time.Hour));e==nil{t.Fatal("early timeout")}
 if _,e:=StopObjective(l,1,2,"cancelled","administrator_cancelled",n.Add(time.Second));e==nil{t.Fatal("stale revision")}
 old:=l;var e error
 l,e=StopObjective(l,1,1,"cancelled","administrator_cancelled",n.Add(time.Second));if e!=nil||old.Records[0].Status!="observing"{t.Fatal(l,e)}
 for i:=1;i<ObservationLimit+2;i++{n=n.Add(time.Minute);v.Start.At=n;v.Start.LastFinished=n;l,e=StartObjective(l,v,n);if e!=nil{t.Fatal(e)};if i<ObservationLimit+1{l,e=StopObjective(l,l.Sequence,1,"interrupted","process_changed",n.Add(time.Second));if e!=nil{t.Fatal(e)}}}
 if l.Evicted!=2||len(l.Records)!=ObservationLimit||l.Records[0].ID!=3||!ValidateObjectives(l,n){t.Fatal(l)}
}
func TestFollowupAndCompletionDiscontinuity(t *testing.T){
 l,_,n:=lifecycleFixture(t);v:=l.Records[0]
 if !CompletionInterrupted(v,12,1)||CompletionInterrupted(v,12,2)||!CompletionInterrupted(v,9,4){t.Fatal("counter comparison")}
 end:=Sample{n.Add(time.Hour),"epoch",14,8,0,n.Add(time.Hour)}
 l,e:=FinishObjective(l,1,1,end,true);if e!=nil{t.Fatal(e)}
 now:=end.At.Add(time.Hour)
 if f:=Followups(l,nil,true,1,now);len(f)!=1||f[0].Status!="history_coverage_changed"{t.Fatal(f)}
 inc:=[]Incident{{4,"persistence","repeated_failure",now,nil}}
 if f:=Followups(l,inc,true,0,now);len(f)!=1||f[0].Status!="same_symptom_returned"||f[0].IncidentID!=4{t.Fatal(f)}
 if l.Records[0].Status!="sampled_improvement"{t.Fatal("history rewritten")}
}

func TestObjectiveTimeoutAndFullActiveCapacity(t *testing.T){
 l,v,n:=lifecycleFixture(t)
 end:=Sample{n.Add(ObservationTimeout),"epoch",14,8,0,n.Add(ObservationTimeout)}
 if _,e:=FinishObjective(l,1,1,end,true);e==nil{t.Fatal("expired finish")}
 if next,e:=StopObjective(l,1,1,"interrupted","observation_timeout",end.At);e!=nil||next.Records[0].StopReason!="observation_timeout"{t.Fatal(next,e)}
 l=Objectives{}
 for _,component:=range []string{"persistence","ingestion","notification_worker","security_sla_worker","hardware_sla_worker","backlog_worker"}{for _,rule:=range []string{"worker_stopped","worker_stale","repeated_failure","repeated_blocked"}{
  v.Component=component;v.Rule=rule;var e error;l,e=StartObjective(l,v,n);if e!=nil{t.Fatal(e)}
 }}
 if len(l.Records)!=ObservationLimit{t.Fatal(l)}
 if next,e:=StartObjective(l,v,n);e==nil||next.Evicted!=0||len(next.Records)!=ObservationLimit{t.Fatal(next,e)}
}

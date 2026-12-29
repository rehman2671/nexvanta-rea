package restartknowledge

import (
 "testing"
 "time"
)

func TestValidFinding(t *testing.T){
 n:=time.Date(2026,12,13,0,0,0,0,time.UTC);future:=n.Add(time.Second);old:=n.Add(-31*time.Minute)
 sys:=TechnicianFinding{Kind:"restart_evidence_reviewed",Source:"native",Stream:"system",CollectedAt:&n,Records:[]uint64{1,2}}
 perf:=TechnicianFinding{Kind:"resource_evidence_reviewed",Source:"native",Stream:"performance",CollectedAt:&n,SampleAt:&n}
 app:=TechnicianFinding{Kind:"application_evidence_reviewed",Source:"native",Stream:"application",CollectedAt:&n,Records:[]uint64{1}}
 gap:=TechnicianFinding{Kind:"evidence_gap_reported",Source:"native"}
 for _,tc:=range []struct{name,rule,source,action string;f *TechnicianFinding;want bool}{
  {"legacy","EW-CPU","native","resume",nil,true},
  {"system","EW-RESTART","native","record_action",&sys,true},
  {"cpu","EW-CPU","native","record_action",&perf,true},
  {"ram","EW-RAM","native","record_action",&perf,true},
  {"application","EW-APP","native","record_action",&app,true},
  {"gap","EW-APP","native","record_action",&gap,true},
  {"wrong rule","EW-APP","native","record_action",&sys,false},
  {"wrong source","EW-RESTART","synthetic","record_action",&sys,false},
  {"wrong action","EW-RESTART","native","resume",&sys,false},
  {"unknown rule","unknown","native","record_action",&gap,false},
  {"duplicate records","EW-RESTART","native","record_action",&TechnicianFinding{Kind:sys.Kind,Source:sys.Source,Stream:sys.Stream,CollectedAt:&n,Records:[]uint64{1,1}},false},
  {"future snapshot","EW-RESTART","native","record_action",&TechnicianFinding{Kind:sys.Kind,Source:sys.Source,Stream:sys.Stream,CollectedAt:&future,Records:[]uint64{1}},false},
  {"old sample","EW-CPU","native","record_action",&TechnicianFinding{Kind:perf.Kind,Source:perf.Source,Stream:perf.Stream,CollectedAt:&n,SampleAt:&old},false},
  {"gap with references","EW-APP","native","record_action",&TechnicianFinding{Kind:gap.Kind,Source:gap.Source,Records:[]uint64{1}},false},
  {"overflow","EW-APP","native","record_action",&TechnicianFinding{Kind:app.Kind,Source:app.Source,Stream:app.Stream,CollectedAt:&n,Records:[]uint64{1,2,3,4,5,6,7,8,9}},false},
 }{t.Run(tc.name,func(t *testing.T){if got:=ValidFinding(tc.f,tc.rule,tc.source,tc.action,n);got!=tc.want{t.Fatal(got,tc.want)}})}
}

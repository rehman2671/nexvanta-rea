package restartknowledge

import (
 "testing"
 "time"
)

func TestRecurringContext(t *testing.T){
 n:=time.Date(2026,12,12,0,0,0,0,time.UTC)
 b:=[]TimedRecord{{n,1},{n.Add(20*time.Minute),2}}
 samples:=[]TimedResource{}
 apps:=[]TimedRecord{}
 for _,boot:=range b{
  for i:=6;i>=1;i--{samples=append(samples,TimedResource{boot.At.Add(-time.Duration(i)*time.Minute),9500,1000})}
  apps=append(apps,TimedRecord{boot.At.Add(-time.Minute),boot.Record})
 }
 r:=BuildTemporalTimeline(b,apps,samples,true,true).RecurringContext
 if r==nil||r.Status!="repeated_context_observed"||r.IndependentWindows!=2||r.OverlappingWindows!=0||len(r.Patterns)!=3{t.Fatal(r)}
 for i,w:=range []int{2,0,2}{p:=r.Patterns[i];if p.Reviewable!=2||p.Observed!=w||len(p.BootRecords)!=w{t.Fatal(p)};if w==2&&(p.Status!="repeated_context_observed"||p.BootRecords[0]!=2||p.BootRecords[1]!=1){t.Fatal(p)}}
 for _,tc:=range []struct{name string;boots []TimedRecord;apps []TimedRecord;eligible bool;status string;independent,overlap int}{
  {"touching",[]TimedRecord{{n,1},{n.Add(15*time.Minute),2}},apps,true,"insufficient_independent_windows",0,2},
  {"overlap",[]TimedRecord{{n,1},{n.Add(time.Minute),2}},apps,true,"insufficient_independent_windows",0,2},
  {"just disjoint",[]TimedRecord{{n,1},{n.Add(15*time.Minute+time.Nanosecond),2}},nil,false,"insufficient_reviewable_windows",2,0},
  {"third unaffected",[]TimedRecord{{n,1},{n.Add(time.Minute),2},{n.Add(40*time.Minute),3}},apps,true,"insufficient_independent_windows",1,2},
  {"single",b[:1],apps,true,"insufficient_independent_windows",1,0},
  {"no boot",nil,apps,true,"insufficient_independent_windows",0,0},
  {"no streams",b,nil,false,"insufficient_reviewable_windows",2,0},
 }{t.Run(tc.name,func(t *testing.T){r:=BuildTemporalTimeline(tc.boots,tc.apps,nil,false,tc.eligible).RecurringContext;if r==nil||r.Status!=tc.status||r.IndependentWindows!=tc.independent||r.OverlappingWindows!=tc.overlap{t.Fatal(r)};for _,p:=range r.Patterns{if p.Status=="repeated_context_observed"{t.Fatal(p)}}})}
}

func TestRecurringContextLimits(t *testing.T){
 n:=time.Date(2026,12,12,0,0,0,0,time.UTC)
 b:=[]TimedRecord{{n,1},{n.Add(20*time.Minute),2}}
 apps:=[]TimedRecord{{n.Add(-time.Minute),1}}
 for i:=2;i<=10;i++{apps=append(apps,TimedRecord{b[1].At.Add(-time.Minute),uint64(i)})}
 r:=BuildTemporalTimeline(b,apps,nil,false,true).RecurringContext
 if r==nil||r.Patterns[2].Reviewable!=1||r.Patterns[2].Observed!=1||r.Patterns[2].Status!="insufficient_reviewable_windows"{t.Fatal(r)}
 for i:=3;i<=33;i++{b=append(b,TimedRecord{n.Add(time.Duration(i)*20*time.Minute),uint64(i)})}
 r=BuildTemporalTimeline(b,nil,nil,false,false).RecurringContext
 if r==nil||r.Status!="boot_limit_exceeded"||len(r.Patterns)!=0{t.Fatal(r)}
}

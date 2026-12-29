package restartknowledge

import (
 "testing"
 "time"
)

func TestPriorPressure(t *testing.T){
 n:=time.Date(2026,12,12,0,0,0,0,time.UTC)
 samples:=func(offsets []int,cpu,ram int)[]TimedResource{
  out:=[]TimedResource{};for _,v:=range offsets{out=append(out,TimedResource{n.Add(time.Duration(v)*time.Minute),cpu,ram})};return out
 }
 high:=samples([]int{-6,-5,-4,-3,-2,-1},9000,8999)
 interrupted:=append([]TimedResource{},high...);interrupted[3].CPU=8999
 short:=samples([]int{-5,-4,-3,-2,-1},10000,9000)
 gap:=samples([]int{-10,-9,-8,-4,-3,-2,-1},9500,9500)
 for _,tc:=range []struct{name string;rows []TimedResource;eligible bool;status,cpu,ram string;count,gaps int}{
  {"threshold and exact span",high,true,"prior_samples_observed","sustained_high_samples_observed","no_high_samples_observed_unverified",6,0},
  {"low reading breaks run",interrupted,true,"prior_samples_observed","high_samples_without_qualifying_run","no_high_samples_observed_unverified",6,0},
  {"five samples insufficient",short,true,"prior_samples_observed","high_samples_without_qualifying_run","high_samples_without_qualifying_run",5,0},
  {"gap breaks run",gap,true,"prior_samples_observed","high_samples_without_qualifying_run","high_samples_without_qualifying_run",7,1},
  {"exact max gap",samples([]int{-10,-8,-6,-4,-2,-1},9500,9500),true,"prior_samples_observed","sustained_high_samples_observed","sustained_high_samples_observed",6,0},
  {"strict boot and lower bound",samples([]int{-11,-10,-9,-8,-7,-6,-5,0,1},9500,9500),true,"prior_samples_observed","sustained_high_samples_observed","sustained_high_samples_observed",6,0},
  {"no prior",samples([]int{0,1},9500,9500),true,"no_prior_samples","unavailable","unavailable",0,0},
  {"unavailable",nil,false,"resource_evidence_unavailable","unavailable","unavailable",0,0},
 }{t.Run(tc.name,func(t *testing.T){r:=BuildTemporalTimeline([]TimedRecord{{n,1}},nil,tc.rows,tc.eligible,false);if r.Status!="review_available"||len(r.Boots)!=1{t.Fatal(r)};p:=r.Boots[0].PriorPressure;if p.Status!=tc.status||p.CPU.Status!=tc.cpu||p.RAM.Status!=tc.ram||p.SampleCount!=tc.count||p.Gaps!=tc.gaps{t.Fatal(p)};if p.CPU.LatestQualifyingRun!=nil&&(p.CPU.LatestQualifyingRun.Samples<6||p.CPU.LatestQualifyingRun.SpanSeconds<300||!p.CPU.LatestQualifyingRun.End.Before(n)){t.Fatal(p.CPU)}})}
}

func TestPriorPressureRetainsQualifyingRun(t *testing.T){
 n:=time.Date(2026,12,12,0,0,0,0,time.UTC)
 rows:=[]TimedResource{}
 for i:=9;i>=4;i--{rows=append(rows,TimedResource{n.Add(-time.Duration(i)*time.Minute),9200,1000})}
 rows=append(rows,TimedResource{n.Add(-3*time.Minute),1000,1000},TimedResource{n.Add(-2*time.Minute),9900,1000})
 // Reversed input must not mutate input order; the later spike is not a run.
 for i,j:=0,len(rows)-1;i<j;i,j=i+1,j-1{rows[i],rows[j]=rows[j],rows[i]}
 p:=priorPressure(n,rows,true)
 r:=p.CPU.LatestQualifyingRun
 if r==nil||r.Samples!=6||r.Peak!=9200||!r.End.Equal(n.Add(-4*time.Minute))||p.CPU.HighSamples!=7||rows[0].CPU!=9900{t.Fatal(p,rows)}
}

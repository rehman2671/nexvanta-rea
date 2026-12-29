package restartknowledge

import (
 "testing"
 "time"
)

func TestTemporalTimeline(t *testing.T){
 n:=time.Date(2026,12,12,0,0,0,0,time.UTC)
 b:=[]TimedRecord{{n,1}}
 a:=[]TimedRecord{{n.Add(time.Minute),3},{n,2},{n.Add(-5*time.Minute),1},{n.Add(-5*time.Minute-time.Nanosecond),4}}
 s:=[]TimedResource{{n.Add(-2*time.Minute),9900,9800},{n.Add(-time.Minute),1000,2000},{n,3000,4000},{n.Add(2*time.Minute),5000,6000},{n.Add(time.Minute),7000,8000}}
 r:=BuildTemporalTimeline(b,a,s,true,true)
 if r.Status!="review_available"||len(r.Boots)!=1||r.Total!=1{t.Fatal(r)}
 x:=r.Boots[0]
 if x.Before==nil||x.Equal==nil||x.After==nil||x.Before.CPU!=1000||x.Equal.CPU!=3000||x.After.CPU!=7000||x.ApplicationTotal!=3||len(x.Applications)!=3{t.Fatal(x)}
 for i,w:=range []string{"before_boot_observation","same_timestamp","after_boot_observation"}{if x.Applications[i].Relation!=w{t.Fatal(x)}}
 if a[0].Record!=3||s[0].CPU!=9900{t.Fatal("source mutated")}
 for _,tc:=range []struct{name string;boots,apps []TimedRecord;samples []TimedResource;res,app bool;status string}{
  {"missing streams",b,nil,nil,false,false,"review_available"},
  {"no boot",nil,a,s,true,true,"no_boot_candidates"},
  {"duplicate boot",[]TimedRecord{b[0],b[0]},a,s,true,true,"invalid_evidence"},
  {"duplicate app",b,[]TimedRecord{a[0],a[0]},s,true,true,"invalid_evidence"},
  {"duplicate sample",b,a,[]TimedResource{s[0],s[0]},true,true,"invalid_evidence"},
  {"zero record",[]TimedRecord{{n,0}},a,s,true,true,"invalid_evidence"},
  {"bad sample",b,a,[]TimedResource{{n,-1,0}},true,true,"invalid_evidence"},
  {"ineligible app",b,a,nil,false,false,"invalid_evidence"},
  {"ineligible resource",b,nil,s,false,false,"invalid_evidence"},
 }{t.Run(tc.name,func(t *testing.T){v:=BuildTemporalTimeline(tc.boots,tc.apps,tc.samples,tc.res,tc.app);if v.Status!=tc.status||v.Boots==nil{t.Fatal(v)};if tc.name=="missing streams"&&(v.Boots[0].Before!=nil||len(v.Boots[0].Applications)!=0||v.ResourceEligible||v.ApplicationEligible){t.Fatal(v)}})}
}

func TestTemporalLimits(t *testing.T){
 n:=time.Date(2026,12,12,0,0,0,0,time.UTC)
 b,a:=[]TimedRecord{},[]TimedRecord{}
 for i:=1;i<=33;i++{b=append(b,TimedRecord{n.Add(time.Duration(i)*time.Second),uint64(i)})}
 for i:=1;i<=9;i++{a=append(a,TimedRecord{n,uint64(i)})}
 r:=BuildTemporalTimeline(b,a,nil,false,true)
 if !r.Truncated||r.Total!=33||len(r.Boots)!=32||r.Boots[0].Boot.Record!=33||!r.Boots[0].ApplicationTruncated||r.Boots[0].ApplicationTotal!=9||len(r.Boots[0].Applications)!=8{t.Fatal(r)}
}

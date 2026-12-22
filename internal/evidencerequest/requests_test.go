package evidencerequest

import (
 "testing"
 "time"
)
func fixture()Request{return Request{DeviceID:"12345678-1234-1234-1234-123456789abc",Source:"native",Stream:"system",Hypothesis:"os_bugcheck_investigation"}}
func TestRequestFreshSourceAndRevision(t *testing.T){
 n:=time.Now().UTC();l,r,e:=Open(Ledger{},fixture(),n);if e!=nil{t.Fatal(e)}
 if _,_,e=Open(l,fixture(),n);e==nil{t.Fatal("duplicate")}
 end:=n.Add(time.Minute);good:=Observation{"native",n.Add(time.Second),n.Add(2*time.Second),"present"}
 for _,o:=range []Observation{{"synthetic",good.Collected,good.Received,"present"},{"native",n,good.Received,"present"},{"native",good.Collected,n,"present"},{"native",end.Add(time.Second),good.Received,"present"},{"native",good.Collected,good.Received,"confirmed"}}{if _,_,e=Finish(l,r.ID,1,"reassess",&o,end);e==nil{t.Fatal(o)}}
 if _,_,e=Finish(l,r.ID,2,"reassess",&good,end);e==nil{t.Fatal("stale revision")}
 next,v,e:=Finish(l,r.ID,1,"reassess",&good,end);if e!=nil||v.Status!="reassessed"||!Validate(next,end)||l.Records[0].Evidence!=nil{t.Fatal(v,e)}
 good.Source="synthetic";if next.Records[0].Evidence.Source!="native"{t.Fatal("aliased input")}
 if _,_,e=Finish(next,r.ID,2,"cancel",nil,end.Add(time.Second));e==nil{t.Fatal("terminal mutation")}
}
func TestAllowlistAndRetention(t *testing.T){
 n:=time.Now().UTC();v:=fixture();v.Stream="dump";if _,_,e:=Open(Ledger{},v,n);e==nil{t.Fatal("unsupported collection")}
 v=fixture();v.Hypothesis="coverage_gap";l,r,e:=Open(Ledger{},v,n);if e!=nil{t.Fatal(e)}
 now:=n.Add(time.Second);o:=Observation{"native",now,now,"present"};if _,_,e=Finish(l,r.ID,1,"reassess",&o,now);e==nil{t.Fatal("coverage gap has no hypothesis")}
 l,_,e=Finish(l,r.ID,1,"cancel",nil,now);if e!=nil{t.Fatal(e)}
 for i:=0;i<Limit;i++{now=now.Add(time.Second);l,r,e=Open(l,v,now);if e!=nil{t.Fatal(e)};now=now.Add(time.Second);l,_,e=Finish(l,r.ID,1,"cancel",nil,now);if e!=nil{t.Fatal(e)}}
 if l.Evicted!=1||l.Records[0].ID!=2||!Validate(l,now){t.Fatal(l)}
}

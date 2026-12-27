package evidencerequest

import("testing";"time")

func TestRetryBudgetAndLineage(t *testing.T){
 n:=time.Now().UTC();ids:=campaignIDs(1);l,_,e:=OpenAutomaticCampaign(Ledger{},ids,ids,"system","coverage_gap",n);if e!=nil{t.Fatal(e)}
 none:=func(Request)*Observation{return nil};n=n.Add(DispatchWindow);l,_,e=AdvanceAutomatic(l,n,none);if e!=nil{t.Fatal(e)}
 if _,_,e=Retry(l,1,2,n);e==nil{t.Fatal("backoff bypass")}
 n=n.Add(2*time.Minute);old:=l;l,r,e:=Retry(l,1,2,n);if e!=nil||r.RetryOf!=1||r.RetryAttempt!=1||old.Records[0].RetriedBy!=0||l.Records[0].RetriedBy!=2{t.Fatal(l,r,e)}
 if _,_,e=Retry(l,1,2,n);e==nil{t.Fatal("duplicate retry")}
 n=n.Add(DispatchWindow);l,_,e=AdvanceAutomatic(l,n,none);if e!=nil||l.Records[1].Status!="expired_unresolved"{t.Fatal(l,e)}
 n=n.Add(5*time.Minute);l,r,e=Retry(l,2,2,n);if e!=nil||r.RetryAttempt!=2{t.Fatal(r,e)}
 n=n.Add(DispatchWindow);l,_,e=AdvanceAutomatic(l,n,none);if e!=nil{t.Fatal(e)}
 if _,_,e=Retry(l,3,2,n.Add(time.Hour));e==nil{t.Fatal("retry budget bypass")}
 if !Validate(l,n){t.Fatal(l)};l.Records[2].RetryAttempt=1;if Validate(l,n){t.Fatal("tampered lineage")}
}
func TestRetryUncertainAndReportedFailure(t *testing.T){
 n:=time.Now().UTC();ids:=campaignIDs(2);l,_,e:=OpenAutomaticCampaign(Ledger{},ids,ids,"system","coverage_gap",n);if e!=nil{t.Fatal(e)}
 at:=n.Add(time.Second);for _,id:=range ids{var j *Job;l,j,e=Claim(l,id,"system",at);if e!=nil||j==nil{t.Fatal(j,e)}}
 l,_,e=ReportDelivery(l,ids[1],2,at,"failed",nil,at.Add(time.Second));if e!=nil{t.Fatal(e)}
 n=n.Add(DispatchWindow);l,_,e=AdvanceAutomatic(l,n,func(Request)*Observation{return nil});if e!=nil{t.Fatal(e)}
 n=n.Add(2*time.Minute);if RetryStatus(l,l.Records[0],n)!="execution_uncertain"{t.Fatal(l)}
 if _,_,e=Retry(l,1,2,n);e==nil{t.Fatal("blind reexecution")}
 l,r,e:=Retry(l,2,2,n);if e!=nil||r.ID!=3{t.Fatal(r,e)}
 end:=n.Add(time.Second);l,_,e=AdvanceAutomatic(l,end,func(Request)*Observation{return &Observation{"native",end,end,"not_applicable"}});if e!=nil||l.Records[2].Status!="reassessed"{t.Fatal(l,e)}
}

func TestRetryLineageRetentionPin(t *testing.T) {
 l:=Ledger{Records:[]Request{{ID:1,RetriedBy:2},{ID:2,RetryOf:1,RetryAttempt:1}}}
 if !retryPinned(l,1)||!retryPinned(l,2){t.Fatal("retry lineage must remain retained")}
 l.Records[0].RetriedBy=0;l.Records[1].RetryOf=0
 if retryPinned(l,1)||retryPinned(l,2){t.Fatal("unlinked records should not be pinned")}
}

package evidencerequest

import("fmt";"testing";"time")
func campaignIDs(n int)[]string{out:=[]string{};for i:=0;i<n;i++{out=append(out,fmt.Sprintf("12345678-1234-1234-1234-%012x",i))};return out}
func TestCampaignAtomicAndBudget(t *testing.T){
 n:=time.Now().UTC();ids:=campaignIDs(4);l,c,e:=OpenCampaign(Ledger{},ids,"system","coverage_gap",n);if e!=nil||len(c.Targets)!=4{t.Fatal(c,e)}
 if next,_,e:=OpenCampaign(l,[]string{campaignIDs(5)[4],ids[0]},"system","coverage_gap",n);e==nil||next.Sequence!=4{t.Fatal("partial admission",next,e)}
 at:=n.Add(time.Second)
 for i:=0;i<2;i++{var j *Job;l,j,e=Claim(l,ids[i],"system",at);if e!=nil||j==nil{t.Fatal(j,e)}}
 if _,j,e:=Claim(l,ids[2],"system",at);e!=nil||j!=nil{t.Fatal("campaign cap",j,e)}
 if _,_,e=FinishCampaign(l,c.ID,1,"close",at.Add(time.Second));e==nil{t.Fatal("pending close")}
 old:=l;l,c,e=FinishCampaign(l,c.ID,1,"cancel",at.Add(time.Second));if e!=nil||c.Status!="cancelled"||old.Records[0].Status!="awaiting_snapshot"||!Validate(l,at.Add(time.Second)){t.Fatal(c,e)}
 rows,ok:=ReviewCampaigns(l,at.Add(time.Second));if !ok||rows[0].Cancelled!=4||rows[0].Reserved!=2||rows[0].Pending!=0{t.Fatal(rows)}
}
func TestCampaignPinnedAndTerminalRetention(t *testing.T){
 n:=time.Now().UTC();ids:=campaignIDs(1);l,c,e:=OpenCampaign(Ledger{},ids,"system","coverage_gap",n);if e!=nil{t.Fatal(e)}
 n=n.Add(time.Second);l,_,e=Finish(l,c.Targets[0].RequestID,1,"cancel",nil,n);if e!=nil{t.Fatal(e)}
 for i:=0;i<Limit;i++{n=n.Add(time.Second);v:=fixture();var r Request;l,r,e=Open(l,v,n);if e!=nil{t.Fatal(e)};n=n.Add(time.Second);l,_,e=Finish(l,r.ID,1,"cancel",nil,n);if e!=nil{t.Fatal(e)}}
 if campaignRequest(l,1)==nil{t.Fatal("open campaign lost child")}
 l,c,e=FinishCampaign(l,c.ID,1,"close",n.Add(time.Second));if e!=nil||c.Targets[0].FinalStatus!="cancelled"{t.Fatal(c,e)}
 n=n.Add(2*time.Second);l,_,e=Open(l,fixture(),n);if e!=nil||campaignRequest(l,1)!=nil{t.Fatal("terminal child not evicted",e)}
 rows,ok:=ReviewCampaigns(l,n);if !ok||rows[0].Cancelled!=1||rows[0].Rows[0].Dispatch!="not_retained"{t.Fatal(rows)}
}

package evidencerequest

import("testing";"time")

func TestAutomaticCampaignMembershipAndExpiry(t *testing.T){
 n:=time.Now().UTC();ids:=campaignIDs(3)
 if ConfirmGroup(ids,ids[:2])||ConfirmGroup([]string{ids[0],ids[0]},[]string{ids[0],ids[0]}){t.Fatal("invalid confirmation")}
 l,c,e:=OpenAutomaticCampaign(Ledger{},ids,[]string{ids[2],ids[0],ids[1]},"system","coverage_gap",n);if e!=nil||!c.Automatic{t.Fatal(c,e)}
 at:=n.Add(time.Second);l,j,e:=Claim(l,ids[1],"system",at);if e!=nil||j==nil{t.Fatal(j,e)}
 obs:=func(r Request)*Observation{if r.DeviceID==ids[2]{return nil};return &Observation{"native",at.Add(time.Second),at.Add(2*time.Second),"not_applicable"}}
 before:=l;l,count,e:=AdvanceAutomatic(l,at.Add(3*time.Second),obs);if e!=nil||count!=1||l.Records[0].Status!="reassessed"||!l.Records[0].AutomaticResolution||l.Records[1].Status!="awaiting_snapshot"||before.Records[0].Status!="awaiting_snapshot"{t.Fatal(l,count,e)}
 end:=n.Add(DispatchWindow);l,count,e=AdvanceAutomatic(l,end,obs);if e!=nil||count!=3||!l.Campaigns[0].AutoClosed||l.Records[1].Status!="reassessed"||l.Records[2].Status!="expired_unresolved"||!Validate(l,end){t.Fatal(l,count,e)}
 rows,ok:=ReviewCampaigns(l,end);if !ok||rows[0].Expired!=1||rows[0].Reassessed!=2||rows[0].Cancelled!=0{t.Fatal(rows)}
}
func TestAutomaticBoundAndLegacyIsolation(t *testing.T){
 n:=time.Now().UTC();ids:=campaignIDs(16);l,_,e:=OpenAutomaticCampaign(Ledger{},ids,ids,"system","coverage_gap",n);if e!=nil{t.Fatal(e)}
 l,_,e=OpenCampaign(l,ids[:1],"application","coverage_gap",n);if e!=nil{t.Fatal(e)}
 end:=n.Add(DispatchWindow);obs:=func(r Request)*Observation{return &Observation{"native",end,end,"not_applicable"}}
 for _,want:=range []int{8,8,1,0}{var count int;l,count,e=AdvanceAutomatic(l,end,obs);if e!=nil||count!=want||!Validate(l,end){t.Fatal(count,e)}}
 if l.Campaigns[0].Status!="closed"||l.Campaigns[1].Status!="open"||l.Records[16].Status!="awaiting_snapshot"{t.Fatal(l)}
 for _,r:=range l.Records[:16]{if r.Status!="expired_unresolved"||r.Evidence!=nil{t.Fatal(r)}}
}

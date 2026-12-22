package evidencerequest

import("testing";"time")
func TestDeliveryClaimAndResult(t *testing.T){
 n:=time.Now().UTC();l,r,e:=Open(Ledger{},fixture(),n);if e!=nil{t.Fatal(e)}
 claim:=n.Add(time.Second)
 next,j,e:=Claim(l,r.DeviceID,r.Stream,claim);if e!=nil||j==nil||!ValidJob(*j,r.DeviceID,r.Stream,claim)||l.Records[0].Delivery!=nil{t.Fatal(j,e)}
 if _,j,e:=Claim(next,r.DeviceID,r.Stream,claim.Add(time.Second));e!=nil||j!=nil{t.Fatal("duplicate claim",j,e)}
 end:=claim.Add(3*time.Second);o:=Observation{"native",claim.Add(time.Second),claim.Add(2*time.Second),"present"}
 if _,_,e=ReportDelivery(next,"wrong",r.ID,claim,"submitted",&o,end);e==nil{t.Fatal("wrong device")}
 if _,_,e=ReportDelivery(next,r.DeviceID,r.ID,n,"submitted",&o,end);e==nil{t.Fatal("wrong claim")}
 old:=next;next,r,e=ReportDelivery(next,r.DeviceID,r.ID,claim,"submitted",&o,end);if e!=nil||r.Delivery.Outcome!="matching_snapshot_observed"||r.Revision!=1||old.Records[0].Delivery.ReportedAt!=nil{t.Fatal(r,e)}
 if _,_,e=ReportDelivery(next,r.DeviceID,r.ID,claim,"submitted",&o,end.Add(time.Second));e==nil{t.Fatal("duplicate result")}
 next,r,e=Finish(next,r.ID,1,"reassess",&o,end.Add(time.Second));if e!=nil||r.Status!="reassessed"||!Validate(next,end.Add(time.Second)){t.Fatal(r,e)}
}
func TestDeliveryExpirySyntheticAndUnverified(t *testing.T){
 n:=time.Now().UTC();r:=fixture();r.Source="synthetic"
 l,_,e:=Open(Ledger{},r,n);if e!=nil{t.Fatal(e)}
 r.Source="native";l,r,e=Open(l,r,n);if e!=nil{t.Fatal(e)}
 claim:=n.Add(time.Second);l,j,e:=Claim(l,r.DeviceID,r.Stream,claim);if e!=nil||j==nil||j.ID!=2{t.Fatal(j,e)}
 if DispatchStatus(l.Records[0],claim)!="manual_only"||DispatchStatus(l.Records[1],n.Add(DispatchWindow))!="dispatch_expired"{t.Fatal(l)}
 if _,_,e=ReportDelivery(l,r.DeviceID,r.ID,claim,"failed",nil,n.Add(DispatchWindow));e==nil{t.Fatal("expired report")}
 o:=Observation{"native",n.Add(time.Millisecond),claim.Add(time.Second),"present"}
 next,v,e:=ReportDelivery(l,r.DeviceID,r.ID,claim,"submitted",&o,claim.Add(2*time.Second));if e!=nil||v.Delivery.Outcome!="submission_reported"||v.Delivery.Observed!=nil{t.Fatal(v,e)}
 if _,_,e=Finish(next,r.ID,1,"cancel",nil,claim.Add(3*time.Second));e!=nil{t.Fatal(e)}
}

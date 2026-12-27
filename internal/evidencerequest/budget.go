package evidencerequest

import (
 "errors"
 "time"
)

const FleetClaims=8
const DeviceCooldown=time.Minute

// A cancelled request can still have a running collector. Keep its
// unreported reservation until expiry; this is a dispatch budget, not
// a guarantee that the remote process has stopped.
func reserved(r Request,now time.Time)bool{
 return r.Delivery!=nil&&r.Delivery.ReportedAt==nil&&now.Before(r.OpenedAt.Add(DispatchWindow))
}
func protectDelivery(r Request,now time.Time)bool{
 return reserved(r,now)||(r.Delivery!=nil&&now.Before(r.Delivery.ClaimedAt.Add(DeviceCooldown)))
}
type Budget struct{
 Status string `json:"status"`
 Reserved int `json:"reserved"`
 Available int `json:"available_native_requests"`
 Expired int `json:"expired_pending"`
 Manual int `json:"manual_pending"`
 Capacity int `json:"capacity"`
}
func ReviewBudget(l Ledger,now time.Time)Budget{
 if !Validate(l,now){return Budget{Status:"invalid_ledger",Capacity:FleetClaims}}
 b:=Budget{Status:"review_summary",Capacity:FleetClaims}
 for _,r:=range l.Records{
  if reserved(r,now){b.Reserved++}
  if r.Status!="awaiting_snapshot"{continue}
  switch DispatchStatus(r,now){case "available_for_poll":b.Available++;case "dispatch_expired":b.Expired++;case "manual_only":b.Manual++}
 }
 return b
}
// Both legacy and consolidated polls share the same durable budget. Existing
// historical claims are counted, even if they exceed the new admission cap.
func ClaimAny(l Ledger,device string,streams []string,now time.Time)(Ledger,*Job,error){
 if !Validate(l,now)||!validIdentity(device)||len(streams)==0||len(streams)>6{return l,nil,errors.New("invalid poll")}
 ready:=map[string]bool{}
 for _,s:=range streams{if ready[s]||!Allowed("coverage_gap",s){return l,nil,errors.New("invalid streams")};ready[s]=true}
 count:=0
 for _,r:=range l.Records{
  if reserved(r,now){count++}
  if r.DeviceID==device&&protectDelivery(r,now){return l,nil,nil}
 }
 if count>=FleetClaims{return l,nil,nil}
 best:=-1
 for i,r:=range l.Records{
  if r.DeviceID!=device||!ready[r.Stream]||DispatchStatus(r,now)!="available_for_poll"||!now.After(r.OpenedAt)||!campaignAdmits(l,r.ID,now){continue}
  // Hypothesis-specific requests precede generic coverage refreshes. Within
  // either class the immutable request ID supplies FIFO order.
  if best<0||(l.Records[best].Hypothesis=="coverage_gap"&&r.Hypothesis!="coverage_gap"){best=i}
 }
 if best<0{return l,nil,nil}
 r:=l.Records[best];r.Delivery=&Delivery{ClaimedAt:now}
 next:=l;next.Records=append([]Request{},l.Records...);next.Records[best]=r
 if !Validate(next,now){return l,nil,errors.New("invalid claim")}
 return next,&Job{r.ID,device,r.Stream,now,r.OpenedAt.Add(DispatchWindow)},nil
}

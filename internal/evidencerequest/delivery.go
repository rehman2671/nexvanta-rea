package evidencerequest

import (
 "errors"
 "time"
)

const DispatchWindow=15*time.Minute

type Delivery struct {
 ClaimedAt time.Time `json:"claimed_at"`
 ReportedAt *time.Time `json:"reported_at,omitempty"`
 Outcome string `json:"outcome,omitempty"`
 Observed *Observation `json:"matching_snapshot,omitempty"`
}
type Job struct {
 ID uint64 `json:"id"`
 DeviceID string `json:"device_id"`
 Stream string `json:"stream"`
 ClaimedAt time.Time `json:"claimed_at"`
 ExpiresAt time.Time `json:"expires_at"`
}
func DispatchStatus(r Request,now time.Time)string{
 if r.Source!="native"{return "manual_only"}
 if r.Delivery!=nil&&r.Delivery.ReportedAt!=nil{return r.Delivery.Outcome}
 if r.Status!="awaiting_snapshot"{return "request_closed"}
 if !now.Before(r.OpenedAt.Add(DispatchWindow)){return "dispatch_expired"}
 if r.Delivery!=nil{return "claimed_unreported"}
 return "available_for_poll"
}
func validDelivery(r Request,now time.Time)bool{
 d:=r.Delivery;if d==nil{return true}
 deadline:=r.OpenedAt.Add(DispatchWindow)
 if r.Source!="native"||!d.ClaimedAt.After(r.OpenedAt)||!d.ClaimedAt.Before(deadline)||d.ClaimedAt.After(now){return false}
 if r.FinishedAt!=nil&&!d.ClaimedAt.Before(*r.FinishedAt){return false}
 if d.ReportedAt==nil{return d.Outcome==""&&d.Observed==nil}
 if !d.ReportedAt.After(d.ClaimedAt)||!d.ReportedAt.Before(deadline)||d.ReportedAt.After(now)||(r.FinishedAt!=nil&&!d.ReportedAt.Before(*r.FinishedAt)){return false}
 switch d.Outcome{
 case "collection_failed":return d.Observed==nil
 case "submission_reported":return d.Observed==nil
 case "matching_snapshot_observed":return d.Observed!=nil&&qualifies(r,*d.Observed,*d.ReportedAt)&&d.Observed.Collected.After(d.ClaimedAt)&&d.Observed.Received.After(d.ClaimedAt)
 }
 return false
}
// One durable claim per request. A lost response does not authorize replay.
// The administrator review revision and agent delivery state are independent.
func Claim(l Ledger,device,stream string,now time.Time)(Ledger,*Job,error){
 if !Validate(l,now)||!validIdentity(device)||!Allowed("coverage_gap",stream){return l,nil,errors.New("invalid poll")}
 for _,r:=range l.Records{if r.DeviceID==device&&r.Stream==stream&&DispatchStatus(r,now)=="claimed_unreported"{return l,nil,nil}}
 for i,r:=range l.Records{
  if r.DeviceID!=device||r.Stream!=stream||DispatchStatus(r,now)!="available_for_poll"||!now.After(r.OpenedAt){continue}
  r.Delivery=&Delivery{ClaimedAt:now}
  next:=l;next.Records=append([]Request{},l.Records...);next.Records[i]=r
  if !Validate(next,now){return l,nil,errors.New("invalid claim")}
  return next,&Job{r.ID,device,stream,now,r.OpenedAt.Add(DispatchWindow)},nil
 }
 return l,nil,nil
}
func ReportDelivery(l Ledger,device string,id uint64,claim time.Time,outcome string,o *Observation,now time.Time)(Ledger,Request,error){
 bad:=func()(Ledger,Request,error){return l,Request{},errors.New("delivery report rejected")}
 if !Validate(l,now){return bad()}
 for i,r:=range l.Records{if r.ID==id&&r.DeviceID==device{
  if DispatchStatus(r,now)!="claimed_unreported"||!r.Delivery.ClaimedAt.Equal(claim)||!now.After(claim){return bad()}
  d:=*r.Delivery;d.ReportedAt=&now
  switch outcome{
  case "failed":if o!=nil{return bad()};d.Outcome="collection_failed"
  case "submitted":
   d.Outcome="submission_reported"
   if o!=nil&&qualifies(r,*o,now)&&o.Collected.After(claim)&&o.Received.After(claim){v:=*o;d.Observed=&v;d.Outcome="matching_snapshot_observed"}
  default:return bad()
  }
  r.Delivery=&d;next:=l;next.Records=append([]Request{},l.Records...);next.Records[i]=r
  if !Validate(next,now){return bad()};return next,r,nil
 }}
 return bad()
}
func ValidJob(j Job,device,stream string,now time.Time)bool{
 return j.ID>0&&validIdentity(device)&&j.DeviceID==device&&j.Stream==stream&&Allowed("coverage_gap",stream)&&!j.ClaimedAt.IsZero()&&!j.ClaimedAt.After(now.Add(time.Minute))&&j.ExpiresAt.After(now)&&j.ExpiresAt.After(j.ClaimedAt)&&j.ExpiresAt.Sub(j.ClaimedAt)<=DispatchWindow
}

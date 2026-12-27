package evidencerequest

import (
 "errors"
 "time"
)

const Limit = 64

type Observation struct {
 Source string `json:"source"`
 Collected time.Time `json:"collected_at"`
 Received time.Time `json:"received_at"`
 Hypothesis string `json:"hypothesis_projection"`
}
type Request struct {
 ID uint64 `json:"id"`
 Revision uint64 `json:"revision"`
 DeviceID string `json:"device_id"`
 Source string `json:"source"`
 Stream string `json:"stream"`
 Hypothesis string `json:"hypothesis"`
 OpenedAt time.Time `json:"opened_at"`
 Status string `json:"status"`
 FinishedAt *time.Time `json:"finished_at,omitempty"`
 Evidence *Observation `json:"evidence,omitempty"`
 Delivery *Delivery `json:"delivery,omitempty"`
 AutomaticResolution bool `json:"automatic_resolution,omitempty"`
 RetryOf uint64 `json:"retry_of,omitempty"`
 RetryAttempt int `json:"retry_attempt,omitempty"`
 RetriedBy uint64 `json:"retried_by,omitempty"`
}
type Ledger struct {
 Sequence uint64 `json:"sequence"`
 Evicted uint64 `json:"evicted"`
 Records []Request `json:"records"`
 CampaignSequence uint64 `json:"campaign_sequence,omitempty"`
 CampaignEvicted uint64 `json:"campaign_evicted,omitempty"`
 Campaigns []Campaign `json:"campaigns,omitempty"`
}
// Only existing bounded snapshot streams are requestable. A refresh cannot
// satisfy an external dump, power, workload or reproduction requirement.
func Allowed(h,stream string)bool{
 switch h{
 case "coverage_gap":switch stream{case "performance","system","application","inventory","drivers","software":return true}
 case "os_bugcheck_investigation","unclean_shutdown_power_or_reset_review":return stream=="system"
 case "application_fault_review":return stream=="application"
 case "resource_pressure_review","current_capacity_review":return stream=="performance"
 case "update_regression_review":return stream=="system"||stream=="application"
 case "driver_regression_review":return stream=="drivers"||stream=="system"
 case "application_compatibility_review":return stream=="software"||stream=="application"
 };return false
}
func validIdentity(s string)bool{
 if len(s)!=36{return false};for i,c:=range s{if i==8||i==13||i==18||i==23{if c!='-'{return false}}else if !(c>='0'&&c<='9'||c>='a'&&c<='f'){return false}};return true
}
func qualifies(r Request,o Observation,now time.Time)bool{
 if o.Source!=r.Source||!o.Collected.After(r.OpenedAt)||!o.Received.After(r.OpenedAt)||o.Collected.After(now)||o.Received.After(now){return false}
 // Agent collection clock may differ slightly from server receipt clock;
 // the adapter must independently validate the stored snapshot and freshness.
 if r.Hypothesis=="coverage_gap"{return o.Hypothesis=="not_applicable"}
 return o.Hypothesis=="present"||o.Hypothesis=="not_present_in_projection"
}
func Validate(l Ledger,now time.Time)bool{
 if now.IsZero()||len(l.Records)>Limit||l.Sequence<uint64(len(l.Records))||l.Sequence-uint64(len(l.Records))!=l.Evicted{return false}
 seen:=map[[4]string]bool{};var last uint64
 for _,r:=range l.Records{
  if r.ID<=last||r.ID>l.Sequence||!validIdentity(r.DeviceID)||(r.Source!="native"&&r.Source!="synthetic")||!Allowed(r.Hypothesis,r.Stream)||r.OpenedAt.IsZero()||r.OpenedAt.After(now){return false};last=r.ID
  if !validDelivery(r,now){return false}
  switch r.Status{
  case "awaiting_snapshot":
   k:=[4]string{r.DeviceID,r.Source,r.Stream,r.Hypothesis};if seen[k]||r.Revision!=1||r.FinishedAt!=nil||r.Evidence!=nil||r.AutomaticResolution{return false};seen[k]=true
  case "reassessed","cancelled","expired_unresolved":
   if r.Revision!=2||r.FinishedAt==nil||!r.FinishedAt.After(r.OpenedAt)||r.FinishedAt.After(now){return false}
   if r.Status=="reassessed"{if r.Evidence==nil||!qualifies(r,*r.Evidence,*r.FinishedAt){return false}}else if r.Evidence!=nil{return false}
   if r.AutomaticResolution{if r.Source!="native"||r.Status=="cancelled"||(r.Status=="reassessed"&&!autoQualifies(r,*r.Evidence,*r.FinishedAt)){return false}}
   if r.Status=="expired_unresolved"&&(!r.AutomaticResolution||r.FinishedAt.Before(r.OpenedAt.Add(DispatchWindow))){return false}
  default:return false
  }
 };return validCampaigns(l,now)&&validRetries(l)
}
func Open(l Ledger,r Request,now time.Time)(Ledger,Request,error){
 return openRequest(l,r,now,0)
}
func openRequest(l Ledger,r Request,now time.Time,protectID uint64)(Ledger,Request,error){
 bad:=func()(Ledger,Request,error){return l,Request{},errors.New("request admission rejected")}
 if !Validate(l,now)||l.Sequence==^uint64(0){return bad()}
 r.ID=l.Sequence+1;r.Revision=1;r.OpenedAt=now;r.Status="awaiting_snapshot";r.FinishedAt=nil;r.Evidence=nil;r.Delivery=nil;r.AutomaticResolution=false;r.RetryOf=0;r.RetryAttempt=0;r.RetriedBy=0
 next:=l;next.Records=append([]Request{},l.Records...)
 if len(next.Records)==Limit{
  i:=-1;for j,v:=range next.Records{if v.ID!=protectID&&v.Status!="awaiting_snapshot"&&!protectDelivery(v,now)&&!campaignPinned(l,v.ID)&&!retryPinned(l,v.ID){i=j;break}}
  if i<0{return bad()};next.Records=append(next.Records[:i],next.Records[i+1:]...);next.Evicted++
 }
 next.Sequence++;next.Records=append(next.Records,r)
 if !Validate(next,now){return bad()};return next,r,nil
}
// Evidence is supplied by the server, never by the request client.
func Finish(l Ledger,id,revision uint64,action string,o *Observation,now time.Time)(Ledger,Request,error){
 bad:=func()(Ledger,Request,error){return l,Request{},errors.New("request transition rejected")}
 if !Validate(l,now){return bad()}
 for i,r:=range l.Records{if r.ID==id{
  if r.Status!="awaiting_snapshot"||r.Revision!=revision||!now.After(r.OpenedAt){return bad()}
  switch action{case "reassess":if o==nil||!qualifies(r,*o,now){return bad()};v:=*o;r.Evidence=&v;r.Status="reassessed"
  case "auto_reassess":if !automaticChild(l,id)||o==nil||!autoQualifies(r,*o,now)||reserved(r,now){return bad()};v:=*o;r.Evidence=&v;r.Status="reassessed";r.AutomaticResolution=true
  case "expire":if !automaticChild(l,id)||o!=nil||now.Before(r.OpenedAt.Add(DispatchWindow)){return bad()};r.Status="expired_unresolved";r.AutomaticResolution=true
  case "cancel":if o!=nil{return bad()};r.Status="cancelled"
  default:return bad()}
  r.Revision++;r.FinishedAt=&now;next:=l;next.Records=append([]Request{},l.Records...);next.Records[i]=r
  if !Validate(next,now){return bad()};return next,r,nil
 }};return bad()
}

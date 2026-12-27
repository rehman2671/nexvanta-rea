package evidencerequest

import (
 "errors"
 "time"
)

const CampaignLimit=8
const CampaignTargets=16
const CampaignClaims=2

type CampaignTarget struct {
 DeviceID string `json:"device_id"`
 RequestID uint64 `json:"request_id"`
 FinalStatus string `json:"final_status,omitempty"`
}
type Campaign struct {
 ID uint64 `json:"id"`
 Revision uint64 `json:"revision"`
 Stream string `json:"stream"`
 Hypothesis string `json:"hypothesis"`
 OpenedAt time.Time `json:"opened_at"`
 ClosedAt *time.Time `json:"closed_at,omitempty"`
 Status string `json:"status"`
 Targets []CampaignTarget `json:"targets"`
 Automatic bool `json:"automatic,omitempty"`
 AutoClosed bool `json:"auto_closed,omitempty"`
}
func campaignRequest(l Ledger,id uint64)*Request{
 for i:=range l.Records{if l.Records[i].ID==id{return &l.Records[i]}};return nil
}
func validCampaigns(l Ledger,now time.Time)bool{
 if len(l.Campaigns)>CampaignLimit||l.CampaignSequence<uint64(len(l.Campaigns))||l.CampaignSequence-uint64(len(l.Campaigns))!=l.CampaignEvicted{return false}
 var last uint64;used:=map[uint64]bool{}
 for _,c:=range l.Campaigns{
  if c.ID<=last||c.ID>l.CampaignSequence||!Allowed(c.Hypothesis,c.Stream)||c.OpenedAt.IsZero()||c.OpenedAt.After(now)||len(c.Targets)==0||len(c.Targets)>CampaignTargets{return false};last=c.ID
  switch c.Status{case "open":if c.Revision!=1||c.ClosedAt!=nil{return false};case "closed","cancelled":if c.Revision!=2||c.ClosedAt==nil||!c.ClosedAt.After(c.OpenedAt)||c.ClosedAt.After(now){return false};default:return false}
  if c.AutoClosed&&(!c.Automatic||c.Status!="closed"){return false}
  seen:=map[string]bool{}
  for _,t:=range c.Targets{
   if !validIdentity(t.DeviceID)||seen[t.DeviceID]||t.RequestID==0||t.RequestID>l.Sequence||used[t.RequestID]{return false};seen[t.DeviceID]=true;used[t.RequestID]=true
   r:=campaignRequest(l,t.RequestID)
   if r!=nil&&(r.DeviceID!=t.DeviceID||r.Source!="native"||r.Stream!=c.Stream||r.Hypothesis!=c.Hypothesis||!r.OpenedAt.Equal(c.OpenedAt)){return false}
   if c.Status=="open"{if r==nil||t.FinalStatus!=""{return false}}else{
    if t.FinalStatus!="reassessed"&&t.FinalStatus!="cancelled"&&(t.FinalStatus!="expired_unresolved"||!c.Automatic){return false}
    if r==nil{if l.Evicted==0{return false}}else if r.Status!=t.FinalStatus||r.FinishedAt==nil||r.FinishedAt.After(*c.ClosedAt){return false}
   }
  }
 };return true
}
func campaignPinned(l Ledger,id uint64)bool{
 for _,c:=range l.Campaigns{if c.Status=="open"{for _,t:=range c.Targets{if t.RequestID==id{return true}}}};return false
}
func campaignAdmits(l Ledger,id uint64,now time.Time)bool{
 for _,c:=range l.Campaigns{if c.Status=="open"{
  member:=false;count:=0
  for _,t:=range c.Targets{if t.RequestID==id{member=true};if r:=campaignRequest(l,t.RequestID);r!=nil&&reserved(*r,now){count++}}
  if member{return count<CampaignClaims}
 }};return true
}
// All targets are explicitly selected and checked by the caller. Admission
// is atomic: neither child requests nor evictions escape a failed batch.
func OpenCampaign(l Ledger,devices []string,stream,hypothesis string,now time.Time)(Ledger,Campaign,error){
 bad:=func()(Ledger,Campaign,error){return l,Campaign{},errors.New("campaign admission rejected")}
 if !Validate(l,now)||len(devices)==0||len(devices)>CampaignTargets||!Allowed(hypothesis,stream)||l.CampaignSequence==^uint64(0){return bad()}
 seen:=map[string]bool{};for _,id:=range devices{if !validIdentity(id)||seen[id]{return bad()};seen[id]=true}
 next:=l;next.Campaigns=append([]Campaign{},l.Campaigns...)
 if len(next.Campaigns)==CampaignLimit{
  i:=-1;for j,c:=range next.Campaigns{if c.Status!="open"{i=j;break}};if i<0{return bad()}
  next.Campaigns=append(next.Campaigns[:i],next.Campaigns[i+1:]...);next.CampaignEvicted++
 }
 c:=Campaign{ID:l.CampaignSequence+1,Revision:1,Stream:stream,Hypothesis:hypothesis,OpenedAt:now,Status:"open",Targets:[]CampaignTarget{}}
 for _,id:=range devices{
  n,r,err:=Open(next,Request{DeviceID:id,Source:"native",Stream:stream,Hypothesis:hypothesis},now);if err!=nil{return bad()};next=n;c.Targets=append(c.Targets,CampaignTarget{DeviceID:id,RequestID:r.ID})
 }
 next.CampaignSequence++;next.Campaigns=append(next.Campaigns,c)
 if !Validate(next,now){return bad()};return next,c,nil
}
// Close requires all children terminal; cancel atomically cancels only
// remaining pending children. Issued remote executions are not revoked.
func FinishCampaign(l Ledger,id,revision uint64,action string,now time.Time)(Ledger,Campaign,error){
 bad:=func()(Ledger,Campaign,error){return l,Campaign{},errors.New("campaign transition rejected")}
 if !Validate(l,now)||(action!="close"&&action!="cancel"){return bad()}
 for i,c:=range l.Campaigns{if c.ID==id{
  if c.Status!="open"||c.Revision!=revision||!now.After(c.OpenedAt){return bad()}
  next:=l;c.Targets=append([]CampaignTarget{},c.Targets...)
  for j,t:=range c.Targets{
   r:=campaignRequest(next,t.RequestID);if r==nil{return bad()}
   status:=r.Status
   if status=="awaiting_snapshot"{if action!="cancel"{return bad()};n,v,err:=Finish(next,r.ID,r.Revision,"cancel",nil,now);if err!=nil{return bad()};next=n;status=v.Status}
   c.Targets[j].FinalStatus=status
  }
  c.Status="closed";if action=="cancel"{c.Status="cancelled"};c.Revision++;c.ClosedAt=&now
  next.Campaigns=append([]Campaign{},next.Campaigns...);next.Campaigns[i]=c
  if !Validate(next,now){return bad()};return next,c,nil
 }};return bad()
}
type TargetReview struct{
 CampaignTarget
 RequestStatus string `json:"request_status"`
 Dispatch string `json:"dispatch_status"`
}
type CampaignReview struct{
 Campaign
 Pending int `json:"pending"`
 Reassessed int `json:"reassessed"`
 Cancelled int `json:"cancelled"`
 Expired int `json:"expired_unresolved"`
 Reserved int `json:"reserved"`
 Rows []TargetReview `json:"rows"`
}
func ReviewCampaigns(l Ledger,now time.Time)([]CampaignReview,bool){
 out:=[]CampaignReview{};if !Validate(l,now){return out,false}
 for _,c:=range l.Campaigns{
  v:=CampaignReview{Campaign:c,Rows:[]TargetReview{}}
  for _,t:=range c.Targets{
   row:=TargetReview{CampaignTarget:t,RequestStatus:t.FinalStatus,Dispatch:"not_retained"}
   if r:=campaignRequest(l,t.RequestID);r!=nil{row.RequestStatus=r.Status;row.Dispatch=DispatchStatus(*r,now);if reserved(*r,now){v.Reserved++}}
   switch row.RequestStatus{case "awaiting_snapshot":v.Pending++;case "reassessed":v.Reassessed++;case "cancelled":v.Cancelled++;case "expired_unresolved":v.Expired++};v.Rows=append(v.Rows,row)
  };out=append(out,v)
 };return out,true
}

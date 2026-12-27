package evidencerequest

import (
 "errors"
 "sort"
 "time"
)

const AutoScanLimit=8

// A group is a point-in-time selection, not an open-ended authorization.
// Canonical ordering and exact membership confirmation prevent silent expansion.
func ConfirmGroup(current,confirmed []string)bool{
 if len(current)==0||len(current)>CampaignTargets||len(current)!=len(confirmed){return false}
 a:=append([]string{},current...);b:=append([]string{},confirmed...);sort.Strings(a);sort.Strings(b)
 for i,id:=range a{if !validIdentity(id)||id!=b[i]||(i>0&&a[i-1]==id){return false}}
 return true
}
func OpenAutomaticCampaign(l Ledger,current,confirmed []string,stream,hypothesis string,now time.Time)(Ledger,Campaign,error){
 if !ConfirmGroup(current,confirmed){return l,Campaign{},errors.New("group membership changed")}
 ids:=append([]string{},current...);sort.Strings(ids)
 next,c,err:=OpenCampaign(l,ids,stream,hypothesis,now);if err!=nil{return l,Campaign{},err}
 c.Automatic=true;next.Campaigns[len(next.Campaigns)-1]=c
 if !Validate(next,now){return l,Campaign{},errors.New("invalid automatic campaign")};return next,c,nil
}
func automaticChild(l Ledger,id uint64)bool{
 if r:=campaignRequest(l,id);r!=nil&&r.RetryOf!=0{return true}
 for _,c:=range l.Campaigns{if c.Automatic&&c.Status=="open"{for _,t:=range c.Targets{if t.RequestID==id{return true}}}};return false
}
func autoQualifies(r Request,o Observation,now time.Time)bool{
 deadline:=r.OpenedAt.Add(DispatchWindow)
 return qualifies(r,o,now)&&o.Collected.Before(deadline)&&o.Received.Before(deadline)
}
// Observation callback supplies only currently eligible server-side telemetry.
// No writes occur here. Caller commits the entire result once, or discards it.
// An in-flight unreported claim is left alone until expiry or result delivery.
func AdvanceAutomatic(l Ledger,now time.Time,observe func(Request)*Observation)(Ledger,int,error){
 if !Validate(l,now)||observe==nil{return l,0,errors.New("invalid campaign scan")}
 next:=l;changes:=0
 for _,c:=range l.Campaigns{
  if !c.Automatic||c.Status!="open"||!now.After(c.OpenedAt){continue}
  for _,t:=range c.Targets{
   if changes>=AutoScanLimit{return next,changes,nil}
   r:=campaignRequest(next,t.RequestID);if r==nil{return l,0,errors.New("missing campaign child")}
   if r.Status!="awaiting_snapshot"||reserved(*r,now){continue}
   o:=observe(*r);action:=""
   if o!=nil&&autoQualifies(*r,*o,now){action="auto_reassess"}else if !now.Before(r.OpenedAt.Add(DispatchWindow)){action="expire";o=nil}
   if action==""{continue}
   n,_,err:=Finish(next,r.ID,r.Revision,action,o,now);if err!=nil{return l,0,err};next=n;changes++
  }
  if changes>=AutoScanLimit{return next,changes,nil}
  ready:=true
  for _,t:=range c.Targets{if campaignRequest(next,t.RequestID).Status=="awaiting_snapshot"{ready=false;break}}
  if ready{
   n,closed,err:=FinishCampaign(next,c.ID,c.Revision,"close",now);if err!=nil{return l,0,err}
   closed.AutoClosed=true
   for i,v:=range n.Campaigns{if v.ID==c.ID{n.Campaigns[i]=closed;break}}
   if !Validate(n,now){return l,0,errors.New("invalid automatic closure")};next=n;changes++
  }
 }
 // Retries are individually authorized, outside closed campaign membership.
 for _,r:=range l.Records{
  if changes>=AutoScanLimit{return next,changes,nil}
  if r.RetryOf==0||r.Status!="awaiting_snapshot"||!now.After(r.OpenedAt)||reserved(r,now){continue}
  o:=observe(r);action:=""
  if o!=nil&&autoQualifies(r,*o,now){action="auto_reassess"}else if !now.Before(r.OpenedAt.Add(DispatchWindow)){action="expire";o=nil}
  if action==""{continue}
  n,_,err:=Finish(next,r.ID,r.Revision,action,o,now);if err!=nil{return l,0,err};next=n;changes++
 }
 return next,changes,nil
}

package diagnosticsession

import (
 "errors"
 "time"
)

type ResponsibilityEvent struct {
 At time.Time `json:"at"`
 Kind string `json:"kind"`
 ReferenceAt time.Time `json:"reference_at"`
 Label string `json:"label"`
}
type ResponsibilityRequest struct {
 ExpectedRevision uint64 `json:"expected_revision"`
 Action string `json:"action"`
 Label string `json:"label"`
}
type ResponsibilityReview struct {
 OwnerAccepted bool `json:"owner_accepted"`
 Unacknowledged int `json:"unacknowledged_notices"`
}
type ClosureEvidence struct {
 RecoveredAt time.Time `json:"incident_recovered_at"`
 TaskRestoredAt *time.Time `json:"task_restored_at,omitempty"`
 LastFinished time.Time `json:"component_last_finished"`
 CaptureAt time.Time `json:"capture_at"`
 ReviewedAt time.Time `json:"reviewed_at"`
}
func validResponsibility(s Session)bool{
 c:=s.Case
 if len(c.Responsibility)>MaxOwners+len(requirementKinds){return false}
 last:=c.Link.LinkedAt
 seen:=map[time.Time]bool{}
 for _,e:=range c.Responsibility{
  if !e.At.After(last)||e.At.After(s.UpdatedAt)||!e.At.After(e.ReferenceAt)||seen[e.ReferenceAt]{return false}
  found:=false
  switch e.Kind{
  case "owner_accepted":
   for _,o:=range c.Owners{if o.At.Equal(e.ReferenceAt)&&o.Owner==e.Label{found=true};if o.At.After(e.ReferenceAt)&&!o.At.After(e.At){return false}}
  case "notice_acknowledged":
   for _,n:=range c.Notices{if n.QueuedAt.Equal(e.ReferenceAt)&&n.Milestone==e.Label{found=true}}
  default:return false
  }
  if !found{return false}
  seen[e.ReferenceAt]=true;last=e.At
 }
 if c.Closure!=nil{
  if s.ClosedAt==nil||!c.Closure.ReviewedAt.Equal(*s.ClosedAt)||!ClosureReady(s,*c.Closure){return false}
 }
 return true
}
func ReviewResponsibility(s Session)ResponsibilityReview{
 r:=ResponsibilityReview{}
 if s.Case==nil{return r}
 c:=s.Case
 for _,n:=range c.Notices{if !NoticeAcknowledged(s,n){r.Unacknowledged++}}
 if len(c.Owners)>0{
  o:=c.Owners[len(c.Owners)-1]
  for _,e:=range c.Responsibility{if e.Kind=="owner_accepted"&&e.ReferenceAt.Equal(o.At)&&e.Label==o.Owner{r.OwnerAccepted=true}}
 }
 return r
}
func NoticeAcknowledged(s Session,n CaseNotice)bool{
 for _,e:=range s.Case.Responsibility{if e.Kind=="notice_acknowledged"&&e.ReferenceAt.Equal(n.QueuedAt)&&e.Label==n.Milestone{return true}}
 return false
}
// Acceptance and acknowledgment are explicit lab-admin assertions. Neither
// attests a named person's identity nor requires receiver delivery.
func ApplyResponsibility(l Ledger,id uint64,in ResponsibilityRequest,now time.Time)(Ledger,Session,error){
 return mutateCase(l,id,in.ExpectedRevision,now,func(s Session)(Session,bool){
  if s.Case==nil{return s,false}
  c:=*s.Case
  e:=ResponsibilityEvent{At:now,Kind:in.Action,Label:in.Label}
  switch in.Action{
  case "owner_accepted":
   if len(c.Owners)==0||ReviewResponsibility(s).OwnerAccepted{return s,false}
   o:=c.Owners[len(c.Owners)-1];if o.Owner!=in.Label{return s,false};e.ReferenceAt=o.At
  case "notice_acknowledged":
   for _,n:=range c.Notices{if n.Milestone==in.Label&&!NoticeAcknowledged(s,n){e.ReferenceAt=n.QueuedAt;break}}
   if e.ReferenceAt.IsZero(){return s,false}
  default:return s,false
  }
  c.Responsibility=append(append([]ResponsibilityEvent{},c.Responsibility...),e);s.Case=&c;return s,true
 })
}
// Evidence is assembled server-side, never supplied by HTTP clients. This
// validates chronology and responsibility, not the independent source ledgers.
func ClosureReady(s Session,e ClosureEvidence)bool{
 if s.Case==nil||len(s.Captures)==0{return false}
 c:=s.Case;latest:=s.Captures[len(s.Captures)-1];r:=ReviewResponsibility(s)
 if !r.OwnerAccepted||r.Unacknowledged!=0||latest.Status!="answered"||!latest.At.Equal(e.CaptureAt)||!latest.At.After(c.Link.LinkedAt)||e.RecoveredAt.IsZero()||e.RecoveredAt.Before(c.Link.IncidentOpenedAt)||!latest.At.After(e.RecoveredAt)||e.LastFinished.Before(e.RecoveredAt)||e.LastFinished.After(e.ReviewedAt)||e.ReviewedAt.Sub(e.LastFinished)>2*time.Minute||e.ReviewedAt.Before(latest.At)||e.ReviewedAt.Sub(latest.At)>2*time.Minute{return false}
 if c.Link.TaskID==0{if e.TaskRestoredAt!=nil{return false}}else if e.TaskRestoredAt==nil||e.TaskRestoredAt.Before(*c.Link.TaskOpenedAt)||!latest.At.After(*e.TaskRestoredAt)||e.LastFinished.Before(*e.TaskRestoredAt){return false}
 if len(c.Assessments)==0||!c.Assessments[len(c.Assessments)-1].CaptureAt.Equal(latest.At)||c.Assessments[len(c.Assessments)-1].At.After(e.ReviewedAt){return false}
 return true
}
func CloseReviewedCase(l Ledger,id,revision uint64,e ClosureEvidence)(Ledger,Session,error){
 reject:=func()(Ledger,Session,error){return l,Session{},errors.New("closure review rejected")}
 if !Validate(l,e.ReviewedAt){return reject()}
 for i,s:=range l.Sessions{
  if s.ID!=id{continue}
  if s.ClosedAt!=nil||s.Revision!=revision||!ClosureReady(s,e){return reject()}
  next,v,err:=Apply(l,id,Change{ExpectedRevision:revision,Action:"close"},nil,e.ReviewedAt)
  if err!=nil{return reject()}
  c:=*v.Case
  if e.TaskRestoredAt!=nil{stamp:=*e.TaskRestoredAt;e.TaskRestoredAt=&stamp}
  c.Closure=&e;v.Case=&c;next.Sessions[i]=v
  if !Validate(next,e.ReviewedAt){return reject()}
  return next,v,nil
 }
 return reject()
}

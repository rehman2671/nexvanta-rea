package diagnosticsession

import (
 "sort"
 "time"
)

const MaxOwners=4
const MaxCaseEscalations=3

type CaseOwner struct {
 At time.Time `json:"at"`
 Owner string `json:"owner"`
}
type CaseEscalation struct {
 At time.Time `json:"at"`
 Milestone string `json:"milestone"`
}
type CaseOperation struct {
 ExpectedRevision uint64 `json:"expected_revision"`
 Action string `json:"action"`
 Owner string `json:"owner"`
 Milestone string `json:"milestone"`
}
type CaseRequirement struct {
 Kind string `json:"kind"`
 DueAt time.Time `json:"due_at"`
 Status string `json:"status"`
 EscalatedAt *time.Time `json:"escalated_at,omitempty"`
 NoticeQueuedAt *time.Time `json:"notice_queued_at,omitempty"`
}
type CaseReview struct {
 ID uint64 `json:"id"`
 Revision uint64 `json:"revision"`
 IncidentID uint64 `json:"incident_id"`
 Component string `json:"component"`
 Priority int `json:"priority"`
 Owner string `json:"owner,omitempty"`
 Responsibility ResponsibilityReview `json:"responsibility"`
 Requirements []CaseRequirement `json:"requirements"`
 Overdue int `json:"overdue"`
 NextCheck string `json:"next_check"`
}
func casePolicy(l CaseLink)(int,[3]time.Duration){
 if l.IncidentRule=="worker_stopped"||(l.Component=="persistence"&&l.IncidentRule=="repeated_failure"){return 1,[3]time.Duration{time.Hour,2*time.Hour,4*time.Hour}}
 if l.IncidentRule=="repeated_failure"||l.IncidentRule=="worker_stale"{return 2,[3]time.Duration{4*time.Hour,8*time.Hour,24*time.Hour}}
 return 3,[3]time.Duration{8*time.Hour,24*time.Hour,48*time.Hour}
}
var requirementKinds=[3]string{"ownership","capture","assessment"}
func validOwner(v string)bool{
 if len(v)==0||len(v)>48{return false}
 for _,r:=range v{if !(r>='a'&&r<='z'||r>='A'&&r<='Z'||r>='0'&&r<='9'||r=='_'||r=='-'||r=='.'){return false}}
 return true
}
func validOperations(s Session)bool{
 c:=s.Case
 if len(c.Owners)>MaxOwners||len(c.Escalations)>MaxCaseEscalations{return false}
 last:=c.Link.LinkedAt;owner:=""
 for _,o:=range c.Owners{if !o.At.After(last)||o.At.After(s.UpdatedAt)||!validOwner(o.Owner)||o.Owner==owner{return false};last=o.At;owner=o.Owner}
 last=c.Link.LinkedAt;seen:=map[string]bool{};_,due:=casePolicy(c.Link)
 for _,e:=range c.Escalations{
  idx:=-1;for i,k:=range requirementKinds{if e.Milestone==k{idx=i;break}}
  if idx<0||seen[e.Milestone]||!e.At.After(last)||e.At.After(s.UpdatedAt)||e.At.Before(c.Link.LinkedAt.Add(due[idx])){return false}
  seen[e.Milestone]=true;last=e.At
 }
 return true
}
// Current outstanding review requirements, not reconstructed historical SLA
// attainment. A newer or evicted capture can reopen a requirement. Deadlines
// remain anchored to the original link, not to reassignment or new captures.
func ReviewCase(s Session,now time.Time)CaseReview{
 c:=s.Case;p,due:=casePolicy(c.Link)
 r:=CaseReview{ID:s.ID,Revision:s.Revision,IncidentID:c.Link.IncidentID,Component:c.Link.Component,Priority:p,Requirements:[]CaseRequirement{},NextCheck:"Review case and linked incident separately; no resolution inferred."}
 r.Responsibility=ReviewResponsibility(s)
 if len(c.Owners)>0{r.Owner=c.Owners[len(c.Owners)-1].Owner}
 latest:=s.Captures[len(s.Captures)-1]
 captured:=latest.At.After(c.Link.LinkedAt)&&latest.Status=="answered"
 assessed:=false
 if captured&&len(c.Assessments)>0{assessed=c.Assessments[len(c.Assessments)-1].CaptureAt.Equal(latest.At)}
 done:=[3]bool{r.Owner!="",captured,assessed}
 checks:=[3]string{"Assign an investigation owner.","Obtain a post-link answered diagnostic capture; coverage may still be incomplete.","Record an administrator assessment of the latest answered capture."}
 for i,k:=range requirementKinds{
  req:=CaseRequirement{Kind:k,DueAt:c.Link.LinkedAt.Add(due[i]),Status:"pending"}
  if done[i]{req.Status="recorded"}else if s.ClosedAt!=nil{req.Status="closed_unmet"}else if !now.Before(req.DueAt){req.Status="overdue";r.Overdue++}
  for _,e:=range c.Escalations{if e.Milestone==k{stamp:=e.At;req.EscalatedAt=&stamp}}
  for _,n:=range c.Notices{if n.Milestone==k{stamp:=n.QueuedAt;req.NoticeQueuedAt=&stamp}}
  r.Requirements=append(r.Requirements,req)
 }
 for _,req:=range r.Requirements{if req.Status=="overdue"{for i,k:=range requirementKinds{if req.Kind==k{r.NextCheck=checks[i]}};return r}}
 for i,req:=range r.Requirements{if req.Status=="pending"{r.NextCheck=checks[i];break}}
 return r
}
func CaseQueue(l Ledger,now time.Time)([]CaseReview,bool){
 if !Validate(l,now){return nil,false}
 rows:=[]CaseReview{}
 for _,s:=range l.Sessions{if s.Case!=nil&&s.ClosedAt==nil{rows=append(rows,ReviewCase(s,now))}}
 sort.Slice(rows,func(i,j int)bool{a,b:=rows[i],rows[j];if (a.Overdue>0)!=(b.Overdue>0){return a.Overdue>0};if a.Priority!=b.Priority{return a.Priority<b.Priority};if a.Overdue!=b.Overdue{return a.Overdue>b.Overdue};return a.ID<b.ID})
 return rows,true
}
func ApplyCaseOperation(l Ledger,id uint64,in CaseOperation,now time.Time)(Ledger,Session,error){
 return mutateCase(l,id,in.ExpectedRevision,now,func(s Session)(Session,bool){
  if s.Case==nil{return s,false}
  c:=*s.Case
  switch in.Action{
  case "assign":
   if in.Milestone!=""||!validOwner(in.Owner)||len(c.Owners)>=MaxOwners||(len(c.Owners)>0&&c.Owners[len(c.Owners)-1].Owner==in.Owner){return s,false}
   c.Owners=append(append([]CaseOwner{},c.Owners...),CaseOwner{now,in.Owner})
  case "record_escalation":
   if in.Owner!=""||len(c.Escalations)>=MaxCaseEscalations{return s,false}
   eligible:=false;for _,r:=range ReviewCase(s,now).Requirements{if r.Kind==in.Milestone&&r.Status=="overdue"&&r.EscalatedAt==nil{eligible=true}}
   if !eligible{return s,false}
   c.Escalations=append(append([]CaseEscalation{},c.Escalations...),CaseEscalation{now,in.Milestone})
  default:return s,false
  }
  s.Case=&c;return s,true
 })
}

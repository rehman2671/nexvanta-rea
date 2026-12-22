package diagnosticsession

import "time"

// Notice is a durable enqueue marker, not a delivery or acknowledgment.
type CaseNotice struct {
 Milestone string `json:"milestone"`
 DueAt time.Time `json:"due_at"`
 QueuedAt time.Time `json:"queued_at"`
}
func validNotices(s Session)bool{
 c:=s.Case
 if len(c.Notices)>len(requirementKinds){return false}
 _,due:=casePolicy(c.Link)
 last:=c.Link.LinkedAt
 seen:=map[string]bool{}
 for _,n:=range c.Notices{
  idx:=-1
  for i,k:=range requirementKinds{if n.Milestone==k{idx=i;break}}
  if idx<0||seen[n.Milestone]||!n.DueAt.Equal(c.Link.LinkedAt.Add(due[idx]))||n.QueuedAt.Before(n.DueAt)||!n.QueuedAt.After(last)||n.QueuedAt.After(s.UpdatedAt){return false}
  seen[n.Milestone]=true;last=n.QueuedAt
 }
 return true
}
// Prepare only. The caller must commit this candidate and its outbox notice
// atomically. A manual escalation is independent of notification enqueueing.
func QueueCaseNotice(l Ledger,id,revision uint64,milestone string,now time.Time)(Ledger,Session,error){
 return mutateCase(l,id,revision,now,func(s Session)(Session,bool){
  if s.Case==nil{return s,false}
  c:=*s.Case
  for _,r:=range ReviewCase(s,now).Requirements{
   if r.Kind!=milestone||r.Status!="overdue"||r.NoticeQueuedAt!=nil{continue}
   c.Notices=append(append([]CaseNotice{},c.Notices...),CaseNotice{milestone,r.DueAt,now})
   s.Case=&c;return s,true
  }
  return s,false
 })
}

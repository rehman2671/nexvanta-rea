package diagnosticsession

import (
 "errors"
 "time"
)

const MaxAssessments=4

// Link snapshots preserve identity even if the source ledger later evicts it.
// They establish an operator-selected association, not a causal relationship.
type CaseLink struct {
 IncidentID uint64 `json:"incident_id"`
 Component string `json:"component"`
 IncidentRule string `json:"incident_rule"`
 IncidentOpenedAt time.Time `json:"incident_opened_at"`
 TaskID uint64 `json:"task_id,omitempty"`
 TaskRule string `json:"task_rule,omitempty"`
 TaskOpenedAt *time.Time `json:"task_opened_at,omitempty"`
 LinkedAt time.Time `json:"linked_at"`
}
type Assessment struct {
 At time.Time `json:"at"`
 CaptureAt time.Time `json:"capture_at"`
 Classification string `json:"classification"`
 Rationale string `json:"rationale"`
}
type Case struct {
 Link CaseLink `json:"link"`
 Assessments []Assessment `json:"assessments"`
 Owners []CaseOwner `json:"ownership,omitempty"`
 Escalations []CaseEscalation `json:"escalations,omitempty"`
 Notices []CaseNotice `json:"notices,omitempty"`
 Responsibility []ResponsibilityEvent `json:"responsibility,omitempty"`
 Closure *ClosureEvidence `json:"closure_review,omitempty"`
}
type AssessmentRequest struct {
 ExpectedRevision uint64 `json:"expected_revision"`
 Classification string `json:"classification"`
 Rationale string `json:"rationale"`
}
func validCaseLink(v CaseLink,s Session)bool{
 if v.IncidentID==0||v.Component=="all"||(s.Scope!="all"&&s.Scope!=v.Component)||v.LinkedAt.Before(s.CreatedAt)||v.LinkedAt.After(s.UpdatedAt)||v.IncidentOpenedAt.IsZero()||v.IncidentOpenedAt.After(v.LinkedAt){return false}
 if _,ok:=Question(v.Component);!ok{return false}
 switch v.IncidentRule{case "worker_stopped","worker_stale","repeated_failure","repeated_blocked":default:return false}
 if v.TaskID==0{return v.TaskRule==""&&v.TaskOpenedAt==nil}
 return (v.TaskRule=="latency_growth"||v.TaskRule=="failure_frequency_growth")&&v.TaskOpenedAt!=nil&&!v.TaskOpenedAt.IsZero()&&!v.TaskOpenedAt.After(v.LinkedAt)
}
func validClassification(v string)bool{return v=="unknown"||v=="suspected_dependency"||v=="suspected_component_fault"||v=="evidence_inconclusive"}
func validCase(s Session)bool{
 if s.Case==nil{return true}
 c:=s.Case
 if !validCaseLink(c.Link,s)||len(c.Assessments)>MaxAssessments||!validOperations(s)||!validNotices(s)||!validResponsibility(s){return false}
 last:=c.Link.LinkedAt
 for _,a:=range c.Assessments{
  if !a.At.After(last)||a.At.After(s.UpdatedAt)||a.CaptureAt.Before(c.Link.LinkedAt)||a.CaptureAt.After(a.At)||!validClassification(a.Classification)||!validText(a.Rationale,MaxNoteBytes){return false}
  // A rolled-out capture is explicitly historical, never reconstructed.
  if !a.CaptureAt.Before(s.Captures[0].At){
   found:=false;for _,v:=range s.Captures{if v.At.Equal(a.CaptureAt){found=true;break}}
   if !found{return false}
  }else if s.CaptureEvicted==0{return false}
  last=a.At
 }
 return true
}
func mutateCase(l Ledger,id,revision uint64,now time.Time,apply func(Session)(Session,bool))(Ledger,Session,error){
 reject:=func()(Ledger,Session,error){return l,Session{},errors.New("case transition rejected")}
 if !Validate(l,now){return reject()}
 next:=l;next.Sessions=append([]Session{},l.Sessions...)
 for i,s:=range next.Sessions{
  if s.ID!=id{continue}
  if s.ClosedAt!=nil||s.Revision!=revision||s.Revision==^uint64(0)||!now.After(s.UpdatedAt){return reject()}
  s.UpdatedAt=now;s.Revision++
  var ok bool;s,ok=apply(s);if !ok{return reject()}
  next.Sessions[i]=s
  if !Validate(next,now){return reject()}
  return next,s,nil
 }
 return reject()
}
// Only server-validated source identities may be passed by the application.
func AttachCase(l Ledger,id,revision uint64,link CaseLink,now time.Time)(Ledger,Session,error){
 return mutateCase(l,id,revision,now,func(s Session)(Session,bool){
  if s.Case!=nil||!link.LinkedAt.Equal(now)||!validCaseLink(link,s){return s,false}
  for _,other:=range l.Sessions{if other.ClosedAt==nil&&other.Case!=nil&&other.Case.Link.IncidentID==link.IncidentID{return s,false}}
  if link.TaskOpenedAt!=nil{stamp:=*link.TaskOpenedAt;link.TaskOpenedAt=&stamp}
  s.Case=&Case{Link:link,Assessments:[]Assessment{}};return s,true
 })
}
func RecordAssessment(l Ledger,id uint64,in AssessmentRequest,now time.Time)(Ledger,Session,error){
 return mutateCase(l,id,in.ExpectedRevision,now,func(s Session)(Session,bool){
  if s.Case==nil||len(s.Case.Assessments)>=MaxAssessments||!validClassification(in.Classification)||!validText(in.Rationale,MaxNoteBytes){return s,false}
  c:=*s.Case
  latest:=s.Captures[len(s.Captures)-1]
  if latest.At.Before(c.Link.LinkedAt){return s,false}
  c.Assessments=append(append([]Assessment{},c.Assessments...),Assessment{now,latest.At,in.Classification,in.Rationale});s.Case=&c;return s,true
 })
}

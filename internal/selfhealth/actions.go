package selfhealth

import (
 "errors"
 "time"
)

const ProposalLimit = 24
const ProposalHistoryLimit = 64
const ApprovalTTL = 15*time.Minute

type ActionProposal struct {
 ID uint64 `json:"id"`
 Revision uint64 `json:"revision"`
 TaskID uint64 `json:"task_id"`
 TaskRevision uint64 `json:"task_revision"`
 Action string `json:"action"`
 Status string `json:"status"`
 CreatedAt time.Time `json:"created_at"`
 ApprovedAt *time.Time `json:"approved_at,omitempty"`
 FinishedAt *time.Time `json:"finished_at,omitempty"`
 AppliedTaskRevision uint64 `json:"applied_task_revision,omitempty"`
 PlaybookID string `json:"playbook_id,omitempty"`
}
type ActionLedger struct {
 Sequence uint64 `json:"sequence"`
 Active []ActionProposal `json:"active"`
 History []ActionProposal `json:"history"`
 Evicted uint64 `json:"evicted"`
}
type ProposalRequest struct {
 TaskID uint64 `json:"task_id"`
 TaskRevision uint64 `json:"task_revision"`
 Action string `json:"action"`
}
type ProposalTransition struct {
 ExpectedRevision uint64 `json:"expected_revision"`
 Action string `json:"action"`
}
func governedAction(a string)bool{return a=="record_action"||a=="retry_action"||a=="close"}
func validActionLedger(l ActionLedger,now time.Time)bool{
 retained:=uint64(len(l.Active)+len(l.History))
 if now.IsZero()||len(l.Active)>ProposalLimit||len(l.History)>ProposalHistoryLimit||retained>l.Sequence||l.Sequence-retained!=l.Evicted{return false}
 ids:=map[uint64]bool{};tasks:=map[uint64]bool{}
 for group,items:=range [][]ActionProposal{l.Active,l.History}{for _,p:=range items{
  if p.ID==0||p.ID>l.Sequence||ids[p.ID]||p.TaskID==0||p.TaskRevision<2||p.TaskRevision==^uint64(0)||!governedAction(p.Action)||p.CreatedAt.IsZero()||p.CreatedAt.After(now){return false};ids[p.ID]=true
  if p.PlaybookID!=""{if _,ok:=lookupPlaybook(p.PlaybookID);!ok||(p.Action!="record_action"&&p.Action!="retry_action"){return false}}
  if p.ApprovedAt!=nil&&(p.ApprovedAt.Before(p.CreatedAt)||!p.ApprovedAt.Before(p.CreatedAt.Add(ApprovalTTL))||p.ApprovedAt.After(now)){return false}
  if group==0{if tasks[p.TaskID]||p.FinishedAt!=nil||p.AppliedTaskRevision!=0{return false};tasks[p.TaskID]=true
   if p.Status=="proposed"{if p.Revision!=1||p.ApprovedAt!=nil{return false}}else if p.Status=="approved"{if p.Revision!=2||p.ApprovedAt==nil{return false}}else{return false}
  }else{
   if p.FinishedAt==nil||p.FinishedAt.Before(p.CreatedAt)||p.FinishedAt.After(now)||(p.ApprovedAt!=nil&&p.FinishedAt.Before(*p.ApprovedAt)){return false}
   switch p.Status{
   case "applied":if p.Revision!=3||p.ApprovedAt==nil||!p.FinishedAt.Before(p.CreatedAt.Add(ApprovalTTL))||p.AppliedTaskRevision!=p.TaskRevision+1{return false}
   case "cancelled","expired":want:=uint64(2);if p.ApprovedAt!=nil{want=3};if p.Revision!=want||p.AppliedTaskRevision!=0||(p.Status=="expired")!=(!p.FinishedAt.Before(p.CreatedAt.Add(ApprovalTTL))){return false}
   default:return false
   }
  }
 }}
 return true
}
func ValidateActionLedger(l ActionLedger,now time.Time)bool{return validActionLedger(l,now)}
func(l ActionLedger) copy()ActionLedger{l.Active=append([]ActionProposal(nil),l.Active...);l.History=append([]ActionProposal(nil),l.History...);return l}
func(p ActionProposal) command()PreventiveAction{return PreventiveAction{ExpectedRevision:p.TaskRevision,Action:p.Action}}
func CreateProposal(l ActionLedger,t PreventiveLedger,in ProposalRequest,r RiskReport)(ActionLedger,ActionProposal,error){return createProposal(l,t,in,"",r)}
func createProposal(l ActionLedger,t PreventiveLedger,in ProposalRequest,playbook string,r RiskReport)(ActionLedger,ActionProposal,error){
 if !validActionLedger(l,r.AsOf)||!governedAction(in.Action)||len(l.Active)>=ProposalLimit||l.Sequence==^uint64(0){return l,ActionProposal{},errors.New("invalid proposal")}
 for _,p:=range l.Active{if p.TaskID==in.TaskID{return l,ActionProposal{},errors.New("existing active proposal")}}
 p:=ActionProposal{ID:l.Sequence+1,Revision:1,TaskID:in.TaskID,TaskRevision:in.TaskRevision,Action:in.Action,Status:"proposed",CreatedAt:r.AsOf.UTC(),PlaybookID:playbook}
 if !playbookEligible(p,t){return l,ActionProposal{},errors.New("playbook not applicable to task")}
 // Validate the exact workflow transition without committing the candidate.
 if _,err:=ApplyPreventive(t,p.TaskID,p.command(),r);err!=nil{return l,ActionProposal{},err}
 next:=l.copy();next.Sequence++;next.Active=append(next.Active,p);return next,p,nil
}
// AdvanceProposal returns both candidates; the caller must persist them in
// one transaction. Applying only records a human-reported maintenance action
// or closes an evidence-qualified task; it never executes a system command.
func AdvanceProposal(l ActionLedger,t PreventiveLedger,id uint64,in ProposalTransition,r RiskReport)(ActionLedger,PreventiveLedger,ActionProposal,error){
 reject:=func(msg string)(ActionLedger,PreventiveLedger,ActionProposal,error){return l,t,ActionProposal{},errors.New(msg)}
 if !validActionLedger(l,r.AsOf){return reject("invalid action ledger")}
 next:=l.copy();now:=r.AsOf.UTC()
 for i,p:=range next.Active{
  if p.ID!=id{continue}
  if p.Revision!=in.ExpectedRevision{return reject("stale proposal revision")}
  expired:=!now.Before(p.CreatedAt.Add(ApprovalTTL))
  updated:=t
  switch in.Action{
  case "approve":
   if expired||p.Status!="proposed"||!playbookEligible(p,t){return reject("approval rejected")}
   if _,err:=ApplyPreventive(t,p.TaskID,p.command(),r);err!=nil{return reject("task transition no longer eligible")}
   p.ApprovedAt=&now;p.Status="approved";p.Revision++;next.Active[i]=p;return next,t,p,nil
  case "apply":
   if expired||p.Status!="approved"||!playbookEligible(p,t){return reject("apply rejected")}
   var err error;updated,err=ApplyPreventive(t,p.TaskID,p.command(),r);if err!=nil{return reject("task transition no longer eligible")}
   p.Status="applied";p.AppliedTaskRevision=p.TaskRevision+1
  case "cancel":
   p.Status="cancelled";if expired{p.Status="expired"}
  default:return reject("unknown proposal action")
  }
  p.Revision++;p.FinishedAt=&now
  if len(next.History)==ProposalHistoryLimit{if next.Evicted==^uint64(0){return reject("audit retention counter exhausted")};next.History=next.History[1:];next.Evicted++}
  next.History=append(next.History,p);next.Active=append(next.Active[:i],next.Active[i+1:]...)
  return next,updated,p,nil
 }
 return reject("proposal not found")
}

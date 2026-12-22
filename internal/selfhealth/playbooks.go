package selfhealth

import (
 "errors"
 "time"
)

type Playbook struct {
 ID string `json:"id"`
 Component string `json:"component"`
 Title string `json:"title"`
 Checks []string `json:"checks"`
}
func DiagnosticPlaybooks() []Playbook {
 return []Playbook{
  {"persistence-review-v1","persistence","Persistence latency and failure review",[]string{"Review save latency and failure observations against the opening task baseline.","Inspect available disk capacity, storage errors and state-directory access using approved read-only tools.","Review competing storage workloads and dependent worker incidents before selecting maintenance."}},
  {"ingestion-review-v1","ingestion","Telemetry ingestion review",[]string{"Separate rejected requests from internal failures; inspect aggregate request outcomes.","Compare successful processing latency with workload and storage observations.","Review component and dependency evidence before changing ingestion configuration."}},
  {"notification-review-v1","notification_worker","Notification worker and delivery review",[]string{"Review worker completion, delivery audit and unresolved lease state.","Separate receiver rejection, receiver unavailability and local processing failures.","Inspect the existing safe-remediation dry run and circuit before considering a controlled restart."}},
  {"security-sla-review-v1","security_sla_worker","Security SLA processing review",[]string{"Review scan freshness, processing duration and blocked outcomes.","Inspect outbox capacity and unresolved security milestones without suppressing alerts.","Compare persistence and worker observations before recording maintenance."}},
  {"hardware-sla-review-v1","hardware_sla_worker","Hardware SLA processing review",[]string{"Review scan freshness, blocked outcomes and retained hardware milestones.","Inspect outbox capacity and task identity conflicts.","Compare storage and worker evidence; do not infer endpoint hardware repair from worker progress."}},
  {"backlog-review-v1","backlog_worker","Backlog sampling review",[]string{"Review sample freshness, invalid windows and current queue pressure separately.","Inspect storage-save latency and sampler completion observations.","Verify fresh completed windows after approved maintenance before closing the task."}},
 }
}
func lookupPlaybook(id string)(Playbook,bool){
 for _,p:=range DiagnosticPlaybooks(){if p.ID==id{return p,true}}
 return Playbook{},false
}
type PlaybookProposalRequest struct {
 TaskID uint64 `json:"task_id"`
 TaskRevision uint64 `json:"task_revision"`
 Action string `json:"action"`
 PlaybookID string `json:"playbook_id"`
}
func playbookEligible(p ActionProposal,t PreventiveLedger)bool{
 if p.PlaybookID==""{return true} // existing unclassified proposals
 book,ok:=lookupPlaybook(p.PlaybookID)
 if !ok||(p.Action!="record_action"&&p.Action!="retry_action"){return false}
 for _,task:=range t.Active{if task.ID==p.TaskID{return task.Component==book.Component&&task.Revision==p.TaskRevision}}
 return false
}
func CreatePlaybookProposal(l ActionLedger,t PreventiveLedger,in PlaybookProposalRequest,r RiskReport)(ActionLedger,ActionProposal,error){
 if in.PlaybookID==""{return l,ActionProposal{},errors.New("playbook required")}
 return createProposal(l,t,ProposalRequest{TaskID:in.TaskID,TaskRevision:in.TaskRevision,Action:in.Action},in.PlaybookID,r)
}
type PlaybookEvidence struct {
 TaskID uint64 `json:"task_id"`
 AttemptOrdinal int `json:"attempt_ordinal"`
 ProposalID uint64 `json:"proposal_id,omitempty"`
 PlaybookID string `json:"playbook_id,omitempty"`
 Attribution string `json:"attribution"`
 Outcome string `json:"outcome"`
}
type PlaybookSummary struct {
 Playbook
 Assessed int `json:"assessed"`
 Persistent int `json:"persistent_risk"`
 Restored int `json:"baseline_restored"`
 Awaiting int `json:"awaiting_assessment"`
}
type PlaybookTask struct {
 TaskID uint64 `json:"task_id"`
 Revision uint64 `json:"task_revision"`
 Component string `json:"component"`
 Rule string `json:"rule"`
 Stage string `json:"stage"`
 SuggestedPlaybook string `json:"suggested_playbook_id"`
 Reassessment string `json:"reassessment"`
}
type PlaybookReport struct {
 Status string `json:"status"`
 AsOf time.Time `json:"as_of"`
 Catalog []PlaybookSummary `json:"catalog"`
 Tasks []PlaybookTask `json:"active_tasks"`
 Evidence []PlaybookEvidence `json:"attempt_evidence"`
 ActionEvicted uint64 `json:"action_audit_evicted"`
 TaskEvicted uint64 `json:"task_history_evicted"`
 LegacyClosures int `json:"legacy_closures_without_attempts"`
 Unclassified int `json:"unclassified_attempts"`
 Limitation string `json:"limitation"`
}
// Exact task/revision/action/timestamp joins; no reconstruction when the
// proposal was evicted, untagged, ambiguous, or inconsistent.
func matchPlaybook(l ActionLedger,t PreventiveTask,ordinal int,at time.Time,outcome string)PlaybookEvidence{
 e:=PlaybookEvidence{TaskID:t.ID,AttemptOrdinal:ordinal,Outcome:outcome,Attribution:"missing_or_untagged"}
 action:="retry_action";if ordinal==1{action="record_action"}
 var match *ActionProposal
 for i:=range l.History{
  p:=&l.History[i]
  if p.TaskID!=t.ID||p.Status!="applied"||p.AppliedTaskRevision!=uint64(ordinal+2){continue}
  if match!=nil{e.Attribution="ambiguous";return e};match=p
 }
 if match==nil{return e}
 if match.Action!=action||match.FinishedAt==nil||!match.FinishedAt.Equal(at){e.Attribution="inconsistent";return e}
 if match.PlaybookID==""{return e}
 book,ok:=lookupPlaybook(match.PlaybookID)
 if !ok||book.Component!=t.Component{e.Attribution="inconsistent";return e}
 e.ProposalID=match.ID;e.PlaybookID=book.ID;e.Attribution="recorded_selection";return e
}
func BuildPlaybookReport(l ActionLedger,t PreventiveLedger,r RiskReport)PlaybookReport{
 out:=PlaybookReport{Status:"retained_review",AsOf:r.AsOf,Catalog:[]PlaybookSummary{},Tasks:[]PlaybookTask{},Evidence:[]PlaybookEvidence{},ActionEvicted:l.Evicted,TaskEvicted:t.Evicted,Limitation:"Versioned built-in investigation guidance; no command execution. Playbook selection is administrator-reported, not proof that its checks were performed. Exact retained audit joins only. Attempt cohorts and conditions differ: counts are not comparative effectiveness rankings, causal proof or success probabilities. Missing and evicted records remain unclassified."}
 for _,p:=range DiagnosticPlaybooks(){out.Catalog=append(out.Catalog,PlaybookSummary{Playbook:p})}
 rows,err:=PreventiveRows(t,r)
 if err!=nil{out.Status="invalid_task_history";return out}
 for _,v:=range rows{
  for _,p:=range out.Catalog{if p.Component==v.Component{out.Tasks=append(out.Tasks,PlaybookTask{v.ID,v.Revision,v.Component,v.Rule,v.Stage,p.ID,v.Reassessment});break}}
 }
 if !ValidateActionLedger(l,r.AsOf){out.Status="invalid_action_history";return out}
 add:=func(e PlaybookEvidence){
  out.Evidence=append(out.Evidence,e)
  if e.Attribution!="recorded_selection"{out.Unclassified++;return}
  for i:=range out.Catalog{p:=&out.Catalog[i];if p.ID!=e.PlaybookID{continue}
   switch e.Outcome{case "awaiting_assessment":p.Awaiting++;case "risk_persists_or_elevated":p.Assessed++;p.Persistent++;case "observed_baseline_restored":p.Assessed++;p.Restored++};break
  }
 }
 for _,group:=range [][]PreventiveTask{t.Active,t.History}{for _,v:=range group{
  if v.Stage=="closed"&&len(v.Attempts)==0{out.LegacyClosures++}
  for i,a:=range v.Attempts{add(matchPlaybook(l,v,i+1,a.ActionAt,a.Outcome))}
  if v.Stage=="awaiting_reassessment"&&v.ActionAt!=nil{add(matchPlaybook(l,v,len(v.Attempts)+1,*v.ActionAt,"awaiting_assessment"))}
 }}
 if len(out.Evidence)==0{out.Status="no_retained_attempt_evidence"}
 return out
}

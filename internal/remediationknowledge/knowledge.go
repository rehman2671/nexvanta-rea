package remediationknowledge

import (
 "sort"
 "time"
)

const RecurrenceWindow = 7*24*time.Hour
const MaxWorkers = 64
const MaxTasks = 60

type Worker struct { ID uint64; Outcome string }
type Task struct { ID uint64; Component,Rule string; Opened time.Time; Closed *time.Time; Attempts []string }
type WorkerReport struct {
 Status string `json:"status"`
 Retained int `json:"retained"`
 Progress int `json:"progress"`
 Stopped int `json:"stopped_again"`
 Timeout int `json:"verification_timeout"`
 Unverified int `json:"process_change_unverified"`
 Pending int `json:"pending"`
 LastOutcome string `json:"last_outcome,omitempty"`
 Recommendations []string `json:"recommendations"`
}
type AttemptStats struct { Ordinal int `json:"ordinal"`; Assessed int `json:"assessed"`; Persistent int `json:"persistent_risk"`; Restored int `json:"baseline_restored"` }
type Recurrence struct { TaskID uint64 `json:"task_id"`; PriorTaskID uint64 `json:"prior_task_id"`; GapSeconds int64 `json:"gap_seconds"` }
type Group struct {
 Component string `json:"component"`
 Rule string `json:"rule"`
 Tasks int `json:"retained_tasks"`
 Active int `json:"active_tasks"`
 LegacyClosures int `json:"legacy_closures"`
 Attempts [3]AttemptStats `json:"attempts_by_ordinal"`
 Recurrences []Recurrence `json:"recurrences"`
 Recommendations []string `json:"recommendations"`
}
type TaskReport struct { Status string `json:"status"`; Groups []Group `json:"groups"` }
// Inputs are normalized from separately validated persisted ledgers. Missing
// sources must not be treated as empty histories or successful actions.
func Workers(rows []Worker,valid bool)WorkerReport{
 r:=WorkerReport{Status:"no_retained_evidence",Recommendations:[]string{}}
 invalid:=func()WorkerReport{return WorkerReport{Status:"invalid_history",Recommendations:[]string{"Review recovery audit integrity before relying on historical outcomes."}}}
 if !valid||len(rows)>MaxWorkers{return invalid()}
 var last uint64
 for _,v:=range rows{
  if v.ID==0||v.ID<=last{return invalid()};last=v.ID
  switch v.Outcome{
  case "worker_progress_observed":r.Progress++
  case "worker_stopped_again":r.Stopped++
  case "verification_timed_out":r.Timeout++
  case "execution_unverified_after_process_change":r.Unverified++
  case "restart_authorized":r.Pending++
  default:return invalid()
  };r.LastOutcome=v.Outcome;r.Retained++
 }
 if r.Retained>0{r.Status="retained_review"}
 if r.Stopped>=2{r.Recommendations=append(r.Recommendations,"Repeated worker exits after authorized recovery: investigate underlying persistence and delivery failures before another restart.")}
 if r.Timeout>=2{r.Recommendations=append(r.Recommendations,"Repeated verification timeouts: inspect scanner freshness and worker completion evidence; timeout is not proof of a crash.")}
 if r.Unverified>0{r.Recommendations=append(r.Recommendations,"Process-change outcomes lack execution confirmation; inspect the audit rather than assume success or failure.")}
 if r.Pending>0{r.Recommendations=append(r.Recommendations,"Wait for fresh verification evidence; do not count pending authorizations as successful recovery.")}
 return r
}
func Tasks(rows []Task,valid bool,now time.Time)TaskReport{
 invalid:=func()TaskReport{return TaskReport{Status:"invalid_history",Groups:[]Group{}}}
 r:=TaskReport{Status:"no_retained_evidence",Groups:[]Group{}}
 if !valid||now.IsZero()||len(rows)>MaxTasks{return invalid()}
 seen:=map[uint64]bool{}
 groups:=map[string][]Task{}
 for _,v:=range rows{
  if v.ID==0||seen[v.ID]||v.Component==""||v.Rule==""||v.Opened.IsZero()||v.Opened.After(now)||len(v.Attempts)>3||(v.Closed!=nil&&(v.Closed.Before(v.Opened)||v.Closed.After(now))){return invalid()};seen[v.ID]=true
  for i,out:=range v.Attempts{if out!="risk_persists_or_elevated"&&(out!="observed_baseline_restored"||v.Closed==nil||i!=len(v.Attempts)-1){return invalid()}}
  if v.Closed!=nil&&len(v.Attempts)>0&&v.Attempts[len(v.Attempts)-1]!="observed_baseline_restored"{return invalid()}
  groups[v.Component+":"+v.Rule]=append(groups[v.Component+":"+v.Rule],v)
 }
 for _,items:=range groups{
  sort.Slice(items,func(i,j int)bool{if items[i].Opened.Equal(items[j].Opened){return items[i].ID<items[j].ID};return items[i].Opened.Before(items[j].Opened)})
  g:=Group{Component:items[0].Component,Rule:items[0].Rule,Tasks:len(items),Recurrences:[]Recurrence{},Recommendations:[]string{}}
  for i:=range g.Attempts{g.Attempts[i].Ordinal=i+1}
  for i,v:=range items{
   if v.Closed==nil{g.Active++}else if len(v.Attempts)==0{g.LegacyClosures++}
   for j,out:=range v.Attempts{a:=&g.Attempts[j];a.Assessed++;if out=="observed_baseline_restored"{a.Restored++}else{a.Persistent++}}
   var prior *Task
   for j:=0;j<i;j++{p:=&items[j];if p.Closed==nil||!p.Closed.Before(v.Opened)||v.Opened.Sub(*p.Closed)>RecurrenceWindow||len(p.Attempts)==0{continue};if prior==nil||p.Closed.After(*prior.Closed)||(p.Closed.Equal(*prior.Closed)&&p.ID>prior.ID){prior=p}}
   if prior!=nil{g.Recurrences=append(g.Recurrences,Recurrence{v.ID,prior.ID,int64(v.Opened.Sub(*prior.Closed)/time.Second)})}
  }
  if len(g.Recurrences)>0{g.Recommendations=append(g.Recommendations,"Same component/risk reopened within seven days of observed baseline restoration. Compare retained task evidence; a common cause is not established.")}
  if g.Attempts[0].Persistent+g.Attempts[1].Persistent+g.Attempts[2].Persistent>=2{g.Recommendations=append(g.Recommendations,"Repeated assessed attempts left risk elevated. Review investigation approach before recording another action.")}
  r.Groups=append(r.Groups,g)
 }
 sort.Slice(r.Groups,func(i,j int)bool{a,b:=r.Groups[i],r.Groups[j];if a.Component!=b.Component{return a.Component<b.Component};return a.Rule<b.Rule})
 if len(r.Groups)>0{r.Status="retained_review"};return r
}

package selfhealth

import (
 "errors"
 "math"
 "time"
)

const PreventiveLimit=12
const PreventiveHistoryLimit=48
const PreventiveDue=24*time.Hour
const PreventiveAttemptLimit=3

type PreventiveTask struct {
 ID uint64 `json:"id"`
 Revision uint64 `json:"revision"`
 Component string `json:"component"`
 Rule string `json:"rule"`
 Stage string `json:"stage"`
 OpenedAt time.Time `json:"opened_at"`
 WindowEnd time.Time `json:"opening_window_end"`
 Baseline float64 `json:"opening_baseline"`
 Recent float64 `json:"opening_recent"`
 Assignee string `json:"assignee,omitempty"`
 ActionAt *time.Time `json:"action_at,omitempty"`
 ClosedAt *time.Time `json:"closed_at,omitempty"`
 Attempts []PreventiveAttempt `json:"assessed_attempts,omitempty"`
 EscalatedAt *time.Time `json:"escalation_queued_at,omitempty"`
}
type PreventiveLedger struct {
 Sequence uint64 `json:"sequence"`
 Active []PreventiveTask `json:"active"`
 History []PreventiveTask `json:"history"`
 Evicted uint64 `json:"evicted"`
}
func validAssignee(v string)bool{
 if len(v)==0||len(v)>48{return false}
 for _,c:=range v{if !(c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c=='-'||c=='_'||c=='.'){return false}}
 return true
}
func validNumber(v float64)bool{return !math.IsNaN(v)&&!math.IsInf(v,0)&&v>=0}
func validPreventive(l PreventiveLedger,now time.Time)bool{
 if now.IsZero()||len(l.Active)>PreventiveLimit||len(l.History)>PreventiveHistoryLimit{return false}
 seen:=map[uint64]bool{};keys:=map[string]bool{}
 for group,items:=range [][]PreventiveTask{l.Active,l.History}{for _,t:=range items{
  if t.ID==0||t.ID>l.Sequence||seen[t.ID]||!knownComponent(t.Component)||(t.Rule!="latency_growth"&&t.Rule!="failure_frequency_growth")||!validNumber(t.Baseline)||!validNumber(t.Recent)||t.Recent<=t.Baseline||t.OpenedAt.IsZero()||t.OpenedAt.After(now)||t.WindowEnd.IsZero()||t.WindowEnd.After(t.OpenedAt){return false}
  seen[t.ID]=true
  if !validAttempts(t,now){return false}
  if t.EscalatedAt!=nil&&(t.EscalatedAt.Before(t.OpenedAt.Add(PreventiveDue))||t.EscalatedAt.After(now)||(t.ClosedAt!=nil&&t.EscalatedAt.After(*t.ClosedAt))){return false}
  if t.Rule=="failure_frequency_growth"&&t.Recent>1{return false}
  if group==0{key:=t.Component+":"+t.Rule;if keys[key]||t.ClosedAt!=nil{return false};keys[key]=true}else if t.Stage!="closed"||t.ClosedAt==nil||t.ClosedAt.After(now){return false}
  switch t.Stage{case "proposed":if t.Revision!=1||t.Assignee!=""||t.ActionAt!=nil{return false};case "assigned":if t.Revision!=2||!validAssignee(t.Assignee)||t.ActionAt!=nil{return false};case "awaiting_reassessment","closed":if !validAssignee(t.Assignee)||t.ActionAt==nil||t.ActionAt.Before(t.OpenedAt)||t.ActionAt.After(now){return false};if t.Stage=="closed"{if group!=1||t.Revision!=closedRevision(t)||t.ClosedAt.Before(*t.ActionAt){return false}}else if t.Revision!=3+uint64(len(t.Attempts)){return false};default:return false}
 }}
 return true
}
func riskValues(r RiskRow,rule string)(float64,float64,string,bool){
 a,b:=r.Baseline,r.Recent
 if rule=="failure_frequency_growth"{if a.Work==0||b.Work==0||a.Failed>a.Work||b.Failed>b.Work{return 0,0,r.FailureStatus,false};return float64(a.Failed)/float64(a.Work),float64(b.Failed)/float64(b.Work),r.FailureStatus,true}
 if a.MeanMS==nil||b.MeanMS==nil||a.Successful==0||b.Successful==0||!validNumber(*a.MeanMS)||!validNumber(*b.MeanMS){return 0,0,r.LatencyStatus,false}
 return *a.MeanMS,*b.MeanMS,r.LatencyStatus,true
}
func validRisk(r RiskReport)bool{
 if r.AsOf.IsZero()||!r.WindowEnd.Equal(r.AsOf.UTC().Truncate(RiskWindow))||len(r.Rows)!=int(componentCount){return false}
 for i,v:=range r.Rows{if v.Component!=names[i]{return false}}
 return true
}
func (l PreventiveLedger) copy()PreventiveLedger{l.Active=append([]PreventiveTask(nil),l.Active...);l.History=append([]PreventiveTask(nil),l.History...);return l}
func OpenPreventive(l PreventiveLedger,r RiskReport)(PreventiveLedger,bool,error){
 if !validRisk(r)||!validPreventive(l,r.AsOf){return l,false,errors.New("invalid preventive evidence or ledger")}
 next:=l.copy();changed:=false
 for _,v:=range r.Rows{for _,rule:=range []string{"failure_frequency_growth","latency_growth"}{
  a,b,status,ok:=riskValues(v,rule);if !ok||status!=rule||b<=a{continue}
  exists:=false;for _,t:=range next.Active{if t.Component==v.Component&&t.Rule==rule{exists=true;break}};if exists{continue}
  if len(next.Active)>=PreventiveLimit||next.Sequence==^uint64(0){return l,false,errors.New("preventive capacity exhausted")}
  next.Sequence++;next.Active=append(next.Active,PreventiveTask{ID:next.Sequence,Revision:1,Component:v.Component,Rule:rule,Stage:"proposed",OpenedAt:r.AsOf.UTC(),WindowEnd:r.WindowEnd,Baseline:a,Recent:b});changed=true
 }}
 return next,changed,nil
}
// No improvement claim from a sliding baseline alone. Compare against the
// original baseline, using four entirely post-action minutes of evidence.
func ReassessPreventive(t PreventiveTask,r RiskReport)string{
 if t.Stage!="awaiting_reassessment"||t.ActionAt==nil{return "action_required"}
 if !validRisk(r)||r.WindowEnd.Add(-4*RiskWindow).Before(*t.ActionAt){return "awaiting_fresh_window"}
 for _,v:=range r.Rows{if v.Component==t.Component{
  _,b,status,ok:=riskValues(v,t.Rule)
  if !ok||(status!=t.Rule&&status!="no_qualifying_growth"){return "insufficient_evidence"}
  if status==t.Rule||b>t.Baseline{return "risk_persists_or_elevated"}
  return "observed_baseline_restored"
 }}
 return "insufficient_evidence"
}
type PreventiveAction struct{ExpectedRevision uint64 `json:"expected_revision"`; Action string `json:"action"`; Assignee string `json:"assignee,omitempty"`}
func ApplyPreventive(l PreventiveLedger,id uint64,in PreventiveAction,r RiskReport)(PreventiveLedger,error){
 if !validRisk(r)||!validPreventive(l,r.AsOf){return l,errors.New("invalid preventive state")}
 next:=l.copy();for i,t:=range next.Active{if t.ID!=id{continue};if t.Revision!=in.ExpectedRevision{return l,errors.New("stale revision")}
  now:=r.AsOf.UTC()
  switch in.Action{
  case "assign":if t.Stage!="proposed"||!validAssignee(in.Assignee){return l,errors.New("assignment rejected")};t.Assignee=in.Assignee;t.Stage="assigned"
  case "record_action":if t.Stage!="assigned"||in.Assignee!=""{return l,errors.New("action rejected")};t.ActionAt=&now;t.Stage="awaiting_reassessment"
  case "retry_action":
   if in.Assignee!=""||len(t.Attempts)>=PreventiveAttemptLimit-1||ReassessPreventive(t,r)!="risk_persists_or_elevated"{return l,errors.New("retry requires fresh persistent risk and available attempt capacity")}
   t.Attempts=appendAttempt(t,r,"risk_persists_or_elevated");t.ActionAt=&now
  case "close":if in.Assignee!=""||ReassessPreventive(t,r)!="observed_baseline_restored"{return l,errors.New("fresh baseline restoration not observed")};t.Attempts=appendAttempt(t,r,"observed_baseline_restored");t.Stage="closed";t.ClosedAt=&now;t.Revision++;if len(next.History)==PreventiveHistoryLimit{if next.Evicted==^uint64(0){return l,errors.New("history counter exhausted")};next.History=next.History[1:];next.Evicted++};next.History=append(next.History,t);next.Active=append(next.Active[:i],next.Active[i+1:]...);return next,nil
  default:return l,errors.New("unknown action")
  };t.Revision++;next.Active[i]=t;return next,nil
 };return l,errors.New("task not found")
}
type PreventiveRow struct{PreventiveTask; Reassessment string `json:"reassessment"`; Overdue bool `json:"overdue"`}
func PreventiveRows(l PreventiveLedger,r RiskReport)([]PreventiveRow,error){
 rows:=[]PreventiveRow{};if !validRisk(r)||!validPreventive(l,r.AsOf){return rows,errors.New("invalid preventive ledger")};for _,t:=range l.Active{rows=append(rows,PreventiveRow{t,ReassessPreventive(t,r),r.AsOf.Sub(t.OpenedAt)>=PreventiveDue})};return rows,nil
}

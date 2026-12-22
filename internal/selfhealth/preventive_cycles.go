package selfhealth

import "time"

type PreventiveAttempt struct {
 ActionAt time.Time `json:"action_at"`
 AssessedAt time.Time `json:"assessed_at"`
 WindowEnd time.Time `json:"window_end"`
 Recent float64 `json:"observed_recent"`
 Outcome string `json:"outcome"`
}
func closedRevision(t PreventiveTask)uint64{
 if len(t.Attempts)==0{return 4} // legacy closure, no reconstructed evidence
 return 3+uint64(len(t.Attempts))
}
func validAttempts(t PreventiveTask,now time.Time)bool{
 if len(t.Attempts)>PreventiveAttemptLimit{return false}
 if t.Stage=="proposed"||t.Stage=="assigned"{return len(t.Attempts)==0}
 if t.ActionAt==nil{return false}
 if t.Stage=="awaiting_reassessment"&&len(t.Attempts)>=PreventiveAttemptLimit{return false}
 var last time.Time
 for i,a:=range t.Attempts{
  if a.ActionAt.IsZero()||a.ActionAt.Before(t.OpenedAt)||a.ActionAt.Before(last)||a.AssessedAt.After(now)||a.WindowEnd.IsZero()||!a.WindowEnd.Equal(a.AssessedAt.UTC().Truncate(RiskWindow))||a.WindowEnd.Add(-4*RiskWindow).Before(a.ActionAt)||!validNumber(a.Recent)||(t.Rule=="failure_frequency_growth"&&a.Recent>1){return false}
  final:=t.Stage=="closed"&&i==len(t.Attempts)-1
  if final{if a.Outcome!="observed_baseline_restored"||a.Recent>t.Baseline||!a.ActionAt.Equal(*t.ActionAt)||t.ClosedAt==nil||!a.AssessedAt.Equal(*t.ClosedAt){return false}}else if a.Outcome!="risk_persists_or_elevated"||a.AssessedAt.After(*t.ActionAt){return false}
  last=a.AssessedAt
 }
 return true
}
func appendAttempt(t PreventiveTask,r RiskReport,outcome string)[]PreventiveAttempt{
 next:=append([]PreventiveAttempt(nil),t.Attempts...)
 for _,row:=range r.Rows{if row.Component==t.Component{_,recent,_,_:=riskValues(row,t.Rule);return append(next,PreventiveAttempt{*t.ActionAt,r.AsOf.UTC(),r.WindowEnd,recent,outcome})}}
 return next
}
// Escalation is independent of the human workflow revision. The caller must
// atomically commit the marker and its outbox item, never the marker alone.
func MarkPreventiveEscalated(l PreventiveLedger,id uint64,now time.Time)(PreventiveLedger,bool){
 if !validPreventive(l,now){return l,false}
 next:=l.copy()
 for i,t:=range next.Active{if t.ID==id&&t.EscalatedAt==nil&&!now.Before(t.OpenedAt.Add(PreventiveDue)){stamp:=now.UTC();t.EscalatedAt=&stamp;next.Active[i]=t;return next,true}}
 return l,false
}
type PreventiveEffectiveness struct {
 Component string `json:"component"`
 Rule string `json:"rule"`
 RetainedTasks int `json:"retained_tasks"`
 AssessedAttempts int `json:"assessed_attempts"`
 PersistentRiskAttempts int `json:"persistent_risk_attempts"`
 BaselineRestoredAttempts int `json:"baseline_restored_attempts"`
 LegacyClosures int `json:"legacy_closures_without_evidence"`
}
func PreventiveEffectivenessReport(l PreventiveLedger)[]PreventiveEffectiveness{
 out:=[]PreventiveEffectiveness{}
 for _,c:=range names{for _,rule:=range []string{"failure_frequency_growth","latency_growth"}{
  row:=PreventiveEffectiveness{Component:c,Rule:rule}
  for _,group:=range [][]PreventiveTask{l.Active,l.History}{for _,t:=range group{if t.Component!=c||t.Rule!=rule{continue};row.RetainedTasks++;if t.Stage=="closed"&&len(t.Attempts)==0{row.LegacyClosures++};for _,a:=range t.Attempts{row.AssessedAttempts++;switch a.Outcome{case "risk_persists_or_elevated":row.PersistentRiskAttempts++;case "observed_baseline_restored":row.BaselineRestoredAttempts++}}}}
  if row.RetainedTasks>0{out=append(out,row)}
 }}
 return out
}

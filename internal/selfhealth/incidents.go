package selfhealth

import (
 "errors"
 "time"
)

const IncidentHistoryLimit = 48
const IncidentInterval = 5*time.Second

type Incident struct {
 ID uint64 `json:"id"`
 Component string `json:"component"`
 Rule string `json:"rule"`
 OpenedAt time.Time `json:"opened_at"`
 RecoveredAt *time.Time `json:"recovered_at,omitempty"`
 OpeningEpoch string `json:"opening_epoch"`
 OpeningCompleted uint64 `json:"opening_completed"`
 Hypothesis string `json:"hypothesis"`
 NextCheck string `json:"next_check"`
}
type Ledger struct {
 Sequence uint64 `json:"sequence"`
 Active []Incident `json:"active"`
 History []Incident `json:"history"`
 Evicted uint64 `json:"evicted"`
}
func knownComponent(s string)bool{for _,n:=range names{if n==s{return true}};return false}
func knownRule(s string)bool{switch s{case "worker_stopped","worker_stale","repeated_failure","repeated_blocked":return true};return false}
func validateLedger(l Ledger,now time.Time)error{
 if now.IsZero()||len(l.Active)>int(componentCount)||len(l.History)>IncidentHistoryLimit{return errors.New("invalid platform incident bounds")}
 seen:=map[uint64]bool{};active:=map[string]bool{}
 for _,group:=range [][]Incident{l.Active,l.History}{
  for _,i:=range group{
   if i.ID==0||i.ID>l.Sequence||seen[i.ID]||!knownComponent(i.Component)||!knownRule(i.Rule)||i.OpenedAt.IsZero()||i.OpenedAt.After(now)||i.OpeningEpoch==""||len(i.OpeningEpoch)>64{return errors.New("invalid platform incident")}
   seen[i.ID]=true
  }
 }
 for _,i:=range l.Active{if i.RecoveredAt!=nil||active[i.Component]{return errors.New("invalid active platform incident")};active[i.Component]=true}
 for _,i:=range l.History{if i.RecoveredAt==nil||i.RecoveredAt.Before(i.OpenedAt)||i.RecoveredAt.After(now){return errors.New("invalid recovered platform incident")}}
 return nil
}
func trigger(r Row)(string,string,string){
 switch{
 case r.Status=="not_configured"||r.Status=="clock_conflict"||r.Status=="not_observed":return "","",""
 case r.Status=="stopped":return "worker_stopped","The monitored worker exited; the triggering error may be elsewhere.","Review the last worker outcome, storage failures and service logs before restarting."
 case r.Status=="stale":return "worker_stale","No fresh completion was observed within the worker threshold; contention or stalled work is possible.","Review active work, processing duration, persistence and service scheduling."
 case r.FailureStreak>=3:return "repeated_failure","Three or more consecutive internal failures were observed; a common dependency may be involved.","Review component diagnostics, storage and request outcomes; verify the cause independently."
 case r.BlockedStreak>=2:return "repeated_blocked","Two or more consecutive blocked cycles were observed.","Review queue capacity, identity conflicts and outstanding workflow milestones."
 }
 return "","",""
}
func freshRecovery(i Incident,r Row,epoch string)bool{
 if r.Status!="observed"||r.Active!=0||r.GoodStreak<2||r.LastFinished==nil||!r.LastFinished.After(i.OpenedAt){return false}
 if i.OpeningEpoch==epoch{return r.Completed>=i.OpeningCompleted&&r.Completed-i.OpeningCompleted>=2}
 return r.Completed>=2
}
// Evaluate is pure copy-on-write. Persist only on open/recovery transitions.
// Repeated snapshots never create duplicate active incidents or count as work.
func Evaluate(l Ledger,report Report,epoch string)(Ledger,bool,error){
 now:=report.AsOf
 if err:=validateLedger(l,now);err!=nil{return l,false,err}
 if epoch==""||len(epoch)>64||len(report.Rows)!=int(componentCount){return l,false,errors.New("invalid health observation")}
 for j,r:=range report.Rows{if r.Component!=names[j]{return l,false,errors.New("unexpected health component")}}
 next:=l;next.Active=append([]Incident(nil),l.Active...);next.History=append([]Incident(nil),l.History...)
 changed:=false
 for _,r:=range report.Rows{
  index:=-1
  for j,i:=range next.Active{if i.Component==r.Component{index=j;break}}
  if index>=0{
   i:=next.Active[index]
   if !freshRecovery(i,r,epoch){continue}
   stamp:=now.UTC();i.RecoveredAt=&stamp
   if len(next.History)==IncidentHistoryLimit{if next.Evicted==^uint64(0){return l,false,errors.New("incident eviction counter exhausted")};next.History=next.History[1:];next.Evicted++}
   next.History=append(next.History,i)
   next.Active=append(next.Active[:index],next.Active[index+1:]...)
   changed=true;continue
  }
  rule,hypothesis,check:=trigger(r);if rule==""{continue}
  if next.Sequence==^uint64(0){return l,false,errors.New("incident identity exhausted")}
  next.Sequence++
  next.Active=append(next.Active,Incident{ID:next.Sequence,Component:r.Component,Rule:rule,OpenedAt:now.UTC(),OpeningEpoch:epoch,OpeningCompleted:r.Completed,Hypothesis:hypothesis,NextCheck:check})
  changed=true
 }
 return next,changed,nil
}

// ValidateIncidentLedger checks persisted incident metadata without changing it.
func ValidateIncidentLedger(l Ledger,now time.Time)error{return validateLedger(l,now)}

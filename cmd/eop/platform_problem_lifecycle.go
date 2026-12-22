package main

import (
 "errors"
 "net/http"
 "time"

 "eop.local/s1lab/internal/problemmanagement"
 "eop.local/s1lab/internal/selfhealth"
)

func objectiveIncidents(s State)[]problemmanagement.Incident{
 out:=[]problemmanagement.Incident{}
 for _,group:=range [][]selfhealth.Incident{s.PlatformIncidents.Active,s.PlatformIncidents.History}{for _,i:=range group{
  out=append(out,problemmanagement.Incident{ID:i.ID,Component:i.Component,Rule:i.Rule,Opened:i.OpenedAt,Recovered:i.RecoveredAt})
 }}
 return out
}
func(a *app)cancelProblemObjective(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 id,ok:=sessionID(r);if !ok{fail(w,400,"invalid objective id");return}
 var in ObjectiveFinish;if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 next,err:=problemmanagement.StopObjective(a.s.s.ProblemObjectives,id,in.ExpectedRevision,"cancelled","administrator_cancelled",time.Now().UTC())
 if err!=nil{fail(w,409,"objective cancellation rejected");return}
 state:=clone(a.s.s);state.ProblemObjectives=next
 if err=a.s.saveRaw(state);err!=nil{fail(w,503,"objective persistence unavailable");return}
 for _,v:=range next.Records{if v.ID==id{jsonOut(w,200,v);return}}
}
// No periodic writes for unchanged observations. All transitions share the
// existing store lock and commit in one save, without fabricating work metrics.
func scanProblemObjectives(s *store)error{
 s.mu.Lock();defer s.mu.Unlock()
 h,risk:=s.health.Snapshot();now:=h.AsOf
 s.objectiveScanAt=now;s.objectiveScanStatus="scan_failed"
 l:=s.s.ProblemObjectives
 if !problemmanagement.ValidateObjectives(l,now){return errors.New("invalid objective ledger")}
 next:=l;changed:=false
 validInc:=selfhealth.ValidateIncidentLedger(s.s.PlatformIncidents,now)==nil
 freshScan:=validInc&&platformScanState(s.incidentScanStatus,s.incidentScanAt,now)=="completed"
 for _,v:=range l.Records{
  if v.Status!="observing"||!now.After(v.Start.At){continue}
  reason:=""
  if s.healthEpoch!=""&&s.healthEpoch!=v.Start.Epoch{reason="process_changed"}
  if reason==""&&validInc&&s.s.PlatformIncidents.Evicted!=v.Start.IncidentEvicted{reason="incident_history_evicted"}
  if reason==""&&validInc{for _,i:=range objectiveIncidents(s.s){if i.Component==v.Component&&i.ID>v.IncidentID{reason="newer_component_incident";break}}}
  if reason==""&&s.healthEpoch==v.Start.Epoch{for _,row:=range h.Rows{if row.Component==v.Component&&problemmanagement.CompletionInterrupted(v,row.Completed,row.GoodStreak){reason="completion_discontinuity";break}}}
  var err error
  if reason==""&&now.Sub(v.Start.At)>=problemmanagement.ObservationTimeout{reason="observation_timeout"}
  if reason!=""{next,err=problemmanagement.StopObjective(next,v.ID,v.Revision,"interrupted",reason,now)}else{
   if !freshScan||now.Sub(v.Start.At)<problemmanagement.ObservationWindow{continue}
   end,ok:=objectiveSample(s,h,v.Component);if !ok||end.Completed<v.Start.Completed||end.Completed-v.Start.Completed<2||!end.LastFinished.After(v.Start.At){continue}
   source,clear:=objectiveSource(s.s,v.CaseID,h,risk)
   if !clear||source.Component!=v.Component||source.Rule!=v.Rule||source.IncidentID!=v.IncidentID||source.TaskID!=v.TaskID||!source.TaskRestoredAt.Equal(v.TaskRestoredAt){continue}
   next,err=problemmanagement.FinishObjective(next,v.ID,v.Revision,end,true)
  }
  if err!=nil{return err};changed=true
 }
 if changed{state:=clone(s.s);state.ProblemObjectives=next;if err:=s.saveRaw(state);err!=nil{return err}}
 s.objectiveScanStatus="completed";return nil
}

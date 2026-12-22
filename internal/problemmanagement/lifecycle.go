package problemmanagement

import (
 "errors"
 "time"
)

const ObservationTimeout=24*time.Hour

func validStop(status,reason string)bool{
 if status=="cancelled"{return reason=="administrator_cancelled"}
 if status!="interrupted"{return false}
 switch reason{case "process_changed","incident_history_evicted","newer_component_incident","completion_discontinuity","observation_timeout":return true};return false
}
// Stop does not manufacture a final successful sample. The caller supplies
// an allowlisted reason from actual observations or explicit cancellation.
func StopObjective(l Objectives,id,revision uint64,status,reason string,now time.Time)(Objectives,error){
 if !ValidateObjectives(l,now)||!validStop(status,reason){return l,errors.New("invalid objective stop")}
 for i,v:=range l.Records{if v.ID==id{
  if v.Revision!=revision||v.Status!="observing"||!now.After(v.Start.At){return l,errors.New("stale objective")}
  v.Revision++;v.Status=status;v.StopReason=reason;v.StoppedAt=&now
  next:=l;next.Records=append([]Objective{},l.Records...);next.Records[i]=v
  if !ValidateObjectives(next,now){return l,errors.New("invalid stop evidence")};return next,nil
 }};return l,errors.New("objective not found")
}
// A process-local cumulative counter can reveal non-good completions even
// if the current cycle has recovered. This is not an uptime measurement.
func CompletionInterrupted(v Objective,completed,good uint64)bool{
 return completed<v.Start.Completed||good>completed||(completed>v.Start.Completed&&good<completed-v.Start.Completed)
}
type Followup struct {
 ObjectiveID uint64 `json:"objective_id"`
 Status string `json:"status"`
 IncidentID uint64 `json:"incident_id,omitempty"`
 DetectedAt *time.Time `json:"detected_at,omitempty"`
}
// Retained evidence after a successful sample, without rewriting its result.
func Followups(l Objectives,inc []Incident,incOK bool,evicted uint64,now time.Time)[]Followup{
 out:=[]Followup{}
 if !ValidateObjectives(l,now){return out}
 valid:=incOK&&validIncidents(inc,now)
 for _,v:=range l.Records{if v.Status=="sampled_improvement"{
  f:=Followup{ObjectiveID:v.ID,Status:"no_retained_new_incident"}
  if !valid{f.Status="invalid_incident_source"}else{
   var found *Incident
   for i:=range inc{p:=&inc[i];if p.Component==v.Component&&p.ID>v.IncidentID&&p.Opened.After(v.End.At)&&(found==nil||p.Opened.Before(found.Opened)||(p.Opened.Equal(found.Opened)&&p.ID<found.ID)){found=p}}
   if found!=nil{f.Status="new_component_incident";if found.Rule==v.Rule{f.Status="same_symptom_returned"};f.IncidentID=found.ID;stamp:=found.Opened;f.DetectedAt=&stamp}else if evicted!=v.End.IncidentEvicted{f.Status="history_coverage_changed"}
  };out=append(out,f)
 }};return out
}

package problemmanagement

import (
 "sort"
 "time"
)

type IncidentCounts struct {
 Retained int `json:"retained"`
 Active int `json:"active"`
 Recovered int `json:"recovered"`
 Recurrences int `json:"seven_day_recurrences"`
}
type OutcomeCounts struct {
 Retained int `json:"retained"`
 Observing int `json:"observing"`
 WaitingForEvidence int `json:"observation_window_elapsed"`
 TimedOutPending int `json:"timeout_pending"`
 Compared int `json:"completed_comparisons"`
 Improvement int `json:"sampled_improvement"`
 NotVerified int `json:"not_verified"`
 Interrupted int `json:"interrupted"`
 Cancelled int `json:"cancelled"`
}
type FollowupCounts struct {
 SameSymptom int `json:"first_new_incident_same_symptom"`
 OtherIncident int `json:"first_new_incident_other_symptom"`
 NoRetainedIncident int `json:"no_retained_new_incident"`
 CoverageChanged int `json:"history_coverage_changed"`
 Unavailable int `json:"unavailable"`
}
type AnalyticsRow struct {
 Component string `json:"component"`
 Incidents *IncidentCounts `json:"incidents"`
 Outcomes *OutcomeCounts `json:"outcomes"`
 Followups *FollowupCounts `json:"followups"`
}
type ReviewItem struct {
 ObjectiveID uint64 `json:"objective_id"`
 Component string `json:"component"`
 Reason string `json:"reason"`
 Priority int `json:"priority"`
 NextCheck string `json:"next_check"`
}
type Analytics struct {
 AsOf time.Time `json:"as_of"`
 IncidentStatus string `json:"incident_source_status"`
 ObjectiveStatus string `json:"objective_source_status"`
 IncidentEvicted *uint64 `json:"incident_evicted"`
 ObjectiveEvicted *uint64 `json:"objective_evicted"`
 Totals AnalyticsRow `json:"totals"`
 Components []AnalyticsRow `json:"components"`
 Review []ReviewItem `json:"review"`
 Limitation string `json:"limitation"`
}
func countOutcome(c *OutcomeCounts,v Objective,now time.Time){
 c.Retained++
 switch v.Status{
 case "observing":c.Observing++;if now.Sub(v.Start.At)>=ObservationTimeout{c.TimedOutPending++}else if now.Sub(v.Start.At)>=ObservationWindow{c.WaitingForEvidence++}
 case "sampled_improvement":c.Compared++;c.Improvement++
 case "not_verified":c.Compared++;c.NotVerified++
 case "interrupted":c.Interrupted++
 case "cancelled":c.Cancelled++
 }
}
func countFollowup(c *FollowupCounts,f Followup){
 switch f.Status{case "same_symptom_returned":c.SameSymptom++;case "new_component_incident":c.OtherIncident++;case "no_retained_new_incident":c.NoRetainedIncident++;case "history_coverage_changed":c.CoverageChanged++;default:c.Unavailable++}
}
// Independently validate sources. Null counters mean unavailable, never zero.
// Each objective is counted once; recurrence followups count objectives, not
// distinct incidents. Only actual completed comparisons enter Compared.
func BuildAnalytics(inc []Incident,incOK bool,evicted uint64,l Objectives,now time.Time)Analytics{
 out:=Analytics{AsOf:now,IncidentStatus:"invalid_source",ObjectiveStatus:"invalid_source",Totals:AnalyticsRow{Component:"all"},Components:[]AnalyticsRow{},Review:[]ReviewItem{},Limitation:"Retained counts only, not fleet uptime, permanent repair, historical SLA compliance or a success rate. Compared excludes cancellations, interruptions and observing records. Follow-up counts classify the earliest retained newer incident per sampled objective; multiple objectives can refer to one incident. No retained incident is not proof of health. Elapsed observation window is not closure eligibility. Review items are advisory, not commands."}
 incOK=incOK&&validIncidents(inc,now);objOK:=ValidateObjectives(l,now)
 if incOK{out.IncidentStatus="validated";out.IncidentEvicted=&evicted}
 if objOK{out.ObjectiveStatus="validated";stamp:=l.Evicted;out.ObjectiveEvicted=&stamp}
 initRow:=func(component string)AnalyticsRow{r:=AnalyticsRow{Component:component};if incOK{r.Incidents=&IncidentCounts{}};if objOK{r.Outcomes=&OutcomeCounts{};r.Followups=&FollowupCounts{}};return r}
 out.Totals=initRow("all")
 index:=map[string]int{}
 for _,c:=range []string{"backlog_worker","hardware_sla_worker","ingestion","notification_worker","persistence","security_sla_worker"}{index[c]=len(out.Components);out.Components=append(out.Components,initRow(c))}
 if incOK{for _,f:=range Build(inc,true,nil,true,now).Families{for _,c:=range []*IncidentCounts{out.Totals.Incidents,out.Components[index[f.Component]].Incidents}{c.Retained+=f.Retained;c.Active+=f.Active;c.Recovered+=f.Recovered;c.Recurrences+=len(f.Recurrences)}}}
 if !objOK{return out}
 follow:=map[uint64]Followup{};for _,f:=range Followups(l,inc,incOK,evicted,now){follow[f.ObjectiveID]=f}
 for _,v:=range l.Records{
  row:=&out.Components[index[v.Component]];countOutcome(row.Outcomes,v,now);countOutcome(out.Totals.Outcomes,v,now)
  item:=ReviewItem{ObjectiveID:v.ID,Component:v.Component}
  switch v.Status{
  case "observing":if now.Sub(v.Start.At)>=ObservationTimeout{item.Priority=1;item.Reason="timeout_pending";item.NextCheck="Review scanner freshness and pending timeout transition."}else if now.Sub(v.Start.At)>=ObservationWindow{item.Priority=3;item.Reason="window_elapsed";item.NextCheck="Review fresh work and linked baseline evidence; elapsed time alone is insufficient."}
  case "interrupted","not_verified":item.Priority=2;item.Reason=v.Status;item.NextCheck="Review the retained interruption or final comparison before repeating maintenance."
  case "sampled_improvement":f:=follow[v.ID];countFollowup(row.Followups,f);countFollowup(out.Totals.Followups,f)
   switch f.Status{case "same_symptom_returned","new_component_incident":item.Priority=1;item.Reason=f.Status;item.NextCheck="Review the newer incident and prior corrective evidence; common cause is unproven.";case "history_coverage_changed","invalid_incident_source":item.Priority=3;item.Reason=f.Status;item.NextCheck="Review incident source coverage; follow-up outcome is incomplete."}
  }
  if item.Priority!=0{out.Review=append(out.Review,item)}
 }
 sort.Slice(out.Review,func(i,j int)bool{a,b:=out.Review[i],out.Review[j];if a.Priority!=b.Priority{return a.Priority<b.Priority};return a.ObjectiveID<b.ObjectiveID})
 return out
}

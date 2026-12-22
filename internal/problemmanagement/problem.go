package problemmanagement

import (
 "sort"
 "time"
)

const RecurrenceWindow = 7*24*time.Hour
const MaxIncidents = 54
const MaxCases = 12

type Incident struct {
 ID uint64
 Component, Rule string
 Opened time.Time
 Recovered *time.Time
}
type Case struct {
 ID, IncidentID uint64
 Component, Rule string
 Opened time.Time // linked incident identity, not case opening time
 ReviewedAt *time.Time
 RecoveryAt *time.Time
 TaskID uint64
 TaskStatus string
}
type Recurrence struct {
 IncidentID uint64 `json:"incident_id"`
 PriorIncidentID uint64 `json:"prior_incident_id"`
 GapSeconds int64 `json:"gap_seconds"`
 AfterReviewedClosure bool `json:"after_reviewed_closure"`
}
type CorrectiveLink struct {
 CaseID uint64 `json:"case_id"`
 IncidentID uint64 `json:"incident_id"`
 TaskID uint64 `json:"task_id"`
 Status string `json:"status"`
}
type Family struct {
 Component string `json:"component"`
 Rule string `json:"rule"`
 Retained int `json:"retained_incidents"`
 Active int `json:"active_incidents"`
 Recovered int `json:"observed_recoveries"`
 Reviewed int `json:"reviewed_incidents"`
 IncidentIDs []uint64 `json:"incident_ids"`
 Recurrences []Recurrence `json:"recurrences"`
 CorrectiveLinks []CorrectiveLink `json:"corrective_links"`
 Recommendation string `json:"recommendation"`
}
type Report struct {
 AsOf time.Time `json:"as_of"`
 IncidentStatus string `json:"incident_status"`
 CaseStatus string `json:"case_status"`
 Families []Family `json:"families"`
 UnmatchedCases int `json:"unmatched_cases"`
 Limitation string `json:"limitation"`
}
func validIncidents(rows []Incident,now time.Time)bool{
 if now.IsZero()||len(rows)>MaxIncidents{return false}
 ids:=map[uint64]bool{};active:=map[string]bool{}
 for _,v:=range rows{
  switch v.Component{case "persistence","ingestion","notification_worker","security_sla_worker","hardware_sla_worker","backlog_worker":default:return false}
  switch v.Rule{case "worker_stopped","worker_stale","repeated_failure","repeated_blocked":default:return false}
  if v.ID==0||ids[v.ID]||v.Opened.IsZero()||v.Opened.After(now){return false};ids[v.ID]=true
  if v.Recovered==nil{if active[v.Component]{return false};active[v.Component]=true}else if v.Recovered.Before(v.Opened)||v.Recovered.After(now){return false}
 }
 return true
}
func validCases(rows []Case,now time.Time)bool{
 if len(rows)>MaxCases{return false};ids:=map[uint64]bool{}
 for _,c:=range rows{
  if c.ID==0||c.IncidentID==0||ids[c.ID]||c.Opened.IsZero()||c.Opened.After(now){return false};ids[c.ID]=true
  if (c.ReviewedAt==nil)!=(c.RecoveryAt==nil){return false}
  if c.ReviewedAt!=nil&&(c.RecoveryAt.Before(c.Opened)||c.ReviewedAt.Before(*c.RecoveryAt)||c.ReviewedAt.After(now)){return false}
  if c.TaskID==0{if c.TaskStatus!=""{return false}}else{switch c.TaskStatus{case "proposed","assigned","awaiting_reassessment","observed_baseline_restored","legacy_closed","not_retained","invalid_source","identity_conflict":default:return false}}
 }
 return true
}
// Only validated retained sources may be passed by the application. Families
// group symptoms, not causes. Each later incident matches at most one prior
// recovery, using latest recovery timestamp then highest ID as tie breaker.
func Build(inc []Incident,incOK bool,cases []Case,caseOK bool,now time.Time)Report{
 out:=Report{AsOf:now,IncidentStatus:"validated",CaseStatus:"validated",Families:[]Family{},Limitation:"Retained evidence only. Same component and incident rule within seven days after recovery is a symptom recurrence, not proof of a common cause or a failed repair. Reviewed closures count distinct incidents; corrective links are administrator-selected maintenance associations, not verified permanent fixes. Missing or evicted evidence is not reconstructed."}
 if !caseOK||!validCases(cases,now){out.CaseStatus="invalid_source";cases=nil}
 if !incOK||!validIncidents(inc,now){out.IncidentStatus="invalid_source";return out}
 byID:=map[uint64]Incident{};groups:=map[string][]Incident{}
 for _,v:=range inc{byID[v.ID]=v;k:=v.Component+":"+v.Rule;groups[k]=append(groups[k],v)}
 matched:=map[uint64][]Case{}
 for _,c:=range cases{
  v,ok:=byID[c.IncidentID]
  if !ok||v.Component!=c.Component||v.Rule!=c.Rule||!v.Opened.Equal(c.Opened)||(c.ReviewedAt!=nil&&(v.Recovered==nil||!v.Recovered.Equal(*c.RecoveryAt))){out.UnmatchedCases++;continue}
  matched[v.ID]=append(matched[v.ID],c)
 }
 for _,rows:=range groups{
  sort.Slice(rows,func(i,j int)bool{if rows[i].Opened.Equal(rows[j].Opened){return rows[i].ID<rows[j].ID};return rows[i].Opened.Before(rows[j].Opened)})
  f:=Family{Component:rows[0].Component,Rule:rows[0].Rule,Retained:len(rows),IncidentIDs:[]uint64{},Recurrences:[]Recurrence{},CorrectiveLinks:[]CorrectiveLink{},Recommendation:"Review incident evidence and applicable diagnostic playbook."}
  for j,v:=range rows{
   f.IncidentIDs=append(f.IncidentIDs,v.ID);if v.Recovered==nil{f.Active++}else{f.Recovered++}
   reviewed:=false
   for _,c:=range matched[v.ID]{if c.ReviewedAt!=nil{reviewed=true};if c.TaskID!=0{f.CorrectiveLinks=append(f.CorrectiveLinks,CorrectiveLink{c.ID,v.ID,c.TaskID,c.TaskStatus})}}
   if reviewed{f.Reviewed++}
   var prior *Incident
   for i:=0;i<j;i++{p:=&rows[i];if p.Recovered==nil||!p.Recovered.Before(v.Opened)||v.Opened.Sub(*p.Recovered)>RecurrenceWindow{continue};if prior==nil||p.Recovered.After(*prior.Recovered)||(p.Recovered.Equal(*prior.Recovered)&&p.ID>prior.ID){prior=p}}
   if prior!=nil{
    r:=Recurrence{IncidentID:v.ID,PriorIncidentID:prior.ID,GapSeconds:int64(v.Opened.Sub(*prior.Recovered)/time.Second)}
    for _,c:=range matched[prior.ID]{if c.ReviewedAt!=nil&&c.ReviewedAt.Before(v.Opened){r.AfterReviewedClosure=true}}
    f.Recurrences=append(f.Recurrences,r)
   }
  }
  sort.Slice(f.CorrectiveLinks,func(i,j int)bool{return f.CorrectiveLinks[i].CaseID<f.CorrectiveLinks[j].CaseID})
  if len(f.Recurrences)>0{f.Recommendation="Compare repeated symptom evidence, prior investigations and linked maintenance before repeating an action."}
  for _,r:=range f.Recurrences{if r.AfterReviewedClosure{f.Recommendation="Reassess the prior reviewed recovery and investigate why the symptom returned; do not assume the same cause.";break}}
  out.Families=append(out.Families,f)
 }
 sort.Slice(out.Families,func(i,j int)bool{a,b:=out.Families[i],out.Families[j];if (a.Active>0)!=(b.Active>0){return a.Active>0};if len(a.Recurrences)!=len(b.Recurrences){return len(a.Recurrences)>len(b.Recurrences)};if a.Component!=b.Component{return a.Component<b.Component};return a.Rule<b.Rule})
 return out
}

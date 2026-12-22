package deliveryaudit

import (
 "sort"
 "time"
 "strconv"
 "strings"
)

type IncidentEvent struct {
 NotificationID string `json:"notification_id"`
 At time.Time `json:"at"`
 Revision int `json:"revision"`
 Action string `json:"action"`
 Status string `json:"status"`
 Result string `json:"result,omitempty"`
}
type IncidentReport struct {
 Status string `json:"status"`
 Incident string `json:"incident"`
 AsOf time.Time `json:"as_of"`
 Evicted uint64 `json:"archive_evictions"`
 Invalid int `json:"invalid_or_duplicate_rows"`
 Totals Metrics `json:"totals"`
 UnavailableAttempts int `json:"unavailable_attempts"`
 RejectedAttempts int `json:"rejected_attempts"`
 LocalErrors int `json:"local_errors"`
 OtherAttempts int `json:"other_attempts"`
 Events []IncidentEvent `json:"events"`
 Limitation string `json:"limitation"`
}
func BuildIncident(a Archive, live []Record, incident string, now time.Time) IncidentReport {
 r:=IncidentReport{Status:"review_summary",Incident:incident,AsOf:now,Evicted:a.Evicted,Events:[]IncidentEvent{},Limitation:"Retained incident observations only. Unavailable attempts are not proof of a continuous outage or a shared cause. Historical receiver identity is not recorded per attempt. Receiver acceptance is not human acknowledgment; evicted or unrecorded events are unavailable."}
 if now.IsZero()||incident==""||!boundedLabel(incident,160){r.Status="invalid_filter";return r}
 if len(live)>LiveLimit||len(a.Records)>ArchiveLimit{r.Status="scan_limit_exceeded";return r}
 seen:=map[string]bool{}
 consume:=func(v Record,archived bool){
  if (v.ArchivedAt!=nil)!=archived||!validRecord(v,now)||seen[v.ID]{r.Invalid++;return}
  seen[v.ID]=true
  if v.IncidentID!=incident{return}
  r.Totals.add(v)
  r.Events=append(r.Events,IncidentEvent{NotificationID:v.ID,At:v.CreatedAt,Action:"created"})
  for _,e:=range v.Audit.History{
   r.Events=append(r.Events,IncidentEvent{v.ID,e.At,e.Revision,e.Action,e.Status,e.Result})
   if e.Action!="attempt"{continue}
   switch {
   case e.Result=="transport_error":r.UnavailableAttempts++
   case e.Result=="encode_error"||e.Result=="request_error":r.LocalErrors++
   case strings.HasPrefix(e.Result,"http_"):
    code,_:=strconv.Atoi(strings.TrimPrefix(e.Result,"http_"))
    switch{case code==408||code==429||code>=500:r.UnavailableAttempts++;case code>=300&&code<500:r.RejectedAttempts++;default:r.OtherAttempts++}
   default:r.OtherAttempts++
   }
  }
 }
 for _,v:=range live{consume(v,false)}
 for _,v:=range a.Records{consume(v,true)}
 sort.Slice(r.Events,func(i,j int)bool{a,b:=r.Events[i],r.Events[j];if !a.At.Equal(b.At){return a.At.Before(b.At)};if a.NotificationID!=b.NotificationID{return a.NotificationID<b.NotificationID};return a.Revision<b.Revision})
 if r.Totals.Records==0{r.Status="no_retained_evidence"}
 return r
}

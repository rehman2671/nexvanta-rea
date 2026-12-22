package main

import (
 "sort"
 "time"
)

// RestartProgress projects persisted incident lifecycle, not checklist completion.
type RestartProgress struct {
 Status string `json:"status"`
 Items []RestartProgressItem `json:"items"`
 Rejected int `json:"rejected_incidents"`
 Limitation string `json:"limitation"`
}
type RestartProgressItem struct {
 IncidentID string `json:"incident_id"`
 Source string `json:"source"`
 Stage string `json:"stage"`
 Revision int `json:"revision"`
 OpenedAt time.Time `json:"opened_at"`
 UpdatedAt time.Time `json:"updated_at"`
 ReportedActions int `json:"reported_action_count"`
 LastActionRevision int `json:"last_action_revision,omitempty"`
 NextReview string `json:"next_review"`
 Recovery RestartActiveRecovery `json:"active_recovery"`
 Decision RestartRecoveryDecision `json:"recovery_decision"`
}

func makeRestartProgress(d Device, now time.Time) RestartProgress {
 p:=RestartProgress{Status:"no_active_incidents",Items:[]RestartProgressItem{},Limitation:"Retained active same-device restart incident lifecycle only; operator actions are assertions, not completed checklist items, current signature associations or verified fixes. Sources remain separate. No operator notes or automatic actions."}
 if d.Disabled{p.Status="device_disabled";return p}
 if len(d.DiagnosticIncidents)>diagnosticEpisodeLimit{p.Status="history_limit_exceeded";return p}
 ids:=map[string]int{}
 for _,v:=range d.DiagnosticIncidents{ids[v.ID]++}
 for _,v:=range d.DiagnosticIncidents{
  if v.Rule!="REL-002"||v.Status=="closed_unverified"{continue}
  if ids[v.ID]!=1{p.Rejected++;continue}
  row,ok:=restartProgressItem(d.ID,v,now)
  if !ok{p.Rejected++;continue}
  p.Items=append(p.Items,row)
 }
 sort.Slice(p.Items,func(i,j int)bool{a,b:=p.Items[i],p.Items[j];if !a.UpdatedAt.Equal(b.UpdatedAt){return a.UpdatedAt.After(b.UpdatedAt)};return a.IncidentID<b.IncidentID})
 if len(p.Items)>0{p.Status="active_incident_review"}
 if p.Rejected>0{p.Status="history_incomplete"}
 return p
}

func restartProgressItem(device string,v DiagnosticIncident,now time.Time)(RestartProgressItem,bool){
 var row RestartProgressItem
 if !uuidRE.MatchString(device)||!uuidRE.MatchString(v.ID)||v.DeviceID!=device||v.Rule!="REL-002"||v.Channel!="System"||(v.Source!=sourceFixture&&v.Source!=sourceWindows)||v.OpenedAt.IsZero()||v.OpenedAt.After(now)||v.ClosedAt!=nil||v.Revision!=len(v.Lifecycle)||len(v.Lifecycle)>lifecycleLimit{return row,false}
 replay:=DiagnosticIncident{OpenedAt:v.OpenedAt,Status:"open"}
 row=RestartProgressItem{IncidentID:v.ID,Source:v.Source,OpenedAt:v.OpenedAt,UpdatedAt:v.OpenedAt}
 for _,e:=range v.Lifecycle{
  if e.Actor!="lab-admin"||e.Revision!=replay.Revision+1||e.At.IsZero()||e.At.After(now){return RestartProgressItem{},false}
  next,status:=transitionLifecycle(replay,LifecycleRequest{ExpectedRevision:replay.Revision,Action:e.Action,Note:e.Note},e.At)
  if status!=200{return RestartProgressItem{},false}
  replay=next;row.UpdatedAt=e.At
  if e.Action=="record_action"{row.ReportedActions++;row.LastActionRevision=e.Revision}
 }
 if replay.Status!=v.Status||replay.ClosedAt!=nil{return RestartProgressItem{},false}
 row.Stage=v.Status;row.Revision=v.Revision
 switch v.Status{
 case "open":row.NextReview="Review opening evidence before acknowledging the incident."
 case "acknowledged":row.NextReview="Review available evidence before starting investigation."
 case "investigating":row.NextReview="Review evidence and document any authorized action separately."
 case "awaiting_verification":row.NextReview="Review independent post-action observations; resolution remains unverified."
 default:return RestartProgressItem{},false
 }
 row.Recovery=restartActiveRecovery(v,row,now)
 row.Decision=restartRecoveryDecision(row)
 return row,true
}

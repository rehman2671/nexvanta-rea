package main

import (
 "sort"
 "time"
)

// A case is a retained lab incident, not a newly archived diagnostic report.
type RestartCase struct {
 IncidentID string `json:"incident_id"`
 Source string `json:"source"`
 OpenedAt time.Time `json:"opened_at"`
 ClosedAt time.Time `json:"closed_at"`
 EvidenceAt time.Time `json:"evidence_at"`
 OpeningRecords []uint64 `json:"opening_record_ids"`
 Codes []uint32 `json:"reported_bugcheck_codes"`
 ActionRevision int `json:"last_reported_action_revision"`
 ActionAt time.Time `json:"last_reported_action_at"`
 Resolution RestartResolutionReview `json:"resolution_review"`
 Verified bool `json:"verified_resolution"`
}

type RestartCaseHistory struct {
 DeviceID string `json:"device_id"`
 AsOf time.Time `json:"as_of"`
 Status string `json:"status"`
 Cases []RestartCase `json:"cases"`
 Rejected int `json:"rejected_closed_cases"`
 Limitation string `json:"limitation"`
}

func makeRestartCaseHistory(d Device, now time.Time) RestartCaseHistory {
 r := RestartCaseHistory{DeviceID:d.ID, AsOf:now, Status:"no_retained_closed_cases", Cases:[]RestartCase{}, Limitation:"Retained same-device closed-unverified restart incidents only. Opening event IDs and numeric codes are historical observations, not confirmed causes or current health. No operator notes, raw event payloads or verified resolution claims. Native and synthetic sources remain labeled separately."}
 if d.Disabled { r.Status="device_disabled"; return r }
 if len(d.DiagnosticIncidents)>diagnosticEpisodeLimit { r.Status="history_limit_exceeded"; return r }
 ids:=map[string]int{}
 for _,v:=range d.DiagnosticIncidents { ids[v.ID]++ }
 for _,v:=range d.DiagnosticIncidents {
  if v.Rule!="REL-002" || v.Status!="closed_unverified" {continue}
  if ids[v.ID]!=1 {r.Rejected++;continue}
  row,ok:=restartCaseFromIncident(d.ID,v,now)
  if !ok {r.Rejected++;continue}
  r.Cases=append(r.Cases,row)
 }
 sort.Slice(r.Cases,func(i,j int)bool{a,b:=r.Cases[i],r.Cases[j];if !a.ClosedAt.Equal(b.ClosedAt){return a.ClosedAt.After(b.ClosedAt)};return a.IncidentID<b.IncidentID})
 if len(r.Cases)>0 {r.Status="retained_closed_cases"}
 if r.Rejected>0 {r.Status="history_incomplete"}
 return r
}

func restartCaseFromIncident(device string,v DiagnosticIncident,now time.Time)(RestartCase,bool){
 var row RestartCase
 if !uuidRE.MatchString(device)||!uuidRE.MatchString(v.ID)||v.DeviceID!=device||v.Rule!="REL-002"||v.Channel!="System"||(v.Source!=sourceFixture&&v.Source!=sourceWindows)||v.Status!="closed_unverified"||v.ClosedAt==nil||v.OpenedAt.IsZero()||v.EvidenceAt.IsZero()||v.EvidenceAt.After(v.OpenedAt)||v.ClosedAt.Before(v.OpenedAt)||v.ClosedAt.After(now)||v.Revision!=len(v.Lifecycle)||len(v.Lifecycle)>lifecycleLimit||len(v.Evidence)==0||len(v.Evidence)>eventLimit{return row,false}
 // Replay the existing lifecycle transition rules without mutating stored state.
 replay:=DiagnosticIncident{OpenedAt:v.OpenedAt,Status:"open"}
 var last LifecycleEntry
 for _,entry:=range v.Lifecycle {
  if entry.Actor!="lab-admin"||entry.Revision!=replay.Revision+1||entry.At.IsZero()||entry.At.After(*v.ClosedAt){return row,false}
  next,status:=transitionLifecycle(replay,LifecycleRequest{ExpectedRevision:replay.Revision,Action:entry.Action,Note:entry.Note},entry.At)
  if status!=200{return row,false};replay=next
  if entry.Action=="record_action"{last=entry}
 }
 if replay.Status!="closed_unverified"||replay.ClosedAt==nil||!replay.ClosedAt.Equal(*v.ClosedAt)||last.Revision==0||last.Revision+1!=replay.Revision{return row,false}
 records:=map[uint64]bool{};codes:=map[uint32]bool{};bootAnchors,failureMarkers:=0,0
 for _,e:=range v.Evidence {
  if e.RecordID==0||records[e.RecordID]||e.At.IsZero()||e.At.After(v.EvidenceAt){return row,false}
  kind:=eventKind(e.Provider,e.EventID)
  switch kind{case "boot_marker":bootAnchors++;case "unclean_marker","unclean_shutdown_marker","bugcheck_marker":failureMarkers++;default:return row,false}
  records[e.RecordID]=true
  if (kind=="unclean_marker"||kind=="bugcheck_marker")&&e.Bugcheck!=nil&&*e.Bugcheck!=0{codes[*e.Bugcheck]=true}
 }
 if bootAnchors==0||failureMarkers==0{return row,false}
 row=RestartCase{IncidentID:v.ID,Source:v.Source,OpenedAt:v.OpenedAt,ClosedAt:*v.ClosedAt,EvidenceAt:v.EvidenceAt,OpeningRecords:[]uint64{},Codes:[]uint32{},ActionRevision:last.Revision,ActionAt:last.At}
 for id:=range records{row.OpeningRecords=append(row.OpeningRecords,id)}
 for code:=range codes{row.Codes=append(row.Codes,code)}
 sort.Slice(row.OpeningRecords,func(i,j int)bool{return row.OpeningRecords[i]<row.OpeningRecords[j]})
 sort.Slice(row.Codes,func(i,j int)bool{return row.Codes[i]<row.Codes[j]})
 row.Resolution=restartResolutionReview(v,row)
 return row,true
}

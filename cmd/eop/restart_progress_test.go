package main

import (
 "encoding/json"
 "strings"
 "testing"
 "time"
)

func TestRestartProgress(t *testing.T){
 now:=time.Date(2026,12,15,0,0,0,0,time.UTC)
 id:="00000000-0000-4000-8000-000000000001"
 makeIncident:=func(id2 string,actions ...string)DiagnosticIncident{
  v:=DiagnosticIncident{ID:id2,DeviceID:id,Rule:"REL-002",Channel:"System",Source:sourceFixture,Status:"open",OpenedAt:now.Add(-time.Hour)}
  for i,a:=range actions{next,status:=transitionLifecycle(v,LifecycleRequest{ExpectedRevision:v.Revision,Action:a,Note:"private note"},v.OpenedAt.Add(time.Duration(i+1)*time.Minute));if status!=200{t.Fatal(status)};v=next};return v
 }
 active:=makeIncident("00000000-0000-4000-8000-000000000002","acknowledge","investigate","record_action","resume_investigation","record_action")
 open:=makeIncident("00000000-0000-4000-8000-000000000003")
 closed:=makeIncident("00000000-0000-4000-8000-000000000004","acknowledge","investigate","record_action","close_unverified")
 d:=Device{ID:id,DiagnosticIncidents:[]DiagnosticIncident{open,closed,active}}
 p:=makeRestartProgress(d,now)
 if p.Status!="active_incident_review"||len(p.Items)!=2||p.Items[0].IncidentID!=active.ID||p.Items[0].Stage!="awaiting_verification"||p.Items[0].ReportedActions!=2||p.Items[0].LastActionRevision!=5||p.Items[1].Stage!="open"||p.Items[1].ReportedActions!=0{t.Fatal(p)}
 raw,err:=json.Marshal(p);if err!=nil||strings.Contains(string(raw),"private note"){t.Fatal(err,string(raw))}
 for _,tc:=range []struct{name string;change func(*DiagnosticIncident)}{
  {"wrong device",func(v *DiagnosticIncident){v.DeviceID="other"}},
  {"invalid source",func(v *DiagnosticIncident){v.Source="unknown"}},
  {"wrong channel",func(v *DiagnosticIncident){v.Channel="Application"}},
  {"future event",func(v *DiagnosticIncident){v.Lifecycle[0].At=now.Add(time.Minute)}},
  {"revision mismatch",func(v *DiagnosticIncident){v.Revision++}},
  {"bad actor",func(v *DiagnosticIncident){v.Lifecycle[0].Actor="other"}},
  {"stage mismatch",func(v *DiagnosticIncident){v.Status="investigating"}},
  {"invalid transition",func(v *DiagnosticIncident){v.Lifecycle[0].Action="record_action"}},
 }{t.Run(tc.name,func(t *testing.T){v:=active;v.Lifecycle=append([]LifecycleEntry(nil),active.Lifecycle...);tc.change(&v);d.DiagnosticIncidents=[]DiagnosticIncident{v};p:=makeRestartProgress(d,now);if p.Status!="history_incomplete"||p.Rejected!=1||len(p.Items)!=0{t.Fatal(p)}})}
 d.DiagnosticIncidents=[]DiagnosticIncident{active,active};if p:=makeRestartProgress(d,now);p.Rejected!=2||len(p.Items)!=0{t.Fatal(p)}
 d.Disabled=true;if p:=makeRestartProgress(d,now);p.Status!="device_disabled"||len(p.Items)!=0{t.Fatal(p)}
 d.Disabled=false;d.DiagnosticIncidents=make([]DiagnosticIncident,diagnosticEpisodeLimit+1);if p:=makeRestartProgress(d,now);p.Status!="history_limit_exceeded"{t.Fatal(p)}
 d.DiagnosticIncidents=[]DiagnosticIncident{closed};if p:=makeRestartProgress(d,now);p.Status!="no_active_incidents"{t.Fatal(p)}
}

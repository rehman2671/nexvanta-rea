package main

import (
 "encoding/json"
 "strings"
 "testing"
 "time"
)

func TestRestartCaseHistory(t *testing.T){
 now:=time.Date(2026,12,15,0,0,0,0,time.UTC)
 device:="00000000-0000-4000-8000-000000000001"
 makeCase:=func(id,source string,closed time.Time)DiagnosticIncident{
  code:=uint32(159);opened:=closed.Add(-time.Hour)
  v:=DiagnosticIncident{ID:id,DeviceID:device,Rule:"REL-002",Channel:"System",Source:source,Status:"open",OpenedAt:opened,EvidenceAt:opened,Evidence:[]ReliabilityEvent{{Provider:"Microsoft-Windows-Kernel-Power",EventID:41,RecordID:2,At:opened.Add(-time.Minute),Bugcheck:&code},{Provider:"Microsoft-Windows-Kernel-General",EventID:12,RecordID:1,At:opened.Add(-time.Minute)}}}
  for i,action:=range []string{"acknowledge","investigate","record_action","close_unverified"}{
   at:=opened.Add(time.Duration(i)*time.Minute);if i==3{at=closed}
   next,status:=transitionLifecycle(v,LifecycleRequest{ExpectedRevision:v.Revision,Action:action,Note:"private operator note"},at);if status!=200{t.Fatal(status)};v=next
  };return v
 }
 a:=makeCase("00000000-0000-4000-8000-000000000002",sourceFixture,now.Add(-time.Hour))
 b:=makeCase("00000000-0000-4000-8000-000000000003",sourceWindows,now.Add(-2*time.Hour))
 d:=Device{ID:device,DiagnosticIncidents:[]DiagnosticIncident{b,a}}
 r:=makeRestartCaseHistory(d,now)
 if r.Status!="retained_closed_cases"||len(r.Cases)!=2||r.Cases[0].IncidentID!=a.ID||r.Cases[1].Source!=sourceWindows||r.Cases[0].Verified||r.Cases[0].ActionRevision!=3||len(r.Cases[0].Codes)!=1||r.Cases[0].Codes[0]!=159||r.Cases[0].OpeningRecords[0]!=1{t.Fatal(r)}
 raw,err:=json.Marshal(r);if err!=nil||strings.Contains(string(raw),"private operator note"){t.Fatal(err,string(raw))}
 for _,tc:=range []struct{name string;change func(*DiagnosticIncident)}{
  {"wrong device",func(v *DiagnosticIncident){v.DeviceID="other"}},
  {"unknown source",func(v *DiagnosticIncident){v.Source="unknown"}},
  {"wrong channel",func(v *DiagnosticIncident){v.Channel="Application"}},
  {"future close",func(v *DiagnosticIncident){x:=now.Add(time.Hour);v.ClosedAt=&x}},
  {"bad revision",func(v *DiagnosticIncident){v.Revision++}},
  {"duplicate event",func(v *DiagnosticIncident){v.Evidence=append(v.Evidence,v.Evidence[0])}},
  {"bad transition",func(v *DiagnosticIncident){v.Lifecycle[1].Action="close_unverified"}},
 }{t.Run(tc.name,func(t *testing.T){v:=makeCase(a.ID,sourceFixture,now.Add(-time.Hour));tc.change(&v);d.DiagnosticIncidents=[]DiagnosticIncident{v};r:=makeRestartCaseHistory(d,now);if r.Status!="history_incomplete"||r.Rejected!=1||len(r.Cases)!=0{t.Fatal(r)}})}
 d.DiagnosticIncidents=[]DiagnosticIncident{a,a};if r:=makeRestartCaseHistory(d,now);r.Rejected!=2||len(r.Cases)!=0{t.Fatal(r)}
 d.Disabled=true;if r:=makeRestartCaseHistory(d,now);r.Status!="device_disabled"||len(r.Cases)!=0{t.Fatal(r)}
 d.Disabled=false;d.DiagnosticIncidents=make([]DiagnosticIncident,diagnosticEpisodeLimit+1);if r:=makeRestartCaseHistory(d,now);r.Status!="history_limit_exceeded"{t.Fatal(r)}
}

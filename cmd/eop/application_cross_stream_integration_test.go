package main

import (
 "testing"
 "time"
)

func TestApplicationCrossStreamIntegrity(t *testing.T) {
 n:=time.Now().UTC()
 id:=uuid()
 s,a:=changeInputs(id,n)
 if r:=makeChangeReport(id,s,a,n);len(r.Links)!=4{t.Fatal(r)}
 if r:=makeApplicationReport(id,a,n);r.Status!="recent_snapshot"||len(r.Groups)!=1||!r.Groups[0].Repeated{t.Fatal(r)}
 for _,tc:=range []struct{name string; mutate func(*ApplicationSnapshot)}{
  {"duplicate record",func(v *ApplicationSnapshot){v.Events[1].RecordID=v.Events[0].RecordID}},
  {"unsafe signature",func(v *ApplicationSnapshot){v.Events[1].App="C:/private.exe"}},
  {"future event",func(v *ApplicationSnapshot){v.Events[1].At=n.Add(time.Second)}},
 }{t.Run(tc.name,func(t *testing.T){
  _,a:=changeInputs(id,n)
  tc.mutate(&a.Snapshot)
  r:=makeApplicationReport(id,a,n)
  if r.Status!="invalid_event_evidence"||len(r.Groups)!=0||len(r.Evidence)!=0||r.CrashMarkers!=0{t.Fatal(r)}
  c:=makeChangeReport(id,s,a,n)
  if c.ApplicationStatus!="invalid_event_evidence"||c.SystemStatus!="eligible_snapshot"||len(c.Links)!=1||c.Links[0].Channel!="System"||len(c.UpdateMarkers)!=3{t.Fatal(c)}
  if got:=candidate(Device{ID:id,Application:a},"application",n);got.rule!=""{t.Fatal(got)}
 })}
 if r:=makeApplicationReport(uuid(),a,n);r.Status!="identity_mismatch"||len(r.Evidence)!=0{t.Fatal(r)}
 if r:=makeApplicationReport(id,a,n.Add(time.Hour));r.Status!="stale_or_future_snapshot"||len(r.Groups)!=1||r.Groups[0].Repeated{t.Fatal(r)}
}

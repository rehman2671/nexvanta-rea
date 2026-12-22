package main

import (
 "testing"
 "time"
)

func TestChangeRejectsInvalidSystemEvidence(t *testing.T) {
 n:=time.Date(2026,12,15,0,0,0,0,time.UTC)
 id:="00000000-0000-4000-8000-000000000001"
 event:=func(provider string, eventID int, record uint64, at time.Time) ReliabilityEvent {
  return ReliabilityEvent{Provider:provider,EventID:eventID,RecordID:record,At:at}
 }
 update:=event("Microsoft-Windows-WindowsUpdateClient",19,1,n.Add(-3*time.Hour))
 boot:=event("Microsoft-Windows-Kernel-General",12,2,n.Add(-2*time.Hour))
 failure:=event("Microsoft-Windows-Kernel-Power",41,3,boot.At)
 app:=&StoredApplication{Snapshot:ApplicationSnapshot{DeviceID:id,Source:sourceFixture,CollectedAt:n,Events:[]ReliabilityEvent{event("Application Error",1000,1,n.Add(-time.Hour))}},ReceivedAt:n}
 makeSystem:=func(events ...ReliabilityEvent)*StoredReliability {
  return &StoredReliability{Snapshot:ReliabilitySnapshot{DeviceID:id,Source:sourceFixture,CollectedAt:n,Events:events},ReceivedAt:n}
 }
 if r:=makeChangeReport(id,makeSystem(update,boot,failure),app,n);len(r.UpdateMarkers)!=1||len(r.Links)!=2||r.SystemStatus!="eligible_snapshot"||r.ApplicationStatus!="eligible_snapshot"{t.Fatal(r)}
 // Application associations need valid update markers, not a boot anchor.
 if r:=makeChangeReport(id,makeSystem(update),app,n);len(r.Links)!=1||r.Links[0].Channel!="Application"||r.SystemStatus!="boot_correlation_ineligible"{t.Fatal(r)}
 for _,tc:=range []struct{name string;bad ReliabilityEvent}{
  {"duplicate update",update},
  {"cross-kind duplicate",event("Microsoft-Windows-Kernel-Power",41,1,boot.At)},
  {"zero record ID",event("Microsoft-Windows-Kernel-Power",41,0,boot.At)},
  {"zero timestamp",event("Microsoft-Windows-Kernel-Power",41,4,time.Time{})},
  {"future anchor",event("Microsoft-Windows-Kernel-General",12,4,n.Add(time.Second))},
 }{t.Run(tc.name,func(t *testing.T){
  r:=makeChangeReport(id,makeSystem(update,boot,failure,tc.bad),app,n)
  if r.SystemStatus!="invalid_event_evidence"||r.ApplicationStatus!="system_snapshot_ineligible"||len(r.UpdateMarkers)!=0||len(r.Links)!=0||r.RootCause!="unknown"{t.Fatal(r)}
 })}
 // A valid but truncated snapshot still exposes descriptive update markers, never links.
 truncated:=makeSystem(update,boot,failure);truncated.Snapshot.Truncated=true
 if r:=makeChangeReport(id,truncated,app,n);r.SystemStatus!="incomplete_snapshot"||len(r.UpdateMarkers)!=1||len(r.Links)!=0{t.Fatal(r)}
}

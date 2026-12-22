package main

import (
 "testing"
 "time"
)

func TestApplicationEvidenceIntegrity(t *testing.T) {
 n:=time.Date(2026,12,15,0,0,0,0,time.UTC)
 id:="00000000-0000-4000-8000-000000000001"
 crash:=ReliabilityEvent{Provider:"Application Error",EventID:1000,RecordID:1,At:n.Add(-time.Hour),App:"demo.exe",Module:"demo.dll",Exception:"c0000005"}
 other:=crash;other.RecordID=2
 base:=ApplicationSnapshot{DeviceID:id,Source:sourceFixture,CollectedAt:n,Events:[]ReliabilityEvent{crash,other}}
 if !applicationEvidenceValid(base){t.Fatal("valid snapshot rejected")}
 for _,tc:=range []struct{name string;mutate func(*ApplicationSnapshot)}{
  {"duplicate ID",func(s *ApplicationSnapshot){s.Events[1].RecordID=1}},
  {"zero ID",func(s *ApplicationSnapshot){s.Events[1].RecordID=0}},
  {"zero time",func(s *ApplicationSnapshot){s.Events[1].At=time.Time{}}},
  {"future event",func(s *ApplicationSnapshot){s.Events[1].At=n.Add(time.Second)}},
  {"outside window",func(s *ApplicationSnapshot){s.Events[1].At=n.Add(-49*time.Hour)}},
  {"cross channel",func(s *ApplicationSnapshot){s.Events[1].Provider="Microsoft-Windows-Kernel-Power";s.Events[1].EventID=41}},
  {"partial signature",func(s *ApplicationSnapshot){s.Events[1].Module=""}},
  {"unsafe name",func(s *ApplicationSnapshot){s.Events[1].App="C:/private.exe"}},
  {"wrong source",func(s *ApplicationSnapshot){s.Source="unknown"}},
  {"nil events",func(s *ApplicationSnapshot){s.Events=nil}},
 }{t.Run(tc.name,func(t *testing.T){s:=base;s.Events=append([]ReliabilityEvent(nil),base.Events...);tc.mutate(&s);if applicationEvidenceValid(s){t.Fatal("invalid snapshot accepted")}})}
}

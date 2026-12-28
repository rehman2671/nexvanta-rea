package main

import (
 "testing"
 "time"
)

func TestCorrelationEvidenceIdentity(t *testing.T) {
 n := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
 a,b := n.Add(-2*time.Hour), n.Add(-time.Hour)
 code := uint32(159)
 base := []ReliabilityEvent{
  {Provider:"Microsoft-Windows-Kernel-General",EventID:12,RecordID:1,At:a},
  {Provider:"Microsoft-Windows-Kernel-Power",EventID:41,RecordID:2,At:a,Bugcheck:&code},
  {Provider:"Microsoft-Windows-Kernel-General",EventID:12,RecordID:3,At:b},
  {Provider:"Microsoft-Windows-Kernel-Power",EventID:41,RecordID:4,At:b,Bugcheck:&code},
 }
 good := correlateBoots(base,n,n,false)
 if !good.RepeatedPattern || good.Unexpected24h!=2 || len(good.Candidates)!=2 {t.Fatal(good)}
 for _,tc := range []struct{name string; change func([]ReliabilityEvent) []ReliabilityEvent}{
  {"duplicate anchor",func(e []ReliabilityEvent) []ReliabilityEvent {e[2].RecordID=1;return e}},
  {"duplicate signature",func(e []ReliabilityEvent) []ReliabilityEvent {e[3].RecordID=2;return e}},
  {"cross-kind identity",func(e []ReliabilityEvent) []ReliabilityEvent {e[3].RecordID=1;return e}},
  {"zero anchor ID",func(e []ReliabilityEvent) []ReliabilityEvent {e[0].RecordID=0;return e}},
  {"zero marker ID",func(e []ReliabilityEvent) []ReliabilityEvent {e[1].RecordID=0;return e}},
  {"zero timestamp",func(e []ReliabilityEvent) []ReliabilityEvent {e[2].At=time.Time{};return e}},
  {"future anchor",func(e []ReliabilityEvent) []ReliabilityEvent {return append(e,ReliabilityEvent{Provider:"Microsoft-Windows-Kernel-General",EventID:12,RecordID:5,At:n.Add(time.Second)})}},
  {"duplicate update identity",func(e []ReliabilityEvent) []ReliabilityEvent {return append(e,ReliabilityEvent{Provider:"Microsoft-Windows-WindowsUpdateClient",EventID:19,RecordID:4,At:b})}},
 } {t.Run(tc.name,func(t *testing.T){
  e:=tc.change(append([]ReliabilityEvent(nil),base...))
  c:=correlateBoots(e,n,n,false)
  if c.Status!="invalid_event_evidence"||c.RepeatedPattern||c.Unexpected24h!=0||len(c.Candidates)!=0||len(c.Hypotheses)!=0{t.Fatal(c)}
 })}
 // A future failure marker remains unassigned under the existing policy.
 future:=append(append([]ReliabilityEvent(nil),base...),ReliabilityEvent{Provider:"Microsoft-Windows-Kernel-Power",EventID:41,RecordID:5,At:n.Add(time.Second)})
 if c:=correlateBoots(future,n,n,false);c.RepeatedPattern||len(c.Unassigned)!=1||c.Unassigned[0]!=5{t.Fatal(c)}
}

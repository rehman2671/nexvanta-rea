package main

import (
 "testing"
 "time"
)

func TestCorrelationWarningConsistency(t *testing.T) {
 n := time.Date(2026,12,14,0,0,0,0,time.UTC)
 boot := func(id uint64, at time.Time) ReliabilityEvent { return ReliabilityEvent{Provider:"Microsoft-Windows-Kernel-General",EventID:12,RecordID:id,At:at} }
 failure := func(id uint64, at time.Time) ReliabilityEvent { return ReliabilityEvent{Provider:"Microsoft-Windows-Kernel-Power",EventID:41,RecordID:id,At:at} }
 a,b,c := n.Add(-4*time.Hour),n.Add(-3*time.Hour),n.Add(-2*time.Hour)
 base := []ReliabilityEvent{boot(1,a),failure(2,a),boot(3,b),failure(4,b),boot(5,c),failure(6,c)}
 if got:=correlateBoots(base,n,n,false); !got.RepeatedPattern || got.Unexpected24h!=3 {t.Fatal(got)}
 for _,tc := range []struct{name string; extra []ReliabilityEvent; want string}{
  {"conflicting planned and unexpected markers",[]ReliabilityEvent{{Provider:"User32",EventID:1074,RecordID:7,At:c.Add(-time.Minute)}},"conflicting_restart_evidence"},
  {"unrelated ambiguous anchors without markers",[]ReliabilityEvent{boot(7,n.Add(-time.Hour)),boot(8,n.Add(-59*time.Minute))},"ambiguous_boot_anchors"},
  {"older ambiguous anchors without markers",[]ReliabilityEvent{boot(7,n.Add(-30*time.Hour)),boot(8,n.Add(-30*time.Hour+time.Minute))},"ambiguous_boot_anchors"},
 } {t.Run(tc.name,func(t *testing.T){
  events:=append(append([]ReliabilityEvent(nil),base...),tc.extra...)
  got:=correlateBoots(events,n,n,false)
  found:=false;for _,v:=range got.Candidates{if v.Classification==tc.want{found=true}}
  if !found||got.Status!="candidate_associations"||len(got.Unassigned)!=0||got.Unexpected24h<2||got.RepeatedPattern{t.Fatal(got)}
 })}
 // A distinct planned-only boot is not contradictory and does not block the warning.
 planned:=n.Add(-time.Hour)
 events:=append(append([]ReliabilityEvent(nil),base...),boot(7,planned),ReliabilityEvent{Provider:"User32",EventID:1074,RecordID:8,At:planned.Add(-time.Minute)})
 if got:=correlateBoots(events,n,n,false);!got.RepeatedPattern||got.Unexpected24h!=3{t.Fatal(got)}
}

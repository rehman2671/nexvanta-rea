package main

import (
 "testing"
 "time"
)

func TestRestartActiveRecovery(t *testing.T){
 action:=time.Date(2026,12,14,0,0,0,0,time.UTC)
 now:=action.Add(35*time.Minute)
 row:=RestartProgressItem{Stage:"awaiting_verification",Revision:3,LastActionRevision:3,UpdatedAt:action}
 q:=RecoveryObservation{ActionRevision:3,ActionAt:action,Status:"awaiting_observations"}
 v:=DiagnosticIncident{Recovery:&q,Evidence:[]ReliabilityEvent{{RecordID:1}}}
 check:=func(want,fresh string){t.Helper();r:=restartActiveRecovery(v,row,now);if r.Status!=want||r.Freshness!=fresh||r.Verified{t.Fatal(r)}}
 check("awaiting_observations","unknown")
 q.Status="observing";q.Samples=1;q.FirstAt=action.Add(30*time.Minute);q.LastAt=q.FirstAt;q.FirstReceived=q.FirstAt;q.LastReceived=q.FirstAt
 check("observing","within_receipt_window")
 q.Status="quiet_window_observed";q.Samples=recoveryMinSamples;q.FirstAt=action.Add(time.Minute);q.FirstReceived=q.FirstAt;q.LastAt=action.Add(31*time.Minute);q.LastReceived=q.LastAt
 check("quiet_window_recorded_unverified","within_receipt_window")
 now=q.LastReceived.Add(recoveryGap);check("quiet_window_recorded_unverified","within_receipt_window")
 now=now.Add(time.Second);check("stale_observations","stale")
 for _,tc:=range []struct{name string;change func(*RecoveryObservation)}{
  {"wrong revision",func(q *RecoveryObservation){q.ActionRevision++}},
  {"wrong action time",func(q *RecoveryObservation){q.ActionAt=q.ActionAt.Add(time.Second)}},
  {"future receipt",func(q *RecoveryObservation){q.LastReceived=now.Add(time.Second)}},
  {"insufficient samples",func(q *RecoveryObservation){q.Samples--}},
  {"short duration",func(q *RecoveryObservation){q.FirstAt=q.FirstAt.Add(time.Minute);q.FirstReceived=q.FirstAt}},
  {"late collection receipt",func(q *RecoveryObservation){q.LastReceived=q.LastAt.Add(3*time.Minute)}},
 }{t.Run(tc.name,func(t *testing.T){copyQ:=q;tc.change(&copyQ);r:=restartActiveRecovery(DiagnosticIncident{Recovery:&copyQ},row,now);if r.Status!="not_established"||r.LastReceived!=nil||r.Verified{t.Fatal(r)}})}
 code:=uint32(159)
 q=RecoveryObservation{ActionRevision:3,ActionAt:action,Status:"recurrence_observed",LastReceived:action.Add(5*time.Minute),Recurrence:&ReliabilityEvent{Provider:"Microsoft-Windows-Kernel-Power",EventID:41,RecordID:9,At:action.Add(4*time.Minute),Bugcheck:&code}}
 check("selected_failure_observed","stale")
 if r:=restartActiveRecovery(v,row,now);r.RecurrenceRecord!=9||r.RecurrenceCode!=159{t.Fatal(r)}
 q.Recurrence.RecordID=1;check("not_established","unknown")
 q.Recurrence.RecordID=9;q.Recurrence.At=action;check("not_established","unknown")
 q.Recurrence=nil;check("not_established","unknown")
 q.Status="insufficient_evidence";now=q.LastReceived.Add(time.Minute);check("insufficient_evidence","within_receipt_window")
 row.Stage="investigating";check("inactive","unknown")
}

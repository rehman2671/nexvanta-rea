package main

import (
 "testing"
 "time"
)

func TestRestartResolutionReview(t *testing.T){
 action:=time.Date(2026,12,14,0,0,0,0,time.UTC)
 row:=RestartCase{ActionRevision:3,ActionAt:action,ClosedAt:action.Add(40*time.Minute),OpeningRecords:[]uint64{1,2},Codes:[]uint32{159}}
 code:=uint32(159)
 q:=RecoveryObservation{ActionRevision:3,ActionAt:action,Status:"recurrence_observed",LastReceived:action.Add(10*time.Minute),Recurrence:&ReliabilityEvent{Provider:"Microsoft-Windows-Kernel-Power",EventID:41,RecordID:9,At:action.Add(9*time.Minute),Bugcheck:&code}}
 v:=DiagnosticIncident{Recovery:&q}
 r:=restartResolutionReview(v,row)
 if r.Status!="selected_failure_observed"||r.SignatureRelation!="matching_reported_code"||r.RecurrenceRecord!=9||r.RecurrenceCode!=159||r.Verified||r.LastReceived==nil{t.Fatal(r)}
 other:=uint32(292);q.Recurrence.Bugcheck=&other
 if r:=restartResolutionReview(v,row);r.SignatureRelation!="different_reported_code"{t.Fatal(r)}
 q.Recurrence.Bugcheck=nil
 if r:=restartResolutionReview(v,row);r.SignatureRelation!="numeric_comparison_unavailable"{t.Fatal(r)}
 for _,tc:=range []struct{name string;change func(*RecoveryObservation)}{
  {"wrong revision",func(q *RecoveryObservation){q.ActionRevision++}},
  {"future receipt",func(q *RecoveryObservation){q.LastReceived=row.ClosedAt.Add(time.Second)}},
  {"old marker",func(q *RecoveryObservation){q.Recurrence.At=action}},
  {"future marker",func(q *RecoveryObservation){q.Recurrence.At=q.LastReceived.Add(time.Second)}},
  {"reused record",func(q *RecoveryObservation){q.Recurrence.RecordID=1}},
  {"wrong provider",func(q *RecoveryObservation){q.Recurrence.Provider="other"}},
 }{t.Run(tc.name,func(t *testing.T){copyQ:=q;copyE:=*q.Recurrence;copyQ.Recurrence=&copyE;tc.change(&copyQ);r:=restartResolutionReview(DiagnosticIncident{Recovery:&copyQ},row);if r.Status!="not_established"||r.RecurrenceRecord!=0||r.LastReceived!=nil||r.Verified{t.Fatal(r)}})}
 q=RecoveryObservation{ActionRevision:3,ActionAt:action,Status:"quiet_window_observed",FirstAt:action.Add(time.Minute),FirstReceived:action.Add(time.Minute),LastAt:action.Add(31*time.Minute),LastReceived:action.Add(31*time.Minute),Samples:recoveryMinSamples}
 if r:=restartResolutionReview(v,row);r.Status!="quiet_window_recorded_unverified"||r.Samples!=recoveryMinSamples||r.Verified{t.Fatal(r)}
 row.ClosedAt=action.Add(42*time.Minute)
 if r:=restartResolutionReview(v,row);r.Status!="quiet_window_stale_at_closure"||r.Verified{t.Fatal(r)}
 q.Samples--
 if r:=restartResolutionReview(v,row);r.Status!="not_established"{t.Fatal(r)}
 q.Samples=recoveryMinSamples;q.FirstAt=action
 if r:=restartResolutionReview(v,row);r.Status!="not_established"{t.Fatal(r)}
 if r:=restartResolutionReview(DiagnosticIncident{},row);r.Status!="not_established"{t.Fatal(r)}
}

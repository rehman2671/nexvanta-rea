package main

import (
 "testing"
 "time"
)

func TestRestartRecoveryDecision(t *testing.T){
 at:=time.Date(2026,12,15,0,0,0,0,time.UTC);receipt:=at.Add(time.Minute)
 row:=RestartProgressItem{Stage:"awaiting_verification",Revision:3,LastActionRevision:3,UpdatedAt:at}
 for _,tc:=range []struct{name string;r RestartActiveRecovery;want string;record uint64}{
  {"awaiting",RestartActiveRecovery{Status:"awaiting_observations",Freshness:"unknown"},"collect_post_action_observations",0},
  {"observing",RestartActiveRecovery{Status:"observing",Freshness:"within_receipt_window",LastReceived:&receipt,Samples:3},"continue_observation",0},
  {"quiet",RestartActiveRecovery{Status:"quiet_window_recorded_unverified",Freshness:"within_receipt_window",LastReceived:&receipt,Samples:recoveryMinSamples},"review_independent_recovery_evidence",0},
  {"insufficient",RestartActiveRecovery{Status:"insufficient_evidence",Freshness:"within_receipt_window",LastReceived:&receipt},"resolve_observation_gaps",0},
  {"stale",RestartActiveRecovery{Status:"stale_observations",Freshness:"stale",LastReceived:&receipt,Samples:3},"refresh_observations",0},
  {"recurrence",RestartActiveRecovery{Status:"selected_failure_observed",Freshness:"within_receipt_window",LastReceived:&receipt,RecurrenceRecord:9},"review_subsequent_failure",9},
  {"stale recurrence",RestartActiveRecovery{Status:"selected_failure_observed",Freshness:"stale",LastReceived:&receipt,RecurrenceRecord:9},"review_subsequent_failure",9},
  {"unknown",RestartActiveRecovery{Status:"future_status"},"validate_recovery_evidence",0},
  {"missing recurrence",RestartActiveRecovery{Status:"selected_failure_observed",Freshness:"stale",LastReceived:&receipt},"validate_recovery_evidence",0},
  {"contradictory freshness",RestartActiveRecovery{Status:"quiet_window_recorded_unverified",Freshness:"stale",LastReceived:&receipt,Samples:recoveryMinSamples},"validate_recovery_evidence",0},
  {"insufficient quiet samples",RestartActiveRecovery{Status:"quiet_window_recorded_unverified",Freshness:"within_receipt_window",LastReceived:&receipt,Samples:1},"validate_recovery_evidence",0},
  {"verified assertion",RestartActiveRecovery{Status:"awaiting_observations",Freshness:"unknown",Verified:true},"validate_recovery_evidence",0},
 }{t.Run(tc.name,func(t *testing.T){row.Recovery=tc.r;d:=restartRecoveryDecision(row);if d.Code!=tc.want||d.ActionRevision!=3||d.RecurrenceRecord!=tc.record||d.Request==""{t.Fatal(d)}})}
 row.Recovery=RestartActiveRecovery{Status:"awaiting_observations",Freshness:"unknown"};row.LastActionRevision=2
 if d:=restartRecoveryDecision(row);d.Code!="validate_recovery_evidence"||d.ActionRevision!=0{t.Fatal(d)}
 row.Stage="investigating";if d:=restartRecoveryDecision(row);d.Code!="not_applicable"||d.ActionRevision!=0{t.Fatal(d)}
}

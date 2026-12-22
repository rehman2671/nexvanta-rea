package main

import (
 "net/http"
 "time"
)

const recoveryVerificationDeadline=30*time.Second
const recoveryFailureThreshold=2

// Review checkpoints are persisted with the recovery ledger. A checkpoint
// never deletes outcomes or renews the process budget.
type RecoveryReview struct {
 ThroughSequence uint64 `json:"through_sequence"`
 Count uint64 `json:"count"`
 At time.Time `json:"at"`
 Reason string `json:"reason"`
}
type RecoveryCircuit struct {
 Status string `json:"status"`
 ConsecutiveUnsuccessful int `json:"consecutive_unsuccessful"`
 Pending int `json:"pending_verification"`
 Progress int `json:"retained_worker_progress"`
 StoppedAgain int `json:"retained_stopped_again"`
 TimedOut int `json:"retained_verification_timeout"`
 Unverified int `json:"retained_process_change_unverified"`
 OpenedBy uint64 `json:"opened_by_recovery_id,omitempty"`
 Review RecoveryReview `json:"last_review"`
 Sequence uint64 `json:"sequence"`
 Recommendation string `json:"recommendation"`
}
func validRecoveryReview(l WorkerRecoveryLedger,now time.Time)bool{
 v:=l.Review
 if v.Count==0{return v.ThroughSequence==0&&v.At.IsZero()&&v.Reason==""}
 if v.ThroughSequence==0||v.ThroughSequence>l.Sequence||v.Count>v.ThroughSequence/2||v.At.IsZero()||v.At.After(now)||v.Reason!="operator_review_completed"{return false}
 for _,r:=range l.Records{
  if r.ID<=v.ThroughSequence{
   if r.VerifiedAt==nil||r.VerifiedAt.After(v.At){return false}
  }else if r.AuthorizedAt.Before(v.At){return false}
 }
 return true
}
// Circuit is derived from durable bounded outcomes after the last explicit
// review. Once open, later retained outcomes cannot silently clear the latch.
// The normal serving-mode startup is not a remediation execution.
func buildRecoveryCircuit(l WorkerRecoveryLedger,now time.Time)RecoveryCircuit{
 out:=RecoveryCircuit{Status:"closed",Review:l.Review,Sequence:l.Sequence,Recommendation:"Review dry-run preconditions before requesting a restart."}
 if !validRecoveryLedger(l,now){out.Status="invalid_audit";out.Recommendation="Inspect recovery audit integrity; do not execute recovery.";return out}
 out.OpenedBy=l.CircuitOpenedBy
 for _,r:=range l.Records{
  switch r.Status{
  case "restart_authorized":out.Pending++
  case "worker_progress_observed":out.Progress++
  case "worker_stopped_again":out.StoppedAgain++
  case "verification_timed_out":out.TimedOut++
  case "execution_unverified_after_process_change":out.Unverified++
  }
  if r.ID<=l.Review.ThroughSequence{continue}
  switch r.Status{
  case "worker_progress_observed":out.ConsecutiveUnsuccessful=0
  case "worker_stopped_again","verification_timed_out","execution_unverified_after_process_change":
   out.ConsecutiveUnsuccessful++
   if out.ConsecutiveUnsuccessful>=recoveryFailureThreshold&&out.OpenedBy==0{out.OpenedBy=r.ID}
  }
 }
 if out.OpenedBy!=0{if out.ConsecutiveUnsuccessful<recoveryFailureThreshold{out.ConsecutiveUnsuccessful=recoveryFailureThreshold};out.Status="open";out.Recommendation="Review worker failure, persistence, delivery lease and receiver evidence before explicitly acknowledging the safety circuit."}
 if out.TimedOut>0{out.Recommendation+=" Retained verification timeouts warrant scanner and worker-progress review; timeout does not establish a crash."}
 if out.Unverified>0{out.Recommendation+=" Process-change outcomes lack execution confirmation; review retained audit before intervention."}
 return out
}
type RecoveryReviewRequest struct{
 ExpectedSequence uint64 `json:"expected_sequence"`
 ExpectedReviewCount uint64 `json:"expected_review_count"`
 Reason string `json:"reason"`
 Confirm bool `json:"confirm"`
}
func reviewRecoveryCircuit(l WorkerRecoveryLedger,in RecoveryReviewRequest,now time.Time)(WorkerRecoveryLedger,bool){
 c:=buildRecoveryCircuit(l,now)
 if c.Status!="open"||c.Pending!=0||!in.Confirm||in.Reason!="operator_review_completed"||in.ExpectedSequence!=l.Sequence||in.ExpectedReviewCount!=l.Review.Count||l.Review.Count==^uint64(0){return l,false}
 l.Review=RecoveryReview{ThroughSequence:l.Sequence,Count:l.Review.Count+1,At:now.UTC(),Reason:in.Reason}
 l.CircuitOpenedBy=0
 if !validRecoveryLedger(l,now){return l,false}
 return l,true
}
func(a *app)reviewWorkerRecovery(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 var in RecoveryReviewRequest;if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 now:=time.Now().UTC()
 l,ok:=reviewRecoveryCircuit(a.s.s.WorkerRecovery,in,now)
 if !ok{fail(w,409,"recovery review rejected");return}
 next:=clone(a.s.s);next.WorkerRecovery=l
 if err:=a.s.saveRaw(next);err!=nil{fail(w,503,"recovery review persistence unavailable");return}
 jsonOut(w,200,buildRecoveryCircuit(l,now))
}

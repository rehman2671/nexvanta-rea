package main

import (
 "testing"
 "time"
 "bytes"
 "net/http"
)
func recoveryOutcome(id uint64,status string,at time.Time)WorkerRecoveryRecord{
 stamp:=at.Add(time.Second)
 if status=="verification_timed_out"{stamp=at.Add(recoveryVerificationDeadline)}
 return WorkerRecoveryRecord{ID:id,StopToken:uuid(),AuthorizedAt:at,Status:status,VerifiedAt:&stamp}
}
func TestRecoveryCircuitPersistentReview(t *testing.T){
 now:=time.Now().UTC()
 s:=stoppedRecoveryFixture(t)
 l:=WorkerRecoveryLedger{Sequence:2,Records:[]WorkerRecoveryRecord{recoveryOutcome(1,"worker_stopped_again",now.Add(-3*time.Minute)),recoveryOutcome(2,"verification_timed_out",now.Add(-2*time.Minute))}}
 s.s.WorkerRecovery=l
 c:=buildRecoveryCircuit(l,now)
 if c.Status!="open"||c.OpenedBy!=2||c.ConsecutiveUnsuccessful!=2||c.StoppedAgain!=1||c.TimedOut!=1{t.Fatal(c)}
 if p:=recoveryPlanLocked(s,now);p.Eligible||p.Reason!="remediation_safety_circuit_open"{t.Fatal(p)}
 if _,ok:=reviewRecoveryCircuit(l,RecoveryReviewRequest{2,0,"operator_review_completed",false},now);ok{t.Fatal("unconfirmed review")}
 next,ok:=reviewRecoveryCircuit(l,RecoveryReviewRequest{2,0,"operator_review_completed",true},now)
 if !ok||next.Review.Count!=1||l.Review.Count!=0||len(next.Records)!=2||buildRecoveryCircuit(next,now).Status!="closed"{t.Fatal(next,ok)}
 if _,ok=reviewRecoveryCircuit(next,RecoveryReviewRequest{2,0,"operator_review_completed",true},now);ok{t.Fatal("replay")}
 state:=clone(s.s);state.WorkerRecovery=next;if err:=s.saveRaw(state);err!=nil{t.Fatal(err)}
 restored,err:=loadStore(s.dir);if err!=nil{t.Fatal(err)}
 if c=buildRecoveryCircuit(restored.s.WorkerRecovery,now);c.Status!="closed"||c.Review.Count!=1||c.TimedOut!=1{t.Fatal(c)}
}
func TestRecoveryCircuitConsecutiveAndLatch(t *testing.T){
 now:=time.Now().UTC()
 records:=[]WorkerRecoveryRecord{recoveryOutcome(1,"worker_stopped_again",now.Add(-5*time.Minute)),recoveryOutcome(2,"worker_progress_observed",now.Add(-4*time.Minute)),recoveryOutcome(3,"execution_unverified_after_process_change",now.Add(-3*time.Minute))}
 l:=WorkerRecoveryLedger{Sequence:3,Records:records}
 if c:=buildRecoveryCircuit(l,now);c.Status!="closed"||c.ConsecutiveUnsuccessful!=1{t.Fatal(c)}
 l.Records=append(l.Records,recoveryOutcome(4,"worker_stopped_again",now.Add(-2*time.Minute)),recoveryOutcome(5,"worker_progress_observed",now.Add(-time.Minute)));l.Sequence=5
 if c:=buildRecoveryCircuit(l,now);c.Status!="open"||c.OpenedBy!=4{t.Fatal(c)}
}
func TestRecoveryVerificationTimeout(t *testing.T){
 s:=stoppedRecoveryFixture(t)
 now:=time.Now().UTC()
 s.recovery.running=true;s.recovery.currentID=1
 s.s.WorkerRecovery=WorkerRecoveryLedger{Sequence:1,Records:[]WorkerRecoveryRecord{{ID:1,StopToken:uuid(),AuthorizedAt:now.Add(-recoveryVerificationDeadline-time.Second),Status:"restart_authorized"}}}
 if err:=scanWorkerRecovery(s);err!=nil{t.Fatal(err)}
 if s.s.WorkerRecovery.Records[0].Status!="verification_timed_out"{t.Fatal(s.s.WorkerRecovery)}
 if err:=scanWorkerRecovery(s);err!=nil{t.Fatal(err)}
 if c:=buildRecoveryCircuit(s.s.WorkerRecovery,time.Now().UTC());c.TimedOut!=1||c.Pending!=0{t.Fatal(c)}
}

func TestRecoveryReviewAuthorizationAndPersistence(t *testing.T){
 dir,a,server,client,_:=lab(t)
 now:=time.Now().UTC()
 a.s.mu.Lock()
 state:=clone(a.s.s)
 state.WorkerRecovery=WorkerRecoveryLedger{Sequence:2,Records:[]WorkerRecoveryRecord{recoveryOutcome(1,"worker_stopped_again",now.Add(-3*time.Minute)),recoveryOutcome(2,"verification_timed_out",now.Add(-2*time.Minute))}}
 err:=a.s.saveRaw(state);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 password,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 post:=func(auth,browser bool,body string)int{
  req,err:=http.NewRequest(http.MethodPost,server.URL+"/lab/platform-remediation/review",bytes.NewBufferString(body));if err!=nil{t.Fatal(err)}
  req.Header.Set("Content-Type","application/json")
  if auth{req.SetBasicAuth("lab-admin",string(password))}
  if browser{req.Header.Set("Origin","https://example.invalid")}
  res,err:=client.Do(req);if err!=nil{t.Fatal(err)};defer res.Body.Close();return res.StatusCode
 }
 body:=`{"expected_sequence":2,"expected_review_count":0,"reason":"operator_review_completed","confirm":true}`
 if code:=post(false,false,body);code!=401{t.Fatal(code)}
 if code:=post(true,true,body);code!=403{t.Fatal(code)}
 if code:=post(true,false,`{"expected_sequence":1,"expected_review_count":0,"reason":"operator_review_completed","confirm":true}`);code!=409{t.Fatal(code)}
 if code:=post(true,false,body);code!=200{t.Fatal(code)}
 if code:=post(true,false,body);code!=409{t.Fatal(code)}
 restored,err:=loadStore(a.s.dir);if err!=nil{t.Fatal(err)}
 if c:=buildRecoveryCircuit(restored.s.WorkerRecovery,time.Now());c.Status!="closed"||c.Review.Count!=1||c.TimedOut!=1{t.Fatal(c)}
}
func TestRecoveryReviewCannotClearPending(t *testing.T){
 now:=time.Now().UTC()
 l:=WorkerRecoveryLedger{Sequence:3,Records:[]WorkerRecoveryRecord{recoveryOutcome(1,"worker_stopped_again",now.Add(-3*time.Minute)),recoveryOutcome(2,"worker_stopped_again",now.Add(-2*time.Minute)),{ID:3,StopToken:uuid(),AuthorizedAt:now.Add(-time.Second),Status:"restart_authorized"}}}
 if c:=buildRecoveryCircuit(l,now);c.Status!="open"||c.Pending!=1{t.Fatal(c)}
 if _,ok:=reviewRecoveryCircuit(l,RecoveryReviewRequest{3,0,"operator_review_completed",true},now);ok{t.Fatal("pending verification bypassed")}
}

func TestRecoveryCircuitLatchPersistsAcrossEviction(t *testing.T) {
 now:=time.Now().UTC()
 s:=stoppedRecoveryFixture(t)
 s.s.WorkerRecovery=WorkerRecoveryLedger{Sequence:2,Records:[]WorkerRecoveryRecord{
  recoveryOutcome(1,"worker_stopped_again",now.Add(-3*time.Minute)),
  recoveryOutcome(2,"verification_timed_out",now.Add(-2*time.Minute)),
 }}
 if err:=scanWorkerRecovery(s);err!=nil{t.Fatal(err)}
 restored,err:=loadStore(s.dir);if err!=nil{t.Fatal(err)}
 if restored.s.WorkerRecovery.CircuitOpenedBy!=2{t.Fatal(restored.s.WorkerRecovery)}
 records:=make([]WorkerRecoveryRecord,workerRecoveryLimit)
 for i:=range records{
  at:=now.Add(-70*time.Minute).Add(time.Duration(i)*time.Minute)
  records[i]=recoveryOutcome(uint64(i+3),"worker_progress_observed",at)
 }
 evicted:=WorkerRecoveryLedger{Sequence:workerRecoveryLimit+2,Evicted:2,CircuitOpenedBy:2,Records:records}
 circuit:=buildRecoveryCircuit(evicted,now)
 if circuit.Status!="open"||circuit.OpenedBy!=2||circuit.ConsecutiveUnsuccessful<recoveryFailureThreshold{t.Fatal(circuit)}
 reviewed,ok:=reviewRecoveryCircuit(evicted,RecoveryReviewRequest{workerRecoveryLimit+2,0,"operator_review_completed",true},now)
 if !ok||reviewed.CircuitOpenedBy!=0||buildRecoveryCircuit(reviewed,now).Status!="closed"{t.Fatal(reviewed,ok)}
}

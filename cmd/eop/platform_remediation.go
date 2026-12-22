package main

import (
 "context"
 "errors"
 "html/template"
 "net/http"
 "time"

 "eop.local/s1lab/internal/channelhealth"
 "eop.local/s1lab/internal/deliveryaudit"
 "eop.local/s1lab/internal/selfhealth"
)

const workerRecoveryPolicy="restart_notification_worker"
const workerRecoveryLimit=64
const workerRecoveryCooldown=time.Minute
const workerRecoveryBudget=3

type WorkerRecoveryRecord struct{
 ID uint64 `json:"id"`
 StopToken string `json:"stop_token"`
 AuthorizedAt time.Time `json:"authorized_at"`
 BaselineCompleted uint64 `json:"baseline_completed"`
 Status string `json:"status"`
 VerifiedAt *time.Time `json:"verified_at,omitempty"`
}
type WorkerRecoveryLedger struct{
 Sequence uint64 `json:"sequence"`
 Evicted uint64 `json:"evicted"`
 Records []WorkerRecoveryRecord `json:"records,omitempty"`
 Review RecoveryReview `json:"review,omitempty"`
 CircuitOpenedBy uint64 `json:"circuit_opened_by,omitempty"`
}
type workerRecoveryRuntime struct{
 ctx context.Context
 client *http.Client
 target string
 running bool
 stopToken string
 lastAuthorized time.Time
 attempts int
 currentID uint64
}
type WorkerRecoveryRequest struct{
 Policy string `json:"policy"`
 ExpectedStopToken string `json:"expected_stop_token"`
 Confirm bool `json:"confirm"`
}
type WorkerRecoveryPlan struct{
 Policy string `json:"policy"`
 Eligible bool `json:"eligible"`
 Reason string `json:"reason"`
 StopToken string `json:"stop_token,omitempty"`
 Attempts int `json:"process_restart_attempts"`
}
func validRecoveryLedger(l WorkerRecoveryLedger,now time.Time)bool{
 if now.IsZero()||len(l.Records)>workerRecoveryLimit||uint64(len(l.Records))>l.Sequence||l.Sequence-uint64(len(l.Records))!=l.Evicted{return false}
 seen:=map[string]bool{};var last time.Time
 for i,r:=range l.Records{
  if r.ID!=l.Evicted+uint64(i)+1||!uuidRE.MatchString(r.StopToken)||seen[r.StopToken]||r.AuthorizedAt.IsZero()||r.AuthorizedAt.Before(last)||r.AuthorizedAt.After(now){return false}
  seen[r.StopToken]=true;last=r.AuthorizedAt
  switch r.Status{
  case "restart_authorized":if r.VerifiedAt!=nil{return false}
  case "worker_progress_observed","worker_stopped_again","verification_timed_out","execution_unverified_after_process_change":
   if r.VerifiedAt==nil||r.VerifiedAt.Before(r.AuthorizedAt)||r.VerifiedAt.After(now){return false}
   if r.Status=="verification_timed_out"&&r.VerifiedAt.Before(r.AuthorizedAt.Add(recoveryVerificationDeadline)){return false}
  default:return false
  }
 }
 if l.CircuitOpenedBy!=0 {
  if l.CircuitOpenedBy<=l.Review.ThroughSequence||l.CircuitOpenedBy>l.Sequence{return false}
  found:=false
  for _,r:=range l.Records {
   if r.ID==l.CircuitOpenedBy {
    found=true
    switch r.Status {
    case "worker_stopped_again","verification_timed_out","execution_unverified_after_process_change":
    default:return false
    }
   }
  }
  if !found&&l.CircuitOpenedBy>l.Evicted{return false}
 }
 return validRecoveryReview(l,now)
}
// Store lock protects configuration and the complete worker lifetime.
// The new worker is never launched until the previous function has returned.
func configureNotificationRecovery(ctx context.Context,s *store,c *http.Client,target string){
 s.mu.Lock();defer s.mu.Unlock()
 if s.recovery.ctx!=nil{return}
 s.recovery=workerRecoveryRuntime{ctx:ctx,client:c,target:target}
 s.health.Expect(selfhealth.Notification,time.Now())
 launchRecoveryWorkerLocked(s)
}
func launchRecoveryWorkerLocked(s *store){
 s.recovery.running=true;s.recovery.stopToken=""
 ctx,c,target:=s.recovery.ctx,s.recovery.client,s.recovery.target
 go func(){
  runObservedNotificationWorker(ctx,s,c,target)
  s.mu.Lock();defer s.mu.Unlock()
  s.recovery.running=false
  if ctx.Err()==nil{s.recovery.stopToken=uuid()}
 }()
}
// Pure dry-run checks. No file writes, worker changes or network requests.
func recoveryPlanLocked(s *store,now time.Time)WorkerRecoveryPlan{
 w:=s.recovery;p:=WorkerRecoveryPlan{Policy:workerRecoveryPolicy,Attempts:w.attempts}
 reject:=func(reason string)WorkerRecoveryPlan{p.Reason=reason;return p}
 circuit:=buildRecoveryCircuit(s.s.WorkerRecovery,now)
 if circuit.Status=="invalid_audit"{return reject("invalid_or_exhausted_recovery_audit")}
 if circuit.Status=="open"{return reject("remediation_safety_circuit_open")}
 if w.ctx==nil||w.client==nil||w.target==""||w.ctx.Err()!=nil{return reject("worker_not_configured_or_shutting_down")}
 if w.running||w.stopToken==""{return reject("worker_not_fully_stopped")}
 row:=s.health.Report(now).Rows[selfhealth.Notification]
 if row.Status!="stopped"||row.LastOutcome!=selfhealth.Failed||row.Active!=0||row.LastFinished==nil||row.LastFinished.After(now){return reject("no_eligible_failed_worker_exit")}
 if w.attempts>=workerRecoveryBudget{return reject("process_restart_budget_exhausted")}
 if !w.lastAuthorized.IsZero()&&now.Sub(w.lastAuthorized)<workerRecoveryCooldown{return reject("restart_cooldown")}
 if !validRecoveryLedger(s.s.WorkerRecovery,now)||s.s.WorkerRecovery.Sequence==^uint64(0){return reject("invalid_or_exhausted_recovery_audit")}
 for _,r:=range s.s.WorkerRecovery.Records{if r.StopToken==w.stopToken{return reject("stop_token_already_consumed")};if r.Status=="restart_authorized"{return reject("previous_recovery_verification_pending")}}
 channel:=s.s.DeliveryChannel
 if channelhealth.ValidateState(channel,now)!=nil{return reject("invalid_channel_state")}
 if !channel.InFlightUntil.IsZero(){return reject("unresolved_delivery_lease")}
 key:=digest([]byte(w.target))
 if channel.ReceiverKey!=""&&channel.ReceiverKey!=key{return reject("receiver_identity_changed")}
 if _,err:=channelhealth.BindHistory(s.s.DeliveryChannelHistory,key,now);err!=nil{return reject("invalid_receiver_history")}
 if _,err:=measureBacklog(s.s.Notifications,now);err!=nil{return reject("invalid_outbox")}
 for _,n:=range s.s.Notifications{if n.Status=="pending"&&!deliveryaudit.CanAttempt(n.DeliveryAudit,n.Attempts,now){return reject("invalid_pending_delivery_audit")}}
 p.Eligible=true;p.Reason="eligible_for_explicit_restart";p.StopToken=w.stopToken;return p
}
// Authorization is persisted before launching. Never replay an authorized
// restart after a process restart; the record alone is not execution proof.
func applyWorkerRecoveryLocked(s *store,in WorkerRecoveryRequest,now time.Time)(WorkerRecoveryRecord,int){
 p:=recoveryPlanLocked(s,now)
 if in.Policy!=workerRecoveryPolicy||!in.Confirm||!p.Eligible||in.ExpectedStopToken!=p.StopToken{return WorkerRecoveryRecord{},409}
 row:=s.health.Report(now).Rows[selfhealth.Notification]
 l:=s.s.WorkerRecovery
 l.Records=append([]WorkerRecoveryRecord(nil),l.Records...)
 if len(l.Records)==workerRecoveryLimit{l.Records=l.Records[1:];l.Evicted++}
 l.Sequence++
 r:=WorkerRecoveryRecord{ID:l.Sequence,StopToken:p.StopToken,AuthorizedAt:now.UTC(),BaselineCompleted:row.Completed,Status:"restart_authorized"}
 l.Records=append(l.Records,r)
 next:=clone(s.s);next.WorkerRecovery=l
 if err:=s.saveRaw(next);err!=nil{return WorkerRecoveryRecord{},503}
 s.recovery.attempts++;s.recovery.lastAuthorized=now;s.recovery.currentID=r.ID
 if !s.health.ResumeNotification(now){return r,503}
 launchRecoveryWorkerLocked(s)
 return r,202
}
func scanWorkerRecovery(s *store)error{
 s.mu.Lock();defer s.mu.Unlock()
 now:=time.Now().UTC();l:=s.s.WorkerRecovery
 if !validRecoveryLedger(l,now){return errors.New("invalid recovery audit")}
 l.Records=append([]WorkerRecoveryRecord(nil),l.Records...)
 row:=s.health.Report(now).Rows[selfhealth.Notification]
 changed:=false
 for i,r:=range l.Records{
  if r.Status!="restart_authorized"{continue}
  status:=""
  switch{
  case r.ID!=s.recovery.currentID:status="execution_unverified_after_process_change"
  case !s.recovery.running:status="worker_stopped_again"
  case !now.Before(r.AuthorizedAt.Add(recoveryVerificationDeadline)):status="verification_timed_out"
  case row.Completed>=r.BaselineCompleted&&row.Completed-r.BaselineCompleted>=2&&row.GoodStreak>=2&&row.LastFinished!=nil&&row.LastFinished.After(r.AuthorizedAt)&&row.Status=="observed":status="worker_progress_observed"
  }
  if status!=""{
   stamp:=now;r.Status=status;r.VerifiedAt=&stamp;l.Records[i]=r;changed=true
   if l.CircuitOpenedBy==0 {
    circuit:=buildRecoveryCircuit(l,now)
    if circuit.Status=="open"&&circuit.OpenedBy!=0 {l.CircuitOpenedBy=circuit.OpenedBy}
   }
  }
 }
 if l.CircuitOpenedBy==0 {
  circuit:=buildRecoveryCircuit(l,now)
  if circuit.Status=="open"&&circuit.OpenedBy!=0 {
   l.CircuitOpenedBy=circuit.OpenedBy
   changed=true
  }
 }
 if !changed{return nil}
 next:=clone(s.s);next.WorkerRecovery=l;return s.saveRaw(next)
}
type WorkerRecoveryReport struct{
 AsOf time.Time `json:"as_of"`
 Plan WorkerRecoveryPlan `json:"dry_run"`
 Ledger WorkerRecoveryLedger `json:"audit"`
 Circuit RecoveryCircuit `json:"safety_circuit"`
 Limitation string `json:"limitation"`
}
func(a *app)readWorkerRecovery(w http.ResponseWriter,r *http.Request)(WorkerRecoveryReport,bool){
 if !a.admin(w,r){return WorkerRecoveryReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 now:=time.Now().UTC();l:=a.s.s.WorkerRecovery
 if !validRecoveryLedger(l,now){fail(w,503,"recovery audit unavailable");return WorkerRecoveryReport{},false}
 l.Records=append([]WorkerRecoveryRecord(nil),l.Records...)
 return WorkerRecoveryReport{now,recoveryPlanLocked(a.s,now),l,buildRecoveryCircuit(l,now),"Only the existing configured loopback notification worker can be restarted. Explicit administrator confirmation and current stopped-generation token required. No arbitrary commands, receiver changes, lease clearing or automatic replay. Two fresh successful cycles verify worker progress only, not receiver acceptance or repair. Dry-run does not test disk writes or receiver connectivity. Verification must be observed by the scanner within 30 seconds; timeout is missing confirmation, not proof of a crash. Two consecutive unsuccessful or unverified outcomes open the persisted remediation circuit. Explicit review does not restart a worker, renew its process budget, clear a delivery lease or establish repair. Normal service startup is outside this circuit. Shared lab-admin identity; bounded audit, not tamper-proof."},true
}
func(a *app)getWorkerRecovery(w http.ResponseWriter,r *http.Request){if v,ok:=a.readWorkerRecovery(w,r);ok{jsonOut(w,200,v)}}
func(a *app)executeWorkerRecovery(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 var in WorkerRecoveryRequest;if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 v,code:=applyWorkerRecoveryLocked(a.s,in,time.Now().UTC())
 if code!=202{fail(w,code,"worker recovery not launched; inspect audit and dry-run");return}
 jsonOut(w,202,v)
}
var recoveryTemplate=template.Must(template.New("worker-recovery").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Safe platform remediation</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337}main{max-width:1000px;margin:auto;padding:24px}section{background:white;padding:16px;border:1px solid #dae1e9;border-radius:8px;margin:16px 0}a{color:#195c9c}</style><main><nav><a href="/lab/platform-command-report">Command center</a> · <a href="/lab/platform-actions-report">Action governance</a> · <a href="/lab/platform-remediation">JSON</a> · <a href="/lab/platform-remediation-knowledge-report">Remediation knowledge</a></nav><h1>Safe platform remediation</h1><p>{{.AsOf}}</p><p>{{.Limitation}}</p><section><h2>Read-only dry run</h2><p>{{.Plan.Policy}} · Eligible {{.Plan.Eligible}} · {{.Plan.Reason}}</p><p>Process restart attempts {{.Plan.Attempts}} / 3</p><p>Execution is an explicit authenticated API request, not a dashboard side effect.</p></section><section><h2>Remediation safety circuit</h2><p>{{.Circuit.Status}} · Consecutive unsuccessful {{.Circuit.ConsecutiveUnsuccessful}} · Pending {{.Circuit.Pending}}</p><p>Retained worker progress {{.Circuit.Progress}} · Stopped again {{.Circuit.StoppedAgain}} · Verification timeout {{.Circuit.TimedOut}} · Process change unverified {{.Circuit.Unverified}}</p><p>{{.Circuit.Recommendation}}</p><p>Review count {{.Circuit.Review.Count}} · Reviewed through recovery #{{.Circuit.Review.ThroughSequence}} · {{.Circuit.Review.At}}</p></section><section><h2>Retained authorization and verification audit</h2><p>Evicted {{.Ledger.Evicted}}</p>{{range .Ledger.Records}}<p>#{{.ID}} · {{.Status}} · Authorized {{.AuthorizedAt}}{{if .VerifiedAt}} · Verified at {{.VerifiedAt}}{{end}}</p>{{else}}<p>No retained recovery authorizations.</p>{{end}}</section></main></html>`))
func(a *app)workerRecoveryPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readWorkerRecovery(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = recoveryTemplate.Execute(w,v)}}

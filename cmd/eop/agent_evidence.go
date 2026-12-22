package main

import (
 "errors"
 "net/http"
 "time"

 "eop.local/s1lab/internal/evidencerequest"
)
type AgentEvidencePoll struct{Stream string `json:"stream"`}
type AgentEvidenceResult struct{
 ID uint64 `json:"id"`
 ClaimedAt time.Time `json:"claimed_at"`
 Outcome string `json:"outcome"`
}
type AgentEvidenceOffer struct{Job *evidencerequest.Job `json:"job"`}
// Call under store lock. A TLS identity and stored fingerprint must agree.
func(a *app)evidenceAgentIdentity(w http.ResponseWriter,r *http.Request,now time.Time)(Device,bool){
 if r.TLS==nil||len(r.TLS.VerifiedChains)==0||len(r.TLS.PeerCertificates)==0{fail(w,401,"device certificate required");return Device{},false}
 c:=r.TLS.PeerCertificates[0];id:=c.Subject.CommonName
 d,ok:=a.s.s.Devices[id]
 if !ok||d.ID!=id||!uuidRE.MatchString(id)||d.Disabled||!equal(d.Fingerprint,digest(c.Raw))||now.Before(c.NotBefore)||now.After(c.NotAfter){fail(w,403,"device not authorized");return Device{},false}
 return d,true
}
func(a *app)pollAgentEvidence(w http.ResponseWriter,r *http.Request){
 if r.TLS==nil||len(r.TLS.VerifiedChains)==0||len(r.TLS.PeerCertificates)==0{fail(w,401,"device certificate required");return}
 var in AgentEvidencePoll;if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 now:=time.Now().UTC();d,ok:=a.evidenceAgentIdentity(w,r,now);if !ok{return}
 l,job,err:=evidencerequest.Claim(a.s.s.EndpointEvidence,d.ID,in.Stream,now)
 if err!=nil{fail(w,409,"evidence poll rejected");return}
 if job!=nil{state:=clone(a.s.s);state.EndpointEvidence=l;if err=a.s.saveRaw(state);err!=nil{fail(w,503,"claim persistence unavailable");return}}
 jsonOut(w,200,AgentEvidenceOffer{Job:job})
}
func(a *app)reportAgentEvidence(w http.ResponseWriter,r *http.Request){
 if r.TLS==nil||len(r.TLS.VerifiedChains)==0||len(r.TLS.PeerCertificates)==0{fail(w,401,"device certificate required");return}
 var in AgentEvidenceResult;if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 now:=time.Now().UTC();d,ok:=a.evidenceAgentIdentity(w,r,now);if !ok{return}
 l:=a.s.s.EndpointEvidence
 if !evidencerequest.Validate(l,now){fail(w,503,"invalid request ledger");return}
 var o *evidencerequest.Observation
 for _,v:=range l.Records{if v.ID==in.ID&&v.DeviceID==d.ID&&in.Outcome=="submitted"&&evidencerequest.DispatchStatus(v,now)=="claimed_unreported"&&v.Delivery.ClaimedAt.Equal(in.ClaimedAt){o,_=evidenceObservation(d,makeUnifiedDiagnostics(d,now),v,now);break}}
 next,_,err:=evidencerequest.ReportDelivery(l,d.ID,in.ID,in.ClaimedAt,in.Outcome,o,now)
 if err!=nil{fail(w,409,"delivery report rejected");return}
 state:=clone(a.s.s);state.EndpointEvidence=next;if err=a.s.saveRaw(state);err!=nil{fail(w,503,"result persistence unavailable");return}
 jsonOut(w,200,map[string]string{"status":"recorded"})
}
// Existing native monitor jobs own their stream. Polling changes neither
// the collector allowlist nor the normal collection interval. A requested
// and a scheduled collection due together are coalesced into one execution.
func evidenceMonitorJob(cl *http.Client,id,stream string,interval time.Duration,collect func()error)monitorJob{
 var next time.Time
 return monitorJob{stream,30*time.Second,func()error{
  var offer AgentEvidenceOffer
  pollErr:=post(cl,origin+"/lab/agent/evidence/poll","",AgentEvidencePoll{Stream:stream},&offer,200)
  job:=offer.Job
  if pollErr!=nil{job=nil}
  if job!=nil&&!evidencerequest.ValidJob(*job,id,stream,time.Now().UTC()){pollErr=errors.New("invalid evidence offer");job=nil}
  due:=next.IsZero()||!time.Now().UTC().Before(next)
  if !due&&job==nil{return pollErr}
  err:=collect()
  if err==nil&&due{next=time.Now().Add(interval)}
  if job!=nil{
   outcome:="submitted";if err!=nil{outcome="failed"}
   var reply map[string]string
   resultErr:=post(cl,origin+"/lab/agent/evidence/result","",AgentEvidenceResult{job.ID,job.ClaimedAt,outcome},&reply,200)
   if resultErr!=nil{return errors.Join(err,resultErr)}
  }
  return errors.Join(err,pollErr)
 }}
}

package main

import (
 "net/http"
 "strconv"
 "time"

 "eop.local/s1lab/internal/evidencerequest"
)
type EvidenceRetryOpen struct{
 ExpectedRevision uint64 `json:"expected_revision"`
}
// The core budget is lineage-specific, not a global cap on independent
// administrator-created requests. A fresh heartbeat does not prove execution.
func evidenceRetryStatus(l evidencerequest.Ledger,d Device,u UnifiedDiagnosticReport,r evidencerequest.Request,now time.Time)string{
 status:=evidencerequest.RetryStatus(l,r,now)
 if status!="eligible_for_review"{return status}
 if d.Disabled||d.ID!=r.DeviceID||d.LastSeen==nil||d.LastSeen.IsZero()||d.LastSeen.After(now)||now.Sub(*d.LastSeen)>staleAfter{return "endpoint_unavailable"}
 if _,ok:=evidenceObservation(d,u,r,now);ok{return "newer_evidence_available"}
 for _,o:=range evidenceRequestOptions(d,u){if o.Source==r.Source&&o.Stream==r.Stream&&o.Hypothesis==r.Hypothesis{return "eligible_for_authorization"}}
 return "requirement_not_currently_eligible"
}
func(a *app)retryEndpointEvidence(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 var in EvidenceRetryOpen;if !decode(w,r,&in){return}
 id:=r.PathValue("id");raw:=r.PathValue("request")
 rid,err:=strconv.ParseUint(raw,10,64);if err!=nil||rid==0||strconv.FormatUint(rid,10)!=raw{fail(w,400,"invalid request id");return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 d,ok:=a.s.s.Devices[id];if !ok||d.ID!=id||!uuidRE.MatchString(id){fail(w,404,"device not found");return}
 now:=time.Now().UTC();l:=a.s.s.EndpointEvidence
 if !evidencerequest.Validate(l,now){fail(w,503,"invalid request ledger");return}
 for _,v:=range l.Records{if v.ID==rid&&v.DeviceID==id{
  if evidenceRetryStatus(l,d,makeUnifiedDiagnostics(d,now),v,now)!="eligible_for_authorization"{fail(w,409,"retry not eligible; review retained evidence and dispatch status");return}
  next,child,err:=evidencerequest.Retry(l,rid,in.ExpectedRevision,now)
  if err!=nil{fail(w,409,"retry admission rejected");return}
  state:=clone(a.s.s);state.EndpointEvidence=next
  if err=a.s.saveRaw(state);err!=nil{fail(w,503,"retry persistence unavailable");return}
  jsonOut(w,201,child);return
 }}
 fail(w,404,"request not found")
}

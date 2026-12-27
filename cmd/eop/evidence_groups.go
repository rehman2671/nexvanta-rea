package main

import (
 "net/http"
 "sort"
 "time"

 "eop.local/s1lab/internal/evidencerequest"
)

type EvidenceGroupReport struct{
 AsOf time.Time `json:"as_of"`
 Stream string `json:"stream"`
 Hypothesis string `json:"hypothesis"`
 Status string `json:"status"`
 Matched *int `json:"matched,omitempty"`
 DeviceIDs []string `json:"device_ids"`
 Limitation string `json:"limitation"`
}
const evidenceGroupLimitation="Current eligible native evidence requirements only. Preview is read-only; opening recomputes and requires exact confirmed membership. No silent truncation, later automatic enrollment, or cross-device causal inference. Groups above 16 require explicit smaller manual campaigns. Automatic group campaigns accept only currently eligible snapshots collected and received before the 15-minute request deadline, wait for outstanding claims until reporting or expiry, and close after all targets are terminal. Expired unresolved is not successful collection or repair. Normal periodic telemetry may satisfy evidence; no proof of request attribution."
func evidenceGroup(s State,stream,hypothesis string,now time.Time)EvidenceGroupReport{
 out:=EvidenceGroupReport{AsOf:now,Stream:stream,Hypothesis:hypothesis,Status:"scan_limit_exceeded",DeviceIDs:[]string{},Limitation:evidenceGroupLimitation}
 if !evidencerequest.Allowed(hypothesis,stream){out.Status="invalid_scope";return out}
 if len(s.Devices)>fleetMaxDevices{return out}
 count:=0
 for id,d:=range s.Devices{
  if d.Disabled||d.ID!=id||!uuidRE.MatchString(id){continue}
  for _,v:=range evidenceRequestOptions(d,makeUnifiedDiagnostics(d,now)){
   if v.Source=="native"&&v.Stream==stream&&v.Hypothesis==hypothesis{
    count++;if count<=evidencerequest.CampaignTargets{out.DeviceIDs=append(out.DeviceIDs,id)};break
   }
  }
 }
 out.Matched=&count
 switch{case count==0:out.Status="no_eligible_targets";case count>evidencerequest.CampaignTargets:out.Status="group_too_large";out.DeviceIDs=[]string{};default:out.Status="eligible_at_snapshot";sort.Strings(out.DeviceIDs)}
 return out
}
func(a *app)getEvidenceGroup(w http.ResponseWriter,r *http.Request){
 if !a.admin(w,r){return}
 q:=r.URL.Query()
 if len(q)!=2||len(q["stream"])!=1||len(q["hypothesis"])!=1||!evidencerequest.Allowed(q.Get("hypothesis"),q.Get("stream")){fail(w,400,"invalid group scope");return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 jsonOut(w,200,evidenceGroup(a.s.s,q.Get("stream"),q.Get("hypothesis"),time.Now().UTC()))
}
func(a *app)openAutomaticEvidenceGroup(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 var in EvidenceCampaignOpen;if !decode(w,r,&in){return}
 if len(in.DeviceIDs)==0||len(in.DeviceIDs)>evidencerequest.CampaignTargets||!evidencerequest.Allowed(in.Hypothesis,in.Stream){fail(w,400,"invalid group confirmation");return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 now:=time.Now().UTC();g:=evidenceGroup(a.s.s,in.Stream,in.Hypothesis,now)
 if g.Status!="eligible_at_snapshot"{fail(w,409,"group unavailable");return}
 next,c,err:=evidencerequest.OpenAutomaticCampaign(a.s.s.EndpointEvidence,g.DeviceIDs,in.DeviceIDs,in.Stream,in.Hypothesis,now)
 if err!=nil{fail(w,409,"group changed or campaign admission rejected");return}
 state:=clone(a.s.s);state.EndpointEvidence=next
 if err=a.s.saveRaw(state);err!=nil{fail(w,503,"campaign persistence unavailable");return}
 jsonOut(w,201,c)
}
// Only opted-in group campaigns and explicitly authorized retries advance.
// Existing scanner, no extra worker.
// The adapter never accepts client-supplied evidence or invents observations.
func advanceEvidenceCampaigns(s State,now time.Time)(evidencerequest.Ledger,int,error){
 return evidencerequest.AdvanceAutomatic(s.EndpointEvidence,now,func(r evidencerequest.Request)*evidencerequest.Observation{
  d,ok:=s.Devices[r.DeviceID];if !ok||d.ID!=r.DeviceID||d.Disabled{return nil}
  o,_:=evidenceObservation(d,makeUnifiedDiagnostics(d,now),r,now);return o
 })
}
func scanEvidenceCampaigns(s *store)error{
 s.mu.Lock();defer s.mu.Unlock()
 now:=time.Now().UTC();s.evidenceCampaignScanAt=now;s.evidenceCampaignScanStatus="scan_failed"
 next,count,err:=advanceEvidenceCampaigns(s.s,now);if err!=nil{return err}
 if count>0{state:=clone(s.s);state.EndpointEvidence=next;if err=s.saveRaw(state);err!=nil{return err}}
 s.evidenceCampaignScanStatus="completed";return nil
}

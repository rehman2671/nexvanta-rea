package main

import (
 "html/template"
 "net/http"
 "strconv"
 "time"

 "eop.local/s1lab/internal/evidencerequest"
)

type EvidenceRequestOpen struct{
 Source string `json:"source"`
 Stream string `json:"stream"`
 Hypothesis string `json:"hypothesis"`
}
type EvidenceRequestTransition struct{
 ExpectedRevision uint64 `json:"expected_revision"`
 Action string `json:"action"`
}
var evidenceStreams=[6]string{"performance","system","application","inventory","drivers","software"}
type EvidenceRequestOption struct{
 Source string `json:"source"`
 Stream string `json:"stream"`
 Hypothesis string `json:"hypothesis"`
}
type EvidenceRequestView struct{
 evidencerequest.Request
 Readiness string `json:"readiness"`
 DispatchStatus string `json:"dispatch_status"`
}
type EndpointEvidenceReport struct{
 DeviceID string `json:"device_id"`
 AsOf time.Time `json:"as_of"`
 Status string `json:"status"`
 Evicted uint64 `json:"global_evicted_requests"`
 Budget evidencerequest.Budget `json:"global_dispatch_budget"`
 Options []EvidenceRequestOption `json:"request_options"`
 Requirements []UnifiedDiagnosticHypothesis `json:"hypothesis_requirements"`
 Records []EvidenceRequestView `json:"records"`
 Limitation string `json:"limitation"`
}
const endpointEvidenceLimitation="Native requests may be claimed once by the enrolled monitor within 15 minutes using existing allowlisted collectors. Consolidated polling admits at most one outstanding request per device and eight fleet-wide, with a one-minute claim cooldown; existing reservations may exceed the new cap. Hypothesis-specific requests precede generic coverage refreshes. Cancelled unreported claims reserve capacity until expiry. These are dispatch budgets, not guaranteed remote execution limits. Synthetic requests remain manual-only. A claim is not execution; submission is an agent assertion; matching snapshot observed means eligible post-claim telemetry, not proof that the request caused it. Expiry ends dispatch, not administrator reassessment. Lost responses are not retried automatically. No arbitrary commands or additional collectors. Reassessment requires the selected existing stream to be eligible, same source, collected and received strictly after request opening, with no future timestamps. A hypothesis absent from the new bounded projection is not disproven or repaired. Refreshing one stream cannot satisfy external dump, power, reproduction or other manual evidence requirements. Native and synthetic are distinct assertions. No raw dumps, uploads, arbitrary commands or external provider. Global capacity 64; terminal history may be evicted, never pending requests."
func evidenceRequestOptions(d Device,u UnifiedDiagnosticReport)[]EvidenceRequestOption{
 out:=[]EvidenceRequestOption{}
 if d.Disabled{return out}
 for _,c:=range u.Coverage{
  switch c.Status{case "missing","stale","invalid","incomplete":
   if evidencerequest.Allowed("coverage_gap",c.Stream){for _,source:=range []string{"native","synthetic"}{out=append(out,EvidenceRequestOption{source,c.Stream,"coverage_gap"})}}
  }
 }
 hs,_:=workbenchHypotheses(u)
 for _,h:=range hs{for _,stream:=range evidenceStreams{if evidencerequest.Allowed(h.Code,stream){out=append(out,EvidenceRequestOption{h.SourceClass,stream,h.Code})}}}
 return out
}
// Snapshot eligibility is taken from the existing validated coverage engine.
// Collection and receipt timestamps are both required; a replayed old
// snapshot cannot be used merely because it was received after the request.
func evidenceObservation(d Device,u UnifiedDiagnosticReport,r evidencerequest.Request,now time.Time)(*evidencerequest.Observation,bool){
 if d.Disabled||d.ID!=r.DeviceID||!u.AsOf.Equal(now){return nil,false}
 source:=""
 for _,c:=range u.Coverage{if c.Stream==r.Stream{source=c.Status;break}}
 if source!=r.Source||(source!="native"&&source!="synthetic"){return nil,false}
 var collected,received time.Time
 switch r.Stream{
 case "performance":if p:=d.Performance;p!=nil{collected,received=p.Snapshot.CollectedAt,p.ReceivedAt}
 case "system":if p:=d.Reliability;p!=nil{collected,received=p.Snapshot.CollectedAt,p.ReceivedAt}
 case "application":if p:=d.Application;p!=nil{collected,received=p.Snapshot.CollectedAt,p.ReceivedAt}
 case "inventory":if p:=d.Inventory;p!=nil{collected,received=p.Snapshot.CollectedAt,p.ReceivedAt}
 case "drivers":if p:=d.Drivers;p!=nil{collected,received=p.Snapshot.CollectedAt,p.ReceivedAt}
 case "software":if p:=d.Software;p!=nil{collected,received=p.Snapshot.CollectedAt,p.ReceivedAt}
 }
 if !collected.After(r.OpenedAt)||!received.After(r.OpenedAt)||collected.After(now)||received.After(now){return nil,false}
 h:="not_applicable"
 if r.Hypothesis!="coverage_gap"{
  hs,bad:=workbenchHypotheses(u);if bad!=0{return nil,false}
  h="not_present_in_projection"
  for _,v:=range hs{if v.Code==r.Hypothesis&&v.SourceClass==r.Source{h="present";break}}
 }
 return &evidencerequest.Observation{Source:source,Collected:collected,Received:received,Hypothesis:h},true
}
func makeEndpointEvidence(s State,id string,now time.Time)EndpointEvidenceReport{
 d:=s.Devices[id];u:=makeUnifiedDiagnostics(d,now)
 l:=s.EndpointEvidence
 out:=EndpointEvidenceReport{DeviceID:id,AsOf:now,Status:"review_summary",Evicted:l.Evicted,Budget:evidencerequest.ReviewBudget(l,now),Options:evidenceRequestOptions(d,u),Requirements:[]UnifiedDiagnosticHypothesis{},Records:[]EvidenceRequestView{},Limitation:endpointEvidenceLimitation}
 out.Requirements,_=workbenchHypotheses(u)
 if d.Disabled{out.Status="device_disabled"}
 if !evidencerequest.Validate(l,now){out.Status="invalid_request_ledger";return out}
 for _,r:=range l.Records{if r.DeviceID==id{
  v:=EvidenceRequestView{Request:r,Readiness:"terminal",DispatchStatus:evidencerequest.DispatchStatus(r,now)}
  if r.Status=="awaiting_snapshot"{v.Readiness="awaiting_eligible_snapshot";if _,ok:=evidenceObservation(d,u,r,now);ok{v.Readiness="eligible_at_snapshot"}}
  out.Records=append(out.Records,v)
 }}
 return out
}
func(a *app)readEndpointEvidence(w http.ResponseWriter,r *http.Request)(EndpointEvidenceReport,bool){
 if !a.admin(w,r){return EndpointEvidenceReport{},false}
 id:=r.PathValue("id")
 a.s.mu.Lock();defer a.s.mu.Unlock()
 d,ok:=a.s.s.Devices[id];if !ok||d.ID!=id||!uuidRE.MatchString(id){fail(w,404,"device not found");return EndpointEvidenceReport{},false}
 return makeEndpointEvidence(a.s.s,id,time.Now().UTC()),true
}
func(a *app)getEndpointEvidence(w http.ResponseWriter,r *http.Request){if v,ok:=a.readEndpointEvidence(w,r);ok{jsonOut(w,200,v)}}
func(a *app)openEndpointEvidence(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 var in EvidenceRequestOpen;if !decode(w,r,&in){return}
 id:=r.PathValue("id")
 a.s.mu.Lock();defer a.s.mu.Unlock()
 d,ok:=a.s.s.Devices[id];if !ok||d.ID!=id||!uuidRE.MatchString(id){fail(w,404,"device not found");return}
 now:=time.Now().UTC();u:=makeUnifiedDiagnostics(d,now)
 eligible:=false
 for _,v:=range evidenceRequestOptions(d,u){if v.Source==in.Source&&v.Stream==in.Stream&&v.Hypothesis==in.Hypothesis{eligible=true}}
 if !eligible{fail(w,409,"request not supported by current evidence");return}
 l,v,err:=evidencerequest.Open(a.s.s.EndpointEvidence,evidencerequest.Request{DeviceID:id,Source:in.Source,Stream:in.Stream,Hypothesis:in.Hypothesis},now)
 if err!=nil{fail(w,409,"request admission rejected");return}
 state:=clone(a.s.s);state.EndpointEvidence=l
 if err=a.s.saveRaw(state);err!=nil{fail(w,503,"request persistence unavailable");return}
 jsonOut(w,201,v)
}
func(a *app)transitionEndpointEvidence(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 var in EvidenceRequestTransition;if !decode(w,r,&in){return}
 if in.Action!="reassess"&&in.Action!="cancel"{fail(w,400,"unsupported administrator transition");return}
 id:=r.PathValue("id");raw:=r.PathValue("request")
 rid,err:=strconv.ParseUint(raw,10,64);if err!=nil||rid==0||strconv.FormatUint(rid,10)!=raw{fail(w,400,"invalid request id");return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 d,ok:=a.s.s.Devices[id];if !ok||d.ID!=id||!uuidRE.MatchString(id){fail(w,404,"device not found");return}
 now:=time.Now().UTC();l:=a.s.s.EndpointEvidence
 if !evidencerequest.Validate(l,now){fail(w,503,"invalid request ledger");return}
 for _,v:=range l.Records{if v.ID==rid&&v.DeviceID==id{
  var o *evidencerequest.Observation
  if in.Action=="reassess"{o,ok=evidenceObservation(d,makeUnifiedDiagnostics(d,now),v,now);if !ok{fail(w,409,"fresh matching snapshot required");return}}
  next,closed,err:=evidencerequest.Finish(l,rid,in.ExpectedRevision,in.Action,o,now)
  if err!=nil{fail(w,409,"request transition rejected");return}
  state:=clone(a.s.s);state.EndpointEvidence=next
  if err=a.s.saveRaw(state);err!=nil{fail(w,503,"request persistence unavailable");return}
  jsonOut(w,200,closed);return
 }}
 fail(w,404,"request not found")
}
var endpointEvidenceTemplate=template.Must(template.New("endpoint-evidence").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Diagnostic evidence requirements</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337;margin:0}main{max-width:1100px;margin:auto;padding:24px}section{background:white;border:1px solid #dae1e9;padding:16px;margin:16px 0;overflow:auto}table{border-collapse:collapse;width:100%}td,th{padding:.6rem;text-align:left;border-bottom:1px solid #ddd}a{color:#195c9c}</style><main><nav><a href="/lab/endpoint-workbench-report/{{.DeviceID}}">Investigation workbench</a> · <a href="/lab/endpoint-evidence/{{.DeviceID}}">JSON</a> · <a href="/lab/evidence-campaigns-report">Fleet diagnostic campaigns</a></nav><h1>Diagnostic evidence requirements</h1><p>{{.DeviceID}} · {{.AsOf}} · {{.Status}}</p><p>{{.Limitation}}</p><section><h2>Current hypothesis requirements</h2>{{range .Requirements}}<h3>{{.Code}} · {{.SourceClass}}</h3><ul>{{range .MissingEvidence}}<li>{{.}}</li>{{end}}</ul><p>{{.NextCheck}}</p>{{else}}<p>No qualifying current hypothesis.</p>{{end}}</section><section><h2>Supported snapshot request options</h2><p>Read-only report; authenticated API mutations only.</p>{{range .Options}}<p>{{.Source}} · {{.Stream}} · {{.Hypothesis}}</p>{{else}}<p>No qualifying options.</p>{{end}}</section><section><h2>Retained collection requests</h2><p>Global evicted request records {{.Evicted}} · dispatch budget {{.Budget.Status}} · reserved {{.Budget.Reserved}} / {{.Budget.Capacity}} · unclaimed native {{.Budget.Available}} · expired pending {{.Budget.Expired}} · manual pending {{.Budget.Manual}}</p><table><tr><th>ID / revision</th><th>Requirement</th><th>State</th><th>Recorded observation</th></tr>{{range .Records}}<tr><td>#{{.ID}} / {{.Revision}}</td><td>{{.Source}} · {{.Stream}} · {{.Hypothesis}}<p>Opened {{.OpenedAt}}</p></td><td>{{.Status}} · {{.Readiness}}{{if .AutomaticResolution}} · automatic resolution{{end}}<p>Agent dispatch {{.DispatchStatus}}</p>{{with .Delivery}}<p>Claimed {{.ClaimedAt}}{{if .ReportedAt}} · reported {{.ReportedAt}}{{end}}</p>{{with .Observed}}<p>Matching snapshot collected {{.Collected}} · received {{.Received}}</p>{{end}}{{end}}{{if .FinishedAt}}<p>Finished {{.FinishedAt}}</p>{{end}}</td><td>{{with .Evidence}}Collected {{.Collected}}<p>Received {{.Received}}</p>{{.Hypothesis}}{{else}}No terminal observation.{{end}}</td></tr>{{else}}<tr><td colspan="4">No retained requests displayed.</td></tr>{{end}}</table></section></main></html>`))
func(a *app)endpointEvidencePage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readEndpointEvidence(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = endpointEvidenceTemplate.Execute(w,v)}}

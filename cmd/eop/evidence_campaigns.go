package main

import (
 "html/template"
 "net/http"
 "strconv"
 "time"

 "eop.local/s1lab/internal/evidencerequest"
)

type EvidenceCampaignOpen struct{
 DeviceIDs []string `json:"device_ids"`
 Stream string `json:"stream"`
 Hypothesis string `json:"hypothesis"`
}
type EvidenceCampaignReport struct{
 AsOf time.Time `json:"as_of"`
 Status string `json:"status"`
 CampaignEvicted uint64 `json:"campaign_evicted"`
 RequestEvicted uint64 `json:"request_evicted"`
 Budget evidencerequest.Budget `json:"budget"`
 Campaigns []evidencerequest.CampaignReview `json:"campaigns"`
 ScanStatus string `json:"automatic_scan_status"`
 Limitation string `json:"limitation"`
}
const evidenceCampaignLimitation="Explicitly selected enrolled devices only; native allowlisted requests require qualifying current coverage gaps or hypothesis options on every target. Atomic admission of up to 16 targets, eight retained campaigns, global 64 request records. Open campaigns pin child records until explicit close or cancellation. All requests share the existing eight fleet-wide outstanding reservations, one per device and cooldown, with at most two outstanding reservations per open campaign. This limits campaign monopolization but does not guarantee fair polling across devices or actual remote concurrency. All dispatch authorizations expire 15 minutes after request opening. Cancellation does not interrupt a remote collector. Progress counts reassessments, cancellations and unresolved expiry separately from dispatch. Confirmed evidence-group campaigns opt into automatic reassessment and closure; explicit-ID legacy campaigns remain manual. Automatic closure means all targets terminal, not verified root cause. Terminal campaign summaries retain child workflow outcomes after child eviction, not missing delivery evidence."
func makeEvidenceCampaignReport(l evidencerequest.Ledger,now time.Time)EvidenceCampaignReport{
 rows,ok:=evidencerequest.ReviewCampaigns(l,now)
 r:=EvidenceCampaignReport{AsOf:now,Status:"invalid_ledger",Campaigns:rows,Budget:evidencerequest.ReviewBudget(l,now),Limitation:evidenceCampaignLimitation}
 if ok{r.Status="review_summary";r.CampaignEvicted=l.CampaignEvicted;r.RequestEvicted=l.Evicted}
 return r
}
func(a *app)readEvidenceCampaigns(w http.ResponseWriter,r *http.Request)(EvidenceCampaignReport,bool){
 if !a.admin(w,r){return EvidenceCampaignReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 now:=time.Now().UTC();out:=makeEvidenceCampaignReport(a.s.s.EndpointEvidence,now)
 out.ScanStatus=platformScanState(a.s.evidenceCampaignScanStatus,a.s.evidenceCampaignScanAt,now)
 if out.Status!="review_summary"{fail(w,503,"invalid campaign ledger");return EvidenceCampaignReport{},false}
 return out,true
}
func(a *app)getEvidenceCampaigns(w http.ResponseWriter,r *http.Request){if v,ok:=a.readEvidenceCampaigns(w,r);ok{jsonOut(w,200,v)}}
func(a *app)openEvidenceCampaign(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 var in EvidenceCampaignOpen;if !decode(w,r,&in){return}
 if len(in.DeviceIDs)==0||len(in.DeviceIDs)>evidencerequest.CampaignTargets||!evidencerequest.Allowed(in.Hypothesis,in.Stream){fail(w,400,"invalid campaign scope");return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 now:=time.Now().UTC()
 seen:=map[string]bool{}
 // Validate all target identities and current evidence before admitting any.
 for _,id:=range in.DeviceIDs{
  if seen[id]{fail(w,400,"duplicate device");return};seen[id]=true
  d,ok:=a.s.s.Devices[id]
  if !ok||d.ID!=id||!uuidRE.MatchString(id)||d.Disabled{fail(w,409,"target unavailable");return}
  eligible:=false
  for _,v:=range evidenceRequestOptions(d,makeUnifiedDiagnostics(d,now)){if v.Source=="native"&&v.Stream==in.Stream&&v.Hypothesis==in.Hypothesis{eligible=true;break}}
  if !eligible{fail(w,409,"target evidence requirement not eligible");return}
 }
 next,c,err:=evidencerequest.OpenCampaign(a.s.s.EndpointEvidence,in.DeviceIDs,in.Stream,in.Hypothesis,now)
 if err!=nil{fail(w,409,"campaign admission rejected");return}
 state:=clone(a.s.s);state.EndpointEvidence=next
 if err=a.s.saveRaw(state);err!=nil{fail(w,503,"campaign persistence unavailable");return}
 jsonOut(w,201,c)
}
func(a *app)transitionEvidenceCampaign(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 var in EvidenceRequestTransition;if !decode(w,r,&in){return}
 raw:=r.PathValue("id");id,err:=strconv.ParseUint(raw,10,64);if err!=nil||id==0||strconv.FormatUint(id,10)!=raw{fail(w,400,"invalid campaign id");return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 now:=time.Now().UTC()
 next,c,err:=evidencerequest.FinishCampaign(a.s.s.EndpointEvidence,id,in.ExpectedRevision,in.Action,now)
 if err!=nil{fail(w,409,"campaign transition rejected");return}
 state:=clone(a.s.s);state.EndpointEvidence=next
 if err=a.s.saveRaw(state);err!=nil{fail(w,503,"campaign persistence unavailable");return}
 jsonOut(w,200,c)
}
var evidenceCampaignTemplate=template.Must(template.New("evidence-campaigns").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Fleet diagnostic campaigns</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337;margin:0}main{max-width:1100px;margin:auto;padding:24px}section{background:white;border:1px solid #dae1e9;padding:16px;margin:16px 0;overflow:auto}table{border-collapse:collapse;width:100%}td,th{padding:.6rem;text-align:left;border-bottom:1px solid #ddd}a{color:#195c9c}</style><main><nav><a href="/lab/endpoint-attention-report">Endpoint investigation queue</a> · <a href="/lab/evidence-campaigns">JSON</a></nav><h1>Fleet diagnostic campaigns</h1><p>{{.AsOf}} · {{.Status}} · automatic scanner {{.ScanStatus}}</p><p><a href="/lab/evidence-groups?stream=system&amp;hypothesis=coverage_gap">Preview system coverage-gap group (JSON)</a>. Other allowed stream and hypothesis pairs use the same group endpoint; confirmation is an authenticated API action.</p><p>{{.Limitation}}</p><section><h2>Dispatch coverage</h2><p>Global reservations {{.Budget.Reserved}} / {{.Budget.Capacity}} · unclaimed native {{.Budget.Available}} · expired pending {{.Budget.Expired}} · manual pending {{.Budget.Manual}}</p><p>Evicted campaigns {{.CampaignEvicted}} · evicted requests {{.RequestEvicted}}</p></section>{{range .Campaigns}}<section><h2>Campaign #{{.ID}} · {{.Stream}} / {{.Hypothesis}}</h2><p>{{.Status}} · automatic {{.Automatic}} · auto-closed {{.AutoClosed}} · revision {{.Revision}} · opened {{.OpenedAt}}{{if .ClosedAt}} · closed {{.ClosedAt}}{{end}}</p><p>Pending {{.Pending}} · reassessed {{.Reassessed}} · cancelled {{.Cancelled}} · expired unresolved {{.Expired}} · reserved {{.Reserved}}</p><table><tr><th>Target</th><th>Request</th><th>Workflow status</th><th>Dispatch evidence</th></tr>{{range .Rows}}<tr><td><a href="/lab/endpoint-evidence-report/{{.DeviceID}}">{{.DeviceID}}</a></td><td>#{{.RequestID}}</td><td>{{.RequestStatus}}</td><td>{{.Dispatch}}</td></tr>{{end}}</table></section>{{else}}<section>No retained campaigns.</section>{{end}}</main></html>`))
func(a *app)evidenceCampaignsPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readEvidenceCampaigns(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = evidenceCampaignTemplate.Execute(w,v)}}

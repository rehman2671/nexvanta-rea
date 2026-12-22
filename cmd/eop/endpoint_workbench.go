package main

import (
 "fmt"
 "html/template"
 "net/http"
 "time"

 "eop.local/s1lab/internal/endpointreview"
 "eop.local/s1lab/internal/hardwarecorrelation"
)

type EndpointWorkbench struct{
 AsOf time.Time `json:"as_of"`
 DeviceID string `json:"device_id"`
 Status string `json:"status"`
 RootCause string `json:"root_cause"`
 AttentionStatus string `json:"attention_status"`
 Attention *endpointreview.Row `json:"attention,omitempty"`
 Coverage []UnifiedDiagnosticCoverage `json:"coverage"`
 Findings []UnifiedDiagnosticFinding `json:"findings"`
 HypothesisStatus string `json:"hypothesis_status"`
 RejectedHypotheses int `json:"rejected_hypotheses"`
 Hypotheses []UnifiedDiagnosticHypothesis `json:"hypotheses"`
 Restart *RestartInvestigationReport `json:"restart,omitempty"`
 Hardware *hardwarecorrelation.Report `json:"hardware_correlation,omitempty"`
 Warnings []EarlyWarningSignal `json:"warnings"`
 Timeline endpointreview.Timeline `json:"timeline"`
 Limitation string `json:"limitation"`
}
func workbenchHypotheses(u UnifiedDiagnosticReport)([]UnifiedDiagnosticHypothesis,int){
 sources:=make([]string,len(u.Findings))
 for i,f:=range u.Findings{sources[i]=f.SourceClass}
 out:=[]UnifiedDiagnosticHypothesis{};rejected:=0
 for _,h:=range u.Hypotheses{
  if !endpointreview.ValidReferences(sources,h.SourceClass,h.Supporting,h.CounterEvidence){rejected++;continue}
  out=append(out,h)
 }
 return out,rejected
}
func workbenchTimeline(u UnifiedDiagnosticReport,warnings []EarlyWarningSignal,now time.Time)endpointreview.Timeline{
 events:=[]endpointreview.EvidenceEvent{}
 add:=func(at time.Time,source,kind,ref string){events=append(events,endpointreview.EvidenceEvent{At:at,Source:source,Kind:kind,Reference:ref})}
 for i,f:=range u.Findings{if f.At!=nil{add(*f.At,f.SourceClass,f.Code,fmt.Sprintf("finding-%d",i))}}
 if u.RestartInvestigation!=nil{
  for i,b:=range u.RestartInvestigation.Boots{add(b.At,u.RestartInvestigation.SourceClass,"boot_observation:"+b.Classification,fmt.Sprintf("boot-%d",i))}
 }
 if u.HardwareCorrelation!=nil{
  for i,f:=range u.HardwareCorrelation.Findings{for j,e:=range f.Evidence{add(e.At,e.Source,"hardware_observation:"+e.Kind,fmt.Sprintf("hardware-%d-%d",i,j))}}
 }
 for i,w:=range warnings{add(w.At,w.SourceClass,"warning_observation:"+w.Rule,fmt.Sprintf("warning-%d",i))}
 return endpointreview.BuildTimeline(events,now)
}
// Direct single-device projection, independent of fleet queue truncation.
// Caller owns store lock; all evidence shares one reference time.
func makeEndpointWorkbench(s State,id string,now time.Time)EndpointWorkbench{
 d:=s.Devices[id]
 u:=makeUnifiedDiagnostics(d,now)
 out:=EndpointWorkbench{AsOf:now,DeviceID:id,Status:u.Status,RootCause:"unknown",AttentionStatus:"not_evaluated",Coverage:u.Coverage,Findings:u.Findings,HypothesisStatus:"not_evaluated",Hypotheses:[]UnifiedDiagnosticHypothesis{},Restart:u.RestartInvestigation,Hardware:u.HardwareCorrelation,Warnings:[]EarlyWarningSignal{},Timeline:endpointreview.Timeline{Status:"not_evaluated",Events:[]endpointreview.EvidenceEvent{}},Limitation:"Local deterministic investigation workbench. Supporting and counterevidence indices are zero-based within this report, not stable historical IDs. Counterevidence limits a specific interpretation; missing evidence does not establish safety. Timeline contains timestamped observations only, not a complete incident sequence or actual failure onset; equal timestamps and co-occurrence do not imply causation. Untimed findings remain in the evidence list. Native-reported and synthetic evidence are distinct assertions. No verified root cause, model dispatch, automatic repair or persistence changes."}
 if d.Disabled{return out}
 curated,ci:=prepareExposure(s,advisoryCurated,now)
 synthetic,si:=prepareExposure(s,sourceFixture,now)
 attention:=endpointreview.Build([]endpointreview.Device{endpointAttentionFromDiagnostics(id,d,now,curated,synthetic,ci,si,u)})
 out.AttentionStatus=attention.Status
 if attention.Status=="review_summary"{
  if len(attention.Rows)==1{out.Attention=&attention.Rows[0];out.AttentionStatus="review_required"}else{out.AttentionStatus="no_qualifying_review"}
 }
 out.Hypotheses,out.RejectedHypotheses=workbenchHypotheses(u)
 out.HypothesisStatus="no_supported_review_hypothesis"
 if u.Status=="evidence_unavailable"{out.HypothesisStatus=u.Status}
 if len(out.Hypotheses)>0{out.HypothesisStatus="review_hypotheses_available"}
 if out.RejectedHypotheses>0{out.HypothesisStatus="invalid_references_excluded"}
 out.Warnings,_,_=earlyWarningSignals(d,now)
 out.Timeline=workbenchTimeline(u,out.Warnings,now)
 return out
}
func(a *app)readEndpointWorkbench(w http.ResponseWriter,r *http.Request)(EndpointWorkbench,bool){
 if !a.admin(w,r){return EndpointWorkbench{},false}
 id:=r.PathValue("id")
 a.s.mu.Lock();defer a.s.mu.Unlock()
 d,ok:=a.s.s.Devices[id]
 if !ok||d.ID!=id||!uuidRE.MatchString(id){fail(w,404,"device not found");return EndpointWorkbench{},false}
 return makeEndpointWorkbench(a.s.s,id,time.Now().UTC()),true
}
func(a *app)getEndpointWorkbench(w http.ResponseWriter,r *http.Request){if v,ok:=a.readEndpointWorkbench(w,r);ok{jsonOut(w,200,v)}}
var endpointWorkbenchTemplate=template.Must(template.New("endpoint-workbench").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Endpoint investigation workbench</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337;margin:0}main{max-width:1100px;margin:auto;padding:24px}section,article{background:white;border:1px solid #dae1e9;padding:16px;margin:16px 0;overflow:auto}table{border-collapse:collapse;width:100%}td,th{padding:.6rem;text-align:left;border-bottom:1px solid #ddd;vertical-align:top}a{color:#195c9c}nav{line-height:2}p{overflow-wrap:anywhere}</style><main><nav><a href="/lab/endpoint-attention-report">Investigation queue</a> · <a href="/lab/unified-diagnostics-report/{{.DeviceID}}">Unified diagnostics</a> · <a href="/lab/endpoint-knowledge-report/{{.DeviceID}}">Prior maintenance knowledge</a> · <a href="/lab/endpoint-workbench/{{.DeviceID}}">JSON</a> · <a href="/lab/endpoint-evidence-report/{{.DeviceID}}">Diagnostic evidence requirements</a></nav><h1>Endpoint investigation workbench</h1><p>{{.DeviceID}} · {{.AsOf}} · {{.Status}} · Root cause {{.RootCause}}</p><p>{{.Limitation}}</p><section><h2>Review reasons and evidence coverage</h2><p>{{.AttentionStatus}}</p>{{with .Attention}}<p>Priority P{{.Priority}} · heartbeat {{.Heartbeat}} · security {{.Security}} · coverage gaps {{.Gaps}}</p>{{range .Signals}}<p>{{.Domain}} · {{.Source}} · {{.Code}} · {{.Evidence}} · P{{.Priority}}</p>{{end}}{{end}}<table><tr><th>Stream</th><th>Coverage</th></tr>{{range .Coverage}}<tr><td>{{.Stream}}</td><td>{{.Status}}</td></tr>{{else}}<tr><td colspan="2">No evaluated coverage.</td></tr>{{end}}</table></section><section><h2>Suspected causes and investigation candidates</h2><p>{{.HypothesisStatus}} · rejected reference sets {{.RejectedHypotheses}}</p>{{range .Hypotheses}}<article><h3>{{.Code}} · {{.SourceClass}}</h3><p>{{.ReviewPriority}} · {{.EvidenceStrength}}</p><p>Supporting evidence: {{range .Supporting}}<a href="#finding-{{.}}">F{{.}}</a> {{end}}</p><p>Counterevidence: {{range .CounterEvidence}}<a href="#finding-{{.}}">F{{.}}</a> {{else}}None identified in this bounded report.{{end}}</p>{{range .Limitations}}<p>{{.}}</p>{{end}}<h4>Missing diagnostic evidence</h4><ul>{{range .MissingEvidence}}<li>{{.}}</li>{{end}}</ul><p><strong>Next check:</strong> {{.NextCheck}}</p></article>{{else}}<p>No qualifying hypothesis; cause remains unknown.</p>{{end}}</section><section><h2>Supporting and contextual findings</h2>{{range $i,$f:=.Findings}}<article id="finding-{{$i}}"><h3>F{{$i}} · {{$f.Code}} · {{$f.SourceClass}}</h3><p>{{$f.Evidence}}</p><p>{{if $f.At}}Observed {{$f.At}}{{else}}No specific timestamp in this finding.{{end}}</p><p>System records {{$f.SystemRecords}} · application records {{$f.ApplicationRecords}} · earlier matching application records {{$f.EarlierApplicationRecords}}</p><p>Next check: {{$f.NextCheck}}</p></article>{{else}}<p>No qualifying finding.</p>{{end}}</section>{{with .Restart}}<section><h2>Restart evidence</h2><p>{{.Status}} · {{.SourceClass}} · unexpected candidates in 24h {{.Unexpected24h}}</p><p>{{.Limitation}}</p>{{range $i,$b:=.Boots}}<article id="boot-{{$i}}"><h3>{{$b.At}} · {{$b.Classification}}</h3><p>{{$b.FailureMode}} · boot records {{$b.BootRecords}} · bugcheck codes {{$b.BugcheckCodes}}</p><p>{{$b.NextCheck}}</p><ul>{{range $b.MissingEvidence}}<li>{{.}}</li>{{end}}</ul></article>{{end}}</section>{{end}}{{with .Hardware}}<section><h2>Hardware evidence</h2><p>{{.Status}} · {{.Limitation}}</p>{{range $i,$f:=.Findings}}<article><h3>{{$f.Code}} · {{$f.Source}}</h3><p>{{$f.NextCheck}}</p>{{range $j,$e:=$f.Evidence}}<p id="hardware-{{$i}}-{{$j}}">{{$e.At}} · {{$e.Kind}} · reference {{$e.Ref}}</p>{{end}}</article>{{end}}</section>{{end}}<section><h2>Proactive warnings</h2>{{range $i,$w:=.Warnings}}<p id="warning-{{$i}}">{{$w.Rule}} · {{$w.SourceClass}} · {{$w.At}} · {{$w.Recommendation}}</p>{{else}}<p>No qualifying warning in eligible evidence.</p>{{end}}</section><section><h2>Timestamped observation timeline</h2><p>{{.Timeline.Status}} · older observations omitted {{.Timeline.Omitted}} · invalid observations rejected {{.Timeline.Rejected}}</p>{{range .Timeline.Events}}<p>{{.At}} · {{.Source}} · {{.Kind}} · <a href="#{{.Reference}}">{{.Reference}}</a></p>{{else}}<p>No retained timestamped observations shown.</p>{{end}}</section></main></html>`))
func(a *app)endpointWorkbenchPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readEndpointWorkbench(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = endpointWorkbenchTemplate.Execute(w,v)}}

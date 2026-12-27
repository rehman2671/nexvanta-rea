package main

import (
 "html/template"
 "net/http"
 "time"

 "eop.local/s1lab/internal/endpointreview"
)

type EndpointAttentionReport struct{
 AsOf time.Time `json:"as_of"`
 Status string `json:"status"`
 Registered int `json:"registered_devices"`
 Disabled int `json:"disabled_devices"`
 InvalidIdentity int `json:"invalid_identity_devices"`
 Review *endpointreview.Report `json:"review,omitempty"`
 CoverageOrder []string `json:"coverage_order"`
 Limitation string `json:"limitation"`
}
func endpointAttentionDevice(id string,d Device,now time.Time,curated,synthetic ExposureSourceReport,ci,si exposureIndex)endpointreview.Device{
 return endpointAttentionFromDiagnostics(id,d,now,curated,synthetic,ci,si,makeUnifiedDiagnostics(d,now))
}
func endpointAttentionFromDiagnostics(id string,d Device,now time.Time,curated,synthetic ExposureSourceReport,ci,si exposureIndex,u UnifiedDiagnosticReport)endpointreview.Device{
 x:=endpointreview.Device{ID:id,Heartbeat:"recent",Security:"unavailable",Coverage:managementDeviceCoverage(d,now),Signals:[]endpointreview.Signal{}}
 if d.LastSeen==nil||d.LastSeen.IsZero(){x.Heartbeat="missing"}else if d.LastSeen.After(now)||now.Sub(*d.LastSeen)>staleAfter{x.Heartbeat="stale_or_future"}
 seen:=map[[4]string]bool{}
 add:=func(domain,source,code,evidence string,p int){
  if source!="native"&&source!="synthetic"{if evidence=="positive"{return};source="unknown"}
  key:=[4]string{domain,source,code,evidence};if seen[key]{return};seen[key]=true
  x.Signals=append(x.Signals,endpointreview.Signal{Domain:domain,Source:source,Code:code,Evidence:evidence,Priority:p})
 }
 for _,f:=range u.Findings{
  switch f.Code{
  case "repeated_unexpected_boot_candidates":add("reliability",f.SourceClass,f.Code,"positive",1)
  case "repeated_unclean_markers_unresolved","unclean_restart_markers","bugcheck_markers","repeated_application_signature":add("reliability",f.SourceClass,f.Code,"positive",2)
  case "current_resource_pressure":add("resource",f.SourceClass,f.Code,"positive",2)
  case "resource_pressure_before_boot_observation":add("resource",f.SourceClass,f.Code,"context",3)
  case "prior_update_marker_association","driver_registration_difference","software_registration_difference":add("reliability",f.SourceClass,f.Code,"context",3)
  }
 }
 if u.HardwareCorrelation!=nil{for _,f:=range u.HardwareCorrelation.Findings{
  p:=2;if f.Priority=="priority_review"{p=1}
  add("hardware",f.Source,f.Code,"positive",p)
 }}
 signals,coverage,capacity:=earlyWarningSignals(d,now)
 for _,f:=range signals{
  switch f.Rule{
  case "EW-RESTART":add("reliability",f.SourceClass,f.Rule,"positive",1)
  case "EW-APP":add("reliability",f.SourceClass,f.Rule,"positive",2)
  case "EW-CPU","EW-RAM":add("resource",f.SourceClass,f.Rule,"positive",2)
  }
 }
 if capacity!=nil&&capacity.Warning&&len(coverage)>0{
  code:="CAPACITY-PROJECTED";p:=2;if capacity.Status=="threshold_reached"{code="CAPACITY-REACHED";p=1}
  add("resource",coverage[0].Status,code,"positive",p)
 }
 // Exact rule matches only. Build the two rule indices once per fleet scan.
 if exposureInventoryState(id,d,now)=="eligible"{
  row,idx,source:=curated,ci,"native"
  if d.Software.Snapshot.Source==sourceFixture{row,idx,source=synthetic,si,"synthetic"}
  if row.Status=="ready"{
   x.Security="assessed_no_match"
   for _,tuple:=range d.Software.Snapshot.Software{if len(idx.rules[tuple])>0{x.Security="assessed_match";add("security",source,"potential_reviewed_rule_match","positive",2);break}}
  }
 }
 // Retained workflow records are separate from positive observations.
 if len(d.DiagnosticIncidents)>diagnosticEpisodeLimit{add("reliability","unknown","retained_incident_limit_exceeded","context",3)}else{
  for _,v:=range d.DiagnosticIncidents{if v.DeviceID==id&&v.Status!="closed_unverified"{
   add("reliability",managementSource(v.Source),"retained_diagnostic_not_closed","retained",2)
  }}
 }
 if d.CapacityIncident!=nil{add("resource",managementSource(d.CapacityIncident.Source),"retained_capacity_incident","retained",2)}
 if len(d.MaintenanceTasks)>maintenanceTaskLimit+hardwareMaintenanceLimit{add("maintenance","unknown","retained_task_limit_exceeded","context",3)}else{
  for _,t:=range d.MaintenanceTasks{
   switch t.Stage{case "proposed","assigned","investigating","awaiting_reassessment":add("maintenance",t.Opening.SourceClass,"retained_"+t.Stage,"retained",3)}
  }
 }
 return x
}
// One reference time and store snapshot. No agent dispatch or writes. Do not
// use truncated fleet queue rows to infer the absence of a device finding.
func makeEndpointAttention(s State,now time.Time)EndpointAttentionReport{
 r:=EndpointAttentionReport{AsOf:now,Status:"scan_limit_exceeded",Registered:len(s.Devices),CoverageOrder:[]string{"performance","system","application","inventory","drivers","software"},Limitation:"Isolated lab, bounded evidence review. Priority is a review ordering, not failure probability or business impact. Positive observations include qualifying retained snapshot markers; not proof of a fault now. Same-source multi-domain counts identify co-occurrence on the same device, not causal or time-aligned correlation. Native-reported and synthetic observations remain separate and may overlap. Retained workflow records and contextual associations do not count as positive domains. A recent heartbeat or no qualifying review is not health. Security exact matches are potential associations only; no match is not safety. Queue cap 100; counts cover all evaluated devices, excluding disabled and invalid identities. No automatic action or external provider."}
 if len(s.Devices)>fleetMaxDevices||len(s.Devices)>endpointreview.FleetLimit{return r}
 curated,ci:=prepareExposure(s,advisoryCurated,now)
 synthetic,si:=prepareExposure(s,sourceFixture,now)
 rows:=[]endpointreview.Device{}
 for id,d:=range s.Devices{
  if d.Disabled{r.Disabled++;continue}
  if d.ID!=id||!uuidRE.MatchString(id){r.InvalidIdentity++;continue}
  rows=append(rows,endpointAttentionDevice(id,d,now,curated,synthetic,ci,si))
 }
 v:=endpointreview.Build(rows);r.Status=v.Status
 if v.Status=="review_summary"{r.Review=&v}
 return r
}
func(a *app)readEndpointAttention(w http.ResponseWriter,r *http.Request)(EndpointAttentionReport,bool){
 if !a.admin(w,r){return EndpointAttentionReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 return makeEndpointAttention(a.s.s,time.Now().UTC()),true
}
func(a *app)getEndpointAttention(w http.ResponseWriter,r *http.Request){if v,ok:=a.readEndpointAttention(w,r);ok{jsonOut(w,200,v)}}
var endpointAttentionTemplate=template.Must(template.New("endpoint-attention").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Endpoint investigation queue</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337;margin:0}main{max-width:1200px;margin:auto;padding:24px}section{background:white;border:1px solid #dae1e9;padding:16px;margin:16px 0;overflow:auto}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.6rem;border-bottom:1px solid #ddd;vertical-align:top}a{color:#195c9c}nav{line-height:2}</style><main><nav><a href="/lab/executive-scorecard-report">Executive scorecard</a> · <a href="/lab/operations-center-report">Operations center</a> · <a href="/lab/endpoint-attention">JSON</a> · <a href="/lab/evidence-campaigns-report">Diagnostic campaigns</a></nav><h1>Endpoint investigation queue</h1><p>{{.AsOf}} · {{.Status}} · registered {{.Registered}}</p><p>{{.Limitation}}</p>{{if .Review}}<p>Disabled {{.Disabled}} · invalid identity excluded {{.InvalidIdentity}}</p><p>Coverage column order: {{.CoverageOrder}}</p>{{with .Review}}<section><h2>Fleet review counts</h2><p>Evaluated {{.Evaluated}} · attention {{.Attention}} · no qualifying review {{.NoReview}} · coverage gaps {{.CoverageGaps}}</p><p>Native positive {{.NativePositive}} · synthetic positive {{.SyntheticPositive}} · multiple native domains {{.MultiNative}} · multiple synthetic domains {{.MultiSynthetic}}</p><p>Omitted detail rows {{.Omitted}}</p></section><section><h2>Prioritized endpoints</h2><table><tr><th>Priority / device</th><th>Presence and evidence coverage</th><th>Reasons for review</th><th>Investigation links</th></tr>{{range .Rows}}<tr><td>P{{.Priority}} · {{.ID}}</td><td>Heartbeat {{.Heartbeat}}<p>{{.Coverage}}</p>Security {{.Security}} · gaps {{.Gaps}}</td><td>Positive domains: native {{.NativeDomains}} / synthetic {{.SyntheticDomains}}{{range .Signals}}<p>P{{.Priority}} · {{.Domain}} · {{.Source}} · {{.Code}} · {{.Evidence}}</p>{{else}}<p>Presence or coverage review only.</p>{{end}}</td><td><a href="/lab/endpoint-workbench-report/{{.ID}}">Investigation workbench</a><p><a href="/lab/unified-diagnostics-report/{{.ID}}">Unified diagnostics</a></p><p><a href="/lab/early-warnings-report/{{.ID}}">Early warnings</a></p><p><a href="/lab/maintenance-report/{{.ID}}">Maintenance</a></p><p><a href="/lab/advisory-exposure-report">Security rule context</a></p></td></tr>{{else}}<tr><td colspan="4">No qualifying review row; not an all-clear.</td></tr>{{end}}</table></section>{{end}}{{else}}<section>Fleet assessment unavailable; counts suppressed.</section>{{end}}</main></html>`))
func(a *app)endpointAttentionPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readEndpointAttention(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = endpointAttentionTemplate.Execute(w,v)}}

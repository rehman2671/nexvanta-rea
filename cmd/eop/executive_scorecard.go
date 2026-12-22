package main

import (
 "html/template"
 "net/http"
 "time"

 "eop.local/s1lab/internal/executivescorecard"
 "eop.local/s1lab/internal/selfhealth"
)

type ExecutiveReport struct{
 executivescorecard.Report
 AsOf time.Time `json:"as_of"`
 Registered int `json:"registered_devices"`
 FleetStatus string `json:"fleet_status"`
 HardwareStatus string `json:"hardware_status"`
 SecurityStatus string `json:"security_status"`
 IncidentScan string `json:"platform_incident_scan"`
 ObjectiveScan string `json:"platform_objective_scan"`
 Limitation string `json:"limitation"`
}
// Caller holds the store lock. Reuse existing bounded source reports rather
// than reinterpreting raw telemetry. No mixed-unit total or composite score.
func makeExecutiveReport(s *store,r selfhealth.RiskReport)ExecutiveReport{
 now:=r.AsOf
 out:=ExecutiveReport{AsOf:now,Registered:len(s.s.Devices),FleetStatus:"scan_limit_exceeded",HardwareStatus:"not_evaluated",SecurityStatus:"not_evaluated",Limitation:"Isolated lab, point-in-time retained evidence. Counts are not a composite reliability score, uptime SLA, risk probability or distinct affected fleet total. Native and synthetic device counts can overlap; source labels are not attestation. Historical records are not current faults. Missing or zero observations do not establish health. Platform and endpoint maintenance are separate. Review priorities are advisory. No external dispatch or mutation."}
 rows:=[]executivescorecard.Metric{}
 add:=func(scope,source,key,unit,path,status string,n int,p int){
  m:=executivescorecard.Metric{Scope:scope,Source:source,Key:key,Unit:unit,Path:path,Status:status,Priority:p}
  if status!="unavailable"{m.Count=&n};rows=append(rows,m)
 }
 platform:=makePlatformManagementReport(s,r)
 out.IncidentScan=platform.IncidentScan;out.ObjectiveScan=platform.ObjectiveScan
 pp:="/lab/platform-management-report"
 if v:=platform.Totals.Incidents;v!=nil{
  add("platform","all","active incidents","incident records",pp,"observed",v.Active,1)
  add("platform","all","seven-day recurrence matches","incident records",pp,"observed",v.Recurrences,2)
 }else{add("platform","all","incident evidence","incident records",pp,"unavailable",0,1)}
 if v:=platform.Totals.Outcomes;v!=nil{
  add("platform","all","observing","objectives",pp,"observed",v.Observing,0)
  add("platform","all","sampled improvement","objectives",pp,"observed",v.Improvement,0)
  add("platform","all","not verified","objectives",pp,"observed",v.NotVerified,2)
  add("platform","all","interrupted","objectives",pp,"observed",v.Interrupted,2)
  add("platform","all","timeout pending","objectives",pp,"observed",v.TimedOutPending,1)
  add("platform","all","cancelled","objectives",pp,"observed",v.Cancelled,0)
 }else{add("platform","all","objective evidence","objectives",pp,"unavailable",0,2)}
 if v:=platform.Totals.Followups;v!=nil{
  add("platform","all","first newer incident same symptom","objectives",pp,"observed",v.SameSymptom,1)
  add("platform","all","first newer incident other symptom","objectives",pp,"observed",v.OtherIncident,1)
  add("platform","all","follow-up coverage changed or unavailable","objectives",pp,"observed",v.CoverageChanged+v.Unavailable,3)
 }
 if v:=platform.Cases;v!=nil{
  add("platform cases","all","overdue","cases",pp,"observed",v.Overdue,2)
  add("platform cases","all","owner acceptance missing","cases",pp,"observed",v.Unaccepted,2)
  add("platform cases","all","unacknowledged","notices",pp,"observed",v.Unacknowledged,2)
 }else{add("platform cases","all","case evidence","cases",pp,"unavailable",0,2)}
 if v:=platform.Maintenance;v!=nil{
  add("platform maintenance","all","active","tasks",pp,"observed",v.Active,2)
  add("platform maintenance","all","baseline restoration closures","tasks",pp,"observed",v.Restored,0)
  add("platform maintenance","all","legacy closures","tasks",pp,"observed",v.LegacyClosed,3)
 }else{add("platform maintenance","all","maintenance evidence","tasks",pp,"unavailable",0,2)}
 fp:="/lab/management-report";wp:="/lab/fleet-proactive-report";hp:="/lab/fleet-hardware-report";sp:="/lab/security-dashboard-report";mp:="/lab/maintenance-report"
 if len(s.s.Devices)>fleetMaxDevices{
  for _,v:=range []struct{scope,path,unit string}{{"endpoint reliability",fp,"incident records"},{"endpoint warning",wp,"devices"},{"endpoint hardware",hp,"devices"},{"endpoint security",sp,"devices"},{"endpoint maintenance",mp,"tasks"}}{add(v.scope,"all","fleet scan skipped",v.unit,v.path,"unavailable",0,1)}
  out.Report=executivescorecard.Build(rows);return out
 }
 m:=makeManagementReport(s.s,now);out.FleetStatus=m.Status
 add("endpoint presence","all","enabled","devices",fp,"observed",m.Enabled,0)
 add("endpoint presence","all","recent heartbeat","devices",fp,"observed",m.HeartbeatRecent,0)
 add("endpoint presence","all","missing heartbeat","devices",fp,"observed",m.HeartbeatMissing,2)
 add("endpoint presence","all","stale or future heartbeat","devices",fp,"observed",m.HeartbeatStale,2)
 for _,v:=range m.Coverage{
  add("endpoint coverage",v.Stream,"fresh native reported","stream observations",fp,"observed",v.Native,0)
  add("endpoint coverage",v.Stream,"fresh synthetic","stream observations",fp,"observed",v.Synthetic,0)
  add("endpoint coverage",v.Stream,"missing stale invalid or incomplete","stream observations",fp,"observed",v.Missing+v.Stale+v.Invalid+v.Incomplete,3)
 }
 for _,v:=range m.Counts{
  add("endpoint reliability",v.Source,"diagnostic not closed","incident records",fp,"observed",v.DiagnosticOpen,2)
  add("endpoint reliability",v.Source,"diagnostic recurrence observed","incident records",fp,"observed",v.Recurrence,1)
  add("endpoint reliability",v.Source,"diagnostic closed unverified","incident records",fp,"observed",v.ClosedUnverified,3)
  add("endpoint reliability",v.Source,"capacity open","incident records",fp,"observed",v.CapacityOpen,2)
  status:="unavailable";switch m.FleetScanStatus{case "no_qualifying_cluster","common_signature_observed":status="observed";case "insufficient_coverage":status="partial"}
  add("endpoint reliability",v.Source,"fleet currently supported","incident records",fp,status,v.FleetSupported,2)
 }
 f:=makeFleetProactive(s.s,now)
 add("endpoint warning","all","no eligible warning stream","devices",wp,"observed",f.Unavailable,3)
 for _,v:=range f.Sources{add("endpoint warning",v.SourceClass,"current qualifying signal","devices",wp,"observed",v.Current,2)}
 h:=makeFleetHardware(s.s,now);out.HardwareStatus=h.Status
 if h.Status=="review_summary"{
  add("endpoint hardware","all","no eligible context","devices",hp,"observed",h.Unavailable,3)
  add("endpoint hardware","all","invalid identity excluded","devices",hp,"observed",h.InvalidIdentity,3)
  for _,v:=range h.Sources{add("endpoint hardware",v.Source,"current qualifying pair","devices",hp,"observed",v.Current,2);add("endpoint hardware",v.Source,"retained maintenance tasks","tasks",hp,"observed",v.Retained,0)}
 }else{add("endpoint hardware","all","hardware evidence","devices",hp,"unavailable",0,2)}
 sec:=makeSecurityDashboard(s.s,now);out.SecurityStatus=sec.AssessmentStatus
 for _,v:=range sec.Sources{
  status:="unavailable";if v.AssessmentAvailable{status="observed";if v.Unassessed>0{status="partial"}}
  add("endpoint security",v.Source,"potential matching devices","devices",sp,status,v.MatchingDevices,2)
  riskStatus:=status;if riskStatus=="observed"&&v.RiskStatus!="ready"{riskStatus="partial"}
  add("endpoint security",v.Source,"urgent review groups","CVE groups",sp,riskStatus,v.Urgent,1)
  add("endpoint security",v.Source,"eligible unassessed","devices",sp,"observed",v.Unassessed,3)
  add("endpoint security",v.Source,"overdue incidents","incident records",sp,"observed",v.SLAOverdue,2)
 }
 tasks:=makeMaintenanceReport(s.s,"",now)
 add("endpoint maintenance","all","proposed","tasks",mp,"observed",tasks.Proposed,2)
 add("endpoint maintenance","all","signal persists","tasks",mp,"observed",tasks.Persists,1)
 add("endpoint maintenance","all","no signal unverified","tasks",mp,"observed",tasks.NoSignal,3)
 add("endpoint maintenance","all","pending or unavailable reassessment","tasks",mp,"observed",tasks.Unavailable,2)
 out.Report=executivescorecard.Build(rows);return out
}
func(a *app)readExecutiveReport(w http.ResponseWriter,r *http.Request)(ExecutiveReport,bool){
 if !a.admin(w,r){return ExecutiveReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 _,risk:=a.s.health.Snapshot()
 return makeExecutiveReport(a.s,risk),true
}
func(a *app)getExecutiveReport(w http.ResponseWriter,r *http.Request){if v,ok:=a.readExecutiveReport(w,r);ok{jsonOut(w,200,v)}}
var executiveTemplate=template.Must(template.New("executive").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Executive reliability scorecard</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337;margin:0}main{max-width:1200px;margin:auto;padding:24px}section{background:white;border:1px solid #dae1e9;padding:16px;margin:16px 0;overflow:auto}table{border-collapse:collapse;width:100%}td,th{padding:.6rem;text-align:left;border-bottom:1px solid #ddd}a{color:#195c9c}nav{line-height:2}</style><main><nav><a href="/lab/operations-center-report">Endpoint operations</a> · <a href="/lab/platform-management-report">Platform management</a> · <a href="/lab/executive-scorecard">JSON</a> · <a href="/lab/endpoint-attention-report">Endpoint investigation queue</a></nav><h1>Executive reliability scorecard</h1><p>{{.AsOf}} · {{.Status}} · registered {{.Registered}}</p><p>{{.Limitation}}</p><section><h2>Source availability</h2><p>Fleet {{.FleetStatus}} · Hardware {{.HardwareStatus}} · Security {{.SecurityStatus}}</p><p>Platform incident scanner {{.IncidentScan}} · corrective scanner {{.ObjectiveScan}}</p></section><section><h2>Prioritized management review</h2><table><tr><th>Priority</th><th>Scope / source</th><th>Finding</th><th>Count / unit</th><th>Evidence</th></tr>{{range .Review}}<tr><td>P{{.Priority}}</td><td>{{.Scope}} / {{.Source}}</td><td><a href="{{.Path}}">{{.Key}}</a></td><td>{{if .Count}}{{.Count}} {{.Unit}}{{else}}Unavailable{{end}}</td><td>{{.Status}}</td></tr>{{else}}<tr><td colspan="5">No qualifying review rows; not an all-clear.</td></tr>{{end}}</table></section><section><h2>Independent evidence indicators</h2><table><tr><th>Scope</th><th>Source</th><th>Indicator</th><th>Count / unit</th><th>Evidence</th></tr>{{range .Metrics}}<tr><td>{{.Scope}}</td><td>{{.Source}}</td><td><a href="{{.Path}}">{{.Key}}</a></td><td>{{if .Count}}{{.Count}} {{.Unit}}{{else}}Unavailable{{end}}</td><td>{{.Status}}</td></tr>{{end}}</table></section></main></html>`))
func(a *app)executivePage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readExecutiveReport(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = executiveTemplate.Execute(w,v)}}

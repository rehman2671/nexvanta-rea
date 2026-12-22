package main

import (
 "html/template"
 "net/http"

 "eop.local/s1lab/internal/diagnosticsession"
 "eop.local/s1lab/internal/problemmanagement"
 "eop.local/s1lab/internal/selfhealth"
)
type ManagementCaseCounts struct {
 Active int `json:"active_linked_cases"`
 Overdue int `json:"overdue_active_cases"`
 Unassigned int `json:"unassigned_active_cases"`
 Unaccepted int `json:"active_cases_without_owner_acceptance"`
 Unacknowledged int `json:"unacknowledged_active_case_notices"`
 Evicted uint64 `json:"evicted_sessions"`
}
type ManagementMaintenanceCounts struct{
 Active int `json:"active_tasks"`
 Restored int `json:"retained_baseline_restoration_closures"`
 LegacyClosed int `json:"retained_legacy_closures"`
 Evicted uint64 `json:"evicted_tasks"`
}
type PlatformManagementReport struct{
 problemmanagement.Analytics
 IncidentScan string `json:"incident_scan"`
 ObjectiveScan string `json:"objective_scan"`
 CaseStatus string `json:"case_source_status"`
 MaintenanceStatus string `json:"maintenance_source_status"`
 Cases *ManagementCaseCounts `json:"cases"`
 Maintenance *ManagementMaintenanceCounts `json:"maintenance"`
 Scope string `json:"scope"`
}
// Caller holds the store lock. All projections share the registry reference
// time; report reads never advance workflows or fabricate observations.
func makePlatformManagementReport(s *store,r selfhealth.RiskReport)PlatformManagementReport{
 now:=r.AsOf
 valid:=selfhealth.ValidateIncidentLedger(s.s.PlatformIncidents,now)==nil
 var inc []problemmanagement.Incident
 if valid{inc=objectiveIncidents(s.s)}
 out:=PlatformManagementReport{Analytics:problemmanagement.BuildAnalytics(inc,valid,s.s.PlatformIncidents.Evicted,s.s.ProblemObjectives,now),IncidentScan:platformScanState(s.incidentScanStatus,s.incidentScanAt,now),ObjectiveScan:platformScanState(s.objectiveScanStatus,s.objectiveScanAt,now),CaseStatus:"invalid_source",MaintenanceStatus:"invalid_source",Scope:"Isolated platform lab only. Counts describe independently validated retained ledgers; scanner freshness is separate from historical evidence validity. Current case requirements are not historical SLA attainment. Maintenance restoration counts are not verified objective outcomes. No endpoint fleet coverage or external dispatch."}
 if rows,ok:=diagnosticsession.CaseQueue(s.s.DiagnosticSessions,now);ok{
  out.CaseStatus="validated";c:=&ManagementCaseCounts{Active:len(rows),Evicted:s.s.DiagnosticSessions.Evicted}
  for _,v:=range rows{if v.Overdue>0{c.Overdue++};if v.Owner==""{c.Unassigned++};if !v.Responsibility.OwnerAccepted{c.Unaccepted++};c.Unacknowledged+=v.Responsibility.Unacknowledged}
  out.Cases=c
 }
 if _,err:=selfhealth.PreventiveRows(s.s.PlatformPreventive,r);err==nil{
  out.MaintenanceStatus="validated";m:=&ManagementMaintenanceCounts{Active:len(s.s.PlatformPreventive.Active),Evicted:s.s.PlatformPreventive.Evicted}
  for _,t:=range s.s.PlatformPreventive.History{if len(t.Attempts)>0&&t.Attempts[len(t.Attempts)-1].Outcome=="observed_baseline_restored"{m.Restored++}else{m.LegacyClosed++}}
  out.Maintenance=m
 }
 return out
}
func(a *app)readPlatformManagementReport(w http.ResponseWriter,r *http.Request)(PlatformManagementReport,bool){
 if !a.admin(w,r){return PlatformManagementReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 _,risk:=a.s.health.Snapshot()
 return makePlatformManagementReport(a.s,risk),true
}
func(a *app)getPlatformManagementReport(w http.ResponseWriter,r *http.Request){if v,ok:=a.readPlatformManagementReport(w,r);ok{jsonOut(w,200,v)}}
var platformManagementTemplate=template.Must(template.New("management").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Operational improvement review</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337;margin:0}main{max-width:1200px;margin:auto;padding:24px}section{background:white;border:1px solid #dae1e9;padding:16px;margin:16px 0;overflow:auto}table{border-collapse:collapse;width:100%}td,th{padding:.6rem;text-align:left;border-bottom:1px solid #ddd;vertical-align:top}a{color:#195c9c}nav{line-height:2}</style><main><nav><a href="/lab/platform-command-report">Command center</a> · <a href="/lab/platform-problems-report">Problems</a> · <a href="/lab/platform-objectives-report">Objectives</a> · <a href="/lab/diagnostic-case-queue-report">Cases</a> · <a href="/lab/platform-management">JSON</a></nav><h1>Operational improvement management report</h1><p>{{.AsOf}}</p><p>{{.Scope}}</p><p>{{.Limitation}}</p><section><h2>Evidence coverage</h2><p>Incident source {{.IncidentStatus}} · scanner {{.IncidentScan}} · evicted {{if .IncidentEvicted}}{{.IncidentEvicted}}{{else}}unavailable{{end}}</p><p>Objective source {{.ObjectiveStatus}} · scanner {{.ObjectiveScan}} · evicted {{if .ObjectiveEvicted}}{{.ObjectiveEvicted}}{{else}}unavailable{{end}}</p><p>Case source {{.CaseStatus}} · maintenance source {{.MaintenanceStatus}}</p></section><section><h2>Retained operational totals</h2>{{with .Totals.Incidents}}<p>Incidents {{.Retained}} · active {{.Active}} · recovered {{.Recovered}} · seven-day recurrence matches {{.Recurrences}}</p>{{else}}<p>Incident counts unavailable.</p>{{end}}{{with .Totals.Outcomes}}<p>Objectives {{.Retained}} · observing {{.Observing}} · elapsed window (excluding timeout) {{.WaitingForEvidence}} · timeout pending {{.TimedOutPending}}</p><p>Completed comparisons {{.Compared}} · sampled improvement {{.Improvement}} · not verified {{.NotVerified}} · interrupted {{.Interrupted}} · cancelled {{.Cancelled}}</p>{{else}}<p>Objective counts unavailable.</p>{{end}}{{with .Totals.Followups}}<p>First newer incident: same symptom {{.SameSymptom}} · other symptom {{.OtherIncident}} · no retained incident {{.NoRetainedIncident}} · coverage changed {{.CoverageChanged}} · unavailable {{.Unavailable}}</p>{{end}}{{with .Cases}}<p>Active cases {{.Active}} · overdue {{.Overdue}} · unassigned {{.Unassigned}} · owner acceptance missing {{.Unaccepted}} · unacknowledged notices {{.Unacknowledged}} · evicted sessions {{.Evicted}}</p>{{else}}<p>Case counts unavailable.</p>{{end}}{{with .Maintenance}}<p>Active maintenance {{.Active}} · retained baseline restoration closures {{.Restored}} · legacy closures {{.LegacyClosed}} · evicted tasks {{.Evicted}}</p>{{else}}<p>Maintenance counts unavailable.</p>{{end}}</section><section><h2>Component breakdown</h2><table><tr><th>Component</th><th>Retained incidents / active / recurrence matches</th><th>Objectives / observing / compared / sampled improvement</th><th>Not verified / interrupted / cancelled</th><th>First newer incident same / other symptom</th></tr>{{range .Components}}<tr><td>{{.Component}}</td><td>{{with .Incidents}}{{.Retained}} / {{.Active}} / {{.Recurrences}}{{else}}Unavailable{{end}}</td><td>{{with .Outcomes}}{{.Retained}} / {{.Observing}} / {{.Compared}} / {{.Improvement}}{{else}}Unavailable{{end}}</td><td>{{with .Outcomes}}{{.NotVerified}} / {{.Interrupted}} / {{.Cancelled}}{{else}}Unavailable{{end}}</td><td>{{with .Followups}}{{.SameSymptom}} / {{.OtherIncident}} (coverage changed {{.CoverageChanged}}, unavailable {{.Unavailable}}){{else}}Unavailable{{end}}</td></tr>{{end}}</table></section><section><h2>Objective review queue</h2>{{range .Review}}<p>P{{.Priority}} · Objective #{{.ObjectiveID}} · {{.Component}} · {{.Reason}}<br>{{.NextCheck}}</p>{{else}}<p>No qualifying retained review items; this is not an all-clear. Check source coverage above.</p>{{end}}</section></main></html>`))
func(a *app)platformManagementPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readPlatformManagementReport(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = platformManagementTemplate.Execute(w,v)}}

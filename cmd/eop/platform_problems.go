package main

import (
 "html/template"
 "net/http"
 "time"

 "eop.local/s1lab/internal/diagnosticsession"
 "eop.local/s1lab/internal/problemmanagement"
 "eop.local/s1lab/internal/selfhealth"
)
type PlatformProblemReport struct{
 problemmanagement.Report
 IncidentEvicted uint64 `json:"incident_history_evicted"`
 CaseEvicted uint64 `json:"case_history_evicted"`
 TaskEvicted uint64 `json:"task_history_evicted"`
 TaskStatus string `json:"maintenance_source_status"`
}
// Use retained independent validated ledgers under the store lock. Corrective
// links reuse the existing case/task workflow; this report grants no authority.
func makePlatformProblems(s State,r selfhealth.RiskReport)PlatformProblemReport{
 now:=r.AsOf
 incOK:=selfhealth.ValidateIncidentLedger(s.PlatformIncidents,now)==nil
 caseOK:=diagnosticsession.Validate(s.DiagnosticSessions,now)
 _,err:=selfhealth.PreventiveRows(s.PlatformPreventive,r)
 inc:=[]problemmanagement.Incident{}
 if incOK{for _,group:=range [][]selfhealth.Incident{s.PlatformIncidents.Active,s.PlatformIncidents.History}{for _,i:=range group{
  inc=append(inc,problemmanagement.Incident{ID:i.ID,Component:i.Component,Rule:i.Rule,Opened:i.OpenedAt,Recovered:i.RecoveredAt})
 }}}
 cases:=[]problemmanagement.Case{}
 if caseOK{for _,v:=range s.DiagnosticSessions.Sessions{if v.Case!=nil{
  l:=v.Case.Link
  c:=problemmanagement.Case{ID:v.ID,IncidentID:l.IncidentID,Component:l.Component,Rule:l.IncidentRule,Opened:l.IncidentOpenedAt,TaskID:l.TaskID}
  if v.Case.Closure!=nil{c.ReviewedAt=&v.Case.Closure.ReviewedAt;c.RecoveryAt=&v.Case.Closure.RecoveredAt}
  if l.TaskID!=0{
   c.TaskStatus="not_retained"
   if err!=nil{c.TaskStatus="invalid_source"}else if t:=caseTask(s.PlatformPreventive,l.TaskID);t!=nil{
    if t.Component!=l.Component||t.Rule!=l.TaskRule||!t.OpenedAt.Equal(*l.TaskOpenedAt){c.TaskStatus="identity_conflict"}else{
     c.TaskStatus=t.Stage
     if t.Stage=="closed"{c.TaskStatus="legacy_closed";if len(t.Attempts)>0&&t.Attempts[len(t.Attempts)-1].Outcome=="observed_baseline_restored"{c.TaskStatus="observed_baseline_restored"}}
    }
   }
  }
  cases=append(cases,c)
 }}}
 status:="validated";if err!=nil{status="invalid_source"}
 return PlatformProblemReport{problemmanagement.Build(inc,incOK,cases,caseOK,now),s.PlatformIncidents.Evicted,s.DiagnosticSessions.Evicted,s.PlatformPreventive.Evicted,status}
}
func(a *app)readPlatformProblems(w http.ResponseWriter,r *http.Request)(PlatformProblemReport,bool){
 if !a.admin(w,r){return PlatformProblemReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 return makePlatformProblems(a.s.s,a.s.health.Risk(time.Now().UTC())),true
}
func(a *app)getPlatformProblems(w http.ResponseWriter,r *http.Request){if v,ok:=a.readPlatformProblems(w,r);ok{jsonOut(w,200,v)}}
var platformProblemsTemplate=template.Must(template.New("problems").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Platform problem review</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337}main{max-width:1100px;margin:auto;padding:24px}section{background:white;border:1px solid #dae1e9;padding:16px;margin:16px 0;overflow:auto}a{color:#195c9c}table{border-collapse:collapse;width:100%}td,th{padding:.6rem;text-align:left;border-bottom:1px solid #ddd}</style><main><nav><a href="/lab/platform-command-report">Command center</a> · <a href="/lab/diagnostic-case-queue-report">Cases</a> · <a href="/lab/platform-remediation-knowledge-report">Knowledge</a> · <a href="/lab/platform-problems">JSON</a> · <a href="/lab/platform-objectives-report">Corrective observation objectives</a> · <a href="/lab/platform-management-report">Management reporting</a></nav><h1>Problem management and recurrence review</h1><p>{{.AsOf}}</p><p>{{.Limitation}}</p><section><h2>Source coverage</h2><p>Incident ledger {{.IncidentStatus}} · case ledger {{.CaseStatus}} · maintenance ledger {{.TaskStatus}}</p><p>Global evictions: incidents {{.IncidentEvicted}} · sessions {{.CaseEvicted}} · maintenance {{.TaskEvicted}} · unmatched retained cases {{.UnmatchedCases}} (only evaluated with valid incidents).</p></section>{{range .Families}}<section><h2>{{.Component}} · {{.Rule}}</h2><p>Retained incidents {{.Retained}} · active {{.Active}} · observed recoveries {{.Recovered}} · distinct reviewed incidents {{.Reviewed}}</p><p>Incident IDs: {{range .IncidentIDs}}#{{.}} {{end}} · <a href="/lab/platform-incidents-report">Incident review</a></p><h3>Seven-day recurrence matches</h3><table><tr><th>Incident</th><th>Earlier recovery</th><th>Gap (seconds)</th><th>After reviewed closure</th></tr>{{range .Recurrences}}<tr><td>#{{.IncidentID}}</td><td>#{{.PriorIncidentID}}</td><td>{{.GapSeconds}}</td><td>{{.AfterReviewedClosure}}</td></tr>{{else}}<tr><td colspan="4">No qualifying retained recurrence match.</td></tr>{{end}}</table><h3>Corrective maintenance associations</h3>{{range .CorrectiveLinks}}<p><a href="/lab/diagnostic-dossier-report/{{.CaseID}}">Case #{{.CaseID}}</a> · incident #{{.IncidentID}} · task #{{.TaskID}} · {{.Status}}</p>{{else}}<p>No retained qualifying associations.</p>{{end}}<p>{{.Recommendation}}</p><a href="/lab/platform-playbooks-report">Diagnostic playbooks</a> · <a href="/lab/platform-preventive-report">Maintenance workflow</a></section>{{else}}<section>No qualifying retained incident families. This does not establish absence of faults.</section>{{end}}</main></html>`))
func(a *app)platformProblemsPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readPlatformProblems(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = platformProblemsTemplate.Execute(w,v)}}

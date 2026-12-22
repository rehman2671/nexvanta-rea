package main

import (
 "html/template"
 "net/http"
 "time"

 "eop.local/s1lab/internal/diagnosticsession"
)
const caseQueueLimitation="Rule-based review priority from the linked incident rule, not current severity or root-cause probability. Deadlines start at case linking; P1 1/2/4 hours, P2 4/8/24 hours, P3 8/24/48 hours for ownership/latest answered capture/latest capture assessment respectively. New evidence may reopen a requirement; deadlines never reset. Current outstanding requirements, not historical SLA attainment. Owner is an administrator-entered label, not verified identity or authorization. Manual escalation is a review marker. Automatic enqueue is separate: one notice per case requirement, even if reopened, using the existing lab outbox; delivery may continue after closure. Receiver acceptance is not human acknowledgment. Explicit administrator acknowledgments and ownership acceptance are local assertions; reassignment requires new acceptance. Counts cover retained sessions and delivery records only, not historical SLA compliance. Closing a case leaves the linked incident and maintenance untouched."
type CaseQueueReport struct {
 AsOf time.Time `json:"as_of"`
 Rows []diagnosticsession.CaseReview `json:"rows"`
 Accountability CaseAccountability `json:"accountability"`
 Evicted uint64 `json:"evicted_sessions"`
 Limitation string `json:"limitation"`
}
func(a *app)changeCaseOperations(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 id,ok:=sessionID(r);if !ok{fail(w,400,"invalid session id");return}
 var in diagnosticsession.CaseOperation;if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 next,v,err:=diagnosticsession.ApplyCaseOperation(a.s.s.DiagnosticSessions,id,in,time.Now().UTC())
 if err!=nil{fail(w,409,"case operation rejected");return}
 state:=clone(a.s.s);state.DiagnosticSessions=next
 if err=a.s.saveRaw(state);err!=nil{fail(w,503,"case persistence unavailable");return}
 jsonOut(w,200,v)
}
func(a *app)readCaseQueue(w http.ResponseWriter,r *http.Request)(CaseQueueReport,bool){
 if !a.admin(w,r){return CaseQueueReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 now:=time.Now().UTC();l:=a.s.s.DiagnosticSessions
 rows,ok:=diagnosticsession.CaseQueue(l,now)
 if !ok{fail(w,503,"invalid case ledger");return CaseQueueReport{},false}
 return CaseQueueReport{now,rows,buildCaseAccountability(a.s,rows,now),l.Evicted,caseQueueLimitation},true
}
func(a *app)getCaseQueue(w http.ResponseWriter,r *http.Request){if v,ok:=a.readCaseQueue(w,r);ok{jsonOut(w,200,v)}}
var caseQueueTemplate=template.Must(template.New("case-queue").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Case investigation queue</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337}main{max-width:1100px;margin:auto;padding:24px}section{background:white;padding:16px;border:1px solid #dae1e9;margin:16px 0;overflow:auto}td,th{padding:.6rem;text-align:left;border-bottom:1px solid #ddd;vertical-align:top}table{border-collapse:collapse;width:100%}a{color:#195c9c}</style><main><nav><a href="/lab/platform-command-report">Command center</a> · <a href="/lab/diagnostic-sessions-report">Sessions</a> · <a href="/lab/diagnostic-case-queue">JSON</a></nav><h1>Investigation review queue</h1><p>{{.AsOf}} · Evicted sessions {{.Evicted}}</p><p>{{.Limitation}}</p><section><h2>Escalation accountability</h2><p>Scan {{.Accountability.ScanStatus}} · {{.Accountability.LastScanAt}}</p><p>Active {{.Accountability.Active}} · unassigned {{.Accountability.Unassigned}} · overdue {{.Accountability.Overdue}} · unqueued overdue requirements {{.Accountability.Unqueued}}</p><p>Retained enqueue markers {{.Accountability.Queued}} · pending {{.Accountability.Pending}} · receiver accepted {{.Accountability.Accepted}} · terminal failed {{.Accountability.Failed}} · unavailable/invalid {{.Accountability.Unavailable}}</p>{{range .Accountability.Notices}}<p>Case #{{.CaseID}}{{if .CaseClosed}} (closed){{end}} · {{.Milestone}} · queued {{.QueuedAt}} · {{.Delivery}} · administrator acknowledged {{.Acknowledged}} · <a href="/lab/delivery-archive-report?id={{.NotificationID | urlquery}}">Delivery audit</a></p>{{else}}<p>No retained notice markers.</p>{{end}}</section><section><table><tr><th>Case / incident</th><th>Priority / owner</th><th>Current requirements</th><th>Next review</th></tr>{{range .Rows}}<tr><td><a href="/lab/diagnostic-dossier-report/{{.ID}}">Case #{{.ID}}</a> rev {{.Revision}}<p>Incident #{{.IncidentID}} · {{.Component}}</p></td><td>P{{.Priority}} · {{if .Owner}}{{.Owner}}{{else}}Unassigned{{end}}<p>Overdue {{.Overdue}} · ownership accepted {{.Responsibility.OwnerAccepted}} · unacknowledged notices {{.Responsibility.Unacknowledged}}</p></td><td>{{range .Requirements}}<p>{{.Kind}} · {{.Status}}<br>Due {{.DueAt}}{{if .EscalatedAt}}<br>Escalation recorded {{.EscalatedAt}}{{end}}{{if .NoticeQueuedAt}}<br>Notice queued {{.NoticeQueuedAt}}{{end}}</p>{{end}}</td><td>{{.NextCheck}}</td></tr>{{else}}<tr><td colspan="4">No retained active linked cases. This does not establish absence of incidents.</td></tr>{{end}}</table></section></main></html>`))
func(a *app)caseQueuePage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readCaseQueue(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = caseQueueTemplate.Execute(w,v)}}

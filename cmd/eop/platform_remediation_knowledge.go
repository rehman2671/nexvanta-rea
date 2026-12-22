package main

import (
 "html/template"
 "net/http"
 "time"

 "eop.local/s1lab/internal/remediationknowledge"
 "eop.local/s1lab/internal/selfhealth"
)

type RemediationKnowledgeReport struct{
 AsOf time.Time `json:"as_of"`
 Workers remediationknowledge.WorkerReport `json:"worker_recovery"`
 Maintenance remediationknowledge.TaskReport `json:"maintenance"`
 WorkerEvicted uint64 `json:"worker_evicted"`
 TaskEvicted uint64 `json:"task_evicted"`
 Circuit RecoveryCircuit `json:"current_safety_circuit"`
 Limitation string `json:"limitation"`
}
// Caller holds the store lock. Each ledger is independently validated;
// corruption in one source does not hide valid evidence from the other.
func makeRemediationKnowledge(s State,risk selfhealth.RiskReport)RemediationKnowledgeReport{
 now:=risk.AsOf
 workerValid:=validRecoveryLedger(s.WorkerRecovery,now)
 workers:=[]remediationknowledge.Worker{}
 if workerValid{for _,r:=range s.WorkerRecovery.Records{workers=append(workers,remediationknowledge.Worker{ID:r.ID,Outcome:r.Status})}}
 _,err:=selfhealth.PreventiveRows(s.PlatformPreventive,risk)
 tasks:=[]remediationknowledge.Task{}
 if err==nil{for _,group:=range [][]selfhealth.PreventiveTask{s.PlatformPreventive.Active,s.PlatformPreventive.History}{for _,t:=range group{
  v:=remediationknowledge.Task{ID:t.ID,Component:t.Component,Rule:t.Rule,Opened:t.OpenedAt,Closed:t.ClosedAt}
  for _,attempt:=range t.Attempts{v.Attempts=append(v.Attempts,attempt.Outcome)}
  tasks=append(tasks,v)
 }}}
 return RemediationKnowledgeReport{now,remediationknowledge.Workers(workers,workerValid),remediationknowledge.Tasks(tasks,err==nil,now),s.WorkerRecovery.Evicted,s.PlatformPreventive.Evicted,buildRecoveryCircuit(s.WorkerRecovery,now),"Bounded retained observations only; eviction and legacy closures limit coverage. Seven-day recurrence matches the same component and risk rule to an earlier evidence-qualified closure, not a proven repeated root cause. Attempt ordinal cohorts differ; do not rank procedures or infer success probabilities. Selected playbook attribution, when recorded, is available in the playbook report; actual performance of its checks is not independently verified. Worker progress is not receiver acceptance. This report neither grants approval nor executes remediation."}
}
func(a *app)readRemediationKnowledge(w http.ResponseWriter,r *http.Request)(RemediationKnowledgeReport,bool){
 if !a.admin(w,r){return RemediationKnowledgeReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 return makeRemediationKnowledge(a.s.s,a.s.health.Risk(time.Now().UTC())),true
}
func(a *app)getRemediationKnowledge(w http.ResponseWriter,r *http.Request){if v,ok:=a.readRemediationKnowledge(w,r);ok{jsonOut(w,200,v)}}
var remediationKnowledgeTemplate=template.Must(template.New("remediation-knowledge").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Remediation knowledge</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337}main{max-width:1100px;margin:auto;padding:24px}section{background:white;border:1px solid #dae1e9;border-radius:8px;padding:16px;margin:16px 0;overflow:auto}table{border-collapse:collapse;width:100%}td,th{padding:.6rem;text-align:left;border-bottom:1px solid #ddd}a{color:#195c9c}</style><main><nav><a href="/lab/platform-command-report">Command center</a> · <a href="/lab/platform-remediation-report">Remediation safety</a> · <a href="/lab/platform-preventive-report">Maintenance</a> · <a href="/lab/platform-remediation-knowledge">JSON</a> · <a href="/lab/platform-playbooks-report">Diagnostic playbooks</a> · <a href="/lab/platform-problems-report">Problem management</a><h1>Remediation knowledge and retained patterns</h1><p>{{.AsOf}}</p><p>{{.Limitation}}</p><section><h2>Worker recovery observations</h2><p>{{.Workers.Status}} · Circuit {{.Circuit.Status}} · Retained {{.Workers.Retained}} · Evicted {{.WorkerEvicted}}</p><p>Progress {{.Workers.Progress}} · Stopped again {{.Workers.Stopped}} · Timeout {{.Workers.Timeout}} · Process change unverified {{.Workers.Unverified}} · Pending {{.Workers.Pending}}</p>{{range .Workers.Recommendations}}<p>{{.}}</p>{{else}}<p>No qualifying retained pattern recommendation.</p>{{end}}</section><section><h2>Maintenance observations</h2><p>{{.Maintenance.Status}} · Evicted tasks {{.TaskEvicted}}</p>{{range .Maintenance.Groups}}<article><h3>{{.Component}} · {{.Rule}}</h3><p>Retained tasks {{.Tasks}} · Active {{.Active}} · Legacy closures without attempt evidence {{.LegacyClosures}}</p><table><tr><th>Attempt ordinal</th><th>Assessed</th><th>Risk persists</th><th>Baseline restored</th></tr>{{range .Attempts}}<tr><td>{{.Ordinal}}</td><td>{{.Assessed}}</td><td>{{.Persistent}}</td><td>{{.Restored}}</td></tr>{{end}}</table>{{range .Recurrences}}<p>Task #{{.TaskID}} after task #{{.PriorTaskID}} · observed gap {{.GapSeconds}} seconds</p>{{end}}{{range .Recommendations}}<p>{{.}}</p>{{end}}</article>{{else}}<p>No valid retained maintenance groups.</p>{{end}}</section></main></html>`))
func(a *app)remediationKnowledgePage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readRemediationKnowledge(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = remediationKnowledgeTemplate.Execute(w,v)}}

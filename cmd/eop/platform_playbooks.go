package main

import (
 "html/template"
 "net/http"
 "time"

 "eop.local/s1lab/internal/selfhealth"
)
func(a *app)proposePlaybookAction(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 var in selfhealth.PlaybookProposalRequest;if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 next,p,err:=selfhealth.CreatePlaybookProposal(a.s.s.PlatformActions,a.s.s.PlatformPreventive,in,a.s.health.Risk(time.Now().UTC()))
 if err!=nil{fail(w,409,"playbook proposal rejected");return}
 state:=clone(a.s.s);state.PlatformActions=next
 if err=a.s.saveRaw(state);err!=nil{fail(w,503,"action persistence unavailable");return}
 jsonOut(w,201,p)
}
func(a *app)readPlaybooks(w http.ResponseWriter,r *http.Request)(selfhealth.PlaybookReport,bool){
 if !a.admin(w,r){return selfhealth.PlaybookReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 return selfhealth.BuildPlaybookReport(a.s.s.PlatformActions,a.s.s.PlatformPreventive,a.s.health.Risk(time.Now().UTC())),true
}
func(a *app)getPlaybooks(w http.ResponseWriter,r *http.Request){if v,ok:=a.readPlaybooks(w,r);ok{jsonOut(w,200,v)}}
var diagnosticPlaybooksTemplate=template.Must(template.New("diagnostic-playbooks").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Diagnostic playbooks</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337}main{max-width:1100px;margin:auto;padding:24px}section{background:white;border:1px solid #dae1e9;border-radius:8px;padding:16px;margin:16px 0;overflow:auto}td,th{padding:.6rem;border-bottom:1px solid #ddd;text-align:left}table{border-collapse:collapse;width:100%}a{color:#195c9c}</style><main><nav><a href="/lab/platform-command-report">Command center</a> · <a href="/lab/platform-actions-report">Governance</a> · <a href="/lab/platform-remediation-knowledge-report">Knowledge</a> · <a href="/lab/platform-playbooks">JSON</a></nav><h1>Diagnostic knowledge base and playbooks</h1><p>{{.AsOf}} · {{.Status}}</p><p>{{.Limitation}}</p><section><h2>Active task suggestions</h2>{{range .Tasks}}<p>Task #{{.TaskID}} rev {{.Revision}} · {{.Component}} · {{.Rule}} · {{.Stage}} · {{.Reassessment}}<br>Suggested {{.SuggestedPlaybook}}</p>{{else}}<p>No available active task suggestions.</p>{{end}}<p>Record a selected playbook using the authenticated proposal API; normal approval and apply are still required.</p></section><section><h2>Versioned playbook catalog</h2>{{range .Catalog}}<article><h3>{{.Title}}</h3><p>{{.ID}} · {{.Component}}</p><ol>{{range .Checks}}<li>{{.}}</li>{{end}}</ol><p>Retained attributed observations: assessed {{.Assessed}} · risk persists {{.Persistent}} · baseline restored {{.Restored}} · awaiting {{.Awaiting}}</p></article>{{end}}</section><section><h2>Exact retained evidence links</h2><p>Unclassified {{.Unclassified}} · Legacy closures {{.LegacyClosures}} · Evicted proposals {{.ActionEvicted}} · Evicted tasks {{.TaskEvicted}}</p><table><tr><th>Task / attempt</th><th>Proposal / selection</th><th>Attribution / observed outcome</th></tr>{{range .Evidence}}<tr><td>#{{.TaskID}} / {{.AttemptOrdinal}}</td><td>{{if .ProposalID}}#{{.ProposalID}} · {{.PlaybookID}}{{else}}Unavailable{{end}}</td><td>{{.Attribution}} · {{.Outcome}}</td></tr>{{else}}<tr><td colspan="3">No valid retained attempt links.</td></tr>{{end}}</table></section></main></html>`))
func(a *app)playbooksPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readPlaybooks(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = diagnosticPlaybooksTemplate.Execute(w,v)}}

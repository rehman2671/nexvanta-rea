package main

import (
 "html/template"
 "net/http"
 "strconv"
 "time"

 "eop.local/s1lab/internal/selfhealth"
)
type PlatformActionReport struct{
 AsOf time.Time `json:"as_of"`
 Active []selfhealth.ActionProposal `json:"active"`
 History []selfhealth.ActionProposal `json:"history"`
 Evicted uint64 `json:"evicted"`
 Limitation string `json:"limitation"`
}
func(a *app)readPlatformActions(w http.ResponseWriter,r *http.Request)(PlatformActionReport,bool){
 if !a.admin(w,r){return PlatformActionReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 now:=time.Now().UTC();l:=a.s.s.PlatformActions
 if !selfhealth.ValidateActionLedger(l,now){fail(w,503,"action ledger unavailable");return PlatformActionReport{},false}
 return PlatformActionReport{now,append([]selfhealth.ActionProposal{},l.Active...),append([]selfhealth.ActionProposal{},l.History...),l.Evicted,"Shared lab-admin identity; explicit approval step, not independent two-person approval. Apply records a reported maintenance action or an evidence-gated task closure only. No OS command execution or verified repair. Proposals expire 15 minutes after creation; cancel expired entries to free capacity. Retained audit is bounded, not tamper-proof."},true
}
func(a *app)getPlatformActions(w http.ResponseWriter,r *http.Request){if v,ok:=a.readPlatformActions(w,r);ok{jsonOut(w,200,v)}}
func(a *app)actionAdmin(w http.ResponseWriter,r *http.Request)bool{
 if !a.admin(w,r){return false}
 if r.Header.Get("Origin")!=""||r.Header.Get("Sec-Fetch-Site")!=""{fail(w,403,"browser mutation not supported");return false};return true
}
func(a *app)proposePlatformAction(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 var in selfhealth.ProposalRequest;if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 next,p,err:=selfhealth.CreateProposal(a.s.s.PlatformActions,a.s.s.PlatformPreventive,in,a.s.health.Risk(time.Now().UTC()))
 if err!=nil{fail(w,409,"proposal rejected");return}
 state:=clone(a.s.s);state.PlatformActions=next
 if err=a.s.saveRaw(state);err!=nil{fail(w,503,"action persistence unavailable");return}
 jsonOut(w,201,p)
}
func(a *app)advancePlatformAction(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 id,err:=strconv.ParseUint(r.PathValue("id"),10,64);if err!=nil||id==0||strconv.FormatUint(id,10)!=r.PathValue("id"){fail(w,400,"invalid proposal id");return}
 var in selfhealth.ProposalTransition;if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 next,t,p,err:=selfhealth.AdvanceProposal(a.s.s.PlatformActions,a.s.s.PlatformPreventive,id,in,a.s.health.Risk(time.Now().UTC()))
 if err!=nil{fail(w,409,"proposal transition rejected");return}
 state:=clone(a.s.s);state.PlatformActions=next;state.PlatformPreventive=t
 if err=a.s.saveRaw(state);err!=nil{fail(w,503,"action persistence unavailable");return}
 jsonOut(w,200,p)
}
var platformActionsTemplate=template.Must(template.New("platform-actions").Funcs(template.FuncMap{"expires":func(t time.Time)time.Time{return t.Add(selfhealth.ApprovalTTL)}}).Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Platform action governance</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337}main{max-width:1100px;margin:auto;padding:24px}section{background:white;padding:16px;border:1px solid #dae1e9;border-radius:8px;margin:16px 0;overflow:auto}td,th{padding:.6rem;border-bottom:1px solid #ddd;text-align:left}table{border-collapse:collapse;width:100%}a{color:#195c9c}</style><main><nav><a href="/lab/platform-command-report">Command center</a> · <a href="/lab/platform-preventive-report">Maintenance</a> · <a href="/lab/platform-actions">JSON</a> · <a href="/lab/platform-playbooks-report">Diagnostic playbooks</a></nav><h1>Platform action governance</h1><p>{{.AsOf}}</p><p>{{.Limitation}}</p><section><h2>Active proposals</h2><table><tr><th>Proposal / revision</th><th>Task / revision</th><th>Action</th><th>Status / expiry</th></tr>{{range .Active}}<tr><td>#{{.ID}} / {{.Revision}}</td><td>#{{.TaskID}} / {{.TaskRevision}}</td><td>{{.Action}}{{if .PlaybookID}}<br>{{.PlaybookID}}{{end}}</td><td>{{.Status}}{{if not ($.AsOf.Before (expires .CreatedAt))}} · Expired; cancel required{{end}}<br>{{expires .CreatedAt}}</td></tr>{{else}}<tr><td colspan="4">No active proposals.</td></tr>{{end}}</table></section><section><h2>Retained action audit</h2><p>Evicted {{.Evicted}}</p>{{range .History}}<p>#{{.ID}} · Task #{{.TaskID}} · {{.Action}} · {{.Status}}{{if .PlaybookID}} · {{.PlaybookID}}{{end}}<br>Proposed {{.CreatedAt}} · Approved {{.ApprovedAt}} · Finished {{.FinishedAt}} · Applied task revision {{.AppliedTaskRevision}}</p>{{else}}<p>No retained terminal proposals.</p>{{end}}</section></main></html>`))
func(a *app)platformActionsPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readPlatformActions(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = platformActionsTemplate.Execute(w,v)}}

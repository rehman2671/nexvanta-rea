package main

import (
 "html/template"
 "net/http"
 "strconv"
 "time"

 "eop.local/s1lab/internal/selfhealth"
)
func scanPlatformPreventive(s *store)error{
 s.mu.Lock();defer s.mu.Unlock()
 now:=time.Now().UTC();s.preventiveScanAt=now;s.preventiveScanStatus="scan_failed"
 next,changed,err:=selfhealth.OpenPreventive(s.s.PlatformPreventive,s.health.Risk(now))
 if err!=nil{return err}
 state:=clone(s.s);state.PlatformPreventive=next
 state,queued,blocked:=queuePlatformPreventiveEscalations(state,now)
 if changed||queued{if err=s.saveRaw(state);err!=nil{return err}}
 s.preventiveScanStatus="completed";if blocked{s.preventiveScanStatus="escalation_blocked"};return nil
}
type PlatformPreventiveReport struct{
 AsOf time.Time `json:"as_of"`
 ScanStatus string `json:"scan_status"`
 LastScanAt *time.Time `json:"last_scan_at,omitempty"`
 Active []selfhealth.PreventiveRow `json:"active"`
 History []selfhealth.PreventiveTask `json:"history"`
 Evicted uint64 `json:"evicted"`
 Effectiveness []selfhealth.PreventiveEffectiveness `json:"effectiveness"`
 Limitation string `json:"limitation"`
}
func(a *app)readPlatformPreventive(w http.ResponseWriter,r *http.Request)(PlatformPreventiveReport,bool){
 if !a.admin(w,r){return PlatformPreventiveReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 now:=time.Now().UTC();l:=a.s.s.PlatformPreventive
 rows,err:=selfhealth.PreventiveRows(l,a.s.health.Risk(now));if err!=nil{fail(w,503,"preventive ledger unavailable");return PlatformPreventiveReport{},false}
 v:=PlatformPreventiveReport{AsOf:now,ScanStatus:a.s.preventiveScanStatus,Active:rows,History:append([]selfhealth.PreventiveTask(nil),l.History...),Evicted:l.Evicted,Effectiveness:selfhealth.PreventiveEffectivenessReport(l),Limitation:"Provisional preventive investigation tasks, not proven faults. One task per component/risk. Assignee is a lab administrator-selected label, not an authenticated account. Reassessment uses completed observation windows after the recorded action; baseline restoration is not proof of causation or repair. A 24-hour overdue task queues one historical escalation via the existing lab outbox when capacity permits. Queue acceptance is not receiver delivery or human acknowledgment. At most three action cycles; retained effectiveness observations are not all-time rates or proof of repair. No automatic repair or close."}
 if a.s.preventiveScanAt.IsZero(){v.ScanStatus="not_observed"}else{stamp:=a.s.preventiveScanAt;v.LastScanAt=&stamp;if now.Before(stamp){v.ScanStatus="clock_conflict"}else if now.Sub(stamp)>3*selfhealth.IncidentInterval{v.ScanStatus="stale"}}
 return v,true
}
func(a *app)getPlatformPreventive(w http.ResponseWriter,r *http.Request){if v,ok:=a.readPlatformPreventive(w,r);ok{jsonOut(w,200,v)}}
func(a *app)changePlatformPreventive(w http.ResponseWriter,r *http.Request){
 if !a.admin(w,r){return}
 if r.Header.Get("Origin")!=""||r.Header.Get("Sec-Fetch-Site")!=""{fail(w,403,"browser mutation not supported");return}
 id,err:=strconv.ParseUint(r.PathValue("id"),10,64);if err!=nil||id==0||strconv.FormatUint(id,10)!=r.PathValue("id"){fail(w,400,"invalid task id");return}
 var in selfhealth.PreventiveAction;if !decode(w,r,&in){return}
 if in.Action!="assign"{fail(w,409,"approved action proposal required");return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 next,err:=selfhealth.ApplyPreventive(a.s.s.PlatformPreventive,id,in,a.s.health.Risk(time.Now().UTC()))
 if err!=nil{fail(w,409,"preventive workflow rejected");return}
 state:=clone(a.s.s);state.PlatformPreventive=next
 if err=a.s.saveRaw(state);err!=nil{fail(w,503,"preventive persistence unavailable");return}
 jsonOut(w,200,map[string]any{"id":id,"revision":in.ExpectedRevision+1,"action":in.Action})
}
var preventiveTemplate=template.Must(template.New("platform-preventive").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Platform preventive maintenance</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337}main{max-width:1100px;margin:auto;padding:24px}section{background:white;padding:16px;border:1px solid #dae1e9;border-radius:8px;margin:16px 0;overflow:auto}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.6rem;border-bottom:1px solid #ddd}a{color:#195c9c}</style><main><nav><a href="/lab/platform-risk-report">Preventive risk</a> · <a href="/lab/platform-incidents-report">Incidents</a> · <a href="/lab/platform-preventive">JSON</a> · <a href="/lab/platform-actions-report">Action governance</a> · <a href="/lab/platform-remediation-knowledge-report">Remediation knowledge</a></nav><h1>Platform preventive maintenance</h1><p>{{.AsOf}} · Scan {{.ScanStatus}} · {{if .LastScanAt}}{{.LastScanAt}}{{else}}Not observed{{end}}</p><p>{{.Limitation}}</p><section><h2>Open tasks ({{len .Active}})</h2><table><tr><th>Task</th><th>Stage / assignee</th><th>Opening baseline / recent</th><th>Reassessment</th></tr>{{range .Active}}<tr><td>#{{.ID}} rev {{.Revision}}<br>{{.Component}} · {{.Rule}}<br>{{.OpenedAt}}</td><td>{{.Stage}} · {{.Assignee}}</td><td>{{printf "%.3f" .Baseline}} / {{printf "%.3f" .Recent}}<br>Latency: ms; failure frequency: fraction</td><td>{{.Reassessment}} · Assessed attempts {{len .Attempts}}{{if .EscalatedAt}}<br>Escalation queued {{.EscalatedAt}}{{end}}{{range .Attempts}}<br>{{.AssessedAt}} · {{.Outcome}} · {{printf "%.3f" .Recent}}{{end}}{{if .Overdue}}<br>Overdue — review required{{end}}</td></tr>{{else}}<tr><td colspan="4">No retained open tasks.</td></tr>{{end}}</table></section><section><h2>Retained effectiveness and recurrence</h2>{{range .Effectiveness}}<p>{{.Component}} · {{.Rule}} · Tasks {{.RetainedTasks}} · Assessed {{.AssessedAttempts}} · Persistent {{.PersistentRiskAttempts}} · Baseline restored {{.BaselineRestoredAttempts}} · Legacy closures {{.LegacyClosures}}</p>{{else}}<p>No retained evidence.</p>{{end}}</section><section><h2>Closed tasks</h2><p>Evicted {{.Evicted}}</p>{{range .History}}<p>#{{.ID}} · {{.Component}} · {{.Rule}} · {{.Assignee}} · {{.ClosedAt}}{{range .Attempts}}<br>{{.AssessedAt}} · {{.Outcome}} · {{printf "%.3f" .Recent}}{{end}}</p>{{else}}<p>No retained closed tasks.</p>{{end}}</section></main></html>`))
func(a *app)platformPreventivePage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readPlatformPreventive(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = preventiveTemplate.Execute(w,v)}}

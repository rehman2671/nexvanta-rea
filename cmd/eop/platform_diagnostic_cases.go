package main

import (
 "html/template"
 "net/http"
 "time"

 "eop.local/s1lab/internal/diagnosticsession"
 "eop.local/s1lab/internal/selfhealth"
)

type DiagnosticCaseAttach struct{
 ExpectedRevision uint64 `json:"expected_revision"`
 IncidentID uint64 `json:"incident_id"`
 TaskID uint64 `json:"task_id"`
}
func caseIncident(l selfhealth.Ledger,id uint64)*selfhealth.Incident{
 for _,group:=range [][]selfhealth.Incident{l.Active,l.History}{for _,v:=range group{if v.ID==id{return &v}}};return nil
}
func caseTask(l selfhealth.PreventiveLedger,id uint64)*selfhealth.PreventiveTask{
 for _,group:=range [][]selfhealth.PreventiveTask{l.Active,l.History}{for _,v:=range group{if v.ID==id{return &v}}};return nil
}
func makeCaseLink(s State,in DiagnosticCaseAttach,r selfhealth.RiskReport)(diagnosticsession.CaseLink,bool){
 now:=r.AsOf
 if selfhealth.ValidateIncidentLedger(s.PlatformIncidents,now)!=nil{return diagnosticsession.CaseLink{},false}
 i:=caseIncident(s.PlatformIncidents,in.IncidentID);if i==nil{return diagnosticsession.CaseLink{},false}
 link:=diagnosticsession.CaseLink{IncidentID:i.ID,Component:i.Component,IncidentRule:i.Rule,IncidentOpenedAt:i.OpenedAt,LinkedAt:now}
 if in.TaskID!=0{
  if _,err:=selfhealth.PreventiveRows(s.PlatformPreventive,r);err!=nil{return diagnosticsession.CaseLink{},false}
  t:=caseTask(s.PlatformPreventive,in.TaskID)
  if t==nil||t.Component!=i.Component{return diagnosticsession.CaseLink{},false}
  link.TaskID=t.ID;link.TaskRule=t.Rule;stamp:=t.OpenedAt;link.TaskOpenedAt=&stamp
 }
 return link,true
}
func(a *app)attachDiagnosticCase(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 id,ok:=sessionID(r);if !ok{fail(w,400,"invalid session id");return}
 var in DiagnosticCaseAttach;if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 risk:=a.s.health.Risk(time.Now().UTC());link,ok:=makeCaseLink(a.s.s,in,risk)
 if !ok{fail(w,409,"case source unavailable or mismatched");return}
 next,v,err:=diagnosticsession.AttachCase(a.s.s.DiagnosticSessions,id,in.ExpectedRevision,link,risk.AsOf)
 if err!=nil{fail(w,409,"case link rejected");return}
 state:=clone(a.s.s);state.DiagnosticSessions=next
 if err=a.s.saveRaw(state);err!=nil{fail(w,503,"case persistence unavailable");return}
 jsonOut(w,200,v)
}
func(a *app)assessDiagnosticCase(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 id,ok:=sessionID(r);if !ok{fail(w,400,"invalid session id");return}
 var in diagnosticsession.AssessmentRequest;if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 next,v,err:=diagnosticsession.RecordAssessment(a.s.s.DiagnosticSessions,id,in,time.Now().UTC())
 if err!=nil{fail(w,409,"assessment rejected; capture post-link evidence first");return}
 state:=clone(a.s.s);state.DiagnosticSessions=next
 if err=a.s.saveRaw(state);err!=nil{fail(w,503,"case persistence unavailable");return}
 jsonOut(w,200,v)
}
type DossierAssessment struct{
 diagnosticsession.Assessment
 CaptureStatus string `json:"capture_status"`
}
type DiagnosticDossier struct{
 AsOf time.Time `json:"as_of"`
 Session diagnosticsession.Session `json:"session"`
 Comparison diagnosticsession.Comparison `json:"comparison"`
 Review diagnosticsession.CaseReview `json:"case_review"`
 IncidentStatus string `json:"incident_status"`
 RecoveredAt *time.Time `json:"incident_recovered_at,omitempty"`
 TaskStatus string `json:"task_status"`
 Task *selfhealth.PreventiveTask `json:"retained_task,omitempty"`
 ActionStatus string `json:"action_history_status"`
 Actions []selfhealth.ActionProposal `json:"retained_actions"`
 Assessments []DossierAssessment `json:"assessment_evidence"`
 Milestones []diagnosticsession.Milestone `json:"milestones"`
 IncidentEvicted uint64 `json:"incident_history_evicted"`
 TaskEvicted uint64 `json:"task_history_evicted"`
 ActionEvicted uint64 `json:"action_history_evicted"`
 Limitation string `json:"limitation"`
}
func makeDiagnosticDossier(s State,v diagnosticsession.Session,r selfhealth.RiskReport)DiagnosticDossier{
 link:=v.Case.Link
 out:=DiagnosticDossier{AsOf:r.AsOf,Session:v,Comparison:diagnosticsession.Compare(v),IncidentStatus:"not_retained",TaskStatus:"not_linked",ActionStatus:"not_linked",Actions:[]selfhealth.ActionProposal{},Assessments:[]DossierAssessment{},Limitation:"Operator-selected associations, not proof of causation. Linked identity is retained even if source history is evicted. Assessments are administrator assertions bound to a capture, not verified root causes. Current source status may differ from historical captures. Session closure does not close incidents, maintenance or governance actions. Milestones show retained recorded events, may describe the same transition from different sources, and are not a complete chronology or proof of actual onset. Eviction counts are global ledger coverage, not missing case-specific counts. No external dispatch. Do not record secrets in notes or rationale."}
 if selfhealth.ValidateIncidentLedger(s.PlatformIncidents,r.AsOf)!=nil{out.IncidentStatus="invalid_source"}else if i:=caseIncident(s.PlatformIncidents,link.IncidentID);i!=nil{
  if i.Component!=link.Component||i.Rule!=link.IncidentRule||!i.OpenedAt.Equal(link.IncidentOpenedAt){out.IncidentStatus="identity_conflict"}else if i.RecoveredAt!=nil{out.IncidentStatus="observed_recovery";out.RecoveredAt=i.RecoveredAt}else{out.IncidentStatus="retained_active"}
 }
 if link.TaskID!=0{
  out.TaskStatus="not_retained";out.ActionStatus="task_identity_unavailable"
  if _,err:=selfhealth.PreventiveRows(s.PlatformPreventive,r);err!=nil{out.TaskStatus="invalid_source"}else if t:=caseTask(s.PlatformPreventive,link.TaskID);t!=nil{
   if t.Component!=link.Component||t.Rule!=link.TaskRule||!t.OpenedAt.Equal(*link.TaskOpenedAt){out.TaskStatus="identity_conflict"}else{
    out.TaskStatus=t.Stage;out.Task=t
    if !selfhealth.ValidateActionLedger(s.PlatformActions,r.AsOf){out.ActionStatus="invalid_source"}else{
     out.ActionStatus="retained_review"
     for _,group:=range [][]selfhealth.ActionProposal{s.PlatformActions.Active,s.PlatformActions.History}{for _,p:=range group{if p.TaskID==t.ID&&p.CreatedAt.After(t.OpenedAt){out.Actions=append(out.Actions,p)}}}
    }
   }
  }
 }
 out.IncidentEvicted=s.PlatformIncidents.Evicted;out.TaskEvicted=s.PlatformPreventive.Evicted;out.ActionEvicted=s.PlatformActions.Evicted
 out.Review=diagnosticsession.ReviewCase(v,r.AsOf)
 out.Milestones=diagnosticsession.SessionMilestones(v)
 add:=func(at time.Time,source,kind string,id uint64,detail string){out.Milestones=append(out.Milestones,diagnosticsession.Milestone{At:at,Source:source,Kind:kind,ID:id,Detail:detail})}
 for _,o:=range v.Case.Owners{add(o.At,"administrator","case_owner_assigned",v.ID,o.Owner)}
 for _,e:=range v.Case.Escalations{add(e.At,"administrator","case_escalation_recorded",v.ID,e.Milestone)}
 for _,n:=range v.Case.Notices{add(n.QueuedAt,"notification_outbox","case_notice_queued",v.ID,n.Milestone)}
 for _,e:=range v.Case.Responsibility{add(e.At,"administrator",e.Kind,v.ID,e.Label)}
 if v.Case.Closure!=nil{add(v.Case.Closure.ReviewedAt,"closure_review","observed_recovery_reviewed",v.ID,"not proof of repair")}
 add(link.IncidentOpenedAt,"linked_identity","incident_detected",link.IncidentID,link.IncidentRule)
 if out.RecoveredAt!=nil{add(*out.RecoveredAt,"incident_ledger","recovery_observed",link.IncidentID,"")}
 if link.TaskOpenedAt!=nil{add(*link.TaskOpenedAt,"linked_identity","maintenance_opened",link.TaskID,link.TaskRule)}
 if t:=out.Task;t!=nil{
  for _,attempt:=range t.Attempts{add(attempt.ActionAt,"maintenance_ledger","action_recorded",t.ID,"");add(attempt.AssessedAt,"maintenance_ledger","attempt_assessed",t.ID,attempt.Outcome)}
  if t.ActionAt!=nil&&t.Stage=="awaiting_reassessment"{add(*t.ActionAt,"maintenance_ledger","action_recorded",t.ID,"awaiting_reassessment")}
  if t.ClosedAt!=nil{add(*t.ClosedAt,"maintenance_ledger","task_closed",t.ID,"")}
  if t.EscalatedAt!=nil{add(*t.EscalatedAt,"maintenance_ledger","escalation_queued",t.ID,"")}
 }
 for _,p:=range out.Actions{
  add(p.CreatedAt,"governance_audit","proposal_created",p.ID,p.Action)
  if p.ApprovedAt!=nil{add(*p.ApprovedAt,"governance_audit","proposal_approved",p.ID,p.Action)}
  if p.FinishedAt!=nil{add(*p.FinishedAt,"governance_audit","proposal_terminal",p.ID,p.Status)}
 }
 out.Milestones=diagnosticsession.OrderMilestones(out.Milestones)
 for _,a:=range v.Case.Assessments{
  d:=DossierAssessment{Assessment:a,CaptureStatus:"not_retained"}
  for _,c:=range v.Captures{if c.At.Equal(a.CaptureAt){d.CaptureStatus="retained";break}}
  out.Assessments=append(out.Assessments,d)
 }
 return out
}
func(a *app)readDiagnosticDossier(w http.ResponseWriter,r *http.Request)(DiagnosticDossier,bool){
 if !a.admin(w,r){return DiagnosticDossier{},false}
 id,ok:=sessionID(r);if !ok{fail(w,400,"invalid session id");return DiagnosticDossier{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 risk:=a.s.health.Risk(time.Now().UTC())
 if !diagnosticsession.Validate(a.s.s.DiagnosticSessions,risk.AsOf){fail(w,503,"invalid session ledger");return DiagnosticDossier{},false}
 for _,v:=range a.s.s.DiagnosticSessions.Sessions{if v.ID==id&&v.Case!=nil{return makeDiagnosticDossier(a.s.s,v,risk),true}}
 fail(w,404,"case not found");return DiagnosticDossier{},false
}
func(a *app)getDiagnosticDossier(w http.ResponseWriter,r *http.Request){if v,ok:=a.readDiagnosticDossier(w,r);ok{jsonOut(w,200,v)}}
var diagnosticDossierTemplate=template.Must(template.New("dossier").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Diagnostic case dossier</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337}main{max-width:1100px;margin:auto;padding:24px}section{background:white;padding:16px;margin:16px 0;border:1px solid #dae1e9;overflow-wrap:anywhere}a{color:#195c9c}</style><main><nav><a href="/lab/diagnostic-session-report/{{.Session.ID}}">Evidence captures and notes</a> · <a href="/lab/diagnostic-sessions/{{.Session.ID}}/dossier">JSON dossier</a></nav><h1>Diagnostic case #{{.Session.ID}}</h1><p>{{.AsOf}} · {{.Session.Scope}} · revision {{.Session.Revision}} · {{if .Session.ClosedAt}}closed{{else}}active{{end}}</p><p>{{.Limitation}}</p><section><h2>Investigation milestones</h2><p>Session opened {{.Session.CreatedAt}}</p><p>Incident #{{.Session.Case.Link.IncidentID}} · {{.Session.Case.Link.Component}} · {{.Session.Case.Link.IncidentRule}} · detected {{.Session.Case.Link.IncidentOpenedAt}}</p><p>Linked {{.Session.Case.Link.LinkedAt}} · current incident status {{.IncidentStatus}} {{.RecoveredAt}}</p>{{if .Session.Case.Link.TaskID}}<p>Maintenance #{{.Session.Case.Link.TaskID}} · {{.Session.Case.Link.TaskRule}} · {{.TaskStatus}}</p>{{end}}{{if .Session.ClosedAt}}<p>Session closed {{.Session.ClosedAt}}</p>{{end}}</section><section><h2>Responsibility and closure</h2><p>Current ownership accepted: {{.Review.Responsibility.OwnerAccepted}} · unacknowledged notices {{.Review.Responsibility.Unacknowledged}}</p>{{if .Session.Case.Closure}}<p>Observed recovery reviewed at {{.Session.Case.Closure.ReviewedAt}} · incident recovery {{.Session.Case.Closure.RecoveredAt}} · assessed capture {{.Session.Case.Closure.CaptureAt}}. Historical observation only; not proof of repair.</p>{{else}}{{if .Session.ClosedAt}}<p>Administrative closure without recovery review.</p>{{else}}<p>Open case; reviewed-close requires fresh source observations, post-recovery assessed capture and recorded responsibility. <a href="/lab/diagnostic-sessions/{{.Session.ID}}/closure-review">Read-only closure preflight (JSON)</a>.</p>{{end}}{{end}}<p>Acceptance and acknowledgment are administrator assertions, not verified owner identity or receiver delivery.</p></section><section><h2>Case review requirements</h2><p>Priority {{.Review.Priority}} · owner {{.Review.Owner}} · overdue {{.Review.Overdue}}</p><p>{{.Review.NextCheck}}</p>{{range .Review.Requirements}}<p>{{.Kind}} · {{.Status}} · due {{.DueAt}}{{if .EscalatedAt}} · escalation recorded {{.EscalatedAt}}{{end}}{{if .NoticeQueuedAt}} · notice queued {{.NoticeQueuedAt}}{{end}}</p>{{end}}<p><a href="/lab/diagnostic-case-queue-report">Investigation review queue</a> · recorded escalation is not notification delivery.</p></section><section><h2>Chronological retained milestones</h2><p>Global ledger evictions: incidents {{.IncidentEvicted}} · tasks {{.TaskEvicted}} · actions {{.ActionEvicted}}</p>{{range .Milestones}}<p>{{.At}} · {{.Source}} · {{.Kind}} · #{{.ID}} · {{.Detail}}</p>{{end}}</section><section><h2>Administrator root-cause assessments</h2>{{range .Assessments}}<p>{{.At}} · {{.Classification}} · {{.Rationale}}<br>Evidence capture {{.CaptureAt}} · {{.CaptureStatus}}</p>{{else}}<p>No recorded assessment; root cause unknown.</p>{{end}}</section><section><h2>Maintenance and action audit</h2><p>{{.TaskStatus}} · {{.ActionStatus}}</p>{{with .Task}}<p>Task revision {{.Revision}} · {{.Stage}} · assessed attempts {{len .Attempts}}</p>{{end}}{{range .Actions}}<p>Proposal #{{.ID}} · {{.Action}} · {{.Status}} · {{.PlaybookID}} · {{.CreatedAt}}</p>{{else}}<p>No qualifying retained action records.</p>{{end}}</section><section><h2>Evidence continuity</h2><p>Retained captures {{len .Session.Captures}} · notes {{len .Session.Notes}} · evicted captures {{.Session.CaptureEvicted}}</p><p>{{.Comparison.Status}} · Added {{len .Comparison.Added}} · Removed {{len .Comparison.Removed}} · unchanged {{.Comparison.Unchanged}}</p><p>{{.Comparison.Limitation}}</p><a href="/lab/diagnostic-session-report/{{.Session.ID}}">Inspect full retained evidence</a></section></main></html>`))
func(a *app)diagnosticDossierPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readDiagnosticDossier(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = diagnosticDossierTemplate.Execute(w,v)}}

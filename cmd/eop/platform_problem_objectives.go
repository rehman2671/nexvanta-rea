package main

import (
 "html/template"
 "net/http"
 "time"

 "eop.local/s1lab/internal/diagnosticsession"
 "eop.local/s1lab/internal/problemmanagement"
 "eop.local/s1lab/internal/selfhealth"
)
type ObjectiveOpen struct {
 CaseID uint64 `json:"case_id"`
 Owner string `json:"owner"`
}
type ObjectiveFinish struct {
 ExpectedRevision uint64 `json:"expected_revision"`
}
const objectiveLimitation="One-hour minimum observation interval, explicit administrator start, automatic follow-up or administrator finish. Requires retained reviewed case and maintenance baseline restoration, fresh incident scan, no newer component incident, fresh successful work at both samples, unchanged incident eviction counter, same process epoch and at least two additional good completions without a non-good completion. Both samples require current risk at or below the original maintenance baseline. Idle completions may count between samples; this is sampled improvement, not continuous availability or proof of permanent repair. Owner is a label, not verified identity. Retained capacity 24; oldest terminal record may be evicted on admission, never an observing record. Automatic follow-up waits for valid source checks and fresh work, with interruption on process change, incident history eviction, newer incident, completion discontinuity or 24-hour timeout. Manual cancellation does not claim verification. Follow-up recurrence is retained context, not proof of failed repair."
// Requires exact retained identities and source evidence, independently of
// objective metadata. Any new component incident invalidates this old recovery.
func objectiveSource(s State,id uint64,h selfhealth.Report,r selfhealth.RiskReport)(problemmanagement.Objective,bool){
 v:=problemmanagement.Objective{}
 if !h.AsOf.Equal(r.AsOf)||!diagnosticsession.Validate(s.DiagnosticSessions,h.AsOf)||selfhealth.ValidateIncidentLedger(s.PlatformIncidents,h.AsOf)!=nil{return v,false}
 if _,err:=selfhealth.PreventiveRows(s.PlatformPreventive,r);err!=nil{return v,false}
 for _,c:=range s.DiagnosticSessions.Sessions{if c.ID==id&&c.Case!=nil&&c.Case.Closure!=nil{
  link:=c.Case.Link
  i:=caseIncident(s.PlatformIncidents,link.IncidentID)
  t:=caseTask(s.PlatformPreventive,link.TaskID)
  if i==nil||i.RecoveredAt==nil||!i.RecoveredAt.Equal(c.Case.Closure.RecoveredAt)||i.Component!=link.Component||i.Rule!=link.IncidentRule||!i.OpenedAt.Equal(link.IncidentOpenedAt)||link.TaskID==0||link.TaskOpenedAt==nil||t==nil||t.Component!=link.Component||t.Rule!=link.TaskRule||!t.OpenedAt.Equal(*link.TaskOpenedAt)||t.Stage!="closed"||t.ClosedAt==nil||c.Case.Closure.TaskRestoredAt==nil||!t.ClosedAt.Equal(*c.Case.Closure.TaskRestoredAt)||len(t.Attempts)==0||t.Attempts[len(t.Attempts)-1].Outcome!="observed_baseline_restored"{return v,false}
  for _,active:=range s.PlatformIncidents.Active{if active.Component==link.Component{return v,false}}
  for _,later:=range s.PlatformIncidents.History{if later.Component==link.Component&&later.ID>i.ID{return v,false}}
  for _,task:=range s.PlatformPreventive.Active{if task.Component==link.Component{return v,false}}
  // Use the existing full-window reassessment rule against the original
  // maintenance baseline, with a window entirely after the recorded action.
  candidate:=*t;candidate.Stage="awaiting_reassessment"
  if selfhealth.ReassessPreventive(candidate,r)!="observed_baseline_restored"{return v,false}
  v.Component=link.Component;v.Rule=link.IncidentRule;v.CaseID=c.ID;v.TaskID=t.ID;v.IncidentID=i.ID;v.TaskRestoredAt=*t.ClosedAt
  return v,true
 }}
 return v,false
}
func objectiveSample(s *store,h selfhealth.Report,component string)(problemmanagement.Sample,bool){
 if platformScanState(s.incidentScanStatus,s.incidentScanAt,h.AsOf)!="completed"||s.healthEpoch==""{return problemmanagement.Sample{},false}
 for _,row:=range h.Rows{if row.Component==component&&row.Status=="observed"&&row.Active==0&&row.LastOutcome==selfhealth.OK&&row.GoodStreak>=2&&row.LastFinished!=nil&&h.AsOf.Sub(*row.LastFinished)<=2*time.Minute&&!row.LastFinished.After(h.AsOf){
  return problemmanagement.Sample{At:h.AsOf,Epoch:s.healthEpoch,Completed:row.Completed,GoodStreak:row.GoodStreak,IncidentEvicted:s.s.PlatformIncidents.Evicted,LastFinished:*row.LastFinished},true
 }}
 return problemmanagement.Sample{},false
}
func(a *app)openProblemObjective(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 var in ObjectiveOpen;if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 h,risk:=a.s.health.Snapshot()
 v,ok:=objectiveSource(a.s.s,in.CaseID,h,risk);if !ok{fail(w,409,"reviewed recovery and baseline evidence required");return}
 // Require a qualifying recurring symptom for the selected incident.
 p:=makePlatformProblems(a.s.s,risk);match:=false
 for _,f:=range p.Families{for _,rec:=range f.Recurrences{if rec.IncidentID==v.IncidentID{match=true}}}
 if !match{fail(w,409,"retained recurrence required");return}
 v.Owner=in.Owner
 v.Start,ok=objectiveSample(a.s,h,v.Component);if !ok{fail(w,409,"fresh component work required");return}
 next,err:=problemmanagement.StartObjective(a.s.s.ProblemObjectives,v,h.AsOf)
 if err!=nil{fail(w,409,"objective rejected");return}
 state:=clone(a.s.s);state.ProblemObjectives=next
 if err=a.s.saveRaw(state);err!=nil{fail(w,503,"objective persistence unavailable");return}
 jsonOut(w,201,next.Records[len(next.Records)-1])
}
func(a *app)finishProblemObjective(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 id,ok:=sessionID(r);if !ok{fail(w,400,"invalid objective id");return}
 var in ObjectiveFinish;if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 h,risk:=a.s.health.Snapshot();l:=a.s.s.ProblemObjectives
 if !problemmanagement.ValidateObjectives(l,h.AsOf){fail(w,503,"invalid objective ledger");return}
 for _,v:=range l.Records{if v.ID==id{
  if v.Revision!=in.ExpectedRevision||v.Status!="observing"{fail(w,409,"stale objective");return}
  end,ok:=objectiveSample(a.s,h,v.Component);if !ok{fail(w,409,"fresh component work required");return}
  source,clear:=objectiveSource(a.s.s,v.CaseID,h,risk)
  clear=clear&&source.Component==v.Component&&source.Rule==v.Rule&&source.IncidentID==v.IncidentID&&source.TaskID==v.TaskID&&source.TaskRestoredAt.Equal(v.TaskRestoredAt)
  next,err:=problemmanagement.FinishObjective(l,id,in.ExpectedRevision,end,clear);if err!=nil{fail(w,409,"observation interval incomplete");return}
  state:=clone(a.s.s);state.ProblemObjectives=next
  if err=a.s.saveRaw(state);err!=nil{fail(w,503,"objective persistence unavailable");return}
  for _,record:=range next.Records{if record.ID==id{jsonOut(w,200,record);return}}
 }}
 fail(w,404,"objective not found")
}
type ObjectiveReport struct {
 AsOf time.Time `json:"as_of"`
 Ledger problemmanagement.Objectives `json:"ledger"`
 Followups []problemmanagement.Followup `json:"followups"`
 ScanStatus string `json:"scan_status"`
 Limitation string `json:"limitation"`
}
func(a *app)readObjectives(w http.ResponseWriter,r *http.Request)(ObjectiveReport,bool){
 if !a.admin(w,r){return ObjectiveReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 now:=time.Now().UTC();l:=a.s.s.ProblemObjectives
 if !problemmanagement.ValidateObjectives(l,now){fail(w,503,"invalid objective ledger");return ObjectiveReport{},false}
 return ObjectiveReport{now,l,problemmanagement.Followups(l,objectiveIncidents(a.s.s),selfhealth.ValidateIncidentLedger(a.s.s.PlatformIncidents,now)==nil,a.s.s.PlatformIncidents.Evicted,now),platformScanState(a.s.objectiveScanStatus,a.s.objectiveScanAt,now),objectiveLimitation},true
}
func(a *app)getObjectives(w http.ResponseWriter,r *http.Request){if v,ok:=a.readObjectives(w,r);ok{jsonOut(w,200,v)}}
var objectivesTemplate=template.Must(template.New("objectives").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Corrective observation objectives</title><style>body{font:16px system-ui;color:#172337;background:#f4f6fa}main{max-width:1100px;margin:auto;padding:24px}section{background:white;border:1px solid #dae1e9;padding:16px;margin:16px 0}a{color:#195c9c}</style><main><nav><a href="/lab/platform-problems-report">Problem management</a> · <a href="/lab/platform-objectives">JSON</a></nav><h1>Corrective observation objectives</h1><p>{{.AsOf}} · scanner {{.ScanStatus}} · evicted objectives {{.Ledger.Evicted}}</p><p>{{.Limitation}}</p>{{range .Ledger.Records}}<section><h2>Objective #{{.ID}} · {{.Component}} / {{.Rule}}</h2><p>{{.Status}} · revision {{.Revision}} · Owner {{.Owner}}</p><p><a href="/lab/diagnostic-dossier-report/{{.CaseID}}">Case #{{.CaseID}}</a> · incident #{{.IncidentID}} · task #{{.TaskID}} · restoration {{.TaskRestoredAt}}</p><p>Start {{.Start.At}} · completions {{.Start.Completed}} · good streak {{.Start.GoodStreak}}</p>{{with .End}}<p>End {{.At}} · completions {{.Completed}} · good streak {{.GoodStreak}}</p>{{end}}{{if .End}}<p>Finish-time linked source checks passed: {{.EndSourceClear}}</p>{{end}}{{if .StoppedAt}}<p>Stopped {{.StoppedAt}} · {{.StopReason}}</p>{{end}}</section>{{else}}<section>No retained objectives.</section>{{end}}<section><h2>Post-verification incident review</h2>{{range .Followups}}<p>Objective #{{.ObjectiveID}} · {{.Status}}{{if .IncidentID}} · incident #{{.IncidentID}} detected {{.DetectedAt}}{{end}}</p>{{else}}<p>No retained sampled improvement to review.</p>{{end}}<p>Absence of a retained incident does not establish continuous health.</p></section></main></html>`))
func(a *app)objectivesPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readObjectives(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = objectivesTemplate.Execute(w,v)}}

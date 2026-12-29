package main

import (
	"html/template"
	"eop.local/s1lab/internal/hardwarecorrelation"
	"net/http"
	"sort"
	"time"

 "eop.local/s1lab/internal/restartknowledge"
)

const maintenanceTaskLimit = 8
const maintenanceHistoryLimit = 32
const maintenanceQueueLimit = 100

type MaintenanceRequest struct {
	ExpectedRevision int `json:"expected_revision"`
	Action string `json:"action"`
	Assignee string `json:"assignee"`
	Disposition string `json:"disposition"`
}
type MaintenanceEvent struct {
	Revision int `json:"revision"`
	At time.Time `json:"at"`
	Actor string `json:"actor"`
	Action string `json:"action"`
	Assignee string `json:"assignee,omitempty"`
	Disposition string `json:"disposition,omitempty"`
	Outcome string `json:"reassessment_outcome,omitempty"`
	RestartBaseline *RestartActionBaseline `json:"restart_baseline,omitempty"`
 Finding *restartknowledge.TechnicianFinding `json:"finding,omitempty"`
}
type MaintenanceTask struct {
	HardwareSLAEvents []HardwareSLAEvent `json:"hardware_sla_events,omitempty"`
	HardwareOpening *hardwarecorrelation.Finding `json:"hardware_opening,omitempty"`
	ID string `json:"id"`
	Opening EarlyWarningSignal `json:"opening_signal"`
	OpenedAt time.Time `json:"opened_at"`
	Stage string `json:"stage"`
	Revision int `json:"revision"`
	Assignee string `json:"assignee,omitempty"`
	ActionAt *time.Time `json:"action_reported_at,omitempty"`
	History []MaintenanceEvent `json:"history"`
}
type MaintenanceView struct {
	OpeningDelivery string `json:"opening_notification_status,omitempty"`
	DeviceID string `json:"device_id"`
	Task MaintenanceTask `json:"task"`
	CurrentSignal bool `json:"current_signal"`
	Reassessment string `json:"reassessment"`
	Verified bool `json:"verified_resolution"`
}
type MaintenanceReport struct {
	AsOf time.Time `json:"as_of"`
	Status string `json:"status"`
	Total int `json:"total_tasks"`
	Proposed int `json:"proposed"`
	Assigned int `json:"assigned"`
	Investigating int `json:"investigating"`
	Awaiting int `json:"awaiting_reassessment"`
	Persists int `json:"signal_persists"`
	NoSignal int `json:"no_signal_unverified"`
	Unavailable int `json:"reassessment_unavailable"`
	Omitted int `json:"omitted_rows"`
	Tasks []MaintenanceView `json:"tasks"`
	Limitation string `json:"limitation"`
}

// One latched task per device, rule and source class. No execution or closure.
func proposeMaintenance(d Device,v EarlyWarningSignal,now time.Time) Device {
	for _,t:=range d.MaintenanceTasks {
		if t.Opening.Rule==v.Rule && t.Opening.SourceClass==v.SourceClass {return d}
	}
	legacy:=0
	for _,t:=range d.MaintenanceTasks {if t.HardwareOpening==nil {legacy++}}
	if legacy>=maintenanceTaskLimit || len(d.MaintenanceTasks)>=maintenanceTaskLimit+hardwareMaintenanceLimit {return d}
	d.MaintenanceTasks=append(append([]MaintenanceTask(nil),d.MaintenanceTasks...),MaintenanceTask{ID:uuid(),Opening:v,OpenedAt:now,Stage:"proposed",History:[]MaintenanceEvent{}})
	return d
}

func maintenanceSignal(t MaintenanceTask,signals []EarlyWarningSignal) bool {
	for _,v:=range signals {if v.Rule==t.Opening.Rule && v.SourceClass==t.Opening.SourceClass {return true}}
	return false
}

// Reassessment uses a fresh same-source observation collected and received
// strictly after action. For recurrence, the entire 48h comparison window
// must be after action; for pressure, require ten minutes of post-action
// observation time plus at least six samples spanning five minutes, no gaps.
func maintenanceReassessment(d Device,t MaintenanceTask,signals []EarlyWarningSignal,coverage []UnifiedDiagnosticCoverage,now time.Time) string {
	if t.Stage!="awaiting_reassessment" {return "not_awaiting"}
	if t.HardwareOpening!=nil {return hardwareMaintenanceReassessment(d,t,now)}
	if (t.Opening.SourceClass!="native" && t.Opening.SourceClass!="synthetic") || d.Disabled || t.ActionAt==nil || t.ActionAt.IsZero() || t.ActionAt.After(now) || len(coverage)<3 {return "evidence_unavailable"}
	at:=*t.ActionAt
	switch t.Opening.Rule {
	case "EW-CPU","EW-RAM":
		if coverage[0].Status!=t.Opening.SourceClass || d.Performance==nil {return "evidence_unavailable"}
		p:=d.Performance
		if !p.Snapshot.CollectedAt.After(at) || !p.ReceivedAt.After(at) {return "awaiting_post_action_observation"}
		samples:=p.Snapshot.Samples
		last:=samples[len(samples)-1].At
		if last.Sub(at)<=10*time.Minute {return "awaiting_post_action_window"}
		count:=0
		start:=last
		for i:=len(samples)-1;i>=0;i-- {
			v:=samples[i]
			if !v.At.After(at) || last.Sub(v.At)>10*time.Minute || start.Sub(v.At)>earlyWarningMaxGap {break}
			count++;start=v.At
		}
		if count<earlyWarningMinSamples || last.Sub(start)<earlyWarningMinSpan {return "insufficient_post_action_coverage"}
	case "EW-RESTART":
		if coverage[1].Status!=t.Opening.SourceClass || d.Reliability==nil {return "evidence_unavailable"}
		p:=d.Reliability
		if !p.Snapshot.CollectedAt.After(at) || !p.ReceivedAt.After(at) {return "awaiting_post_action_observation"}
		if p.Snapshot.CollectedAt.Sub(at)<=48*time.Hour {return "awaiting_post_action_window"}
		c:=correlateBoots(p.Snapshot.Events,p.Snapshot.CollectedAt,now,false)
		if len(c.Unassigned)>0 {return "insufficient_post_action_coverage"}
		for _,b:=range c.Candidates {if b.Classification=="ambiguous_boot_anchors" || b.Classification=="conflicting_restart_evidence" {return "insufficient_post_action_coverage"}}
	case "EW-APP":
		if coverage[2].Status!=t.Opening.SourceClass || d.Application==nil {return "evidence_unavailable"}
		p:=d.Application
		if !p.Snapshot.CollectedAt.After(at) || !p.ReceivedAt.After(at) {return "awaiting_post_action_observation"}
		if p.Snapshot.CollectedAt.Sub(at)<=48*time.Hour {return "awaiting_post_action_window"}
	default:return "evidence_unavailable"
	}
	if maintenanceSignal(t,signals) {return "signal_persists"}
	return "no_current_signal_unverified"
}

func applyMaintenance(s State,deviceID,taskID string,in MaintenanceRequest,now time.Time)(State,MaintenanceTask,int) {
	return applyMaintenanceFinding(s,deviceID,taskID,in,nil,now)
}

func applyMaintenanceFinding(s State,deviceID,taskID string,in MaintenanceRequest,kind *string,now time.Time)(State,MaintenanceTask,int) {
	if !uuidRE.MatchString(deviceID) || !uuidRE.MatchString(taskID) || in.ExpectedRevision<0 {return s,MaintenanceTask{},422}
	d,ok:=s.Devices[deviceID]
	if !ok || d.ID!=deviceID {return s,MaintenanceTask{},404}
	if d.Disabled {return s,MaintenanceTask{},409}
	for i,t:=range d.MaintenanceTasks {
		if t.ID!=taskID {continue}
		if t.Revision!=in.ExpectedRevision || t.Revision!=len(t.History) || len(t.History)>=maintenanceHistoryLimit || now.Before(t.OpenedAt) || (len(t.History)>0 && now.Before(t.History[len(t.History)-1].At)) {return s,MaintenanceTask{},409}
		var finding *restartknowledge.TechnicianFinding
		if kind!=nil {
			if in.Action!="record_action"||restartknowledge.FindingStream(t.Opening.Rule,*kind)=="" {return s,MaintenanceTask{},422}
			if _,ok:=knowledgeAttempts(t,now);!ok{return s,MaintenanceTask{},409}
			finding=captureTechnicianFinding(d,t,*kind,now)
			if finding==nil{return s,MaintenanceTask{},409}
		}
		outcome:=""
		switch in.Action {
		case "acknowledge":
			if t.HardwareOpening==nil || in.Assignee!="" || in.Disposition!="" {return s,MaintenanceTask{},422}
			if t.Stage!="proposed" {return s,MaintenanceTask{},409}
			for _,e:=range t.History {if e.Action=="acknowledge" || e.Action=="assign" {return s,MaintenanceTask{},409}}
		case "assign":
			if !securityAssignmentID.MatchString(in.Assignee) || in.Disposition!="" {return s,MaintenanceTask{},422}
			if t.Stage!="proposed" && t.Stage!="assigned" && t.Stage!="investigating" {return s,MaintenanceTask{},409}
			if t.Assignee==in.Assignee {return s,MaintenanceTask{},409}
			t.Assignee=in.Assignee;t.Stage="assigned"
		case "start":
			if in.Assignee!="" || in.Disposition!="" {return s,MaintenanceTask{},422}
			if t.Stage!="assigned" {return s,MaintenanceTask{},409}
			t.Stage="investigating"
		case "record_action":
			if in.Assignee!="" || (in.Disposition!="inspection_reported" && in.Disposition!="maintenance_attempt_reported" && in.Disposition!="investigation_inconclusive") {return s,MaintenanceTask{},422}
			if t.Stage!="investigating" {return s,MaintenanceTask{},409}
			t.Stage="awaiting_reassessment";stamp:=now.UTC();t.ActionAt=&stamp
		case "resume":
			if in.Assignee!="" || in.Disposition!="" {return s,MaintenanceTask{},422}
			if t.Stage!="awaiting_reassessment" {return s,MaintenanceTask{},409}
			signals,coverage,_:=earlyWarningSignals(d,now)
			outcome=maintenanceReassessment(d,t,signals,coverage,now)
			t.Stage="investigating";t.ActionAt=nil
		default:return s,MaintenanceTask{},422
		}
		var baseline *RestartActionBaseline
		if in.Action=="record_action" { baseline=captureRestartActionBaseline(d,t,now) }
		t.Revision++
		t.History=append(append([]MaintenanceEvent{},t.History...),MaintenanceEvent{Revision:t.Revision,At:now.UTC(),Actor:"lab-admin",Action:in.Action,Assignee:t.Assignee,Disposition:in.Disposition,Outcome:outcome,RestartBaseline:baseline,Finding:finding})
		d.MaintenanceTasks=append([]MaintenanceTask(nil),d.MaintenanceTasks...)
		d.MaintenanceTasks[i]=t
		n:=clone(s);n.Devices[deviceID]=d
		return n,t,200
	}
	return s,MaintenanceTask{},404
}

func makeMaintenanceReport(s State,deviceID string,now time.Time) MaintenanceReport {
	r:=MaintenanceReport{AsOf:now,Status:"review_summary",Tasks:[]MaintenanceView{},Limitation:"Latched tasks for four early warning rules and three hardware correlation rules; capacity uses existing incident workflow. Hardware tasks preserve paired opening evidence. Hardware reassessment requires fresh post-action paired evidence; absence is unverified. Operator-reported actions are not execution. Reassessment compares fresh same-source evidence after action; recurrence waits for a full post-action 48-hour window, pressure waits over ten minutes and requires adequate samples. No signal does not verify recovery or log completeness. No closure, automatic maintenance, real individual routing or notification. Bounded history and queue."}
	if deviceID=="" && len(s.Devices)>fleetMaxDevices {r.Status="scan_limit_exceeded";return r}
	delivery:=hardwareOpeningDeliveryIndex(s.Notifications)
	ids:=[]string{}
	if deviceID!="" {ids=append(ids,deviceID)} else {for id:=range s.Devices {ids=append(ids,id)};sort.Strings(ids)}
	for _,id:=range ids {
		d,ok:=s.Devices[id]
		if !ok || d.ID!=id || d.Disabled || !uuidRE.MatchString(id) || len(d.MaintenanceTasks)==0 {continue}
		signals,coverage,_:=earlyWarningSignals(d,now)
		var hardware *hardwarecorrelation.Report
		for _,t:=range d.MaintenanceTasks {if t.HardwareOpening!=nil {hardware=makeUnifiedDiagnostics(d,now).HardwareCorrelation;break}}
		for _,t:=range d.MaintenanceTasks {
			r.Total++
			v:=MaintenanceView{DeviceID:id,Task:t,CurrentSignal:maintenanceSignal(t,signals),Reassessment:maintenanceReassessment(d,t,signals,coverage,now)}
			switch t.Stage {case "proposed":r.Proposed++;case "assigned":r.Assigned++;case "investigating":r.Investigating++;case "awaiting_reassessment":r.Awaiting++;switch v.Reassessment {case "signal_persists":r.Persists++;case "no_current_signal_unverified":r.NoSignal++;default:r.Unavailable++}}
			if t.HardwareOpening!=nil {v.CurrentSignal=hardwareMaintenanceCurrent(t,hardware);v.OpeningDelivery=hardwareOpeningDelivery(t,id,delivery)}
			r.Tasks=append(r.Tasks,v)
		}
	}
	sort.Slice(r.Tasks,func(i,j int)bool{a,b:=r.Tasks[i],r.Tasks[j];if a.CurrentSignal!=b.CurrentSignal{return a.CurrentSignal};if !a.Task.OpenedAt.Equal(b.Task.OpenedAt){return a.Task.OpenedAt.Before(b.Task.OpenedAt)};return a.Task.ID<b.Task.ID})
	if len(r.Tasks)>maintenanceQueueLimit {r.Omitted=len(r.Tasks)-maintenanceQueueLimit;r.Tasks=r.Tasks[:maintenanceQueueLimit]}
	return r
}
func (a *app) changeMaintenance(w http.ResponseWriter,r *http.Request) {
	if !a.admin(w,r) {return}
	if r.Header.Get("Origin")!="" || r.Header.Get("Sec-Fetch-Site")!="" {fail(w,403,"browser mutation not supported");return}
	var in MaintenanceFindingRequest
	if !decode(w,r,&in) {return}
	a.s.mu.Lock();defer a.s.mu.Unlock()
	n,out,code:=applyMaintenanceFinding(a.s.s,r.PathValue("id"),r.PathValue("task"),in.MaintenanceRequest,in.Finding,time.Now().UTC())
	if code!=200 {fail(w,code,"maintenance request rejected");return}
	if a.s.save(n)!=nil {fail(w,503,"maintenance persistence unavailable");return}
	jsonOut(w,200,out)
}
func (a *app) readMaintenance(w http.ResponseWriter,r *http.Request)(MaintenanceReport,bool) {
	if !a.admin(w,r) {return MaintenanceReport{},false}
	a.s.mu.Lock();defer a.s.mu.Unlock()
	id:=r.PathValue("id")
	if id!="" {d,ok:=a.s.s.Devices[id];if !ok || d.ID!=id {fail(w,404,"device not found");return MaintenanceReport{},false}}
	return makeMaintenanceReport(a.s.s,id,time.Now().UTC()),true
}
func (a *app) getMaintenance(w http.ResponseWriter,r *http.Request) {
	if out,ok:=a.readMaintenance(w,r);ok {jsonOut(w,200,out)}
}
var maintenanceTemplate=template.Must(template.New("maintenance").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>Preventive maintenance review</title><style>body{font:16px system-ui;max-width:1100px;margin:2rem auto;padding:1rem;color:#172337}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.5rem;border-bottom:1px solid #ddd}p{line-height:1.5}</style><a href="/lab/fleet-proactive-report">Fleet proactive review</a> · <a href="/lab/maintenance-tasks">JSON</a> · <a href="/lab/hardware-sla-report">Hardware SLA review</a><h1>Preventive maintenance review</h1><p>{{.AsOf}} · {{.Status}}</p><p>{{.Limitation}}</p>{{if eq .Status "scan_limit_exceeded"}}<p>Scan skipped; counts unavailable.</p>{{else}}<p>Total {{.Total}} · Proposed {{.Proposed}} · Assigned {{.Assigned}} · Investigating {{.Investigating}} · Awaiting reassessment {{.Awaiting}}</p><p>Persistent {{.Persists}} · No current signal (unverified) {{.NoSignal}} · Unavailable/pending {{.Unavailable}} · Omitted {{.Omitted}}</p><table><tr><th>Endpoint / rule</th><th>Task</th><th>Evidence and next check</th><th>Reassessment</th></tr>{{range .Tasks}}<tr><td><a href="/lab/early-warnings-report/{{.DeviceID}}">{{.DeviceID}}</a> · <a href="/lab/endpoint-knowledge-report/{{.DeviceID}}">Knowledge</a><br>{{.Task.Opening.Rule}} · {{.Task.Opening.SourceClass}}</td><td>{{.Task.ID}}<br>{{.Task.Stage}} · Rev {{.Task.Revision}} · {{.Task.Assignee}}<details><summary>History</summary>{{range .Task.History}}<p>{{.At}} · {{.Action}} · {{.Disposition}} · {{.Outcome}}</p>{{with .Finding}}<p>Operator-reported finding: {{.Kind}} · {{.Source}} {{.Stream}}{{with .CollectedAt}} · Snapshot {{.}}{{end}}{{with .SampleAt}} · Sample {{.}}{{end}}{{if .Records}} · Snapshot record sample {{.Records}}{{end}}. Unverified assertion; references are server-captured context, not proof of inspection.</p>{{end}}{{end}}</details></td><td>{{.Task.Opening.Recommendation}}{{with .Task.HardwareOpening}}<p>{{.Priority}} · {{.Code}} · gap {{.GapSeconds}} seconds</p>{{range .Evidence}}<p>{{.Kind}} · {{.At}} · ref {{.Ref}} · {{.Detail}}</p>{{end}}{{end}}{{if .OpeningDelivery}}<p>Opening notification: {{.OpeningDelivery}} (receiver acceptance is not administrator acknowledgment)</p>{{end}}<br>Current signal: {{.CurrentSignal}}</td><td>{{.Reassessment}}</td></tr>{{else}}<tr><td colspan="4">No retained task; not proof of health.</td></tr>{{end}}</table>{{end}}</html>`))
func (a *app) maintenancePage(w http.ResponseWriter,r *http.Request) {
	if out,ok:=a.readMaintenance(w,r);ok {w.Header().Set("Content-Type","text/html; charset=utf-8");_ = maintenanceTemplate.Execute(w,out)}
}

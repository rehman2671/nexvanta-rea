package main

import (
	"html/template"
	"net/http"
	"sort"
	"time"

 "eop.local/s1lab/internal/restartknowledge"
)

const knowledgePeerLimit = 10

type MaintenanceAttemptSummary struct {
	ActionAt time.Time `json:"action_at"`
	ReviewedAt time.Time `json:"reviewed_at"`
	ActionRevision int `json:"action_revision"`
	Disposition string `json:"disposition"`
	Outcome string `json:"outcome"`
	Verified bool `json:"verified_resolution"`
 Finding *restartknowledge.TechnicianFinding `json:"finding,omitempty"`
}

type KnowledgePeerSummary struct {
	Devices int `json:"distinct_peer_devices_with_same_rule_source"`
	Current int `json:"peer_devices_with_current_signal"`
	Persistent int `json:"retained_peer_attempts_with_persistent_signal"`
	NoSignal int `json:"retained_peer_attempts_without_signal_unverified"`
	Inconclusive int `json:"retained_peer_attempts_inconclusive"`
	Sample []string `json:"peer_device_id_sample"`
}

type DiagnosticKnowledgeTask struct {
	TaskID string `json:"task_id"`
	Rule string `json:"rule"`
	SourceClass string `json:"source_class"`
	Stage string `json:"stage"`
	CurrentSignal bool `json:"current_signal"`
	Reassessment string `json:"current_reassessment"`
	Attempts []MaintenanceAttemptSummary `json:"previous_attempts"`
	HistoryStatus string `json:"history_status"`
	SignalAfterNoSignal bool `json:"signal_observed_after_unverified_no_signal"`
	Peers *KnowledgePeerSummary `json:"peer_context,omitempty"`
	Feedback *restartknowledge.DiagnosticFeedback `json:"review_feedback,omitempty"`
	Recommendations []string `json:"recommendations"`
}

type EndpointKnowledgeReport struct {
	AsOf time.Time `json:"as_of"`
	DeviceID string `json:"device_id"`
	Status string `json:"status"`
	PeerStatus string `json:"peer_scan_status"`
	PeerSignatures *restartknowledge.PeerSignatureReview `json:"peer_signatures,omitempty"`
	Tasks []DiagnosticKnowledgeTask `json:"tasks"`
	Diagnostics DiagnosticHypothesisReport `json:"current_diagnostic_hypotheses"`
	Limitation string `json:"limitation"`
}

func validKnowledgeTask(t MaintenanceTask,now time.Time) bool {
	if !uuidRE.MatchString(t.ID) || t.OpenedAt.IsZero() || t.OpenedAt.After(now) || t.Revision!=len(t.History) || len(t.History)>maintenanceHistoryLimit {return false}
	if t.Opening.SourceClass!="native" && t.Opening.SourceClass!="synthetic" {return false}
	switch t.Opening.Rule {case "EW-CPU","EW-RAM","EW-RESTART","EW-APP":return true}
	return false
}

func knowledgeAttempts(t MaintenanceTask,now time.Time)([]MaintenanceAttemptSummary,bool) {
	out:=[]MaintenanceAttemptSummary{}
	if !validKnowledgeTask(t,now) {return out,false}
	prev:=t.OpenedAt
	stage:="proposed"
	assignee:=""
	for i,e:=range t.History {
		if e.Revision!=i+1 || e.At.Before(prev) || e.At.After(now) || e.Actor!="lab-admin" || !validRestartActionBaseline(e.RestartBaseline,t.Opening.Rule,t.Opening.SourceClass,e.Action,e.At) || !restartknowledge.ValidFinding(e.Finding,t.Opening.Rule,t.Opening.SourceClass,e.Action,e.At) {return []MaintenanceAttemptSummary{},false}
		prev=e.At
		switch e.Action {
		case "assign":
			if (stage!="proposed" && stage!="assigned" && stage!="investigating") || !securityAssignmentID.MatchString(e.Assignee) || e.Assignee==assignee || e.Disposition!="" || e.Outcome!="" {return []MaintenanceAttemptSummary{},false}
			assignee=e.Assignee;stage="assigned"
		case "start":
			if stage!="assigned" || e.Assignee!=assignee || e.Disposition!="" || e.Outcome!="" {return []MaintenanceAttemptSummary{},false}
			stage="investigating"
		case "record_action":
			if stage!="investigating" || e.Assignee!=assignee || e.Outcome!="" {return []MaintenanceAttemptSummary{},false}
			switch e.Disposition {case "inspection_reported","maintenance_attempt_reported","investigation_inconclusive":default:return []MaintenanceAttemptSummary{},false}
			stage="awaiting_reassessment"
		case "resume":
			if stage!="awaiting_reassessment" || i==0 || t.History[i-1].Action!="record_action" || e.Assignee!=assignee || e.Disposition!="" {return []MaintenanceAttemptSummary{},false}
			switch e.Outcome {
			case "signal_persists","no_current_signal_unverified","evidence_unavailable","awaiting_post_action_observation","awaiting_post_action_window","insufficient_post_action_coverage":
			default:return []MaintenanceAttemptSummary{},false
			}
			p:=t.History[i-1]
			out=append(out,MaintenanceAttemptSummary{ActionAt:p.At,ReviewedAt:e.At,ActionRevision:p.Revision,Disposition:p.Disposition,Outcome:e.Outcome,Finding:p.Finding})
			stage="investigating"
		default:return []MaintenanceAttemptSummary{},false
		}
	}
	if stage!=t.Stage || assignee!=t.Assignee {return []MaintenanceAttemptSummary{},false}
	if stage=="awaiting_reassessment" {
		if t.ActionAt==nil || !t.ActionAt.Equal(t.History[len(t.History)-1].At) {return []MaintenanceAttemptSummary{},false}
	} else if t.ActionAt!=nil {return []MaintenanceAttemptSummary{},false}
	return out,true
}

func makeEndpointKnowledge(s State,id string,now time.Time) EndpointKnowledgeReport {
	d:=s.Devices[id]
	r:=EndpointKnowledgeReport{AsOf:now,DeviceID:id,Status:"review_summary",PeerStatus:"available",Tasks:[]DiagnosticKnowledgeTask{},Diagnostics:diagnosticHypothesesFromReport(makeUnifiedDiagnostics(d,now)),Limitation:"Deterministic reuse of retained operator assertions, not model training or verified fixes. Peer similarity means same warning rule and asserted source only, not same failure signature, hardware, workload or cause. Counts refer to retained attempts, not success rates. A signal after an earlier no-signal observation is not proof of a new independent episode. No automatic execution or closure. Disabled and invalid devices excluded from peer review; sample IDs bounded."}
	if d.Disabled {r.Status="device_disabled";r.PeerStatus="not_scanned";return r}
	r.PeerSignatures=makePeerSignatureReview(s,id,now)
	signals,coverage,_:=earlyWarningSignals(d,now)
	if len(s.Devices)>fleetMaxDevices {r.PeerStatus="scan_limit_exceeded"}
	type key struct{rule,source string}
	scopeCounts:=map[key]int{}
	for _,t:=range d.MaintenanceTasks {scopeCounts[key{t.Opening.Rule,t.Opening.SourceClass}]++}
	peers:=map[key]*KnowledgePeerSummary{}
	for _,t:=range d.MaintenanceTasks {if validKnowledgeTask(t,now) {peers[key{t.Opening.Rule,t.Opening.SourceClass}]=&KnowledgePeerSummary{Sample:[]string{}}}}
	if r.PeerStatus=="available" && len(peers)>0 {
		ids:=[]string{}
		for k:=range s.Devices {if k!=id {ids=append(ids,k)}}
		sort.Strings(ids)
		for _,pid:=range ids {
			p:=s.Devices[pid]
			if p.Disabled || p.ID!=pid || !uuidRE.MatchString(pid) || len(p.MaintenanceTasks)>maintenanceTaskLimit {continue}
			ps,_,_:=earlyWarningSignals(p,now)
			seen:=map[key]bool{}
			for _,t:=range p.MaintenanceTasks {
				k:=key{t.Opening.Rule,t.Opening.SourceClass}
				row:=peers[k]
				if row==nil || seen[k] {continue}
				attempts,valid:=knowledgeAttempts(t,now)
				if !valid {continue}
				seen[k]=true;row.Devices++
				if maintenanceSignal(t,ps) {row.Current++}
				if len(row.Sample)<knowledgePeerLimit {row.Sample=append(row.Sample,pid)}
				for _,v:=range attempts {switch v.Outcome {case "signal_persists":row.Persistent++;case "no_current_signal_unverified":row.NoSignal++;default:row.Inconclusive++}}
			}
		}
	}
	for _,t:=range d.MaintenanceTasks {
		attempts,valid:=knowledgeAttempts(t,now)
		row:=DiagnosticKnowledgeTask{TaskID:t.ID,Rule:t.Opening.Rule,SourceClass:t.Opening.SourceClass,Stage:t.Stage,CurrentSignal:maintenanceSignal(t,signals),Reassessment:"history_invalid",Attempts:attempts,HistoryStatus:"valid_retained_history",Recommendations:[]string{}}
		if !valid {row.HistoryStatus="invalid_history";row.Recommendations=append(row.Recommendations,"Review inconsistent task history before interpreting outcomes.");r.Tasks=append(r.Tasks,row);continue}
		if len(d.MaintenanceTasks)<=maintenanceTaskLimit&&scopeCounts[key{row.Rule,row.SourceClass}]==1{row.Feedback=makeReviewedFeedback(t,attempts,signals,now)}
		row.Reassessment=maintenanceReassessment(d,t,signals,coverage,now)
		if r.PeerStatus=="available" {row.Peers=peers[key{row.Rule,row.SourceClass}]}
		persistent,inconclusive:=false,false
		for _,v:=range attempts {
			switch v.Outcome {
			case "signal_persists":persistent=true
			case "no_current_signal_unverified":
				for _,sig:=range signals {if sig.Rule==row.Rule && sig.SourceClass==row.SourceClass && sig.At.After(v.ReviewedAt) {row.SignalAfterNoSignal=true}}
			default:inconclusive=true
			}
		}
		row.Recommendations=append(row.Recommendations,t.Opening.Recommendation)
		if persistent {row.Recommendations=append(row.Recommendations,"Review prior reported actions with persistent signals; do not assume the same action will resolve the issue.")}
		if inconclusive {row.Recommendations=append(row.Recommendations,"Obtain missing post-action observations before comparing attempts.")}
		if row.SignalAfterNoSignal {row.Recommendations=append(row.Recommendations,"A later qualifying signal followed an unverified no-signal observation; review recurrence and evidence coverage.")}
		if row.Peers!=nil && row.Peers.Devices>0 {row.Recommendations=append(row.Recommendations,"Compare same-rule, same-source peer records as context only; establish actual signature and environment before transferring any troubleshooting action.")}
		r.Tasks=append(r.Tasks,row)
	}
	sort.Slice(r.Tasks,func(i,j int)bool{a,b:=r.Tasks[i],r.Tasks[j];if a.SourceClass!=b.SourceClass{return a.SourceClass<b.SourceClass};if a.Rule!=b.Rule{return a.Rule<b.Rule};return a.TaskID<b.TaskID})
	return r
}
func (a *app) readEndpointKnowledge(w http.ResponseWriter,r *http.Request)(EndpointKnowledgeReport,bool) {
	if !a.admin(w,r) {return EndpointKnowledgeReport{},false}
	a.s.mu.Lock();defer a.s.mu.Unlock()
	id:=r.PathValue("id")
	d,ok:=a.s.s.Devices[id]
	if !ok || d.ID!=id || !uuidRE.MatchString(id) {fail(w,404,"device not found");return EndpointKnowledgeReport{},false}
	return makeEndpointKnowledge(a.s.s,id,time.Now().UTC()),true
}
func (a *app) getEndpointKnowledge(w http.ResponseWriter,r *http.Request) {
	if out,ok:=a.readEndpointKnowledge(w,r);ok {jsonOut(w,200,out)}
}
var endpointKnowledgeTemplate=template.Must(template.New("endpoint-knowledge").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>Diagnostic knowledge review</title><style>body{font:16px system-ui;max-width:1100px;margin:2rem auto;padding:1rem;color:#172337}article{border-top:1px solid #ddd;padding:1rem 0}p{line-height:1.5}</style><a href="/lab/unified-diagnostics-report/{{.DeviceID}}">Current diagnostics</a> · <a href="/lab/maintenance-report/{{.DeviceID}}">Maintenance</a> · <a href="/lab/endpoint-knowledge/{{.DeviceID}}">JSON</a><h1>Diagnostic knowledge review</h1><p>{{.DeviceID}} · {{.AsOf}} · {{.Status}} · Peer scan {{.PeerStatus}}</p><p>{{.Limitation}}</p>{{with .PeerSignatures}}<h2>Cross-endpoint numeric stop-code context</h2><p>{{.Status}} · Source {{.Source}} · Compared peers {{.Compared}} · Distinct matching peers {{.Matched}} · Excluded peers {{.Excluded}}</p><p>{{.Limitation}}</p><table><tr><th>Numeric stop code</th><th>Matching peers</th><th>Reviewed finding context</th><th>Persistent findings</th><th>Reported evidence gaps</th><th>History unavailable</th><th>Configuration context</th><th>Comparative configuration context</th></tr>{{range .Groups}}<tr><td>{{.Code}}</td><td>{{.Peers}}</td><td>{{.ReviewedFindingPeers}}</td><td>{{.PersistentFindingPeers}}</td><td>{{.GapFindingPeers}}</td><td>{{.HistoryUnavailablePeers}}</td><td>{{with .Configuration}}<p>Target inventory eligible {{.TargetInventoryAvailable}} · Compared {{.InventoryCompared}} · Same CPU {{.SameCPUs}} · RAM {{.SameRAM}} · Volume {{.SameVolume}} · Full profile {{.SameProfile}}</p><p>Target software eligible {{.TargetSoftwareAvailable}} · Compared {{.SoftwareCompared}} · Shared peers {{.PeersSharingSoftware}} · Shared registrations {{.SharedTotal}}{{if .SharedTruncated}} (display limited){{end}}</p><ul>{{range .Shared}}<li>{{.Name}} · {{.Publisher}} · {{.Version}} · Matching peers {{.Peers}}</li>{{else}}<li>No shared registration observed.</li>{{end}}</ul><p>Driver coverage only · target {{.TargetDriverAvailable}} · eligible peers {{.DriverEligiblePeers}}</p>{{end}}</td><td>{{with .Contrast}}<p>{{.Status}} · Matching-code peers {{.MatchingPeers}} · Code not observed peers {{.OtherPeers}}</p><p>Code not observed means absent from the bounded eligible dossier, not healthy or a verified negative.</p>{{range .Registrations}}<p>{{.Name}} · {{.Publisher}} · {{.Version}} · Matching {{.Matching}} · Code not observed {{.Other}}</p>{{end}}<p>{{.Limitation}}</p>{{end}}</td></tr>{{else}}<tr><td colspan="8">No eligible numeric signature comparison.</td></tr>{{end}}</table>{{end}}{{range .Tasks}}<article><h2>{{.Rule}} · {{.SourceClass}}</h2><p>{{.TaskID}} · {{.Stage}} · Current signal {{.CurrentSignal}} · {{.Reassessment}} · {{.HistoryStatus}}</p><h3>Previous reported actions</h3>{{range .Attempts}}<p>{{.ActionAt}} · {{.Disposition}} · Reviewed {{.ReviewedAt}} · {{.Outcome}} (unverified)</p>{{with .Finding}}<p>Operator-reported finding: {{.Kind}} · {{.Source}} {{.Stream}}{{with .CollectedAt}} · Snapshot {{.}}{{end}}{{with .SampleAt}} · Sample {{.}}{{end}}{{if .Records}} · Snapshot record sample {{.Records}}{{end}}. Unverified assertion; references are server-captured context, not proof of inspection.</p>{{end}}{{else}}<p>No valid retained reviewed attempt.</p>{{end}}{{with .Feedback}}<h3>Reviewed maintenance feedback</h3><p>{{.Status}} · Reviewed attempts {{.Reviewed}} · Follow-up checks {{.Total}}{{if .Truncated}} (display limited){{end}}</p><table><tr><th>Reported disposition</th><th>Reviewed</th><th>Persistent</th><th>No signal (unverified)</th><th>Inconclusive</th></tr>{{range .Dispositions}}<tr><td>{{.Disposition}}</td><td>{{.Reviewed}}</td><td>{{.Persistent}}</td><td>{{.QuietUnverified}}</td><td>{{.Inconclusive}}</td></tr>{{else}}<tr><td colspan="5">No reviewed attempt.</td></tr>{{end}}</table><ul>{{range .Checks}}<li>Action revision {{.Revision}} · {{.Check}}</li>{{else}}<li>No additional feedback check.</li>{{end}}</ul>{{with .Findings}}<h4>Reviewed finding context</h4><p>{{.Status}} · With finding {{.WithFinding}} · Without finding {{.WithoutFinding}}</p>{{range .Categories}}<p>{{.Kind}} · Reviewed {{.Reviewed}} · Persistent {{.Persistent}} · No signal (unverified) {{.QuietUnverified}} · Inconclusive {{.Inconclusive}} · {{.FollowUp}}</p>{{end}}<p>{{.Limitation}}</p>{{end}}<p>{{.Limitation}}</p>{{end}}{{with .Peers}}<h3>Same-rule peer context</h3><p>Devices {{.Devices}} · Current {{.Current}} · Persistent attempts {{.Persistent}} · No signal unverified {{.NoSignal}} · Inconclusive {{.Inconclusive}}</p>{{end}}<h3>Review recommendations</h3><ul>{{range .Recommendations}}<li>{{.}}</li>{{end}}</ul></article>{{else}}<p>No retained maintenance task.</p>{{end}}<h2>Current investigation hypotheses</h2>{{range .Diagnostics.Hypotheses}}<p>{{.Code}} · {{.SourceClass}} · {{.ReviewPriority}} · {{.NextCheck}}</p>{{else}}<p>No supported current hypothesis; not proof of health.</p>{{end}}</html>`))
func (a *app) endpointKnowledgePage(w http.ResponseWriter,r *http.Request) {
	if out,ok:=a.readEndpointKnowledge(w,r);ok {w.Header().Set("Content-Type","text/html; charset=utf-8");_ = endpointKnowledgeTemplate.Execute(w,out)}
}

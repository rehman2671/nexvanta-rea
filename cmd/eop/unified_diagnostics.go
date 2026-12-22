package main

import (
	"html/template"
	"net/http"
	"time"
)

type UnifiedDiagnosticFinding struct {
	Code string `json:"code"`
	SourceClass string `json:"source_class"`
	Evidence string `json:"evidence"`
	At *time.Time `json:"at,omitempty"`
	SystemRecords []uint64 `json:"system_record_ids,omitempty"`
	ApplicationRecords []uint64 `json:"application_record_ids,omitempty"`
	EarlierApplicationRecords []uint64 `json:"earlier_application_record_ids,omitempty"`
	CPU int `json:"cpu_bp,omitempty"`
	RAM int `json:"ram_bp,omitempty"`
	Disk int `json:"os_volume_used_bp,omitempty"`
	NextCheck string `json:"next_check"`
}

type UnifiedDiagnosticCoverage struct {
	Stream string `json:"stream"`
	Status string `json:"status"`
}

type UnifiedDiagnosticReport struct {
	RestartInvestigation *RestartInvestigationReport `json:"restart_investigation,omitempty"`
	Hypotheses []UnifiedDiagnosticHypothesis `json:"hypotheses"`
	AsOf time.Time `json:"as_of"`
	DeviceID string `json:"device_id"`
	Status string `json:"status"`
	RootCause string `json:"root_cause"`
	Coverage []UnifiedDiagnosticCoverage `json:"coverage"`
	Findings []UnifiedDiagnosticFinding `json:"findings"`
	Limitation string `json:"limitation"`
}

func makeUnifiedDiagnostics(d Device,now time.Time) UnifiedDiagnosticReport {
	r:=UnifiedDiagnosticReport{AsOf:now,DeviceID:d.ID,Status:"evidence_unavailable",RootCause:"unknown",Hypotheses:[]UnifiedDiagnosticHypothesis{},Coverage:[]UnifiedDiagnosticCoverage{},Findings:[]UnifiedDiagnosticFinding{},Limitation:"Deterministic diagnostic review, not a verified cause or health score. Source labels are client assertions. Boot observation is not failure onset. Resource readings and changes are context, not proof of causation. Bounded snapshots, not continuous monitoring. Missing or incomplete evidence does not establish health. No automatic remediation."}
	if d.Disabled { r.Status="device_disabled";return r }
	q:=managementDeviceCoverage(d,now)
	eligible:=func(i int)bool { return q[i]=="native" || q[i]=="synthetic" }
	for i,name:=range []string{"performance","system","application","inventory","drivers","software"} {
		r.Coverage=append(r.Coverage,UnifiedDiagnosticCoverage{name,q[i]})
		if eligible(i) { r.Status="eligible_evidence_no_findings" }
	}
	add:=func(f UnifiedDiagnosticFinding) { r.Findings=append(r.Findings,f);r.Status="review_findings" }
	var sys *StoredReliability
	var app *StoredApplication
	if eligible(1) {
		sys=d.Reliability
		v:=makeReport(d.ID,sys,now)
		if v.Correlation!=nil && v.Correlation.Status=="candidate_associations" && v.Correlation.RepeatedPattern && len(v.Correlation.Unassigned)==0 {
			ids:=[]uint64{}
			for _,b:=range v.Correlation.Candidates {
				if b.At.Before(v.CollectedAt.Add(-24*time.Hour)) || b.At.After(v.CollectedAt) { continue }
				if b.Classification=="unclean_associated" || b.Classification=="bugcheck_associated" { ids=append(ids,b.BootRecords...) }
			}
			add(UnifiedDiagnosticFinding{Code:"repeated_unexpected_boot_candidates",SourceClass:q[1],Evidence:"Repeated unexpected boot candidates in retained system records; failure onset and cause unknown.",SystemRecords:ids,NextCheck:"Review distinct boot sessions, bugcheck/dump metadata and power or thermal evidence."})
		} else if v.Event41Count>=2 {
			add(UnifiedDiagnosticFinding{Code:"repeated_unclean_markers_unresolved",SourceClass:q[1],Evidence:"Multiple Event 41 markers; distinct unexpected boots are not established.",NextCheck:"Review system record IDs and boot session boundaries in the reliability report."})
		}
		if v.Event41Count>0 || v.State=="restart_or_crash_markers_observed" {
			ids:=[]uint64{}
			for _,e:=range v.Evidence { k:=eventKind(e.Provider,e.EventID);if k=="unclean_marker" || k=="unclean_shutdown_marker" { ids=append(ids,e.RecordID) } }
			if len(ids)>0 { add(UnifiedDiagnosticFinding{Code:"unclean_restart_markers",SourceClass:q[1],SystemRecords:ids,Evidence:"Unclean shutdown or restart markers are present; power loss and crash cannot be distinguished from these markers alone.",NextCheck:"Review independent power and boot evidence."}) }
		}
		if v.BugcheckMarkers>0 { ids:=[]uint64{};for _,e:=range v.Evidence { k:=eventKind(e.Provider,e.EventID);if k=="bugcheck_marker" || (k=="unclean_marker" && e.Bugcheck!=nil && *e.Bugcheck!=0) { ids=append(ids,e.RecordID) } };add(UnifiedDiagnosticFinding{Code:"bugcheck_markers",SourceClass:q[1],SystemRecords:ids,Evidence:"Bugcheck markers are present; driver, hardware and software cause are not established.",NextCheck:"Collect authorized dump metadata and compare failure signatures."}) }
	}
	if eligible(2) {
		app=d.Application
		v:=makeApplicationReport(d.ID,app,now)
		for _,g:=range v.Groups {
			if g.Repeated { add(UnifiedDiagnosticFinding{Code:"repeated_application_signature",SourceClass:q[2],Evidence:"Repeated application fault record signature; records may not be independent crashes.",ApplicationRecords:g.RecordIDs,NextCheck:"Verify application and module versions; review authorized crash evidence."}) }
		}
	}
	if eligible(0) {
		p:=d.Performance
		var correlated *StoredReliability
		if sys!=nil && q[0]==q[1] { correlated=sys }
		v:=makePerformanceReport(d.ID,p,correlated,now)
		for _,b:=range v.PreBoot {
			for _,sample:=range b.Samples {
				if sample.CPU<9000 && sample.RAM<9000 && sample.Disk<9000 { continue }
				t:=sample.At
				add(UnifiedDiagnosticFinding{Code:"resource_pressure_before_boot_observation",SourceClass:q[0],Evidence:"At least one reported resource reading reached 90%; sampled before boot observation, not necessarily before failure. Disk is volume occupancy, not I/O latency.",At:&t,SystemRecords:b.BootRecords,CPU:sample.CPU,RAM:sample.RAM,Disk:sample.Disk,NextCheck:"Compare resource trends and independent failure evidence; do not infer a reboot cause from utilization."})
				break
			}
		}
		last:=p.Snapshot.Samples[len(p.Snapshot.Samples)-1]
		if last.CPU>=9000 || last.RAM>=9000 || last.Disk>=9000 {
			t:=last.At
			add(UnifiedDiagnosticFinding{Code:"current_resource_pressure",SourceClass:q[0],Evidence:"Latest eligible sample reached the provisional 90% review threshold for CPU, RAM or volume occupancy; not a sustained trend.",At:&t,CPU:last.CPU,RAM:last.RAM,Disk:last.Disk,NextCheck:"Collect additional samples and review authorized workload and capacity evidence."})
		}
	}
	if sys!=nil {
		if q[1]!=q[2] { app=nil }
		c:=makeChangeReport(d.ID,sys,app,now)
		for _,l:=range c.Links {
			t:=l.At
			f:=UnifiedDiagnosticFinding{Code:"prior_update_marker_association",SourceClass:q[1],Evidence:"A prior update marker falls in the existing temporal review window; update identity and causal relationship are unverified.",At:&t,SystemRecords:append([]uint64{},l.PriorUpdateRecords...),NextCheck:"Verify update identity, compare earlier failure signatures and unaffected endpoints."}
			if l.Channel=="System" { f.SystemRecords=append(f.SystemRecords,l.Records...) } else { f.ApplicationRecords=l.Records }
			if len(l.EarlierMatchingAppRecords)>0 { f.EarlierApplicationRecords=append([]uint64{},l.EarlierMatchingAppRecords...);f.Evidence+=" Matching application records also predate the update marker." }
			add(f)
		}
	}
	if eligible(4) {
		v:=makeDriverReport(d,now)
		if v.ChangeStatus=="tuple_difference_observed" { t:=d.Drivers.Snapshot.CollectedAt;add(UnifiedDiagnosticFinding{Code:"driver_registration_difference",SourceClass:q[4],At:&t,Evidence:"Driver tuple differences observed between retained snapshots; change time and causal relationship unknown.",NextCheck:"Verify driver identity and installation history before comparing to failure records."}) }
	}
	if eligible(5) {
		v:=makeSoftwareReport(d,now)
		if v.ChangeStatus=="tuple_difference_observed" { t:=d.Software.Snapshot.CollectedAt;add(UnifiedDiagnosticFinding{Code:"software_registration_difference",SourceClass:q[5],At:&t,Evidence:"Software registration differences observed between retained snapshots; not proof of installation or cause.",NextCheck:"Review actual approved software change history and relevant application evidence."}) }
	}
	r.RestartInvestigation=makeRestartInvestigation(d,r,now)
	r.Hypotheses=diagnosticHypothesesFromReport(r).Hypotheses
	return r
}

func (a *app) readUnifiedDiagnostics(w http.ResponseWriter,r *http.Request)(UnifiedDiagnosticReport,bool) {
	if !a.admin(w,r) { return UnifiedDiagnosticReport{},false }
	a.s.mu.Lock()
	id:=r.PathValue("id")
	d,ok:=a.s.s.Devices[id]
	if !ok || d.ID!=id { a.s.mu.Unlock();fail(w,404,"device not found");return UnifiedDiagnosticReport{},false }
	out:=makeUnifiedDiagnostics(d,time.Now().UTC())
	a.s.mu.Unlock()
	return out,true
}

func (a *app) exportUnifiedDiagnostics(w http.ResponseWriter,r *http.Request) {
	if out,ok:=a.readUnifiedDiagnostics(w,r);ok { writeDiagnosticExport(w,out) }
}

func (a *app) getUnifiedDiagnostics(w http.ResponseWriter,r *http.Request) {
	if out,ok:=a.readUnifiedDiagnostics(w,r);ok { jsonOut(w,200,out) }
}

var unifiedDiagnosticTemplate=template.Must(template.New("unified-diagnostics").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Unified endpoint diagnostics</title><style>body{font:16px system-ui;max-width:1100px;margin:2rem auto;padding:1rem;color:#172337}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.5rem;border-bottom:1px solid #ddd}th{background:#e8edf4}p{line-height:1.5}article{border-top:1px solid #ddd;padding:.5rem 0}</style><a href="/">Endpoints</a> · <a href="/lab/unified-diagnostics/{{.DeviceID}}">JSON</a> · <a href="/lab/unified-diagnostics-export/{{.DeviceID}}">Download diagnostic JSON</a> · <a href="/lab/restart-case-history-report/{{.DeviceID}}">Restart case history</a> · <a href="/lab/diagnostic-hypotheses/{{.DeviceID}}">Hypotheses JSON</a> · <a href="/lab/endpoint-knowledge-report/{{.DeviceID}}">Diagnostic knowledge</a> · <a href="/lab/early-warnings-report/{{.DeviceID}}">Early warnings</a> · <a href="/lab/reports/{{.DeviceID}}">Reliability</a> · <a href="/lab/application-report/{{.DeviceID}}">Application</a> · <a href="/lab/performance-report/{{.DeviceID}}">Performance</a> · <a href="/lab/change-report/{{.DeviceID}}">Change</a><h1>Unified endpoint diagnostics</h1><p>{{.DeviceID}} · {{.AsOf}} · {{.Status}}</p><p>Root cause: {{.RootCause}}. {{.Limitation}}</p><h2>Evidence coverage</h2><table><tr><th>Stream</th><th>Status</th></tr>{{range .Coverage}}<tr><td>{{.Stream}}</td><td>{{.Status}}</td></tr>{{end}}</table>{{with .RestartInvestigation}}<h2>Restart investigation dossier</h2><p>{{.Status}} · {{.SourceClass}} · Root cause: {{.RootCause}}</p><p>{{.Limitation}}</p><p>Unexpected boot candidates in 24h: {{.Unexpected24h}} · Unassigned markers: {{.UnassignedRecords}}</p>{{range .Boots}}<article><h3>{{.At}} — {{.Classification}}</h3><p>Boot records {{.BootRecords}} · Unclean records {{.UncleanRecords}} · Bugcheck records {{.BugcheckRecords}} · Initiated records {{.InitiatedRecords}}</p>{{if .BugcheckCodes}}<p>Reported nonzero bugcheck codes: {{.BugcheckCodes}}</p>{{end}}<p>{{.FailureMode}}</p><p>Signature evidence: {{.SignatureStatus}}</p>{{range .Signatures}}<h4>{{.Hex}} — {{.Name}}</h4><p>{{.Meaning}} · {{.Area}} · Records {{.RecordIDs}}</p><p>{{.NextCheck}}</p>{{if .Reference}}<p><a href="{{.Reference}}" rel="noreferrer">Microsoft bugcheck reference</a></p>{{end}}{{end}}{{with .UpdateContext}}<p>Prior update marker: {{.At}} · Records {{.RecordIDs}} · Gap {{.GapSeconds}} seconds. {{.Interpretation}}</p>{{end}}{{range .Context}}<p>Context: {{.Code}} · {{.Evidence}} · System record IDs {{.SystemRecords}}</p>{{end}}<p>Missing evidence:</p><ul>{{range .MissingEvidence}}<li>{{.}}</li>{{end}}</ul><p>Next check: {{.NextCheck}}</p></article>{{else}}<p>No eligible boot candidate dossier; not proof of health.</p>{{end}}<h3>Adjacent same-signature boot intervals</h3><p>Observation spacing only; not uptime, failure onset or a prediction.</p>{{range .RecurrenceIntervals}}<p>{{.EarlierAt}} (record {{.EarlierRecord}}) to {{.LaterAt}} (record {{.LaterRecord}}): {{.GapSeconds}} seconds · Bugcheck {{.Code}} · Signature records {{.EarlierSignatureRecords}} → {{.LaterSignatureRecords}}</p>{{else}}<p>No eligible adjacent interval.</p>{{end}}<h3>Restart investigation review order</h3><p>Ordered by eligible interval count, then latest observation. Not severity, root-cause probability or prediction.</p>{{range .ReviewItems}}<article><p>Bugcheck {{.Code}} · {{.IntervalCount}} eligible intervals · spacing {{.MinGapSeconds}}–{{.MaxGapSeconds}} seconds · latest {{.LatestAt}}</p><p>Boot records {{.BootRecords}} · Signature records {{.SignatureRecords}}</p><p>{{.NextCheck}}</p></article>{{else}}<p>No eligible recurrence review item; not proof of health.</p>{{end}}<h3>Recommended evidence checks</h3><p>Read-only investigation guidance; no collection or action is performed.</p>{{range .Recommendations}}<article><h4>{{.Name}} — {{.ReviewArea}}</h4><p>Boot records {{.BootRecords}} · Signature records {{.SignatureRecords}}</p><ul>{{range .RequestedEvidence}}<li>{{.}}</li>{{end}}</ul><p>{{.NextCheck}}</p>{{if .Reference}}<p><a href="{{.Reference}}" rel="noreferrer">Microsoft bugcheck reference</a></p>{{end}}<p>{{.Limitation}}</p></article>{{else}}<p>No eligible recommendation; not proof of health.</p>{{end}}<h3>Diagnostic evidence quality</h3>{{with .EvidenceQuality}}<p>{{.Status}} · Source {{.SourceClass}} · Root cause {{.RootCauseStatus}}</p><p>Observed boot records {{.BootRecords}} · Reported signature records {{.SignatureRecords}}</p><p>Conflicting records {{.ConflictRecords}} · Unassigned records {{.UnassignedRecords}}</p><p>Unverified checks (not proof of missing data):</p><ul>{{range .UnverifiedChecks}}<li>{{.}}</li>{{end}}</ul>{{end}}<h3>Bounded historical interval comparison</h3><p>{{.History.Status}} — {{.History.Limitation}}</p>{{if ne .History.Status "evidence_unavailable"}}<p>Earlier: {{.History.WindowStart}} to {{.History.Boundary}} (exclusive). Recent: {{.History.Boundary}} to {{.History.WindowEnd}}.</p>{{end}}{{range .History.Items}}<article><h4>Reported bugcheck {{.Code}}</h4><p>Earlier intervals {{len .Earlier}} · Recent intervals {{len .Recent}} · Boundary-crossing intervals {{len .Crossing}}</p>{{range .Earlier}}<p>Earlier: {{.GapSeconds}} seconds · Boot records {{.EarlierRecord}} → {{.LaterRecord}} · Signature records {{.EarlierSignatureRecords}} → {{.LaterSignatureRecords}}</p>{{end}}{{range .Recent}}<p>Recent: {{.GapSeconds}} seconds · Boot records {{.EarlierRecord}} → {{.LaterRecord}} · Signature records {{.EarlierSignatureRecords}} → {{.LaterSignatureRecords}}</p>{{end}}{{range .Crossing}}<p>Crossing: {{.GapSeconds}} seconds · Boot records {{.EarlierRecord}} → {{.LaterRecord}} · Signature records {{.EarlierSignatureRecords}} → {{.LaterSignatureRecords}}</p>{{end}}</article>{{else}}<p>No eligible interval comparison; not proof of health.</p>{{end}}<h3>Observed recurrence spacing comparison</h3><p>{{.Spacing.Status}} — {{.Spacing.Limitation}}</p>{{range .Spacing.Items}}<article><h4>Bugcheck {{.Code}} — {{.Status}}</h4><p>Earlier intervals {{.EarlierCount}} · Recent intervals {{.RecentCount}}</p>{{if ne .Status "insufficient_comparable_intervals"}}<p>Earlier range {{.EarlierMin}}–{{.EarlierMax}} seconds · Recent range {{.RecentMin}}–{{.RecentMax}} seconds</p>{{end}}</article>{{else}}<p>No eligible spacing comparison.</p>{{end}}<h3>Consolidated restart investigation summary</h3><p>{{.Summary.Status}} · Source {{.Summary.SourceClass}} · Evidence {{.Summary.EvidenceStatus}} · Root cause {{.Summary.RootCauseStatus}}</p><p>Observed boot records {{.Summary.BootRecordCount}} · Signature records {{.Summary.SignatureRecordCount}} · History {{.Summary.HistoryStatus}} · Spacing {{.Summary.SpacingStatus}}</p><p>Conflicting records {{.Summary.ConflictRecords}} · Unassigned records {{.Summary.UnassignedRecords}}</p><ul>{{range .Summary.UnverifiedChecks}}<li>{{.}}</li>{{end}}</ul>{{range .Summary.Items}}<article><h4>Reported bugcheck {{.Code}}</h4><p>Eligible intervals {{.IntervalCount}} · Spacing {{.SpacingStatus}}</p><p>Boot records {{.BootRecords}} · Signature records {{.SignatureRecords}}</p><p>{{.NextCheck}}</p><ul>{{range .RequestedEvidence}}<li>{{.}}</li>{{end}}</ul></article>{{else}}<p>No consolidated recurrence review row.</p>{{end}}<p>{{.Summary.Limitation}}</p><h3>Retained investigation progress</h3><p>{{.Progress.Status}} — {{.Progress.Limitation}}</p><p>Rejected active incidents {{.Progress.Rejected}}</p>{{range .Progress.Items}}<article><h4>Incident {{.IncidentID}}</h4><p>Source {{.Source}} · Stage {{.Stage}} · Revision {{.Revision}} · Opened {{.OpenedAt}} · Updated {{.UpdatedAt}}</p><p>Reported actions {{.ReportedActions}}{{if .LastActionRevision}} · Last action revision {{.LastActionRevision}}{{end}}</p><p>{{.NextReview}}</p><p><strong>Active recovery:</strong> {{.Recovery.Status}} · Receipt freshness {{.Recovery.Freshness}} · Verified resolution {{.Recovery.Verified}}{{with .Recovery.LastReceived}} · Last receipt {{.}}{{end}}{{if .Recovery.Samples}} · Retained samples {{.Recovery.Samples}}{{end}}{{if .Recovery.RecurrenceRecord}} · Recurrence record {{.Recovery.RecurrenceRecord}}{{end}}{{if .Recovery.RecurrenceCode}} · Reported bugcheck {{.Recovery.RecurrenceCode}}{{end}}</p><p><strong>Recovery decision support:</strong> {{.Decision.Code}} — {{.Decision.Request}}{{if .Decision.ActionRevision}} · Action revision {{.Decision.ActionRevision}}{{end}}{{if .Decision.RecurrenceRecord}} · Evidence record {{.Decision.RecurrenceRecord}}{{end}}</p></article>{{else}}<p>No eligible retained active incident.</p>{{end}}<h3>Investigation evidence checklist</h3><p>{{.Plan.Status}} — {{.Plan.Limitation}}</p><ul>{{range .Plan.EvidenceChecks}}<li>{{.}}</li>{{end}}</ul>{{range .Plan.Items}}<article><h4>Reported bugcheck {{.Code}}</h4><p>Boot records {{.BootRecords}} · Signature records {{.SignatureRecords}}</p><ul>{{range .CurrentChecks}}<li>{{.}}</li>{{end}}</ul><p>{{.NextCheck}}</p><ul>{{range .HistoricalChecks}}<li>{{.Request}} ({{.CaseCount}} matching cases)</li>{{end}}</ul></article>{{else}}<p>No eligible signature-specific checklist.</p>{{end}}<h3>Historical restart case matches</h3><p>{{.CaseMatches.Status}} — {{.CaseMatches.Limitation}}</p>{{range .CaseMatches.Items}}<article><h4>Reported bugcheck {{.Code}}</h4><p>Current evidence begins {{.EarliestCurrentEvidence}} · Boot records {{.CurrentBootRecords}} · Signature records {{.CurrentSignatureRecords}} · Matching retained cases {{.MatchingCases}} · Details shown {{len .Cases}}</p><p>All matching retained outcomes: selected failure {{.Outcomes.SelectedFailure}} · Quiet window unverified {{.Outcomes.QuietUnverified}} · Quiet window stale at closure {{.Outcomes.QuietStale}} · Not established {{.Outcomes.NotEstablished}}. Not a success rate.</p>{{range .HistoricalChecks}}<p><strong>Historical evidence check:</strong> {{.Request}} ({{.CaseCount}} matching cases)</p>{{else}}<p>No eligible historical evidence check.</p>{{end}}{{range .Cases}}<p>Case {{.IncidentID}} · Closed unverified {{.ClosedAt}} · Opening records {{.OpeningRecords}} · Last action revision {{.ActionRevision}} · Post-action evidence {{.Resolution.Status}} {{.Resolution.SignatureRelation}}. Not a verified fix.</p>{{end}}</article>{{else}}<p>No eligible historical case match.</p>{{end}}<h3>Repeated failure signatures</h3><p>Knowledge revision: {{.SignatureKnowledgeVersion}}. Repeated numeric stop codes do not establish a shared cause.</p>{{range .RepeatedSignatures}}<p>{{.Hex}} — {{.Name}} · {{.CandidateCount}} distinct boot candidates · Boot records {{.BootRecords}}. {{.NextCheck}}</p>{{else}}<p>No eligible repeated signature pattern.</p>{{end}}{{end}}<h2>Review findings</h2>{{range .Findings}}<article><h3>{{.Code}}</h3><p>{{.SourceClass}} {{with .At}} · {{.}}{{end}} · {{.Evidence}}</p><p>System record IDs {{.SystemRecords}} · Application record IDs {{.ApplicationRecords}} · Earlier matching application IDs {{.EarlierApplicationRecords}}</p>{{if or (eq .Code "current_resource_pressure") (eq .Code "resource_pressure_before_boot_observation")}}<p>CPU {{.CPU}} bp · RAM {{.RAM}} bp · OS volume {{.Disk}} bp (100 bp = 1%)</p>{{end}}<p><strong>Next check:</strong> {{.NextCheck}}</p></article>{{else}}<p>No supported review finding; not proof of health.</p>{{end}}<h2>Investigation hypotheses</h2><p>Priorities are review order, not causal probability. Finding indices in the JSON are zero-based.</p>{{range .Hypotheses}}<article><h3>{{.Code}}</h3><p>{{.SourceClass}} · {{.ReviewPriority}} · {{.EvidenceStrength}}</p><p>Supporting finding indices {{.Supporting}} · Counterevidence indices {{.CounterEvidence}}</p>{{range .Limitations}}<p>{{.}}</p>{{end}}<p>Missing evidence:</p><ul>{{range .MissingEvidence}}<li>{{.}}</li>{{end}}</ul><p><strong>Next check:</strong> {{.NextCheck}}</p></article>{{else}}<p>No supported hypothesis; not proof of health.</p>{{end}}</html>`))

func (a *app) unifiedDiagnosticsPage(w http.ResponseWriter,r *http.Request) {
	if out,ok:=a.readUnifiedDiagnostics(w,r);ok {
		w.Header().Set("Content-Type","text/html; charset=utf-8")
		_ = unifiedDiagnosticTemplate.Execute(w,out)
	}
}

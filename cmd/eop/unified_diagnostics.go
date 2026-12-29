package main

import (
	"html/template"
	"eop.local/s1lab/internal/hardwarecorrelation"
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
	HardwareCorrelation *hardwarecorrelation.Report `json:"hardware_correlation,omitempty"`
	ThermalHealth *ThermalHealthReport `json:"thermal_health,omitempty"`
	StorageHealth *StorageHealthReport `json:"storage_health,omitempty"`
	HardwareEvents *HardwareEventReview `json:"hardware_events,omitempty"`
	HardwareDriver *HardwareDriverReview `json:"hardware_driver_review,omitempty"`
	RestartInvestigation *RestartInvestigationReport `json:"restart_investigation,omitempty"`
	TemporalEvidence *UnifiedTemporalReport `json:"temporal_evidence,omitempty"`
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
	if r.RestartInvestigation!=nil { r.RestartInvestigation.MaintenanceContext=makeRestartMaintenanceContext(d,r.RestartInvestigation,now) }
	r.TemporalEvidence=makeTemporalEvidence(d,r.RestartInvestigation,q)
	r.HardwareDriver=makeHardwareDriverReview(d,r,now)
	r.HardwareEvents=makeHardwareEventReview(d,r,now)
	if d.StorageHealth!=nil { review:=makeStorageHealthReport(d,now);r.StorageHealth=&review }
	if d.ThermalHealth!=nil { review:=makeThermalHealthReport(d,now);r.ThermalHealth=&review }
	r.HardwareCorrelation=makeHardwareCorrelation(r,now)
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

func (a *app) getUnifiedDiagnostics(w http.ResponseWriter,r *http.Request) {
	if out,ok:=a.readUnifiedDiagnostics(w,r);ok { jsonOut(w,200,out) }
}

var unifiedDiagnosticTemplate=template.Must(template.New("unified-diagnostics").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Unified endpoint diagnostics</title><style>body{font:16px system-ui;max-width:1100px;margin:2rem auto;padding:1rem;color:#172337}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.5rem;border-bottom:1px solid #ddd}th{background:#e8edf4}p{line-height:1.5}article{border-top:1px solid #ddd;padding:.5rem 0}</style><a href="/">Endpoints</a> · <a href="/lab/unified-diagnostics/{{.DeviceID}}">JSON</a> · <a href="/lab/unified-diagnostics-export/{{.DeviceID}}">Download JSON dossier</a> · <a href="/lab/diagnostic-hypotheses/{{.DeviceID}}">Hypotheses JSON</a> · <a href="/lab/endpoint-workbench-report/{{.DeviceID}}">Investigation workbench</a> · <a href="/lab/endpoint-knowledge-report/{{.DeviceID}}">Diagnostic knowledge</a> · <a href="/lab/early-warnings-report/{{.DeviceID}}">Early warnings</a> · <a href="/lab/reports/{{.DeviceID}}">Reliability</a> · <a href="/lab/application-report/{{.DeviceID}}">Application</a> · <a href="/lab/performance-report/{{.DeviceID}}">Performance</a> · <a href="/lab/change-report/{{.DeviceID}}">Change</a><h1>Unified endpoint diagnostics</h1><p>{{.DeviceID}} · {{.AsOf}} · {{.Status}}</p><p>Root cause: {{.RootCause}}. {{.Limitation}}</p><h2>Evidence coverage</h2><table><tr><th>Stream</th><th>Status</th></tr>{{range .Coverage}}<tr><td>{{.Stream}}</td><td>{{.Status}}</td></tr>{{end}}</table>{{with .RestartInvestigation}}<h2>Restart investigation dossier</h2><p>{{.Status}} · {{.SourceClass}} · Root cause: {{.RootCause}}</p><p>{{.Limitation}}</p><p>Unexpected boot candidates in 24h: {{.Unexpected24h}} · Unassigned markers: {{.UnassignedRecords}}</p>{{range .Boots}}<article><h3>{{.At}} — {{.Classification}}</h3><p>Boot records {{.BootRecords}} · Unclean records {{.UncleanRecords}} · Bugcheck records {{.BugcheckRecords}} · Initiated records {{.InitiatedRecords}}</p>{{if .BugcheckCodes}}<p>Reported nonzero bugcheck codes: {{.BugcheckCodes}}</p>{{end}}<p>{{.FailureMode}}</p><p>Signature evidence: {{.SignatureStatus}}</p>{{range .Signatures}}<h4>{{.Hex}} — {{.Name}}</h4><p>{{.Meaning}} · {{.Area}} · Records {{.RecordIDs}}</p><p>{{.NextCheck}}</p>{{if .Reference}}<p><a href="{{.Reference}}" rel="noreferrer">Microsoft bugcheck reference</a></p>{{end}}{{end}}{{with .UpdateContext}}<p>Prior update marker: {{.At}} · Records {{.RecordIDs}} · Gap {{.GapSeconds}} seconds. {{.Interpretation}}</p>{{end}}{{range .Context}}<p>Context: {{.Code}} · {{.Evidence}} · System record IDs {{.SystemRecords}}</p>{{end}}<p>Missing evidence:</p><ul>{{range .MissingEvidence}}<li>{{.}}</li>{{end}}</ul><p>Next check: {{.NextCheck}}</p></article>{{else}}<p>No eligible boot candidate dossier; not proof of health.</p>{{end}}{{with .MaintenanceContext}}<h3>Historical restart maintenance context</h3><p>{{.Status}} · {{.SourceClass}} {{.TaskID}}</p><p>{{.Limitation}}</p>{{range .Attempts}}<p>Action revision {{.ActionRevision}} · {{.ActionAt}} · {{.Disposition}} · Reviewed {{.ReviewedAt}} · {{.Outcome}} (unverified) · Signature comparison {{.SignatureComparison}} · Later same numeric-code observations {{len .LaterSameCode}} · Later unexpected boot records {{.LaterBootRecords}}</p>{{with .Finding}}<p>Operator-reported finding: {{.Kind}} · {{.Source}} {{.Stream}}{{with .CollectedAt}} · Snapshot {{.}}{{end}}{{with .SampleAt}} · Sample {{.}}{{end}}{{if .Records}} · Snapshot record sample {{.Records}}{{end}}. Unverified assertion; references are server-captured context, not proof of inspection.</p>{{end}}{{else}}<p>No eligible reviewed attempt in supplied history.</p>{{end}}{{with .Feedback}}<h4>Reviewed maintenance feedback</h4><p>{{.Status}} · Reviewed {{.Reviewed}} · Follow-up checks {{.Total}}</p>{{with .Findings}}<h5>Reviewed finding context</h5><p>{{.Status}} · With finding {{.WithFinding}} · Without finding {{.WithoutFinding}}</p>{{range .Categories}}<p>{{.Kind}} · Reviewed {{.Reviewed}} · Persistent {{.Persistent}} · No signal (unverified) {{.QuietUnverified}} · Inconclusive {{.Inconclusive}}</p>{{end}}{{end}}{{range .Checks}}<p>Action revision {{.Revision}} · {{.Check}}</p>{{end}}<p>{{.Limitation}}</p>{{end}}{{end}}{{with $.TemporalEvidence}}<h2>Temporal evidence around boot observations</h2><p>{{.Status}} · Source {{.SourceClass}} · Boot candidates {{.Total}}{{if .Truncated}} · Additional candidates omitted{{end}}</p><p>{{.Limitation}}</p>{{range .Boots}}<article><h3>Boot observation {{.Boot.At}} · record {{.Boot.Record}}</h3><h4>Prior sustained resource pressure</h4><p>Prior pressure: {{.PriorPressure.Status}} · Samples {{.PriorPressure.SampleCount}} · CPU {{.PriorPressure.CPU.Status}} · RAM {{.PriorPressure.RAM.Status}}</p>{{if .PriorPressure.CPU.LatestQualifyingRun}}<p>CPU sustained sample run {{.PriorPressure.CPU.LatestQualifyingRun.Start}} to {{.PriorPressure.CPU.LatestQualifyingRun.End}} · samples {{.PriorPressure.CPU.LatestQualifyingRun.Samples}} · Peak {{.PriorPressure.CPU.LatestQualifyingRun.Peak}} bp</p>{{end}}{{if .PriorPressure.RAM.LatestQualifyingRun}}<p>RAM sustained sample run {{.PriorPressure.RAM.LatestQualifyingRun.Start}} to {{.PriorPressure.RAM.LatestQualifyingRun.End}} · samples {{.PriorPressure.RAM.LatestQualifyingRun.Samples}} · Peak {{.PriorPressure.RAM.LatestQualifyingRun.Peak}} bp</p>{{end}}<p>Nearby application markers {{.ApplicationTotal}}{{if .ApplicationTruncated}} · additional markers omitted{{end}}</p>{{range .Applications}}<p>{{.At}} · record {{.Record}} · {{.Relation}}</p>{{end}}</article>{{else}}<p>No eligible temporal boot windows.</p>{{end}}{{with .RecurringContext}}<h3>Recurring diagnostic context</h3><p>{{.Status}} · independent windows {{.IndependentWindows}} · overlapping windows excluded {{.OverlappingWindows}}</p>{{range .Patterns}}<p>{{.Kind}} · {{.Status}} · reviewable {{.Reviewable}} · observed {{.Observed}} · boot records {{.BootRecords}}</p>{{end}}<p>{{.Limitation}}</p>{{end}}{{end}}<h3>Repeated failure signatures</h3><p>Knowledge revision: {{.SignatureKnowledgeVersion}}. Repeated numeric stop codes do not establish a shared cause.</p>{{range .RepeatedSignatures}}<p>{{.Hex}} — {{.Name}} · {{.CandidateCount}} distinct boot candidates · Boot records {{.BootRecords}}. {{.NextCheck}}</p>{{else}}<p>No eligible repeated signature pattern.</p>{{end}}<h3>Observed recurrence intervals</h3><p>Intervals are between eligible boot observations, not uptime, failure onset, or a prediction.</p>{{range .RecurrenceIntervals}}<p>{{.EarlierAt}} (record {{.EarlierRecord}}) to {{.LaterAt}} (record {{.LaterRecord}}) · {{.GapSeconds}} seconds · reported code {{.Code}} · signature records {{.EarlierSignatureRecords}} / {{.LaterSignatureRecords}}</p>{{else}}<p>No unambiguous adjacent same-signature interval is available.</p>{{end}}<h3>Prioritized evidence review queue</h3><p>{{.ReviewQueueTotal}} review items · truncated: {{.ReviewQueueTruncated}}. Resolve association and conflicting markers before interpreting downstream evidence.</p>{{range .ReviewQueue}}<article><h4>{{.Kind}}</h4><p>Boot records {{.BootRecords}} · evidence records {{.EvidenceRecords}}</p><p>{{.Check}}</p></article>{{else}}<p>No eligible review tasks.</p>{{end}}<h3>Investigation progress</h3><p>{{.Progress.Status}} · rejected lifecycle records {{.Progress.Rejected}}. Operator actions are reported assertions, not verified work or a confirmed repair.</p><p><a href="/lab/restart-case-history-report/{{$.DeviceID}}">Read-only retained closed restart case history</a></p>{{range .Progress.Items}}<article><h4>{{.IncidentID}} · {{.Source}} · {{.Stage}}</h4><p>Revision {{.Revision}} · opened {{.OpenedAt}} · last updated {{.UpdatedAt}} · reported actions {{.ReportedActions}}</p><p>{{.NextReview}}</p><p>Active recovery: {{.Recovery.Status}} · freshness {{.Recovery.Freshness}} · samples {{.Recovery.Samples}}{{if .Recovery.LastReceived}} · received {{.Recovery.LastReceived}}{{end}}{{if .Recovery.RecurrenceRecord}} · recurrence record {{.Recovery.RecurrenceRecord}} · reported code {{.Recovery.RecurrenceCode}}{{end}}</p><p>Recovery decision support: {{.Decision.Code}} · {{.Decision.Request}}</p></article>{{else}}<p>No active retained restart incidents.</p>{{end}}<h3>Historical same-code case matches</h3><p>{{.CaseMatches.Status}} · {{.CaseMatches.Total}} code group(s) · truncated: {{.CaseMatches.Truncated}}. Same-device, same-source numeric-code overlap only; not a confirmed cause, verified fix or success rate.</p>{{range .CaseMatches.Items}}<article><h4>Reported code {{.Code}} · {{.MatchingCases}} retained matches</h4><p>Earliest current evidence {{.EarliestCurrentEvidence}}</p><p>Current boot records {{.CurrentBootRecords}} · signature records {{.CurrentSignatureRecords}}</p><p>Outcomes: selected failure observed {{.Outcomes.SelectedFailure}} · quiet window recorded unverified {{.Outcomes.QuietUnverified}} · stale at closure {{.Outcomes.QuietStale}} · not established {{.Outcomes.NotEstablished}}</p>{{range .Cases}}<p>Case {{.IncidentID}} · closed {{.ClosedAt}} · source {{.Source}} · outcome {{.Resolution.Status}} · opening records {{.OpeningRecords}}</p>{{end}}</article>{{else}}<p>No eligible historical same-code comparison.</p>{{end}}<h3>Bounded historical interval comparison</h3><p>{{.History.Status}} · window {{.History.WindowStart}} to {{.History.WindowEnd}} · boundary {{.History.Boundary}}</p><p>{{.History.Limitation}}</p>{{range .History.Items}}<article><h4>Reported code {{.Code}}</h4><p>Earlier intervals {{len .Earlier}} · recent intervals {{len .Recent}} · boundary-crossing intervals {{len .Crossing}}</p>{{range .Earlier}}<p>Earlier {{.EarlierAt}} → {{.LaterAt}} · observed gap {{.GapSeconds}} seconds</p>{{end}}{{range .Recent}}<p>Recent {{.EarlierAt}} → {{.LaterAt}} · observed gap {{.GapSeconds}} seconds</p>{{end}}{{range .Crossing}}<p>Boundary crossing {{.EarlierAt}} → {{.LaterAt}} · observed gap {{.GapSeconds}} seconds (excluded from comparison)</p>{{end}}</article>{{else}}<p>No eligible intervals in the bounded snapshot.</p>{{end}}<h3>Descriptive spacing review</h3><p>{{.Spacing.Status}}. {{.Spacing.Limitation}}</p>{{range .Spacing.Items}}<p>Code {{.Code}} · {{.Status}} · earlier range {{.EarlierMin}}–{{.EarlierMax}} seconds ({{.EarlierCount}} intervals) · recent range {{.RecentMin}}–{{.RecentMax}} seconds ({{.RecentCount}} intervals)</p>{{end}}<h3>Evidence quality</h3><p>{{.EvidenceQuality.Status}} · root cause {{.EvidenceQuality.RootCauseStatus}} · source {{.EvidenceQuality.SourceClass}}</p><p>Boot records {{.EvidenceQuality.BootRecords}} · signature records {{.EvidenceQuality.SignatureRecords}} · conflicting records {{.EvidenceQuality.ConflictRecords}} · unassigned records {{.EvidenceQuality.UnassignedRecords}}</p><ul>{{range .EvidenceQuality.UnverifiedChecks}}<li>{{.}}</li>{{end}}</ul><h3>Evidence requests for repeated signatures</h3>{{range .Recommendations}}<article><h4>{{.Name}} · reported code {{.Code}} · {{.ReviewArea}}</h4><p>Boot records {{.BootRecords}} · signature records {{.SignatureRecords}}</p><p>Requested evidence: {{.RequestedEvidence}}</p><p>Next check: {{.NextCheck}}</p><p>{{.Limitation}}</p>{{if .Reference}}<p><a href="{{.Reference}}">Official reference</a></p>{{end}}</article>{{else}}<p>No repeated unambiguous signatures qualify for an evidence request.</p>{{end}}<h3>Consolidated restart investigation summary</h3><p>{{.Summary.Version}} · {{.Summary.Status}} · evidence {{.Summary.EvidenceStatus}} · root cause {{.Summary.RootCauseStatus}}</p><p>Source {{.Summary.SourceClass}} · observed boot records {{.Summary.BootRecordCount}} · reported signature records {{.Summary.SignatureRecordCount}}</p><p>History {{.Summary.HistoryStatus}} · spacing {{.Summary.SpacingStatus}}</p><p>{{.Summary.Limitation}}</p><ul>{{range .Summary.UnverifiedChecks}}<li>{{.}}</li>{{end}}</ul>{{range .Summary.Items}}<article><h4>Reported code {{.Code}} · {{.IntervalCount}} validated adjacent intervals</h4><p>Boot records {{.BootRecords}} · signature records {{.SignatureRecords}}</p><p>Spacing {{.SpacingStatus}} · next check {{.NextCheck}}</p><p>Requested evidence {{.RequestedEvidence}}</p></article>{{else}}<p>No consolidated recurrence review rows are eligible.</p>{{end}}<h3>Ordered recurrence review</h3>{{range .ReviewItems}}<p>Code {{.Code}} · {{.IntervalCount}} intervals · latest {{.LatestAt}} · observed gap {{.MinGapSeconds}}–{{.MaxGapSeconds}} seconds · next check {{.NextCheck}}</p>{{else}}<p>No validated recurrence intervals qualify for ordered review.</p>{{end}}<h3>Investigation evidence checklist</h3><p>{{.Plan.Status}} · {{.Plan.Limitation}}</p><ul>{{range .Plan.EvidenceChecks}}<li>{{.}}</li>{{end}}</ul>{{range .Plan.Items}}<article><h4>Reported code {{.Code}}</h4><p>Boot records {{.BootRecords}} · signature records {{.SignatureRecords}}</p><p>Current evidence checks: {{.CurrentChecks}}</p><p>Next check: {{.NextCheck}}</p>{{range .HistoricalChecks}}<p>{{.Code}} · {{.CaseCount}} retained cases · {{.Request}}</p>{{end}}</article>{{else}}<p>No bounded investigation checklist items are eligible.</p>{{end}}{{end}}{{with .HardwareDriver}}<h2>Hardware and driver evidence review</h2><p>{{.Status}} · {{.Limitation}}</p>{{range .Sources}}<h3>{{.SourceClass}}</h3>{{with .Inventory}}<p>Inventory observed {{.CollectedAt}}: {{.VisibleLogicalCPUs}} process-visible logical CPUs, {{.OSVisibleRAMBytes}} OS-visible RAM bytes, {{.OSVolumeCallerTotalBytes}} caller-visible volume bytes.</p>{{end}}<p>Driver comparison: {{.DriverStatus}}</p>{{with .DriverChanges}}<p>Observation interval {{.PreviousAt}} — {{.LatestAt}}. {{.Limitation}}</p><table><tr><th>Local INF</th><th>Newly observed versions</th><th>No longer observed versions</th></tr>{{range .Groups}}<tr><td>{{.INF}}</td><td>{{.Added}}</td><td>{{.Removed}}</td></tr>{{end}}</table>{{end}}{{range .ResourcePressure}}<p>{{.Metric}}: {{.Samples}} consecutive high samples, {{.From}} — {{.To}}, peak {{.PeakBP}} bp. {{.NextCheck}}</p>{{end}}{{range .BootContext}}<p>Boot {{.At}} · {{.BootRecords}} · {{.Relation}}. {{.Interpretation}}</p>{{end}}{{end}}<p>Uncollected evidence: {{.MissingEvidence}}</p>{{end}}{{with .HardwareEvents}}<h2>Hardware event intelligence</h2><p>{{.Status}} · {{.SourceClass}} · {{.Limitation}}</p>{{range .Groups}}<article><h3>{{.Code}}</h3><p>{{.Priority}} · {{len .Records}} selected records in 24h</p>{{range .Records}}<p>{{.At}} · {{.Provider}} / {{.EventID}} · record {{.RecordID}}</p>{{end}}<p>{{.NextCheck}}</p></article>{{end}}{{range .BootContext}}<p>Boot {{.BootAt}} · boot records {{.BootRecords}} · preceding hardware/storage record {{.EventRecord}} · {{.GapSeconds}} seconds. Temporal context only.</p>{{end}}{{end}}{{with .StorageHealth}}<h2>Physical storage health</h2><p>{{.Status}} · {{.Source}} · {{.Limitation}}</p><p>Observed {{.CollectedAt}} · truncated {{.Truncated}}</p>{{range .Disks}}<article><h3>Snapshot disk {{.Ordinal}} — {{.Status}}</h3><p>Provider health: {{.Reading.Health}}</p><p>Temperature °C: {{if .Reading.TemperatureC}}{{.Reading.TemperatureC}}{{else}}unknown{{end}} · Wear %: {{if .Reading.WearPercent}}{{.Reading.WearPercent}}{{else}}unknown{{end}}</p><p>Reported uncorrected reads: {{if .Reading.ReadErrors}}{{.Reading.ReadErrors}}{{else}}unknown{{end}} · writes: {{if .Reading.WriteErrors}}{{.Reading.WriteErrors}}{{else}}unknown{{end}}</p>{{range .Checks}}<p>{{.}}</p>{{end}}</article>{{end}}{{end}}{{with .ThermalHealth}}<h2>ACPI thermal zone intelligence</h2><p>{{.Status}} · {{.Source}} · {{.Limitation}}</p><p>Observed {{.CollectedAt}} · truncated {{.Truncated}}</p>{{range .Zones}}<article><h3>Snapshot zone {{.Ordinal}} — {{.Status}}</h3><p>Active: {{if .Reading.Active}}{{.Reading.Active}}{{else}}unknown{{end}} · current {{.CurrentC}} °C · passive threshold {{.PassiveC}} °C · critical threshold {{.CriticalC}} °C</p><p>{{.NextCheck}}</p></article>{{end}}{{end}}{{with .HardwareCorrelation}}<h2>Preventive hardware investigation</h2><p>{{.Status}} · {{.Limitation}}</p>{{range .Findings}}<article><h3>{{.Code}} — {{.Priority}}</h3><p>{{.Source}} · observation gap {{.GapSeconds}} seconds</p>{{range .Evidence}}<p>{{.Kind}} · {{.At}} · reference {{.Ref}} · {{.Detail}}</p>{{end}}<p>{{.NextCheck}}</p></article>{{else}}<p>No supported multi-signal pair; not proof of health.</p>{{end}}{{end}}<h2>Review findings</h2>{{range .Findings}}<article><h3>{{.Code}}</h3><p>{{.SourceClass}} {{with .At}} · {{.}}{{end}} · {{.Evidence}}</p><p>System record IDs {{.SystemRecords}} · Application record IDs {{.ApplicationRecords}} · Earlier matching application IDs {{.EarlierApplicationRecords}}</p>{{if or (eq .Code "current_resource_pressure") (eq .Code "resource_pressure_before_boot_observation")}}<p>CPU {{.CPU}} bp · RAM {{.RAM}} bp · OS volume {{.Disk}} bp (100 bp = 1%)</p>{{end}}<p><strong>Next check:</strong> {{.NextCheck}}</p></article>{{else}}<p>No supported review finding; not proof of health.</p>{{end}}<h2>Investigation hypotheses</h2><p>Priorities are review order, not causal probability. Finding indices in the JSON are zero-based.</p>{{range .Hypotheses}}<article><h3>{{.Code}}</h3><p>{{.SourceClass}} · {{.ReviewPriority}} · {{.EvidenceStrength}}</p><p>Supporting finding indices {{.Supporting}} · Counterevidence indices {{.CounterEvidence}}</p>{{range .Limitations}}<p>{{.}}</p>{{end}}<p>Missing evidence:</p><ul>{{range .MissingEvidence}}<li>{{.}}</li>{{end}}</ul><p><strong>Next check:</strong> {{.NextCheck}}</p></article>{{else}}<p>No supported hypothesis; not proof of health.</p>{{end}}</html>`))

func (a *app) unifiedDiagnosticsPage(w http.ResponseWriter,r *http.Request) {
	if out,ok:=a.readUnifiedDiagnostics(w,r);ok {
		w.Header().Set("Content-Type","text/html; charset=utf-8")
		_ = unifiedDiagnosticTemplate.Execute(w,out)
	}
}

package main

import (
	"html/template"
	"net/http"
	"time"
)

type OperationsWarningSource struct {
	Source string `json:"source_class"`
	Eligible int `json:"eligible_devices"`
	Current int `json:"current_warning_devices"`
	HistoricalOnly int `json:"historical_only_devices"`
	Omitted int `json:"detail_queue_rows_omitted"`
}
type OperationsWarnings struct {
	Current int `json:"distinct_current_devices"`
	NoCurrent int `json:"eligible_without_current_signal"`
	Unavailable int `json:"no_eligible_warning_stream"`
	Sources []OperationsWarningSource `json:"sources"`
}
type OperationsMaintenance struct {
	Total int `json:"retained_tasks"`
	Proposed int `json:"proposed"`
	Assigned int `json:"assigned"`
	Investigating int `json:"investigating"`
	Awaiting int `json:"awaiting_reassessment"`
	Persists int `json:"signal_persists"`
	NoSignal int `json:"no_signal_unverified"`
	Unavailable int `json:"reassessment_pending_or_unavailable"`
	Omitted int `json:"detail_queue_rows_omitted"`
}
type OperationsAI struct {
	Sharing string `json:"sharing_status"`
	Circuit string `json:"circuit_status"`
	Daily int `json:"daily_reservations"`
	DailyLimit int `json:"daily_limit"`
	Audit int `json:"retained_audit_records"`
	AuditLimit int `json:"audit_limit"`
	Gateway AIGatewayStats `json:"process_counters"`
}
type OperationsReview struct {
	Area string `json:"area"`
	Source string `json:"source"`
	Reason string `json:"reason"`
	Count int `json:"count"`
	Unit string `json:"unit"`
	Path string `json:"detail_path"`
}
type OperationsCenterReport struct {
	AsOf time.Time `json:"as_of"`
	Status string `json:"status"`
	Registered int `json:"registered_devices"`
	Management *ManagementReport `json:"management,omitempty"`
	Warnings *OperationsWarnings `json:"warnings,omitempty"`
	SecurityStatus string `json:"security_assessment_status"`
	SecurityCoverage *ExposureCoverage `json:"security_inventory_coverage,omitempty"`
	Security []SecurityDashboardSource `json:"security_sources"`
	Maintenance *OperationsMaintenance `json:"maintenance,omitempty"`
	AI OperationsAI `json:"ai_governance"`
	Notifications NotificationManagerSummary `json:"notifications"`
	IncidentDelivery UnifiedDeliveryReport `json:"incident_delivery"`
	Review []OperationsReview `json:"review_lanes"`
	Limitation string `json:"limitation"`
}

// One state snapshot and reference time. Review lanes are independent units,
// not a combined risk score or deduplicated cross-domain incident queue.
func makeOperationsCenter(s State,g *AIGateway,now time.Time) OperationsCenterReport {
	daily,circuit:=aiAuditStatus(s.AIAudit,now)
	r:=OperationsCenterReport{AsOf:now,Status:"review_summary",Registered:len(s.Devices),SecurityStatus:"not_assessed",Security:[]SecurityDashboardSource{},Review:[]OperationsReview{},AI:OperationsAI{Sharing:aiSharingStatus(s.AIPolicy,g,now),Circuit:circuit,Daily:daily,DailyLimit:aiDailyLimit,Audit:len(s.AIAudit),AuditLimit:aiAuditLimit,Gateway:g.snapshot()},Limitation:"Point-in-time lab summary; no composite health/risk score, failure probability or verified remediation. Current signals, historical incident records, tasks, security groups and delivery records have different units and may overlap. Never sum review lanes as affected endpoints. Native and synthetic evidence separate where available; maintenance totals span sources and link to detailed records. Source claims are not attestation. Missing evidence or zero matches is not health. AI counters are process-local; audit reservations are not confirmed dispatch or cost. No new execution, notifications or external provider. Fleet guard suppresses device-derived panels. Notification lanes may overlap security lanes; notification counts are retained records, not affected endpoints."}
	add:=func(area,source,reason,unit,path string,n int) {if n>0 {r.Review=append(r.Review,OperationsReview{area,source,reason,n,unit,path})}}
	r.Notifications=notificationManagerSummary(makeNotificationOperations(s.Notifications,now))
	r.Review=append(r.Review,notificationManagerReview(r.Notifications)...)
	r.IncidentDelivery=makeUnifiedDelivery(s,now)
	r.Review=append(r.Review,unifiedDeliveryReview(r.IncidentDelivery)...)
	if len(s.Devices)>fleetMaxDevices {
		r.Status="scan_limit_exceeded";r.SecurityStatus="scan_limit_exceeded"
		return r
	}
	m:=makeManagementReport(s,now)
	r.Management=&m
	f:=makeFleetProactive(s,now)
	w:=OperationsWarnings{Current:f.Current,NoCurrent:f.NoCurrent,Unavailable:f.Unavailable,Sources:[]OperationsWarningSource{}}
	for _,x:=range f.Sources {
		w.Sources=append(w.Sources,OperationsWarningSource{x.SourceClass,x.Eligible,x.Current,x.HistoricalOnly,x.Omitted})
		add("Proactive",x.SourceClass,"Current qualifying warning","devices within source","/lab/fleet-proactive-report",x.Current)
	}
	r.Warnings=&w
	add("Coverage","all enabled","No eligible early-warning stream","devices","/lab/fleet-proactive-report",f.Unavailable)
	v:=makeMaintenanceReport(s,"",now)
	r.Maintenance=&OperationsMaintenance{v.Total,v.Proposed,v.Assigned,v.Investigating,v.Awaiting,v.Persists,v.NoSignal,v.Unavailable,v.Omitted}
	add("Maintenance","all sources","Proposed task requires review","tasks","/lab/maintenance-report",v.Proposed)
	add("Maintenance","all sources","Signal persists after reported action","tasks","/lab/maintenance-report",v.Persists)
	add("Maintenance","all sources","Pending or unavailable reassessment","tasks","/lab/maintenance-report",v.Unavailable)
	sec:=makeSecurityDashboard(s,now)
	r.SecurityStatus=sec.AssessmentStatus;r.SecurityCoverage=&sec.Coverage
	for _,x:=range sec.Sources {
		// No detailed CVE or device identifiers in the overview.
		x.Priorities=[]SecurityPriority{}
		r.Security=append(r.Security,x)
		add("Security",x.Source,"Urgent positive review groups","CVE groups","/lab/security-dashboard-report",x.Urgent)
		add("Security",x.Source,"Overdue workflow milestones","incidents","/lab/security-dashboard-report",x.SLAOverdue)
		add("Security",x.Source,"Eligible inventory not assessed","devices within source","/lab/security-dashboard-report",x.Unassessed)
		add("Security",x.Source,"Retained failed security delivery","notification records","/lab/security-dashboard-report",x.Failed)
	}
	for _,x:=range m.Counts {
		add("Reliability",x.Source,"Diagnostic incident not closed","incident records","/lab/diagnostic-incidents-report",x.DiagnosticOpen)
		add("Capacity",x.Source,"Open capacity incident","incident records","/lab/incidents-report",x.CapacityOpen)
		add("Reliability",x.Source,"Currently supported fleet incident","incident records","/lab/management-report",x.FleetSupported)
	}
	return r
}
func (a *app) readOperationsCenter(w http.ResponseWriter,r *http.Request)(OperationsCenterReport,bool) {
	if !a.admin(w,r) {return OperationsCenterReport{},false}
	a.s.mu.Lock()
	out:=makeOperationsCenter(a.s.s,a.aiGateway,time.Now().UTC())
	a.s.mu.Unlock()
	return out,true
}
func (a *app) getOperationsCenter(w http.ResponseWriter,r *http.Request) {
	if out,ok:=a.readOperationsCenter(w,r);ok {jsonOut(w,200,out)}
}
var operationsCenterTemplate=template.Must(template.New("operations-center").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Nexvanta intelligent operations center</title><style>body{font:16px system-ui;margin:0;background:#f4f6fa;color:#172337}header{padding:24px;background:#14263d;color:white}main{max-width:1200px;margin:auto;padding:24px}section{background:white;padding:18px;margin:16px 0;border:1px solid #dae1e9;border-radius:8px}.scroll{overflow:auto}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.55rem;border-bottom:1px solid #ddd}th{background:#e8edf4}a{color:#195c9c}p{line-height:1.5}nav{line-height:2}</style><header><h1>Nexvanta | Intelligent Operations Center</h1><p>Isolated lab · Point-in-time evidence review</p></header><main><nav><a href="/">Endpoints and diagnostic drill-down</a> · <a href="/lab/management-report">Reliability</a> · <a href="/lab/security-dashboard-report">Security</a> · <a href="/lab/fleet-proactive-report">Early warnings</a> · <a href="/lab/fleet-incidents">Fleet incident delivery JSON</a> · <a href="/lab/maintenance-report">Maintenance and knowledge</a> · <a href="/lab/diagnostic-assistant">Assistant</a> · <a href="/lab/ai-governance-report">AI governance</a> · <a href="/lab/notification-operations-report">Notification operations</a> · <a href="/lab/operations-center">JSON</a></nav><p>{{.AsOf}} · {{.Status}} · Registered {{.Registered}}</p><p>{{.Limitation}}</p>{{if eq .Status "scan_limit_exceeded"}}<section><h2>Device assessment unavailable</h2><p>Fleet scan limit exceeded; device-derived counts suppressed.</p></section>{{else}}{{with .Management}}<section><h2>Presence and evidence coverage</h2><p>Enabled {{.Enabled}} · Disabled {{.Disabled}} · Recent heartbeat {{.HeartbeatRecent}} · Missing {{.HeartbeatMissing}} · Stale/future {{.HeartbeatStale}}</p><div class="scroll"><table><tr><th>Stream</th><th>Native</th><th>Synthetic</th><th>Missing</th><th>Stale</th><th>Invalid</th><th>Incomplete</th></tr>{{range .Coverage}}<tr><td>{{.Stream}}</td><td>{{.Native}}</td><td>{{.Synthetic}}</td><td>{{.Missing}}</td><td>{{.Stale}}</td><td>{{.Invalid}}</td><td>{{.Incomplete}}</td></tr>{{end}}</table></div><h3>Recorded incident status</h3><div class="scroll"><table><tr><th>Source</th><th>Diagnostic not closed</th><th>Capacity open</th><th>Fleet open / supported</th><th>Closed unverified</th></tr>{{range .Counts}}<tr><td>{{.Source}}</td><td>{{.DiagnosticOpen}}</td><td>{{.CapacityOpen}}</td><td>{{.FleetOpen}} / {{.FleetSupported}}</td><td>{{.ClosedUnverified}}</td></tr>{{end}}</table></div></section>{{end}}{{with .Warnings}}<section><h2>Proactive warnings</h2><p>Distinct current {{.Current}} · Eligible without current signal {{.NoCurrent}} · Unavailable {{.Unavailable}}</p>{{range .Sources}}<p>{{.Source}}: eligible {{.Eligible}}, current {{.Current}}, historical-only {{.HistoricalOnly}}, omitted detail rows {{.Omitted}}</p>{{end}}</section>{{end}}<section><h2>Security review</h2><p>Assessment {{.SecurityStatus}}</p><div class="scroll"><table><tr><th>Source</th><th>Mapping status</th><th>Assessed / eligible</th><th>Potential matches</th><th>Urgent groups</th><th>Open / supported incidents</th><th>Overdue</th></tr>{{range .Security}}<tr><td>{{.Source}}</td><td>{{.MappingStatus}}</td><td>{{.Assessed}} / {{.Eligible}}</td><td>{{.MatchingDevices}}</td><td>{{.Urgent}}</td><td>{{.Open}} / {{.Supported}}</td><td>{{.SLAOverdue}}</td></tr>{{end}}</table></div></section>{{with .Maintenance}}<section><h2>Preventive maintenance</h2><p>Total {{.Total}} · Proposed {{.Proposed}} · Assigned {{.Assigned}} · Investigating {{.Investigating}} · Awaiting {{.Awaiting}}</p><p>Persistent {{.Persists}} · No signal unverified {{.NoSignal}} · Pending/unavailable {{.Unavailable}} · Omitted detail rows {{.Omitted}}</p></section>{{end}}{{end}}<section><h2>Notification delivery review</h2>{{with .Notifications}}<p>Status {{.Status}} · Retained {{.Retained}} / {{.Limit}}</p>{{if .BreakdownAvailable}}<p>Pending {{.Pending}} · Failed {{.Failed}} · Invalid payloads {{.InvalidPayloads}} · Ready to process {{.Ready}} · Waiting retry {{.WaitingRetry}} · Waiting predecessor {{.WaitingPredecessor}} · Queue blocked {{.QueueBlocked}}</p>{{if .IncidentGroupsAvailable}}<p>Valid incident/source groups {{.IncidentGroups}} · With pending {{.GroupsWithPending}} · With failures {{.GroupsWithFailures}}</p>{{else}}<p>Incident grouping unavailable because queue integrity is invalid.</p>{{end}}{{else}}<p>Breakdown unavailable: queue exceeds report bound.</p>{{end}}{{end}}{{with .Notifications}}<h3>Delivery aging and bottlenecks</h3>{{with .Aging}}<p>Measured pending {{.MeasuredPending}} · Unverified timing {{.UnverifiedPending}} · Aged pending {{.AgedPending}} · Overdue eligible {{.OverdueReady}} · Aged waiting predecessor {{.AgedPredecessor}}</p><p>{{with .OldestPendingSeconds}}Oldest measured pending age {{.}} s. {{end}}{{with .MaxReadyDelaySeconds}}Maximum eligible delay {{.}} s.{{end}}</p><p>Lab review thresholds: {{.AgedThresholdSeconds}} s pending age, {{.OverdueThresholdSeconds}} s eligible delay. Predecessor age is time since enqueue, not measured blocking duration. Counts can overlap; not worker liveness or contractual SLA.</p>{{else}}<p>Aging assessment unavailable.</p>{{end}}{{end}}{{with .Notifications}}<h3>Notification recovery guidance</h3>{{with .Recovery}}<p>{{.Status}} · {{.Limitation}}</p>{{if .Available}}<div class="scroll"><table><tr><th>Category</th><th>Priority</th><th>Retained notices</th><th>Review guidance</th></tr>{{range .Categories}}<tr><td>{{.Code}}</td><td>{{.Priority}}</td><td>{{.Count}}</td><td>{{.Guidance}}</td></tr>{{else}}<tr><td colspan="4">No retained recovery categories; not proof of delivery health.</td></tr>{{end}}</table></div>{{else}}<p>Recovery assessment unavailable; review queue integrity.</p>{{end}}{{else}}<p>Recovery assessment unavailable.</p>{{end}}{{end}}{{with .Notifications}}<h3>Notification dependency chains</h3>{{with .Dependencies}}<p>{{.Status}} · {{.Limitation}}</p>{{if .Available}}<p>Blocking heads {{.BlockingHeads}} · Blocked notices {{.BlockedNotices}} · Heads needing review {{.HeadsNeedingReview}} · Blocked behind review {{.BlockedBehindReview}} · Maximum blocked per head {{.MaxBlockedPerHead}}</p><p>Different-source blocked {{.CrossSourceBlocked}} · Unverified-source blocked {{.UnverifiedSourceBlocked}}. Review the earliest pending record before investigating its followers.</p>{{else}}<p>Dependency assessment unavailable.</p>{{end}}{{else}}<p>Dependency assessment unavailable.</p>{{end}}{{end}}{{with .Notifications.Priority}}<h3>Notification recovery priority</h3><p>{{.Status}} · {{.Limitation}}</p>{{if .Available}}<p>Blocking review {{.BlockingReview}} · Independent review {{.IndependentReview}} · Dependent review {{.DependentReview}} · Blocking observe {{.BlockingObserve}}</p><p>Review-list candidates {{.Total}} · Shown {{.Shown}} · Omitted {{.Omitted}}</p>{{else}}<p>Priority assessment unavailable.</p>{{end}}{{end}}<p>Retained V1 records only; not worker liveness or human receipt. <a href="/lab/notification-operations-report">Review notification delivery details</a> · <a href="/lab/notification-operations-report#recovery-evidence">Recovery evidence workbench</a>.</p></section><section><h2>Unified incident delivery intelligence</h2>{{with .IncidentDelivery}}<p>Status {{.Status}} · Retained notices {{.Retained}}</p><p>{{.Limitation}}</p>{{if .Available}}<p>Associated {{.Associated}} · Unassociated {{.Unassociated}}</p>{{with .UnassociatedReasons}}<h3>Unassociated notice reasons</h3><p>No retained incident {{.NoRetainedIncident}} · Ambiguous incident identity {{.AmbiguousIdentity}} · Conflicting evidence {{.ConflictingEvidence}} · Unverified incident identity {{.UnverifiedIdentity}} · Unclassified {{.Unclassified}}</p><p>Review retention for missing records, duplicate identities for ambiguous records, and source/episode evidence for conflicts. These counts are notification records, not incident counts; missing records may have been pruned.</p>{{end}}<div class="scroll"><table><tr><th>Domain</th><th>Incident records</th><th>Traced / not retained</th><th>Conflict / unverified identity</th><th>Associated notices</th><th>Ready / retry / predecessor</th><th>Delivered / failed / unverified outcome</th><th>SLA notices</th></tr>{{range .Domains}}<tr><td>{{.Domain}}</td><td>{{.Incidents}}</td><td>{{.Traced}} / {{.NotRetained}}</td><td>{{.Conflicts}} / {{.Unverified}}</td><td>{{.Notices}}</td><td>{{.Ready}} / {{.Retry}} / {{.Predecessor}}</td><td>{{.Delivered}} / {{.Failed}} / {{.UnverifiedOutcomes}}</td><td>{{.SLANotices}}</td></tr>{{end}}</table></div>{{else}}<p>Assessment unavailable; no domain breakdown.</p>{{end}}{{end}}<p><a href="/lab/diagnostic-incidents-report">Diagnostic incidents</a> · <a href="/lab/incidents-report">Capacity incidents</a> · <a href="/lab/fleet-incidents">Fleet incidents JSON</a> · <a href="/lab/security-incidents-report">Security incidents</a> · <a href="/lab/security-sla-report">SLA</a></p></section><section><h2>Manager review lanes</h2><div class="scroll"><table><tr><th>Area</th><th>Source</th><th>Reason</th><th>Count and unit</th></tr>{{range .Review}}<tr><td><a href="{{.Path}}">{{.Area}}</a></td><td>{{.Source}}</td><td>{{.Reason}}</td><td>{{.Count}} {{.Unit}}</td></tr>{{else}}<tr><td colspan="4">No qualifying review lane; not proof of health.</td></tr>{{end}}</table></div></section><section><h2>AI governance</h2><p>Sharing {{.AI.Sharing}} · Circuit {{.AI.Circuit}} · Daily reservations {{.AI.Daily}} / {{.AI.DailyLimit}} · Audit {{.AI.Audit}} / {{.AI.AuditLimit}}</p><p>Process attempts {{.AI.Gateway.Attempted}} · Accepted {{.AI.Gateway.Accepted}} · Fallback {{.AI.Gateway.Fallback}}</p><p><a href="/lab/ai-governance-report">Review policy and audit</a></p></section></main></html>`))
func (a *app) operationsCenterPage(w http.ResponseWriter,r *http.Request) {
	if out,ok:=a.readOperationsCenter(w,r);ok {w.Header().Set("Content-Type","text/html; charset=utf-8");_ = operationsCenterTemplate.Execute(w,out)}
}

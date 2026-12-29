package main

import (
	"html/template"
	"net/http"
	"sort"
	"time"

 "eop.local/s1lab/internal/restartknowledge"
)

const fleetProactiveQueueLimit = 100
const fleetProactiveSampleLimit = 10

type FleetProactiveGroup struct {
	Rule string `json:"rule"`
	SourceClass string `json:"source_class"`
	Devices int `json:"distinct_current_devices"`
	DeviceSample []string `json:"device_id_sample"`
	Recommendation string `json:"recommendation"`
}

type FleetProactiveQueueRow struct {
	DeviceID string `json:"device_id"`
	SourceClass string `json:"source_class"`
	Priority string `json:"review_priority"`
	Rules []string `json:"current_rules"`
}

type FleetProactiveSource struct {
	SourceClass string `json:"source_class"`
	Eligible int `json:"devices_with_any_eligible_warning_stream"`
	Current int `json:"devices_with_current_signals"`
	HistoricalOnly int `json:"devices_with_history_but_no_current_signal"`
	HistoryRecords int `json:"retained_warning_records"`
	Groups []FleetProactiveGroup `json:"groups"`
	Queue []FleetProactiveQueueRow `json:"review_queue"`
	Omitted int `json:"queue_rows_omitted"`
}

type FleetProactiveReport struct {
	AsOf time.Time `json:"as_of"`
	Status string `json:"status"`
	Registered int `json:"registered_devices"`
	Enabled int `json:"enabled_devices"`
	Disabled int `json:"disabled_devices"`
	InvalidIdentity int `json:"invalid_identity_devices"`
	Current int `json:"distinct_devices_with_current_signals"`
	NoCurrent int `json:"eligible_devices_without_current_signals"`
	Unavailable int `json:"devices_without_eligible_warning_stream"`
	Coverage []ManagementCoverage `json:"coverage"`
	Sources []FleetProactiveSource `json:"sources"`
	DiagnosticClusters *restartknowledge.FleetClusterReview `json:"diagnostic_clusters,omitempty"`
	Limitation string `json:"limitation"`
}

func makeFleetProactive(s State,now time.Time) FleetProactiveReport {
	r:=FleetProactiveReport{AsOf:now,Status:"review_summary",Registered:len(s.Devices),Coverage:[]ManagementCoverage{},Sources:[]FleetProactiveSource{},Limitation:"Current signals from eligible bounded snapshots only; not a failure probability, confirmed common cause or health score. Rule groups overlap; native-reported and synthetic source counts can overlap on the same endpoint. Source labels are assertions. Historical records do not prove current issues or recovery. Review order: reached capacity threshold, recurrence markers, then other pressure or conditional capacity estimates; not calibrated severity. Maximum 100 queue rows per source and 10 example IDs per rule. Existing exact application signature fleet reports are separate. No new notifications, background scan or automatic remediation."}
	if len(s.Devices)>fleetMaxDevices {r.Status="scan_limit_exceeded";return r}
	clusters:=makeFleetClusterReview(s,now)
	r.DiagnosticClusters=&clusters
	for _,name:=range []string{"performance","system","application"} {r.Coverage=append(r.Coverage,ManagementCoverage{Stream:name})}
	type aggregate struct {
		row FleetProactiveSource
		groups map[string]*FleetProactiveGroup
	}
	bySource:=map[string]*aggregate{}
	for _,source:=range []string{"native","synthetic"} {
		bySource[source]=&aggregate{row:FleetProactiveSource{SourceClass:source,Groups:[]FleetProactiveGroup{},Queue:[]FleetProactiveQueueRow{}},groups:map[string]*FleetProactiveGroup{}}
	}
	ids:=make([]string,0,len(s.Devices))
	for id:=range s.Devices {ids=append(ids,id)}
	sort.Strings(ids)
	for _,id:=range ids {
		d:=s.Devices[id]
		if d.Disabled {r.Disabled++;continue}
		r.Enabled++
		if d.ID!=id || !uuidRE.MatchString(id) {
			r.InvalidIdentity++;r.Unavailable++
			for i:=range r.Coverage {r.Coverage[i].Invalid++}
			continue
		}
		signals,coverage,capacity:=earlyWarningSignals(d,now)
		eligible:=map[string]bool{}
		for i:=0;i<3;i++ {
			q:=coverage[i].Status
			r.Coverage[i].add(q)
			if q=="native" || q=="synthetic" {eligible[q]=true}
		}
		if capacity!=nil && capacity.Warning {
			rule:="CAPACITY-PROJECTED"
			if capacity.Status=="threshold_reached" {rule="CAPACITY-REACHED"}
			signals=append(signals,EarlyWarningSignal{Rule:rule,SourceClass:coverage[0].Status,Recommendation:"Review OS volume growth, retention and verified capacity changes."})
		}
		rules:=map[string][]string{}
		history:=map[string]int{}
		for _,h:=range d.EarlyWarnings {
			source:=h.Opening.SourceClass
			if bySource[source]!=nil {history[source]++}
		}
		for _,v:=range signals {
			a:=bySource[v.SourceClass]
			if a==nil {continue}
			duplicate:=false
			for _,rule:=range rules[v.SourceClass] {if rule==v.Rule {duplicate=true}}
			if duplicate {continue}
			rules[v.SourceClass]=append(rules[v.SourceClass],v.Rule)
			g:=a.groups[v.Rule]
			if g==nil {
				g=&FleetProactiveGroup{Rule:v.Rule,SourceClass:v.SourceClass,DeviceSample:[]string{},Recommendation:v.Recommendation}
				a.groups[v.Rule]=g
			}
			g.Devices++
			if len(g.DeviceSample)<fleetProactiveSampleLimit {g.DeviceSample=append(g.DeviceSample,id)}
		}
		hasCurrent:=false
		for _,source:=range []string{"native","synthetic"} {
			a:=bySource[source]
			if eligible[source] {a.row.Eligible++}
			a.row.HistoryRecords+=history[source]
			current:=rules[source]
			if len(current)==0 {
				if history[source]>0 {a.row.HistoricalOnly++}
				continue
			}
			hasCurrent=true;a.row.Current++
			priority:="context_review"
			for _,rule:=range current {
				if rule=="CAPACITY-REACHED" {priority="capacity_threshold_review";break}
				if rule=="EW-APP" || rule=="EW-RESTART" {priority="recurrence_review"}
			}
			sort.Strings(current)
			a.row.Queue=append(a.row.Queue,FleetProactiveQueueRow{DeviceID:id,SourceClass:source,Priority:priority,Rules:current})
		}
		if hasCurrent {r.Current++} else if len(eligible)>0 {r.NoCurrent++} else {r.Unavailable++}
	}
	rank:=func(v string)int {switch v {case "capacity_threshold_review":return 0;case "recurrence_review":return 1;default:return 2}}
	for _,source:=range []string{"native","synthetic"} {
		a:=bySource[source]
		for _,g:=range a.groups {a.row.Groups=append(a.row.Groups,*g)}
		sort.Slice(a.row.Groups,func(i,j int)bool {
			x,y:=a.row.Groups[i],a.row.Groups[j]
			if x.Devices!=y.Devices {return x.Devices>y.Devices};return x.Rule<y.Rule
		})
		sort.Slice(a.row.Queue,func(i,j int)bool {
			x,y:=a.row.Queue[i],a.row.Queue[j]
			if rank(x.Priority)!=rank(y.Priority) {return rank(x.Priority)<rank(y.Priority)}
			if len(x.Rules)!=len(y.Rules) {return len(x.Rules)>len(y.Rules)}
			return x.DeviceID<y.DeviceID
		})
		if len(a.row.Queue)>fleetProactiveQueueLimit {
			a.row.Omitted=len(a.row.Queue)-fleetProactiveQueueLimit
			a.row.Queue=a.row.Queue[:fleetProactiveQueueLimit]
		}
		r.Sources=append(r.Sources,a.row)
	}
	return r
}

func (a *app) readFleetProactive(w http.ResponseWriter,r *http.Request)(FleetProactiveReport,bool) {
	if !a.admin(w,r) {return FleetProactiveReport{},false}
	a.s.mu.Lock()
	out:=makeFleetProactive(a.s.s,time.Now().UTC())
	a.s.mu.Unlock()
	return out,true
}
func (a *app) getFleetProactive(w http.ResponseWriter,r *http.Request) {
	if out,ok:=a.readFleetProactive(w,r);ok {jsonOut(w,200,out)}
}

var fleetProactiveTemplate=template.Must(template.New("fleet-proactive").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Fleet proactive review</title><style>body{font:16px system-ui;max-width:1150px;margin:2rem auto;padding:1rem;color:#172337}table{border-collapse:collapse;width:100%;margin:1rem 0}td,th{text-align:left;padding:.5rem;border-bottom:1px solid #ddd;overflow-wrap:anywhere}th{background:#e8edf4}p{line-height:1.5}.scroll{overflow:auto}section{border-top:1px solid #ddd;margin-top:2rem}</style><nav><a href="/lab/management-report">Operational summary</a> · <a href="/lab/maintenance-report">Preventive maintenance</a> · <a href="/lab/fleet-hardware-report">Hardware review</a> · <a href="/lab/fleet-proactive">JSON</a> · <a href="/lab/fleet-incidents">Exact signature incident records</a></nav><h1>Fleet proactive review</h1><p>{{.AsOf}} · {{.Status}}</p><p>{{.Limitation}}</p>{{if eq .Status "scan_limit_exceeded"}}<p>Registered {{.Registered}}. Scan skipped; current counts unavailable.</p>{{else}}<p>Registered {{.Registered}} · Enabled {{.Enabled}} · Disabled {{.Disabled}}</p><p>Distinct devices with current signals {{.Current}} · Eligible without current signals {{.NoCurrent}} · No eligible warning stream {{.Unavailable}} · Invalid identity {{.InvalidIdentity}}</p><h2>Enabled-device coverage</h2><div class="scroll"><table><tr><th>Stream</th><th>Native</th><th>Synthetic</th><th>Missing</th><th>Stale</th><th>Invalid</th><th>Incomplete</th></tr>{{range .Coverage}}<tr><td>{{.Stream}}</td><td>{{.Native}}</td><td>{{.Synthetic}}</td><td>{{.Missing}}</td><td>{{.Stale}}</td><td>{{.Invalid}}</td><td>{{.Incomplete}}</td></tr>{{end}}</table></div>{{with .DiagnosticClusters}}<section><h2>Fleet diagnostic clusters</h2><p>{{.Status}} · Registered {{.Registered}} · Excluded {{.Excluded}}</p><p>{{.Limitation}}</p>{{range .Sources}}{{$source := .Source}}<h3>{{.Source}} · Numeric stop-code clusters</h3><p>Eligible {{.Eligible}} · With reported codes {{.WithCodes}} · Total clusters {{.Total}} · Displayed {{len .Clusters}}</p><div class="scroll"><table><tr><th>Numeric code</th><th>Distinct devices</th><th>Inventory eligible</th><th>Software eligible</th><th>Driver coverage</th><th>History unavailable</th><th>Reviewed findings</th><th>Persistent findings</th><th>Reported gaps</th></tr>{{range .Clusters}}<tr><td><a href="/lab/fleet-cluster-report/{{$source}}/{{.Code}}">{{.Code}}</a></td><td>{{.Devices}}</td><td>{{.InventoryEligible}}</td><td>{{.SoftwareEligible}}</td><td>{{.DriverEligible}}</td><td>{{.HistoryUnavailable}}</td><td>{{.ReviewedFinding}}</td><td>{{.PersistentFinding}}</td><td>{{.GapFinding}}</td></tr>{{else}}<tr><td colspan="9">No repeated numeric code cluster observed.</td></tr>{{end}}</table></div><h4>Prioritized cluster investigation (displayed clusters only)</h4><ol>{{range .Investigation.Items}}<li>Code {{.Code}} · {{.Devices}} devices · Persistent findings {{.Persistent}} · Reported gaps {{.ReportedGaps}} · Missing inventory/software/driver/history {{.MissingInventory}}/{{.MissingSoftware}}/{{.MissingDrivers}}/{{.MissingHistory}}<ul>{{range .Checks}}<li>{{.}}</li>{{end}}</ul></li>{{else}}<li>No displayed cluster candidate.</li>{{end}}</ol>{{end}}</section>{{end}}{{range .Sources}}<section><h2>{{.SourceClass}}</h2><p>Eligible {{.Eligible}} · Current {{.Current}} · Historical records {{.HistoryRecords}} · History without current signal {{.HistoricalOnly}}</p><h3>Common warning categories (not common causes)</h3><div class="scroll"><table><tr><th>Rule</th><th>Distinct devices</th><th>Review action</th></tr>{{range .Groups}}<tr><td>{{.Rule}}</td><td>{{.Devices}}</td><td>{{.Recommendation}}</td></tr>{{else}}<tr><td colspan="3">No current signals; not proof of health.</td></tr>{{end}}</table></div><h3>Prioritized endpoint review</h3><p>Omitted queue rows: {{.Omitted}}</p><div class="scroll"><table><tr><th>Endpoint</th><th>Priority</th><th>Rules</th></tr>{{range .Queue}}<tr><td><a href="/lab/early-warnings-report/{{.DeviceID}}">{{.DeviceID}}</a></td><td>{{.Priority}}</td><td>{{.Rules}}</td></tr>{{else}}<tr><td colspan="3">No current review rows.</td></tr>{{end}}</table></div></section>{{end}}{{end}}</html>`))
func (a *app) fleetProactivePage(w http.ResponseWriter,r *http.Request) {
	if out,ok:=a.readFleetProactive(w,r);ok {w.Header().Set("Content-Type","text/html; charset=utf-8");_ = fleetProactiveTemplate.Execute(w,out)}
}

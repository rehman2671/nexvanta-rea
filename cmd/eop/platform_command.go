package main

import (
 "html/template"
 "net/http"
 "sort"
 "strconv"
 "time"

 "eop.local/s1lab/internal/backloghealth"
 "eop.local/s1lab/internal/channelhealth"
 "eop.local/s1lab/internal/selfhealth"
)

type PlatformReview struct {
 Key string `json:"key"`
 Priority int `json:"priority"`
 Scope string `json:"scope"`
 Evidence string `json:"evidence"`
 Reason string `json:"reason"`
 NextCheck string `json:"next_check"`
 Path string `json:"detail_path"`
 IncidentID uint64 `json:"incident_id,omitempty"`
 TaskID uint64 `json:"task_id,omitempty"`
}
type PlatformCommandReport struct {
 AsOf time.Time `json:"as_of"`
 Status string `json:"status"`
 Health selfhealth.Report `json:"health"`
 Risk selfhealth.RiskReport `json:"risk"`
 IncidentScan string `json:"incident_scan"`
 PreventiveScan string `json:"preventive_scan"`
 IncidentLedgerStatus string `json:"incident_ledger_status"`
 PreventiveLedgerStatus string `json:"preventive_ledger_status"`
 ActiveIncidents []selfhealth.Incident `json:"active_incidents"`
 Tasks []selfhealth.PreventiveRow `json:"tasks"`
 Correlation selfhealth.CorrelationReport `json:"correlation"`
 QueueStatus string `json:"queue_status"`
 ChannelStatus string `json:"channel_status"`
 Backlog *backloghealth.Report `json:"backlog,omitempty"`
 Channel *channelhealth.Report `json:"channel,omitempty"`
 RecoveryStatus string `json:"recovery_status"`
 RemediationCircuit RecoveryCircuit `json:"remediation_circuit"`
 ReceiverEpoch uint64 `json:"receiver_epoch"`
 AcceptedRecoveries int `json:"accepted_recoveries_latest_epoch"`
 ReachableRejections int `json:"reachable_rejections_latest_epoch"`
 ActiveDegradationEpisodes int `json:"active_degradation_episodes_latest_epoch"`
 Review []PlatformReview `json:"review_order"`
 Limitation string `json:"limitation"`
}
func platformScanState(status string,at,now time.Time)string{
 if at.IsZero(){return "not_observed"}
 if now.Before(at){return "clock_conflict"}
 if now.Sub(at)>3*selfhealth.IncidentInterval{return "stale"}
 switch status{case "completed","scan_failed","escalation_blocked":return status}
 return "unknown"
}
// Caller holds the store lock. The registry snapshot takes its own lock once;
// all projections use the same reference time. No report writes or dispatches.
func makePlatformCommand(s *store)PlatformCommandReport{
 health,risk:=s.health.Snapshot()
 now:=health.AsOf
 r:=PlatformCommandReport{AsOf:now,Status:"review_summary",Health:health,Risk:risk,IncidentScan:platformScanState(s.incidentScanStatus,s.incidentScanAt,now),PreventiveScan:platformScanState(s.preventiveScanStatus,s.preventiveScanAt,now),IncidentLedgerStatus:"validated",PreventiveLedgerStatus:"validated",ActiveIncidents:[]selfhealth.Incident{},Tasks:[]selfhealth.PreventiveRow{},Review:[]PlatformReview{},Limitation:"Read-only isolated lab snapshot. Review rows have different units and may overlap; never sum them as affected endpoints or independent faults. Priority is an investigation order, not a probability or composite health score. Current worker observations, retained incidents and receiver history have different freshness. No automatic repair, suppression or dispatch. Missing evidence is not health."}
 add:=func(key string,priority int,scope,evidence,reason,check,path string,incident,task uint64){
  r.Review=append(r.Review,PlatformReview{key,priority,scope,evidence,reason,check,path,incident,task})
 }
 for _,scan:=range []struct{name,status,path string}{{"incident",r.IncidentScan,"/lab/platform-incidents-report"},{"preventive",r.PreventiveScan,"/lab/platform-preventive-report"}}{
  if scan.status!="completed"{p:=2;if scan.status=="not_observed"{p=4};add("scan:"+scan.name,p,scan.name+"_scanner","coverage",scan.status,"Review scanner freshness and persistence; do not infer absence of incidents.",scan.path,0,0)}
 }
 r.RemediationCircuit=buildRecoveryCircuit(s.s.WorkerRecovery,now)
 if r.RemediationCircuit.Status!="closed"{add("remediation:circuit",2,"notification_worker_recovery","retained_recovery_outcomes",r.RemediationCircuit.Status,r.RemediationCircuit.Recommendation,"/lab/platform-remediation-report",0,0)}
 ledger:=s.s.PlatformIncidents
 active:=map[string]selfhealth.Incident{}
 if selfhealth.ValidateIncidentLedger(ledger,now)!=nil{
  r.IncidentLedgerStatus="invalid"
  add("ledger:incident",2,"incident_ledger","coverage","invalid_ledger","Inspect persisted incident metadata; current component observations remain separate.","/lab/platform-incidents-report",0,0)
 }else{
  r.ActiveIncidents=append(r.ActiveIncidents,ledger.Active...)
  for _,i:=range r.ActiveIncidents{active[i.Component]=i}
 }
 r.Correlation=selfhealth.Correlate(ledger,health,s.healthEpoch,r.IncidentScan)
 classes:=map[uint64]selfhealth.Investigation{}
 for _,v:=range r.Correlation.Queue{classes[v.ID]=v}
 for _,v:=range health.Rows{
  i,has:=active[v.Component]
  priority:=0;reason:=v.Status;evidence:="current_observation";check:="Review current component observations and processing outcomes."
  switch v.Status{
  case "stopped","stale","last_cycle_failed":priority=2
  case "blocked":priority=3
  case "clock_conflict":priority=2;evidence="coverage";check="Check clock consistency before interpreting worker freshness."
  case "not_observed":priority=4;evidence="coverage";check="Obtain actual component observations before judging health."
  }
  path:="/lab/platform-health-report"
  if has{
   path="/lab/platform-incidents-report"
   if priority==0||evidence=="coverage"{if priority==0{priority=4};evidence="retained_context";reason=i.Rule+"; current "+v.Status;check="Review retained incident and obtain fresh evidence."}
   if c,ok:=classes[i.ID];ok&&evidence=="current_observation"{
    reason+="; "+c.Classification;check=c.NextCheck
    if c.Classification=="shared_dependency_candidate"{priority=1}
   }
  }
  if priority!=0{add("component:"+v.Component,priority,v.Component,evidence,reason,check,path,i.ID,0)}
 }
 tasks,err:=selfhealth.PreventiveRows(s.s.PlatformPreventive,risk)
 taskKeys:=map[string]bool{}
 if err!=nil{
  r.PreventiveLedgerStatus="invalid"
  add("ledger:preventive",2,"preventive_ledger","coverage","invalid_ledger","Review persisted task metadata before workflow changes.","/lab/platform-preventive-report",0,0)
 }else{
  r.Tasks=tasks
  for _,t:=range tasks{
   taskKeys[t.Component+":"+t.Rule]=true
   p:=4;check:="Review task assignment or obtain fresh reassessment evidence."
   if t.Overdue{p=2;check="Review overdue investigation and escalation delivery."}else if t.Reassessment=="risk_persists_or_elevated"||t.Stage=="proposed"{p=3;check="Review risk evidence and record an authorized investigation action."}
   if t.Reassessment=="observed_baseline_restored"&&!t.Overdue{check="Review evidence before an authorized closure; not proof of repair."}
   reason:=t.Stage+"; "+t.Reassessment;if t.Overdue{reason+="; overdue"}
   add("task:"+strconv.FormatUint(t.ID,10),p,t.Component,"retained_task",reason,check,"/lab/platform-preventive-report",0,t.ID)
  }
 }
 for _,v:=range risk.Rows{
  for _,rule:=range []string{"latency_growth","failure_frequency_growth"}{
   if (v.LatencyStatus==rule||v.FailureStatus==rule)&&!taskKeys[v.Component+":"+rule]{add("risk:"+v.Component+":"+rule,3,v.Component,"completed_windows",rule,v.NextCheck,"/lab/platform-risk-report",0,0)}
  }
 }
 current,err:=measureBacklog(s.s.Notifications,now)
 if err!=nil{
  r.QueueStatus="invalid_queue"
  add("queue:invalid",2,"notification_queue","coverage","invalid_queue","Review outbox metadata and scan bounds.","/lab/notifications",0,0)
 }else{
  b:=backloghealth.Build(s.s.NotificationBacklog,current);r.Backlog=&b;r.QueueStatus=b.Status
  if b.Status!="review_summary"{
   add("queue:history",2,"notification_queue","coverage",b.Status,"Inspect retained sampling history; current queue observations do not prove a trend.","/lab/notification-backlog-report",0,0)
   // Recompute current-only findings without trusting malformed history.
   currentOnly:=backloghealth.Build(nil,current);b.Findings=currentOnly.Findings
  }
  for _,f:=range b.Findings{p:=3;if f.Priority=="priority_review"{p=2};add("queue:"+f.Code,p,"notification_queue","current_or_window_observation",f.Code,f.Recommendation,"/lab/notification-backlog-report",0,0)}
  if current.Pending>0&&health.Rows[selfhealth.Notification].Status=="not_configured"{add("queue:worker_disabled",2,"notification_queue","current_observation","pending_without_configured_worker","Review serving mode and authorized receiver configuration.","/lab/delivery-channel-health-report",0,0)}
 }
 if channelhealth.ValidateState(s.s.DeliveryChannel,now)!=nil{
  r.ChannelStatus="invalid_state"
  add("channel:invalid",2,"delivery_channel","coverage","invalid_state","Review retained channel and lease metadata.","/lab/delivery-channel-health-report",0,0)
 }else if err==nil{
  c:=buildDeliveryChannelHealth(s.s.DeliveryChannel,s.s.Notifications,now);r.Channel=&c;r.ChannelStatus=c.Status
  switch c.Status{
  case "circuit_open","attempt_lease_expired","probe_lease_expired","receiver_reachable_rejecting","local_error":
   add("channel:review",2,"delivery_channel","retained_channel_observation",c.Status,"Review receiver response history and worker progress; acceptance is not operator acknowledgment.","/lab/delivery-channel-health-report",0,0)
  case "degraded":
   add("channel:review",3,"delivery_channel","retained_channel_observation",c.Status,"Review unavailable attempts and recovery probe scheduling.","/lab/delivery-channel-health-report",0,0)
  }
 }else{r.ChannelStatus="queue_unavailable"}
 h:=channelhealth.BuildHistory(s.s.DeliveryChannelHistory,now);r.RecoveryStatus=h.Status;r.ReceiverEpoch=h.Epoch
 if h.Status=="review_summary"{for _,e:=range h.Episodes{if e.Epoch!=h.Epoch{continue};switch e.EndReason{case "accepted":r.AcceptedRecoveries++;case "receiver_rejected":r.ReachableRejections++;case "":r.ActiveDegradationEpisodes++}}}
 if h.Status=="invalid_history"{add("channel:history",2,"delivery_channel_history","coverage",h.Status,"Inspect retained recovery episodes before interpreting recovery history.","/lab/delivery-channel-history",0,0)}
 sort.Slice(r.Review,func(i,j int)bool{a,b:=r.Review[i],r.Review[j];if a.Priority!=b.Priority{return a.Priority<b.Priority};return a.Key<b.Key})
 if len(r.Review)==0{r.Status="no_qualifying_review_rows"}
 return r
}
func(a *app)readPlatformCommand(w http.ResponseWriter,r *http.Request)(PlatformCommandReport,bool){
 if !a.admin(w,r){return PlatformCommandReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 return makePlatformCommand(a.s),true
}
func(a *app)getPlatformCommand(w http.ResponseWriter,r *http.Request){if v,ok:=a.readPlatformCommand(w,r);ok{jsonOut(w,200,v)}}
var platformCommandTemplate=template.Must(template.New("platform-command").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Nexvanta platform command center</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337;margin:0}header{background:#14263d;color:white;padding:24px}main{max-width:1200px;margin:auto;padding:24px}section{background:white;border:1px solid #dae1e9;border-radius:8px;padding:16px;margin:16px 0;overflow:auto}table{border-collapse:collapse;width:100%}td,th{padding:.65rem;text-align:left;border-bottom:1px solid #ddd;vertical-align:top;overflow-wrap:anywhere}th{background:#e8edf4}nav{line-height:2}a{color:#195c9c}p{line-height:1.5}</style><header><h1>Nexvanta | Platform command center</h1><p>Isolated lab · Internal operational evidence</p></header><main><nav><a href="/lab/operations-center-report">Endpoint operations</a> · <a href="/lab/platform-health-report">Self-health</a> · <a href="/lab/platform-incidents-report">Incidents and dependencies</a> · <a href="/lab/platform-risk-report">Risk</a> · <a href="/lab/platform-preventive-report">Maintenance</a> · <a href="/lab/platform-actions-report">Action governance</a> · <a href="/lab/platform-remediation-report">Safe remediation</a> · <a href="/lab/platform-remediation-knowledge-report">Remediation knowledge</a> · <a href="/lab/platform-playbooks-report">Diagnostic playbooks</a> · <a href="/lab/diagnostic-case-queue-report">Case review queue</a> · <a href="/lab/platform-problems-report">Problem management</a> · <a href="/lab/platform-management-report">Management reporting</a> · <a href="/lab/executive-scorecard-report">Executive scorecard</a> · <a href="/lab/diagnostic-assistant">Diagnostic assistant</a> · <a href="/lab/diagnostic-sessions-report">Investigation sessions</a> · <a href="/lab/delivery-channel-health-report">Channel</a> · <a href="/lab/notification-backlog-report">Backlog</a> · <a href="/lab/alert-center-report?domain=platform">Platform alerts</a> · <a href="/lab/platform-command">JSON</a></nav><p>{{.AsOf}} · {{.Status}}</p><p>{{.Limitation}}</p><section><h2>Evidence coverage</h2><p>Incident scan {{.IncidentScan}} · Ledger {{.IncidentLedgerStatus}} · Correlation {{.Correlation.Status}}</p><p>Preventive scan {{.PreventiveScan}} · Ledger {{.PreventiveLedgerStatus}}</p><p>Queue {{.QueueStatus}} · Channel {{.ChannelStatus}} · Recovery history {{.RecoveryStatus}}</p><p>Remediation safety circuit {{.RemediationCircuit.Status}} · Retained verification timeouts {{.RemediationCircuit.TimedOut}} · <a href="/lab/platform-remediation-report">Review</a></p></section><section><h2>Recommended investigation order</h2><p>1: shared dependency candidate; 2: urgent review or integrity/coverage issue; 3: emerging risk or obstruction; 4: retained review or missing observations. Not an automated execution queue.</p><table><tr><th>Priority / scope</th><th>Evidence / reason</th><th>Recommended next check</th></tr>{{range .Review}}<tr><td>{{.Priority}} · {{.Scope}}{{if .IncidentID}}<br>Incident #{{.IncidentID}}{{end}}{{if .TaskID}}<br>Task #{{.TaskID}}{{end}}</td><td>{{.Evidence}}<br>{{.Reason}}</td><td>{{.NextCheck}}<br><a href="{{.Path}}">Detailed review</a></td></tr>{{else}}<tr><td colspan="3">No qualifying review rows; not proof of health.</td></tr>{{end}}</table></section><section><h2>Current component observations</h2><table><tr><th>Component</th><th>Status</th><th>Completed / failures / blocked</th><th>Last duration (ms)</th></tr>{{range .Health.Rows}}<tr><td>{{.Component}}</td><td>{{.Status}}</td><td>{{.Completed}} / {{.Failures}} / {{.Blocked}}</td><td>{{.LastDurationMS}}</td></tr>{{end}}</table></section><section><h2>Dependency evidence</h2>{{range .Correlation.Links}}<p>Incident #{{.UpstreamID}} → #{{.DownstreamID}} · {{.Classification}} · gap {{.DetectionGapSeconds}} seconds</p>{{else}}<p>No qualifying links in available evidence.</p>{{end}}</section><section><h2>Preventive evidence</h2><p>Window end {{.Risk.WindowEnd}}</p>{{range .Risk.Rows}}<p>{{.Component}} · {{.LatencyStatus}} · {{.FailureStatus}}</p>{{end}}<p>Retained active tasks {{len .Tasks}} (see ledger status above).</p>{{range .Tasks}}<p>Task #{{.ID}} · {{.Component}} · {{.Rule}} · {{.Stage}} · {{.Reassessment}}{{if .EscalatedAt}} · Escalation queued{{end}}</p>{{end}}</section><section><h2>Notification impact</h2>{{with .Backlog}}<p>Pending {{.Current.Pending}} · Ready {{.Current.Ready}} · Blocked {{.Current.Blocked}} · Failed {{.Current.Failed}} · Oldest pending seconds {{.Current.OldestSeconds}} · Trend {{.Trend}}</p>{{else}}<p>Queue evidence unavailable.</p>{{end}}{{with .Channel}}<p>Last observed channel status {{.Status}} · Circuit {{.Circuit}} · Consecutive unavailable {{.ConsecutiveFailures}}</p>{{else}}<p>Channel report unavailable.</p>{{end}}<p>Retained receiver recovery observations in latest epoch {{.ReceiverEpoch}}: accepted {{.AcceptedRecoveries}} · reachable rejections {{.ReachableRejections}} · active episodes {{.ActiveDegradationEpisodes}}. See recovery status above; not an uptime or delivery guarantee.</p></section></main></html>`))
func(a *app)platformCommandPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readPlatformCommand(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = platformCommandTemplate.Execute(w,v)}}

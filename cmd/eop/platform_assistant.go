package main

import (
 "fmt"
 "strings"

 "eop.local/s1lab/internal/selfhealth"
)

const platformAssistantFactLimit=48
const platformAssistantCheckLimit=12

// Fixed phrases only. The scope is an allowlisted component, never a user
// supplied selector, command, endpoint identifier or provider prompt.
func platformAssistantScope(question string)(string,bool){
 q:=strings.TrimRight(strings.ToLower(strings.Join(strings.Fields(question)," ")),"?!. ")
 switch q{
 case "platform summary","summarize platform diagnostics","what is wrong with the platform","platform mein kya problem hai":return "all",true
 case "why is storage slow","persistence investigation":return "persistence",true
 case "why is ingestion slow","ingestion investigation":return "ingestion",true
 case "why is the notification worker stopped","notification investigation":return "notification_worker",true
 case "security sla investigation":return "security_sla_worker",true
 case "hardware sla investigation":return "hardware_sla_worker",true
 case "backlog investigation":return "backlog_worker",true
 }
 return "",false
}

// Called under the store lock. Read-only, no provider calls or remediation.
// Command Center provides the shared registry snapshot and its reference time.
func makePlatformAssistant(s *store,in DiagnosticAssistantRequest,scope string)(DiagnosticAssistantAnswer,int){
 out:=DiagnosticAssistantAnswer{Mode:"local_platform_deterministic",Intent:"platform_"+scope,Status:"unsupported_question",Answer:"Platform questions require an empty device_id and a supported phrase.",Facts:[]AssistantFact{},NextChecks:[]string{},ProviderStatus:"local_only",Limitation:"Evidence-grounded local rule engine, not a trained model. Current observations, historical patterns and dependency hypotheses are distinct. Missing evidence is not health. No confirmed root cause, provider dispatch, automatic action or permission grant."}
 if !validAssistantQuestion(in.Question)||in.DeviceID!=""{return out,422}
 expected,ok:=platformAssistantScope(in.Question)
 if !ok||expected!=scope{return out,422}
 v:=makePlatformCommand(s)
 out.AsOf=v.AsOf
 k:=makeRemediationKnowledge(s.s,v.Risk)
 p:=selfhealth.BuildPlaybookReport(s.s.PlatformActions,s.s.PlatformPreventive,v.Risk)
 relevant:=func(c string)bool{return scope=="all"||scope==c}
 notification:=scope=="all"||scope=="notification_worker"||scope=="backlog_worker"
 omitted:=0
 add:=func(ref,source,statement string){
  if len(out.Facts)>=platformAssistantFactLimit{omitted++;return}
  out.Facts=append(out.Facts,AssistantFact{Reference:ref,SourceClass:source,Statement:statement})
 }
 checks:=map[string]bool{}
 next:=func(check string){
  if check==""||checks[check]{return}
  checks[check]=true
  if len(out.NextChecks)<platformAssistantCheckLimit{out.NextChecks=append(out.NextChecks,check)}
 }
 hasEvidence:=false
 add("/lab/platform-incidents-report","coverage",fmt.Sprintf("Incident scanner: %s; retained ledger: %s; correlation: %s.",v.IncidentScan,v.IncidentLedgerStatus,v.Correlation.Status))
 add("/lab/platform-preventive-report","coverage",fmt.Sprintf("Preventive scanner: %s; retained ledger: %s.",v.PreventiveScan,v.PreventiveLedgerStatus))
 for _,row:=range v.Health.Rows{
  if !relevant(row.Component){continue}
  source:="current_observation"
  switch row.Status{case "not_configured","not_observed","clock_conflict","stale":source="coverage"}
  if source=="current_observation"&&row.Completed>0{hasEvidence=true}
  add("/lab/platform-health-report",source,fmt.Sprintf("%s: %s; process completions %d; failures %d; blocked %d. Counts are process-local.",row.Component,row.Status,row.Completed,row.Failures,row.Blocked))
 }
 for _,row:=range v.Risk.Rows{
  if !relevant(row.Component){continue}
  source:="completed_windows"
  if row.LatencyStatus=="insufficient_evidence"||row.FailureStatus=="insufficient_evidence"||row.LatencyStatus=="invalid_window"||row.FailureStatus=="invalid_window"{source="window_coverage"}
  if row.LatencyStatus=="latency_growth"||row.FailureStatus=="failure_frequency_growth"{hasEvidence=true}
  add("/lab/platform-risk-report",source,fmt.Sprintf("%s: latency %s; failure frequency %s; completed window end %s.",row.Component,row.LatencyStatus,row.FailureStatus,v.Risk.WindowEnd.UTC().Format("2006-01-02T15:04:05Z")))
 }
 // Use only the validated retained ledger and qualifying current links.
 incidentComponents:=map[uint64]string{}
 for _,i:=range v.ActiveIncidents{incidentComponents[i.ID]=i.Component;if relevant(i.Component){hasEvidence=true;add("/lab/platform-incidents", "retained_incident",fmt.Sprintf("Incident #%d: %s / %s. Detection time %s; actual onset and cause unknown.",i.ID,i.Component,i.Rule,i.OpenedAt.UTC().Format("2006-01-02T15:04:05Z")))}}
 relatedUpstream:=map[string]bool{}
 if v.Correlation.Status=="review_summary"{for _,link:=range v.Correlation.Links{
  if !relevant(incidentComponents[link.UpstreamID])&&!relevant(link.Downstream){continue}
  upstream:=incidentComponents[link.UpstreamID]
  relatedUpstream[upstream]=true
  add("/lab/platform-correlation","dependency_hypothesis",fmt.Sprintf("Incident #%d (%s) and #%d (%s): %s; detection gap %d seconds. Association is not causal proof.",link.UpstreamID,upstream,link.DownstreamID,link.Downstream,link.Classification,link.DetectionGapSeconds))
 }}
 if notification{
  add("/lab/platform-remediation","safety_policy",fmt.Sprintf("Remediation circuit: %s; pending verification %d.",v.RemediationCircuit.Status,v.RemediationCircuit.Pending))
  add("/lab/delivery-channel-health","retained_channel_context",fmt.Sprintf("Channel status %s; queue status %s; recovery history %s. Receiver acceptance is not human acknowledgment.",v.ChannelStatus,v.QueueStatus,v.RecoveryStatus))
  if v.Backlog!=nil{add("/lab/notification-backlog","current_queue_observation",fmt.Sprintf("Pending %d; failed %d; ready %d; trend %s.",v.Backlog.Current.Pending,v.Backlog.Current.Failed,v.Backlog.Current.Ready,v.Backlog.Trend));if v.Backlog.Current.Pending>0||v.Backlog.Current.Failed>0{hasEvidence=true}}
 }
 // Preserve priority order for recommended checks, but keep history as context.
 for _,row:=range v.Review{
  if !relevant(row.Scope)&&!relatedUpstream[row.Scope]&&!(notification&&(row.Scope=="notification_queue"||row.Scope=="delivery_channel"||row.Scope=="delivery_channel_history"||row.Scope=="notification_worker_recovery"))&&row.Evidence!="coverage"{continue}
  next(row.NextCheck)
 }
 for _,t:=range v.Tasks{if relevant(t.Component){hasEvidence=true;add("/lab/platform-preventive","retained_task",fmt.Sprintf("Task #%d rev %d: %s / %s; stage %s; reassessment %s.",t.ID,t.Revision,t.Component,t.Rule,t.Stage,t.Reassessment))}}
 add("/lab/platform-remediation-knowledge","coverage",fmt.Sprintf("Maintenance history: %s; evicted tasks %d; worker history: %s; evicted recoveries %d.",k.Maintenance.Status,k.TaskEvicted,k.Workers.Status,k.WorkerEvicted))
 if notification&&k.Workers.Status=="retained_review"{
  add("/lab/platform-remediation-knowledge","retained_history",fmt.Sprintf("Worker progress %d; stopped again %d; verification timeout %d; process change unverified %d; pending %d. Not a repair success rate.",k.Workers.Progress,k.Workers.Stopped,k.Workers.Timeout,k.Workers.Unverified,k.Workers.Pending))
  for _,x:=range k.Workers.Recommendations{next(x)}
 }
 for _,g:=range k.Maintenance.Groups{if relevant(g.Component){
  add("/lab/platform-remediation-knowledge","retained_history",fmt.Sprintf("%s / %s: retained tasks %d; seven-day recurrence matches %d; legacy closures %d. Common cause not established.",g.Component,g.Rule,g.Tasks,len(g.Recurrences),g.LegacyClosures))
  for _,x:=range g.Recommendations{next(x)}
 }}
 add("/lab/platform-playbooks","coverage",fmt.Sprintf("Playbook evidence: %s; unclassified attempts %d; evicted proposals %d.",p.Status,p.Unclassified,p.ActionEvicted))
 for _,book:=range p.Catalog{if relevant(book.Component){
  add("/lab/platform-playbooks","investigation_guidance",fmt.Sprintf("%s: %s. Retained attributed assessed %d; persistent %d; baseline restored %d; awaiting %d. Selection is not proof of performed checks.",book.ID,book.Title,book.Assessed,book.Persistent,book.Restored,book.Awaiting))
  // At most three playbook checks per component; bounded overall.
  for _,check:=range book.Checks{next(check)}
 }}
 if len(out.NextChecks)==0{next("Collect fresh authorized component observations and inspect the Command Center.")}
 out.Status="answered";out.Answer="Review the scoped platform observations, retained context and investigation recommendations below. Root cause remains unknown."
 if !hasEvidence{out.Status="evidence_unavailable";out.Answer="No qualifying scoped current work, retained incident or task evidence was found. Review coverage and historical context; platform health and root cause remain unknown."}
 if omitted>0{out.Limitation+=fmt.Sprintf(" %d additional fact rows omitted by the response bound; consult linked reports.",omitted)}
 out.Limitation+=" At most 12 distinct next checks are returned; full playbooks and review order remain in their reports."
 return out,200
}

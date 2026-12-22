package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const assistantQuestionLimit=512

type DiagnosticAssistantRequest struct {
	Question string `json:"question"`
	DeviceID string `json:"device_id"`
}
type AssistantFact struct {
	Reference string `json:"reference"`
	SourceClass string `json:"source_class,omitempty"`
	Statement string `json:"statement"`
}
type DiagnosticAssistantAnswer struct {
	ProviderStatus string `json:"provider_status,omitempty"`
	ProviderPlan *AIPlan `json:"provider_plan,omitempty"`
	AsOf time.Time `json:"as_of"`
	Mode string `json:"mode"`
	Intent string `json:"intent"`
	Status string `json:"status"`
	Answer string `json:"answer"`
	Facts []AssistantFact `json:"facts"`
	NextChecks []string `json:"next_checks"`
	Limitation string `json:"limitation"`
}

// Exact normalized supported phrases only. Never interpret arbitrary text as
// instructions, a command, a URL or a data selection expression.
func assistantIntent(question string) string {
	q:=strings.ToLower(strings.Join(strings.Fields(question)," "))
	q=strings.TrimRight(q,"?!. ")
	switch q {
	case "why does my system keep restarting","why is my system restarting","why is my computer restarting","mera system baar-baar restart kyu ho raha hai","mera system bar bar restart kyu ho raha hai","restart investigation":
		return "restart"
	case "summarize endpoint diagnostics","what is wrong with this endpoint","endpoint summary","endpoint diagnostic report":
		return "endpoint_summary"
	case "has this problem happened before","what maintenance was attempted","kya ye problem pehle bhi observe hui thi","maintenance history":
		return "history"
	case "which endpoints need preventive maintenance","kaunse endpoints par preventive maintenance required hai","fleet early warnings","fleet summary":
		return "fleet"
	}
	return ""
}

func validAssistantQuestion(q string) bool {
	if !utf8.ValidString(q) || len(q)>assistantQuestionLimit || strings.TrimSpace(q)=="" {return false}
	for _,r:=range q {if unicode.IsControl(r) {return false}}
	return true
}

func makeDiagnosticAssistant(s State,in DiagnosticAssistantRequest,now time.Time)(DiagnosticAssistantAnswer,int) {
	r:=DiagnosticAssistantAnswer{AsOf:now,Mode:"local_deterministic",Intent:assistantIntent(in.Question),Status:"unsupported_question",Answer:"This lab supports only the listed diagnostic questions. No commands or arbitrary queries are executed.",Facts:[]AssistantFact{},NextChecks:[]string{},Limitation:"Local rule-based answer, not an LLM or verified diagnosis. Evidence is bounded and source labels are asserted. Missing evidence or no signal does not establish health. No prompt storage, automatic action or root cause claim. References identify the report and observation within this response."}
	if !validAssistantQuestion(in.Question) {return r,422}
	if in.DeviceID!="" && !uuidRE.MatchString(in.DeviceID) {return r,422}
	if r.Intent=="" {return r,200}
	add:=func(ref,source,statement string){r.Facts=append(r.Facts,AssistantFact{ref,source,statement})}
	if r.Intent=="fleet" {
		if in.DeviceID!="" {return r,422}
		v:=makeFleetProactive(s,now)
		if v.Status=="scan_limit_exceeded" {r.Status="evidence_unavailable";r.Answer="Fleet scan limit exceeded; current warning counts are unavailable.";return r,200}
		r.Status="answered"
		r.Answer=fmt.Sprintf("%d distinct enabled endpoints have current qualifying warning signals; %d have no eligible warning stream. These are review indicators, not predicted failures.",v.Current,v.Unavailable)
		add("fleet-proactive:coverage","",fmt.Sprintf("Enabled %d; eligible without current signal %d; unavailable %d.",v.Enabled,v.NoCurrent,v.Unavailable))
		for _,row:=range v.Sources {
			for _,g:=range row.Groups {add("fleet-proactive:"+g.Rule,row.SourceClass,fmt.Sprintf("%s: %d distinct devices within this source.",g.Rule,g.Devices))}
		}
		r.NextChecks=append(r.NextChecks,"Open the fleet proactive review queue and verify endpoint evidence before assigning maintenance.")
		return r,200
	}
	if in.DeviceID=="" {return r,422}
	d,ok:=s.Devices[in.DeviceID]
	if !ok || d.ID!=in.DeviceID {return r,404}
	if d.Disabled {r.Status="device_disabled";r.Answer="Endpoint is disabled; current diagnostic assessment is suppressed.";return r,200}
	if r.Intent=="history" {
		v:=makeEndpointKnowledge(s,in.DeviceID,now)
		count:=0
		for _,t:=range v.Tasks {
			if t.HistoryStatus!="valid_retained_history" {add("endpoint-knowledge:history",t.SourceClass,"A retained task has inconsistent history; its outcomes are not used.");continue}
			for _,a:=range t.Attempts {
				count++
				add("endpoint-knowledge:"+t.Rule,t.SourceClass,fmt.Sprintf("Reported %s; reassessment %s; reviewed %s; resolution unverified.",a.Disposition,a.Outcome,a.ReviewedAt.UTC().Format(time.RFC3339)))
			}
			if t.SignalAfterNoSignal {add("endpoint-knowledge:"+t.Rule,t.SourceClass,"A later qualifying signal followed an unverified no-signal observation.")}
		}
		r.Status="answered"
		r.Answer=fmt.Sprintf("%d valid retained reviewed maintenance attempts were found. These are operator assertions and rule outcomes, not verified fixes.",count)
		r.NextChecks=append(r.NextChecks,"Review retained action outcomes and collect missing fresh evidence before repeating an action.")
		return r,200
	}
	v:=makeUnifiedDiagnostics(d,now)
	r.Status="answered"
	r.Answer="Current evidence is summarized below. Root cause remains unknown."
	if v.Status=="evidence_unavailable" {r.Status="evidence_unavailable";r.Answer="No eligible diagnostic evidence is available; collect fresh authorized telemetry."}
	for _,c:=range v.Coverage {add("unified-diagnostics:coverage","",fmt.Sprintf("%s: %s",c.Stream,c.Status))}
	n:=0
	for i,f:=range v.Findings {
		if r.Intent=="restart" {
			switch f.Code {case "repeated_unexpected_boot_candidates","repeated_unclean_markers_unresolved","unclean_restart_markers","bugcheck_markers","resource_pressure_before_boot_observation":default:continue}
		}
		// Only fixed engine evidence text; do not pass raw event content, names,
		// device identifiers, record IDs, paths, or the original question.
		add(fmt.Sprintf("unified-diagnostics:finding:%d",i),f.SourceClass,f.Evidence)
		if n<8 {r.NextChecks=append(r.NextChecks,f.NextCheck)}
		n++
	}
	if r.Intent=="restart" && n==0 {r.Answer="No eligible restart-specific review finding is available. This does not establish that restarts did not occur; root cause is unknown."}
	if n==0 {r.NextChecks=append(r.NextChecks,"Review evidence coverage and collect an authorized fresh snapshot.")}
	return r,200
}

func (a *app) askDiagnosticAssistant(w http.ResponseWriter,r *http.Request) {
	if !a.admin(w,r) {return}
	if r.Header.Get("Origin")!="" || r.Header.Get("Sec-Fetch-Site")!="" {fail(w,403,"browser mutation not supported");return}
	var in DiagnosticAssistantRequest
	if !decode(w,r,&in) {return}
	if scope,ok:=platformAssistantScope(in.Question);ok{
		a.s.mu.Lock();out,code:=makePlatformAssistant(a.s,in,scope);a.s.mu.Unlock()
		if code!=200{fail(w,code,"assistant request rejected");return}
		jsonOut(w,200,out);return // platform evidence must never reach the optional planner
	}
	a.s.mu.Lock()
	out,code:=makeDiagnosticAssistant(a.s.s,in,time.Now().UTC())
	a.s.mu.Unlock()
	if code!=200 {fail(w,code,"assistant request rejected");return}
	out.ProviderPlan,out.ProviderStatus=a.governedAIPlan(r.Context(),out)
	if a.aiGateway!=nil {out.Limitation+=" Approved configured loopback planner may receive bounded minimized evidence and can select indices only; the local answer and all facts remain authoritative. No direct cloud connection."}
	jsonOut(w,200,out)
}

var diagnosticAssistantHelp=template.Must(template.New("diagnostic-assistant").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>Diagnostic assistant lab</title><style>body{font:16px system-ui;max-width:900px;margin:2rem auto;padding:1rem;color:#172337}p{line-height:1.5}pre{white-space:pre-wrap;background:#eee;padding:1rem}</style><a href="/lab/management-report">Management</a><h1>Diagnostic assistant lab</h1><p>Local deterministic assistant; optional loopback planner selects evidence indices only. No direct cloud provider or arbitrary command execution. <a href="/lab/ai-gateway-status">Gateway counters</a> · <a href="/lab/ai-governance-report">AI governance</a>. Explicit lab sharing approval required before provider dispatch. Authorized API clients may POST application/json to /lab/diagnostic-assistant with question and device_id (empty for fleet). Browser submission not supported. No prompt history is stored by the assistant. Explicit local platform captures and administrator notes may be retained in <a href="/lab/diagnostic-sessions-report">diagnostic investigation sessions</a>.</p><h2>Supported question examples</h2><ul><li>Why does my system keep restarting?</li><li>Summarize endpoint diagnostics</li><li>Has this problem happened before?</li><li>Which endpoints need preventive maintenance?</li></ul><h2>Platform questions (local-only)</h2><ul><li>Platform summary</li><li>Persistence investigation</li><li>Ingestion investigation</li><li>Notification investigation</li><li>Security SLA investigation</li><li>Hardware SLA investigation</li><li>Backlog investigation</li></ul><p>Use empty device_id for platform questions. Current observations, retained evidence, dependency hypotheses and playbook guidance are separately labeled. Platform evidence is never forwarded to the optional planner. <a href="/lab/platform-command-report">Platform Command Center</a>.</p><p>Use an enrolled endpoint UUID for endpoint questions. Responses include evidence references, source class, limitations and next checks. No confirmed cause or health guarantee.</p><pre>{"question":"Which endpoints need preventive maintenance?","device_id":""}</pre></html>`))
func (a *app) diagnosticAssistantPage(w http.ResponseWriter,r *http.Request) {
	if !a.admin(w,r) {return}
	w.Header().Set("Content-Type","text/html; charset=utf-8")
	_ = diagnosticAssistantHelp.Execute(w,nil)
}

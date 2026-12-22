package main

import (
	"html/template"
	"net/http"
	"regexp"
	"time"
)

const securityWorkflowLimit = 32

var securityAssignmentID = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_-]{0,31}$")

type SecurityWorkflowRequest struct {
	ExpectedRevision int `json:"expected_revision"`
	Action string `json:"action"`
	Assignee string `json:"assignee"`
	Disposition string `json:"disposition"`
}

type SecurityWorkflowEvent struct {
	Outcome *SecurityActionOutcome `json:"reassessment_outcome,omitempty"`
	Revision int `json:"revision"`
	At time.Time `json:"at"`
	Actor string `json:"actor"`
	Action string `json:"action"`
	Assignee string `json:"assignee,omitempty"`
	Disposition string `json:"disposition,omitempty"`
}

type SecurityWorkflow struct {
	Reassessment *SecurityReassessmentBaseline `json:"reassessment_baseline,omitempty"`
	Revision int `json:"revision"`
	Stage string `json:"stage"`
	Assignee string `json:"assignee,omitempty"`
	Disposition string `json:"disposition,omitempty"`
	History []SecurityWorkflowEvent `json:"history"`
}

func (v SecurityIncident) WorkflowState() SecurityWorkflow {
	if v.Workflow == nil {
		return SecurityWorkflow{Stage:"unacknowledged",History:[]SecurityWorkflowEvent{}}
	}
	return *v.Workflow
}

func validSecurityDisposition(s string) bool {
	switch s {
	case "vendor_guidance_reviewed","patch_attempt_reported","mitigation_attempt_reported","mapping_review_requested","investigation_inconclusive":
		return true
	}
	return false
}

// A workflow tracks operator assertions, not execution or verified remediation.
// The incident's latched evidence and severity are never overwritten.
func applySecurityWorkflow(s State,id string,in SecurityWorkflowRequest,now time.Time)(State,SecurityWorkflow,int) {
	if !uuidRE.MatchString(id) || in.ExpectedRevision<0 { return s,SecurityWorkflow{},422 }
	for i,v:=range s.SecurityIncidents {
		if v.ID!=id { continue }
		w:=v.WorkflowState()
		if v.Status!="open" || in.ExpectedRevision!=w.Revision || w.Revision<0 || w.Revision!=len(w.History) || len(w.History)>=securityWorkflowLimit || now.Before(v.Opening.At) || (len(w.History)>0 && now.Before(w.History[len(w.History)-1].At)) {
			return s,SecurityWorkflow{},409
		}
		var outcome *SecurityActionOutcome
		switch in.Action {
		case "acknowledge":
			if in.Assignee!="" || in.Disposition!="" { return s,SecurityWorkflow{},422 }
			if w.Stage!="unacknowledged" { return s,SecurityWorkflow{},409 }
			w.Stage="acknowledged"
		case "assign":
			if !securityAssignmentID.MatchString(in.Assignee) || in.Disposition!="" { return s,SecurityWorkflow{},422 }
			if w.Stage!="acknowledged" && w.Stage!="assigned" && w.Stage!="investigating" { return s,SecurityWorkflow{},409 }
			if in.Assignee==w.Assignee { return s,SecurityWorkflow{},409 }
			w.Stage="assigned"
			w.Assignee=in.Assignee
			w.Disposition=""
		case "start_investigation":
			if in.Assignee!="" || in.Disposition!="" { return s,SecurityWorkflow{},422 }
			if w.Stage!="assigned" || !securityAssignmentID.MatchString(w.Assignee) { return s,SecurityWorkflow{},409 }
			w.Stage="investigating"
		case "record_action":
			if in.Assignee!="" || !validSecurityDisposition(in.Disposition) { return s,SecurityWorkflow{},422 }
			if w.Stage!="investigating" { return s,SecurityWorkflow{},409 }
			w.Stage="awaiting_reassessment"
			w.Disposition=in.Disposition
			w.Reassessment=captureSecurityReassessment(s,v,w.Revision+1,now)
		case "resume_investigation":
			if in.Assignee!="" || in.Disposition!="" { return s,SecurityWorkflow{},422 }
			if w.Stage!="awaiting_reassessment" { return s,SecurityWorkflow{},409 }
			outcome=captureSecurityActionOutcome(s,v,now)
			w.Stage="investigating"
			w.Disposition=""
			w.Reassessment=nil
		default:
			return s,SecurityWorkflow{},422
		}
		w.Revision++
		w.History=append(append([]SecurityWorkflowEvent{},w.History...),SecurityWorkflowEvent{Outcome:outcome,Revision:w.Revision,At:now.UTC(),Actor:"lab-admin",Action:in.Action,Assignee:w.Assignee,Disposition:in.Disposition})
		n:=s
		n.SecurityIncidents=append([]SecurityIncident(nil),s.SecurityIncidents...)
		v.Workflow=&w
		n.SecurityIncidents[i]=v
		return n,w,200
	}
	return s,SecurityWorkflow{},404
}

func (a *app) changeSecurityWorkflow(w http.ResponseWriter,r *http.Request) {
	if !a.admin(w,r) { return }
	if r.Header.Get("Origin")!="" || r.Header.Get("Sec-Fetch-Site")!="" { fail(w,403,"browser mutation not supported");return }
	var in SecurityWorkflowRequest
	if !decode(w,r,&in) { return }
	a.s.mu.Lock()
	defer a.s.mu.Unlock()
	n,out,code:=applySecurityWorkflow(a.s.s,r.PathValue("id"),in,time.Now().UTC())
	if code!=200 { fail(w,code,"security workflow request rejected");return }
	if a.s.save(n)!=nil { fail(w,503,"security workflow persistence unavailable");return }
	jsonOut(w,200,out)
}

var securityWorkflowTemplate=template.Must(template.New("security-workflow").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Security review workbench</title><style>body{font:16px system-ui;max-width:1200px;margin:2rem auto;padding:1rem;color:#172337}table{border-collapse:collapse;width:100%;margin:1rem 0}td,th{text-align:left;padding:.55rem;border-bottom:1px solid #ddd;overflow-wrap:anywhere}th{background:#e8edf4}.scroll{overflow:auto}p{line-height:1.5}details{margin:.5rem 0}</style><a href="/lab/management-report">Operational summary</a> · <a href="/lab/security-incidents">JSON</a> · <a href="/lab/security-priorities">Priority queues</a> · <a href="/lab/security-sla-report">SLA review</a> · <a href="/lab/security-dashboard-report">Unified dashboard</a><h1>Security review workbench</h1><p>{{.AsOf}} · {{.AssessmentStatus}}</p><p>{{.Limitation}} Operator workflow is separate from incident evidence. Recorded actions and no current matches do not prove remediation. Read-only lab dashboard. Retained delivery is not human receipt or verified remediation.</p><h2>Review coverage</h2>{{range .Sources}}<p>{{.Source}} · {{.MappingStatus}} · {{.RiskStatus}} · Assessed {{.Assessed}} · Eligible unassessed {{.EligibleUnassessed}}</p>{{end}}<h2>Security review incidents</h2><div class="scroll"><table><tr><th>CVE / incident</th><th>Catalog source</th><th>Historical severity / peak matches</th><th>Current evidence</th><th>Operator workflow</th><th>Retained notification delivery</th></tr>{{range .Incidents}}<tr><td>{{.CVE}}<br><small>{{.ID}}</small><br><a href="/lab/security-incidents/{{.ID}}/reassessment">Reassessment JSON</a><br><a href="/lab/security-incidents/{{.ID}}/knowledge">Review recommendations</a></td><td>{{.Source}}</td><td>{{.Severity}} / {{.PeakMatched}}</td><td>{{.EvidenceState}}{{with .Current}}<br>{{.Priority.MatchingDevices}} potential matches · {{.Priority.Queue}}{{end}}</td><td>{{with .WorkflowState}}{{.Stage}} · Revision {{.Revision}}<br>{{.Assignee}} {{.Disposition}}<details><summary>Recorded history</summary>{{range .History}}<p>{{.At}} · {{.Actor}} · {{.Action}} · {{.Assignee}} {{.Disposition}}{{with .Outcome}} · Historical reassessment: {{.Status}} ({{.Reassessed}}/{{.Baseline}} reassessed; unverified){{end}}</p>{{else}}<p>No operator action recorded.</p>{{end}}</details>{{end}}</td><td>{{with .Delivery}}{{.Status}}{{range .Events}}<p>{{.Kind}} · {{.Status}} · Attempts {{.Attempts}}{{with .ResultClass}} · {{.}}{{end}}{{with .DueAt}} · Historical due {{.}}{{end}}{{with .NextAttempt}} · Eligible {{.}}{{end}}</p>{{end}}{{else}}Not assessed{{end}}</td></tr>{{else}}<tr><td colspan="6">No recorded incidents; not proof of safety.</td></tr>{{end}}</table></div><h2>Review guidance</h2><p>Validate the exact software registration and vendor affected-version guidance against authorized evidence. Review applicability and asset context with the assigned team. Use approved change controls for any patch or mitigation. Collect fresh evidence and reassess; never treat a missing match as a verified fix.</p></html>`))

func (a *app) securityWorkflowPage(w http.ResponseWriter,r *http.Request) {
	if !a.admin(w,r) { return }
	a.s.mu.Lock()
	now:=time.Now().UTC()
	out:=securityIncidentReportWithDelivery(a.s.s,makeSecurityPriorities(a.s.s,now),now,newDiagnosticDeliveryIndex(a.s.s.Notifications))
	a.s.mu.Unlock()
	w.Header().Set("Content-Type","text/html; charset=utf-8")
	_ = securityWorkflowTemplate.Execute(w,out)
}

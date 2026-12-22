package main

import (
	"context"
	"log"
	"html/template"
	"net/http"
	"sort"
	"time"
)

const securitySLARule = "SEC-002"
const securitySLABatch = 16
const securitySLAInterval = time.Minute

type SecuritySLAEvent struct {
	Kind string `json:"kind"`
	DueAt time.Time `json:"due_at"`
	QueuedAt time.Time `json:"queued_at"`
	Severity string `json:"severity_at_queue"`
}

type SecuritySLADeadline struct {
	Kind string `json:"kind"`
	DueAt time.Time `json:"due_at"`
	Status string `json:"status"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	EscalatedAt *time.Time `json:"escalated_at,omitempty"`
}

type SecuritySLAIncident struct {
	ID string `json:"incident_id"`
	CVE string `json:"cve_id"`
	Source string `json:"catalog_source"`
	Severity string `json:"latched_severity"`
	Stage string `json:"workflow_stage"`
	AgeSeconds int64 `json:"age_seconds"`
	Status string `json:"status"`
	Deadlines []SecuritySLADeadline `json:"deadlines"`
	Delivery *SecurityDeliveryTrace `json:"notification_delivery,omitempty"`
}

type SecuritySLAReport struct {
	AsOf time.Time `json:"as_of"`
	Open int `json:"open_incidents"`
	Overdue int `json:"incidents_with_overdue_milestones"`
	Unqueued int `json:"overdue_milestones_not_queued"`
	Incidents []SecuritySLAIncident `json:"incidents"`
	Limitation string `json:"limitation"`
}

func securitySLAHours(severity string) ([3]int,bool) {
	switch severity {
	case "high": return [3]int{1,4,24},true
	case "warning": return [3]int{4,12,72},true
	default: return [3]int{},false
	}
}

// All deadlines run from opening, using the current latched severity.
// A later severity increase tightens them; it never resets the clock.
func makeSecuritySLAIncident(v SecurityIncident,now time.Time) SecuritySLAIncident {
	w:=v.WorkflowState()
	r:=SecuritySLAIncident{ID:v.ID,CVE:v.CVE,Source:v.Source,Severity:v.Severity,Stage:w.Stage,Status:"invalid_evidence",Deadlines:[]SecuritySLADeadline{}}
	hours,ok:=securitySLAHours(v.Severity)
	if v.Status!="open" || !ok || !uuidRE.MatchString(v.ID) || !validAdvisorySource(v.Source) || !advisoryID.MatchString(v.CVE) || v.Opening.At.IsZero() || v.Opening.At.After(now) || w.Revision!=len(w.History) || len(w.History)>securityWorkflowLimit { return r }
	r.AgeSeconds=int64(now.Sub(v.Opening.At)/time.Second)
	var ack,assign *time.Time
	prev:=v.Opening.At
	for i,e:=range w.History {
		if e.Revision!=i+1 || e.Actor!="lab-admin" || e.At.Before(prev) || e.At.After(now) { return r }
		prev=e.At
		if e.Action=="acknowledge" && ack==nil { t:=e.At;ack=&t }
		if e.Action=="assign" && assign==nil { t:=e.At;assign=&t }
	}
	switch w.Stage {
	case "unacknowledged": if ack!=nil || assign!=nil || w.Revision!=0 { return r }
	case "acknowledged": if ack==nil || assign!=nil { return r }
	case "assigned","investigating","awaiting_reassessment": if ack==nil || assign==nil || assign.Before(*ack) || !securityAssignmentID.MatchString(w.Assignee) { return r }
	default: return r
	}
	kinds:=[]string{"sla_ack_overdue","sla_assignment_overdue","sla_unresolved_overdue"}
	completed:=[]*time.Time{ack,assign,nil}
	events:=map[string]SecuritySLAEvent{}
	for _,e:=range v.SLAEvents {
		valid:=false
		for _,k:=range kinds { if k==e.Kind { valid=true } }
		if !valid || e.DueAt.Before(v.Opening.At) || e.QueuedAt.Before(e.DueAt) || e.QueuedAt.After(now) { return r }
		if _,dup:=events[e.Kind];dup { return r }
		events[e.Kind]=e
	}
	r.Status="within_targets"
	for i,k:=range kinds {
		d:=SecuritySLADeadline{Kind:k,DueAt:v.Opening.At.Add(time.Duration(hours[i])*time.Hour),Status:"pending",CompletedAt:completed[i]}
		if d.CompletedAt!=nil {
			d.Status="completed_on_time"
			if d.CompletedAt.After(d.DueAt) { d.Status="completed_late_under_current_policy" }
		} else if !now.Before(d.DueAt) { d.Status="overdue";r.Status="overdue" }
		if e,ok:=events[k];ok { t:=e.QueuedAt;d.EscalatedAt=&t }
		r.Deadlines=append(r.Deadlines,d)
	}
	return r
}

func makeSecuritySLAReport(s State,now time.Time) SecuritySLAReport {
	return makeSecuritySLAReportWithDelivery(s,now,nil)
}

func makeSecuritySLAReportWithDelivery(s State,now time.Time,delivery *diagnosticDeliveryIndex) SecuritySLAReport {
	r:=SecuritySLAReport{AsOf:now,Incidents:[]SecuritySLAIncident{},Limitation:"Provisional elapsed-time lab policy, not contractual SLA or evidence of current vulnerability. High: 1h acknowledgement, 4h assignment, 24h unresolved; warning: 4h, 12h, 72h. All deadlines measured from opening using current latched severity, including after escalation. No business calendar, pause, verified closure or human delivery guarantee. One queued escalation per milestone per incident; completed milestones are not newly escalated."}
	for _,v:=range s.SecurityIncidents {
		if v.Status!="open" { continue }
		row:=makeSecuritySLAIncident(v,now)
		if delivery!=nil { trace:=delivery.securityTrace(v,now);row.Delivery=&trace }
		r.Open++
		if row.Status=="overdue" { r.Overdue++ }
		for _,d:=range row.Deadlines { if d.Status=="overdue" && d.EscalatedAt==nil { r.Unqueued++ } }
		r.Incidents=append(r.Incidents,row)
	}
	sort.Slice(r.Incidents,func(i,j int)bool{
		a,b:=r.Incidents[i],r.Incidents[j]
		if a.Severity!=b.Severity { return a.Severity=="high" || (b.Severity!="high" && a.Severity<b.Severity) }
		if a.AgeSeconds!=b.AgeSeconds { return a.AgeSeconds>b.AgeSeconds }
		return a.ID<b.ID
	})
	return r
}

// Persist each bounded batch atomically with the outbox. Full outbox stops
// the batch without losing the unqueued milestone or duplicating prior ones.
func queueSecuritySLA(s State,now time.Time)(State,int,bool) {
	r:=makeSecuritySLAReport(s,now)
	n:=s
	n.SecurityIncidents=append([]SecurityIncident(nil),s.SecurityIncidents...)
	count:=0
	for _,row:=range r.Incidents {
		for _,d:=range row.Deadlines {
			if d.Status!="overdue" || d.EscalatedAt!=nil { continue }
			if count>=securitySLABatch { return n,count,false }
			for i,v:=range n.SecurityIncidents {
				if v.ID!=row.ID { continue }
				due:=d.DueAt
				item:=Notification{Rule:securitySLARule,ID:v.ID+":"+d.Kind,IncidentID:v.ID,Source:v.Source,Kind:d.Kind,Severity:v.Severity,SecurityCVE:v.CVE,SecuritySLADueAt:&due,EvidenceAt:v.Latest.At,CreatedAt:now,Status:"pending",NextAttempt:now}
				if err:=appendNotification(&n,item);err!=nil { return n,count,true }
				v.SLAEvents=append(append([]SecuritySLAEvent(nil),v.SLAEvents...),SecuritySLAEvent{Kind:d.Kind,DueAt:due,QueuedAt:now,Severity:v.Severity})
				n.SecurityIncidents[i]=v
				count++
				break
			}
		}
	}
	return n,count,false
}

func runSecuritySLAScan(s *store,now time.Time)(int,bool,error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n,count,blocked:=queueSecuritySLA(s.s,now)
	if count==0 { return 0,blocked,nil }
	if err:=s.save(n);err!=nil { return 0,blocked,err }
	return count,blocked,nil
}

// Server-owned periodic work; starts only after a successful loopback bind.
func runSecuritySLAWorker(ctx context.Context,s *store) {
	ticker:=time.NewTicker(securitySLAInterval)
	defer ticker.Stop()
	for {
		if ctx.Err()!=nil { return }
		_,blocked,err:=runSecuritySLAScan(s,time.Now().UTC())
		if err!=nil { log.Print("security SLA scan: persistence failed; retry on next tick") } else if blocked { log.Print("security SLA scan: outbox full; unqueued milestones retained") }
		select {
		case <-ctx.Done(): return
		case <-ticker.C:
		}
	}
}

func (a *app) getSecuritySLA(w http.ResponseWriter,r *http.Request) {
	if !a.admin(w,r) { return }
	a.s.mu.Lock()
	out:=makeSecuritySLAReportWithDelivery(a.s.s,time.Now().UTC(),newDiagnosticDeliveryIndex(a.s.s.Notifications))
	a.s.mu.Unlock()
	jsonOut(w,200,out)
}

var securitySLATemplate=template.Must(template.New("security-sla").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Security SLA review</title><style>body{font:16px system-ui;max-width:1100px;margin:2rem auto;padding:1rem;color:#172337}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.5rem;border-bottom:1px solid #ddd}th{background:#e8edf4}p{line-height:1.5}.scroll{overflow:auto}</style><a href="/lab/security-incidents-report">Security workbench</a> · <a href="/lab/security-sla">JSON</a> · <a href="/lab/notifications">Notification records</a><h1>Security SLA review</h1><p>{{.AsOf}} UTC · Open {{.Open}} · Overdue incidents {{.Overdue}} · Unqueued overdue milestones {{.Unqueued}}</p><p>{{.Limitation}} Retained delivery is not human receipt; historical due time can differ from the current SLA deadline.</p><div class="scroll"><table><tr><th>Incident / source</th><th>Severity / stage</th><th>Age (seconds)</th><th>Milestones</th><th>Retained notification delivery</th></tr>{{range .Incidents}}<tr><td>{{.CVE}}<br>{{.Source}}<br><a href="/lab/security-incidents/{{.ID}}/knowledge">Review guidance</a></td><td>{{.Severity}} / {{.Stage}}</td><td>{{.AgeSeconds}}</td><td>{{.Status}}{{range .Deadlines}}<p>{{.Kind}}: {{.Status}} · Due {{.DueAt}}{{with .EscalatedAt}} · Queued {{.}}{{end}}</p>{{end}}</td><td>{{with .Delivery}}{{.Status}}{{range .Events}}<p>{{.Kind}} · {{.Status}} · Attempts {{.Attempts}}{{with .ResultClass}} · {{.}}{{end}}{{with .DueAt}} · Historical due {{.}}{{end}}{{with .NextAttempt}} · Eligible {{.}}{{end}}</p>{{end}}{{else}}Not assessed{{end}}</td></tr>{{else}}<tr><td colspan="5">No open security review incidents. Not proof of safety.</td></tr>{{end}}</table></div></html>`))

func (a *app) securitySLAPage(w http.ResponseWriter,r *http.Request) {
	if !a.admin(w,r) { return }
	a.s.mu.Lock()
	out:=makeSecuritySLAReportWithDelivery(a.s.s,time.Now().UTC(),newDiagnosticDeliveryIndex(a.s.s.Notifications))
	a.s.mu.Unlock()
	w.Header().Set("Content-Type","text/html; charset=utf-8")
	_ = securitySLATemplate.Execute(w,out)
}

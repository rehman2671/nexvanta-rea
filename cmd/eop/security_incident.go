package main

import (
	"net/http"
	"time"
)

const securityIncidentRule = "SEC-001"
const securityIncidentLimit = 128

type SecurityObservation struct {
	At time.Time `json:"at"`
	CatalogRevision int `json:"catalog_revision"`
	MappingRevision int `json:"mapping_revision"`
	RiskRevision int `json:"risk_revision"`
	Assessed int `json:"assessed_against_rules"`
	Priority SecurityPriority `json:"priority"`
}
type SecurityIncident struct {
	SLAEvents []SecuritySLAEvent `json:"sla_events,omitempty"`
	Workflow *SecurityWorkflow `json:"workflow,omitempty"`
	ID string `json:"id"`
	Rule string `json:"rule"`
	Source string `json:"catalog_source"`
	CVE string `json:"cve_id"`
	Status string `json:"status"`
	Severity string `json:"severity"`
	Opening SecurityObservation `json:"opening_observation"`
	Latest SecurityObservation `json:"last_qualifying_observation"`
	PeakMatched int `json:"peak_potential_matching_devices"`
}
type SecurityEvaluation struct {
	At time.Time `json:"at"`
	Status string `json:"status"`
	QualifyingGroups int `json:"qualifying_groups"`
	SuppressedNewGroups int `json:"suppressed_new_groups"`
}
type securityIncidentKey struct { source,cve string }

func securityIncidentSeverity(p SecurityPriority) string {
	if p.MetadataStatus!="reviewed_assertion" || p.MatchingDevices<=0 { return "" }
	switch p.Queue {
	case "urgent_review": return "high"
	case "elevated_review": return "warning"
	}
	return ""
}
func securityObservation(src SecurityPrioritySource,p SecurityPriority,now time.Time) SecurityObservation {
	return SecurityObservation{At:now,CatalogRevision:src.CatalogRevision,MappingRevision:src.MappingRevision,RiskRevision:src.RiskRevision,Assessed:src.Assessed,Priority:p}
}
func queueSecurityTransition(s *State,v SecurityIncident,kind string,now time.Time) error {
	return appendNotification(s,Notification{Rule:securityIncidentRule,ID:v.ID+":"+kind,IncidentID:v.ID,Source:v.Source,Kind:kind,Severity:v.Severity,SecurityCVE:v.CVE,SecurityMatched:v.Latest.Priority.MatchingDevices,EvidenceAt:v.Latest.At,CreatedAt:now,Status:"pending",NextAttempt:now})
}
// Copy-on-write; caller persists trigger, incident and notification together.
func evaluateSecurityIncidents(s *State,now time.Time) error {
	if s.SecurityEvaluation!=nil && now.Before(s.SecurityEvaluation.At) { return nil }
	r:=makeSecurityPriorities(*s,now)
	n:=*s
	n.SecurityIncidents=append([]SecurityIncident(nil),s.SecurityIncidents...)
	e:=SecurityEvaluation{At:now,Status:r.Status}
	index:=map[securityIncidentKey]int{}
	for i,v:=range n.SecurityIncidents { index[securityIncidentKey{v.Source,v.CVE}]=i }
	for _,src:=range r.Sources {
		for _,p:=range src.Items {
			severity:=securityIncidentSeverity(p)
			if severity=="" { continue }
			e.QualifyingGroups++
			k:=securityIncidentKey{src.Source,p.CVE}
			obs:=securityObservation(src,p,now)
			if i,ok:=index[k];ok {
				v:=n.SecurityIncidents[i]
				v.Latest=obs
				if p.MatchingDevices>v.PeakMatched { v.PeakMatched=p.MatchingDevices }
				if v.Severity=="warning" && severity=="high" {
					v.Severity="high"
					if err:=queueSecurityTransition(&n,v,"severity_increased",now);err!=nil { return err }
				}
				n.SecurityIncidents[i]=v
				continue
			}
			if len(n.SecurityIncidents)>=securityIncidentLimit { e.SuppressedNewGroups++;continue }
			v:=SecurityIncident{ID:uuid(),Rule:securityIncidentRule,Source:src.Source,CVE:p.CVE,Status:"open",Severity:severity,Opening:obs,Latest:obs,PeakMatched:p.MatchingDevices}
			if err:=queueSecurityTransition(&n,v,"opened",now);err!=nil { return err }
			index[k]=len(n.SecurityIncidents)
			n.SecurityIncidents=append(n.SecurityIncidents,v)
		}
	}
	if e.SuppressedNewGroups>0 { e.Status="incident_limit_reached" }
	n.SecurityEvaluation=&e
	*s=n
	return nil
}
type SecurityIncidentView struct {
	SecurityIncident
	EvidenceState string `json:"evidence_state"`
	Current *SecurityObservation `json:"current_positive_observation,omitempty"`
	Delivery *SecurityDeliveryTrace `json:"notification_delivery,omitempty"`
}
type SecurityIncidentSource struct {
	Source string `json:"source"`
	MappingStatus string `json:"mapping_status"`
	RiskStatus string `json:"risk_metadata_status"`
	Assessed int `json:"assessed_against_rules"`
	EligibleUnassessed int `json:"eligible_but_unassessed"`
}
type SecurityIncidentReport struct {
	AsOf time.Time `json:"as_of"`
	AssessmentStatus string `json:"assessment_status"`
	Coverage ExposureCoverage `json:"coverage"`
	Sources []SecurityIncidentSource `json:"sources"`
	LastEvaluation *SecurityEvaluation `json:"last_evaluation,omitempty"`
	Incidents []SecurityIncidentView `json:"incidents"`
	Limitation string `json:"limitation"`
}
func makeSecurityIncidentReport(s State,now time.Time) SecurityIncidentReport {
	return securityIncidentReportFromPriorities(s,makeSecurityPriorities(s,now),now)
}

func securityIncidentReportFromPriorities(s State,r SecurityPriorityReport,now time.Time) SecurityIncidentReport {
	return securityIncidentReportWithDelivery(s,r,now,nil)
}

func securityIncidentReportWithDelivery(s State,r SecurityPriorityReport,now time.Time,delivery *diagnosticDeliveryIndex) SecurityIncidentReport {
	out:=SecurityIncidentReport{AsOf:now,AssessmentStatus:r.Status,Coverage:r.Coverage,Sources:[]SecurityIncidentSource{},LastEvaluation:s.SecurityEvaluation,Incidents:[]SecurityIncidentView{},Limitation:"Latched review incidents, not confirmed vulnerabilities or active exploitation. Opening, last qualifying and peak counts are historical. No match, lower priority or unavailable evidence does not prove patching or resolution. No automatic downgrade, closure, recurrence or remediation."}
	sources:=map[string]SecurityPrioritySource{}
	current:=map[securityIncidentKey]SecurityObservation{}
	for _,src:=range r.Sources {
		sources[src.Source]=src
		out.Sources=append(out.Sources,SecurityIncidentSource{src.Source,src.MappingStatus,src.RiskStatus,src.Assessed,src.EligibleUnassessed})
		for _,p:=range src.Items { current[securityIncidentKey{src.Source,p.CVE}]=securityObservation(src,p,now) }
	}
	for _,v:=range s.SecurityIncidents {
		row:=SecurityIncidentView{SecurityIncident:v,EvidenceState:"no_current_positive_match"}
		src,ok:=sources[v.Source]
		if r.Status=="scan_limit_exceeded" { row.EvidenceState="scan_limit_exceeded" } else if !ok || src.MappingStatus!="ready" || src.Assessed==0 { row.EvidenceState="assessment_unavailable" }
		if obs,ok:=current[securityIncidentKey{v.Source,v.CVE}];ok {
			row.Current=&obs
			row.EvidenceState="positive_match_priority_not_qualifying"
			if securityIncidentSeverity(obs.Priority)!="" { row.EvidenceState="currently_supported" }
		}
		if delivery!=nil { trace:=delivery.securityTrace(v,now);row.Delivery=&trace }
		out.Incidents=append(out.Incidents,row)
	}
	return out
}
func (a *app) getSecurityIncidents(w http.ResponseWriter,r *http.Request) {
	if !a.admin(w,r) { return }
	a.s.mu.Lock()
	now:=time.Now().UTC()
	out:=securityIncidentReportWithDelivery(a.s.s,makeSecurityPriorities(a.s.s,now),now,newDiagnosticDeliveryIndex(a.s.s.Notifications))
	a.s.mu.Unlock()
	jsonOut(w,200,out)
}

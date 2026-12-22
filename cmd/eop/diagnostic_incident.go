package main

import (
	"errors"
	"html/template"
	"net/http"
	"sort"
	"time"
)

// A latched, aggregate investigation per rule, device and source. No automatic
// recovery: rolling snapshots cannot establish log continuity or verified fixes.
type DiagnosticIncident struct {
	ID         string               `json:"id"`
	DeviceID   string               `json:"device_id"`
	Rule       string               `json:"rule"`
	Source     string               `json:"source"`
	Channel    string               `json:"channel"`
	Severity   string               `json:"severity"`
	Status     string               `json:"status"`
	OpenedAt   time.Time            `json:"opened_at"`
	EvidenceAt time.Time            `json:"evidence_at"`
	Evidence   []ReliabilityEvent   `json:"opening_evidence"`
	RootCause  string               `json:"root_cause"`
	Revision   int                  `json:"revision"`
	Lifecycle  []LifecycleEntry     `json:"lifecycle,omitempty"`
	Recovery   *RecoveryObservation `json:"recovery,omitempty"`
	ClosedAt   *time.Time           `json:"closed_at,omitempty"`
}
type diagnosticCandidate struct {
	rule, source, channel, severity string
	at                              time.Time
	evidence                        []ReliabilityEvent
}

func candidate(d Device, stream string, now time.Time) diagnosticCandidate {
	if d.Disabled {
		return diagnosticCandidate{}
	}
	var c diagnosticCandidate
	ids := map[uint64]bool{}
	var events []ReliabilityEvent
	switch stream {
	case "restart":
		if d.Reliability == nil {
			return c
		}
		s := d.Reliability.Snapshot
		r := correlateBoots(s.Events, s.CollectedAt, now, s.Truncated)
		if !r.RepeatedPattern {
			return c
		}
		c = diagnosticCandidate{rule: "REL-002", source: s.Source, channel: "System", severity: "high", at: s.CollectedAt}
		events = s.Events
		for _, b := range r.Candidates {
			if b.At.Before(s.CollectedAt.Add(-24*time.Hour)) || (b.Classification != "bugcheck_associated" && b.Classification != "unclean_associated") {
				continue
			}
			for _, group := range [][]uint64{b.BootRecords, b.UncleanRecords, b.BugcheckRecords} {
				for _, id := range group {
					ids[id] = true
				}
			}
		}
	case "application":
		if d.Application == nil {
			return c
		}
		r := makeApplicationReport(d.ID, d.Application, now)
		if r.Status != "recent_snapshot" {
			return c
		}
		for _, g := range r.Groups {
			if g.Repeated {
				for _, id := range g.RecordIDs {
					ids[id] = true
				}
			}
		}
		if len(ids) == 0 {
			return c
		}
		c = diagnosticCandidate{rule: "REL-003", source: r.Source, channel: "Application", severity: "warning", at: r.CollectedAt}
		events = r.Evidence
	default:
		return c
	}
	for _, e := range events {
		if ids[e.RecordID] {
			if e.At.After(c.at) {
				return diagnosticCandidate{}
			}
			c.evidence = append(c.evidence, e)
		}
	}
	sort.Slice(c.evidence, func(i, j int) bool { return c.evidence[i].RecordID < c.evidence[j].RecordID })
	return c
}

// The caller owns the store lock and commits both the device and the outbox.
func evaluateDiagnosticIncident(n *State, d *Device, stream string, now time.Time) error {
	c := candidate(*d, stream, now)
	if c.rule == "" || len(c.evidence) == 0 {
		return nil
	}
	for _, old := range d.DiagnosticIncidents {
		if old.Rule != c.rule || old.Source != c.source {
			continue
		}
		if old.Status != "closed_unverified" || old.ClosedAt == nil {
			return nil
		}
		// A mixed old/new pattern cannot establish a new independent episode.
		for _, e := range c.evidence {
			if !e.At.After(*old.ClosedAt) {
				return nil
			}
		}
	}
	if len(d.DiagnosticIncidents) >= diagnosticEpisodeLimit {
		return errors.New("diagnostic episode limit reached")
	}
	v := DiagnosticIncident{ID: uuid(), DeviceID: d.ID, Rule: c.rule, Source: c.source, Channel: c.channel, Severity: c.severity, Status: "open", OpenedAt: now, EvidenceAt: c.at, Evidence: c.evidence, RootCause: "unknown"}
	if err := appendNotification(n, Notification{ID: v.ID + ":opened", IncidentID: v.ID, DeviceID: v.DeviceID, Rule: v.Rule, Source: v.Source, Kind: "opened", Severity: v.Severity, EvidenceAt: v.EvidenceAt, CreatedAt: now, Status: "pending", NextAttempt: now}); err != nil {
		return err
	}
	d.DiagnosticIncidents = append(append([]DiagnosticIncident(nil), d.DiagnosticIncidents...), v)
	return nil
}

type DiagnosticIncidentView struct {
	DiagnosticIncident
	EvidenceState string `json:"evidence_state"`
	RecoveryState string `json:"recovery_state"`
	Delivery *DiagnosticDeliveryTrace `json:"notification_delivery,omitempty"`
}

func diagnosticViews(devices map[string]Device, now time.Time) []DiagnosticIncidentView {
	return diagnosticViewsWithDelivery(devices, now, nil)
}

func diagnosticViewsWithDelivery(devices map[string]Device, now time.Time, delivery *diagnosticDeliveryIndex) []DiagnosticIncidentView {
	out := []DiagnosticIncidentView{}
	for key, d := range devices {
		for _, v := range d.DiagnosticIncidents {
			state := "pattern_not_currently_supported"
			stream := "restart"
			var s *ReliabilitySnapshot
			if v.Rule == "REL-003" {
				stream = "application"
				if d.Application != nil {
					x := ReliabilitySnapshot(d.Application.Snapshot)
					s = &x
				}
			} else if d.Reliability != nil {
				s = &d.Reliability.Snapshot
			}
			switch {
			case d.Disabled:
				state = "device_disabled"
			case s == nil:
				state = "unavailable"
			case s.Source != v.Source:
				state = "different_source"
			case s.CollectedAt.After(now) || now.Sub(s.CollectedAt) > 15*time.Minute:
				state = "stale_or_future"
			case s.Truncated:
				state = "incomplete"
			case candidate(d, stream, now).rule == v.Rule:
				state = "pattern_currently_supported"
			}
			row := DiagnosticIncidentView{DiagnosticIncident: v, EvidenceState: state, RecoveryState: recoveryView(v, d, now)}
			if delivery != nil {
				deviceID := d.ID
				if key != d.ID { deviceID = "" }
				trace := delivery.trace(v, deviceID, now)
				row.Delivery = &trace
			}
			out = append(out, row)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func (a *app) readDiagnosticIncidents(w http.ResponseWriter, r *http.Request) ([]DiagnosticIncidentView, bool) {
	if !a.admin(w, r) {
		return nil, false
	}
	a.s.mu.Lock()
	defer a.s.mu.Unlock()
	w.Header().Set("Cache-Control", "no-store")
	return diagnosticViewsWithDelivery(a.s.s.Devices, time.Now().UTC(), newDiagnosticDeliveryIndex(a.s.s.Notifications)), true
}
func (a *app) getDiagnosticIncidents(w http.ResponseWriter, r *http.Request) {
	if v, ok := a.readDiagnosticIncidents(w, r); ok {
		jsonOut(w, 200, v)
	}
}

var diagnosticIncidentsTemplate = template.Must(template.New("diag").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>Diagnostic incidents</title><style>body{font:16px system-ui;max-width:1000px;margin:2rem auto;padding:1rem}article{border-top:1px solid #ccc;padding:1rem 0}td,th{text-align:left;padding:.4rem;overflow-wrap:anywhere}</style><a href="/">Dashboard</a> · <a href="/lab/incidents-report">Capacity incidents</a><h1>Diagnostic incidents</h1><p>Lab only. Repeated marker patterns, not confirmed root causes. Opening evidence is retained. Operator lifecycle is available through the authenticated API; unverified closure does not establish recovery.</p>{{range .}}<article><h2>{{.Rule}} · {{.Severity}} · {{.Status}}</h2><p>Device {{.DeviceID}} · Incident {{.ID}}<br>Source {{.Source}} · {{.EvidenceState}}<br>Recovery observation: {{.RecoveryState}} (not proof of fix){{if .Recovery}} · Samples (capped): {{.Recovery.Samples}} · Last received: {{.Recovery.LastReceived}}{{end}}<br>Root cause: {{.RootCause}} · Revision {{.Revision}}{{if .ClosedAt}} · Closed unverified {{.ClosedAt}}{{end}}</p>{{with .Delivery}}<h3>Opening notification delivery</h3><p>{{.Status}} · Attempts {{.Attempts}}{{with .ResultClass}} · {{.}}{{end}}{{with .NextAttempt}} · Next eligible time {{.}}{{end}}<br>{{.Limitation}} <a href="/lab/notification-operations-report">Notification operations</a></p>{{end}}{{range .Lifecycle}}<p>{{.At}} · {{.Actor}} · {{.Action}} · {{.Note}}</p>{{end}}<p>{{if eq .Rule "REL-002"}}<a href="/lab/reports/{{.DeviceID}}">Latest reliability report</a>{{else}}<a href="/lab/application-report/{{.DeviceID}}">Latest application report</a>{{end}} · <a href="/lab/diagnostic-incidents/{{.DeviceID}}/{{.ID}}/knowledge">Historical actions (JSON)</a> · Opening evidence {{.EvidenceAt}} ({{.Channel}})</p><table><tr><th>Record</th><th>Event</th><th>Provider</th><th>UTC</th><th>Fault signature / bugcheck</th></tr>{{range .Evidence}}<tr><td>{{.RecordID}}</td><td>{{.EventID}}</td><td>{{.Provider}}</td><td>{{.At}}</td><td>{{if .App}}{{.App}} / {{.Module}} / 0x{{.Exception}}{{end}}{{if .Bugcheck}} · bugcheck {{.Bugcheck}}{{end}}</td></tr>{{end}}</table></article>{{else}}<p>No diagnostic incidents recorded; health is not established.</p>{{end}}</html>`))

func (a *app) diagnosticIncidentsPage(w http.ResponseWriter, r *http.Request) {
	if v, ok := a.readDiagnosticIncidents(w, r); ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = diagnosticIncidentsTemplate.Execute(w, v)
	}
}

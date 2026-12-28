package main

import (
	"html/template"
	"net/http"
	"sort"
	"time"
)

const incidentHistoryLimit = 32
const recoveryThreshold = 9000
const recoveryMinGap = time.Minute
const recoveryMaxGap = 5 * time.Minute

// One capacity incident per device, not per physical volume.
type CapacityIncident struct {
	ID             string     `json:"id"`
	DeviceID       string     `json:"device_id"`
	Source         string     `json:"source"`
	Status         string     `json:"status"`
	Severity       string     `json:"severity"`
	OpenedAt       time.Time  `json:"opened_at"`
	LastEvidenceAt time.Time  `json:"last_evidence_at"`
	LastWarningAt  time.Time  `json:"last_warning_at"`
	LastStatus     string     `json:"last_forecast_status"`
	LastUsageBP    int        `json:"last_usage_bp"`
	RecoverySince  time.Time  `json:"recovery_since"`
	ClosedAt       *time.Time `json:"closed_at,omitempty"`
}

// Called in the same store transaction as accepted performance evidence.
// Unknown or low-quality evidence cannot clear a warning. Closing a warning
// does not prove a fix. Repeated samples cannot advance recovery.
func evaluateCapacityIncident(d Device, now time.Time) Device {
	r := capacityForecast(d.ID, d.Performance, d.CapacityHistory, now)
	if d.Disabled || d.Performance == nil || len(d.Performance.Snapshot.Samples) == 0 {
		return d
	}
	p := d.Performance.Snapshot.Samples[len(d.Performance.Snapshot.Samples)-1]
	var v CapacityIncident
	if d.CapacityIncident != nil {
		v = *d.CapacityIncident
		if !p.At.After(v.LastEvidenceAt) {
			return d
		}
		// Every intervening retained sample matters. A high sample between two
		// low endpoints breaks the recovery window even if the latest sample is low.
		for _, sample := range d.Performance.Snapshot.Samples {
			if sample.At.After(v.LastEvidenceAt) && sample.Disk > recoveryThreshold {
				v.RecoverySince = time.Time{}
			}
		}
	} else {
		if !r.Warning || r.CurrentBP == nil {
			return d
		}
		v = CapacityIncident{ID: uuid(), DeviceID: d.ID, Source: r.Source, Status: "open", OpenedAt: now}
	}
	if r.CurrentBP == nil || r.Status == "invalid_history" || r.Source != v.Source {
		v.RecoverySince = time.Time{}
		d.CapacityIncident = &v
		return d
	}
	previous := v.LastEvidenceAt
	v.LastEvidenceAt = p.At
	v.LastStatus = r.Status
	v.LastUsageBP = *r.CurrentBP
	if r.Warning {
		v.LastWarningAt = p.At
		v.Severity = "warning"
		if r.Status == "threshold_reached" {
			v.Severity = "high"
		}
		v.RecoverySince = time.Time{}
	} else if *r.CurrentBP <= recoveryThreshold && (r.Status == "outside_warning_horizon" || (r.Status == "no_rising_trend" && (r.R2 == nil || *r.R2 >= 0.8))) {
		if v.RecoverySince.IsZero() || p.At.Sub(previous) > recoveryMaxGap {
			v.RecoverySince = p.At
		}
		if p.At.Sub(v.RecoverySince) >= recoveryMinGap {
			v.Status = "warning_cleared"
			v.ClosedAt = &now
			history := append(append([]CapacityIncident(nil), d.CapacityIncidentHistory...), v)
			if len(history) > incidentHistoryLimit {
				history = history[len(history)-incidentHistoryLimit:]
			}
			d.CapacityIncidentHistory = history
			d.CapacityIncident = nil
			return d
		}
	} else {
		v.RecoverySince = time.Time{}
	}
	d.CapacityIncident = &v
	return d
}

type IncidentView struct {
	CapacityIncident
	EvidenceState string `json:"evidence_state"`
}
type IncidentList struct {
	Open       []IncidentView `json:"open"`
	History    []IncidentView `json:"history"`
	Limitation string         `json:"limitation"`
}

func incidentViews(devices map[string]Device, now time.Time) IncidentList {
	out := IncidentList{Open: []IncidentView{}, History: []IncidentView{}, Limitation: "Capacity warning incidents only. Clearing a warning does not verify remediation or physical disk health. Volume identity is not tracked. Lab-only notification outbox; external delivery not implemented. Synthetic source is explicitly labeled."}
	for _, d := range devices {
		if d.CapacityIncident != nil {
			v := *d.CapacityIncident
			state := "current"
			current := capacityForecast(d.ID, d.Performance, d.CapacityHistory, now)
			if d.Disabled {
				state = "device_disabled"
			} else if v.LastEvidenceAt.After(now) || now.Sub(v.LastEvidenceAt) > 2*time.Minute || current.Status == "stale_or_future" {
				state = "stale_or_future"
			} else if current.CurrentBP == nil || current.Status == "invalid_history" {
				state = "unavailable"
			} else if current.Status == "insufficient_data" || current.Status == "unstable_trend" {
				state = "inconclusive"
			}
			out.Open = append(out.Open, IncidentView{v, state})
		}
		for _, v := range d.CapacityIncidentHistory {
			out.History = append(out.History, IncidentView{v, "historical"})
		}
	}
	sort.Slice(out.Open, func(i, j int) bool { return out.Open[i].ID < out.Open[j].ID })
	sort.Slice(out.History, func(i, j int) bool { return out.History[i].ID < out.History[j].ID })
	return out
}
func (a *app) readIncidents(w http.ResponseWriter, r *http.Request) (IncidentList, bool) {
	if !a.admin(w, r) {
		return IncidentList{}, false
	}
	a.s.mu.Lock()
	defer a.s.mu.Unlock()
	w.Header().Set("Cache-Control", "no-store")
	return incidentViews(a.s.s.Devices, time.Now().UTC()), true
}
func (a *app) getIncidents(w http.ResponseWriter, r *http.Request) {
	if v, ok := a.readIncidents(w, r); ok {
		jsonOut(w, 200, v)
	}
}

var incidentsTemplate = template.Must(template.New("incidents").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>Capacity incidents</title><style>body{font:16px system-ui;max-width:1100px;margin:2rem auto;padding:1rem;color:#172337}table{border-collapse:collapse;width:100%}td,th{padding:.65rem;border-bottom:1px solid #ddd;text-align:left;overflow-wrap:anywhere}</style><a href="/">Dashboard</a><h1>Capacity incidents</h1><p>Lab only · {{.Limitation}}</p><h2>Open ({{len .Open}})</h2><table><tr><th>Device / incident</th><th>Severity / evidence</th><th>Last observed capacity (bp)</th><th>Last forecast</th></tr>{{range .Open}}<tr><td><a href="/lab/capacity-report/{{.DeviceID}}">{{.DeviceID}}</a><br>{{.ID}}<br>{{.Source}}</td><td>{{.Severity}} / {{.EvidenceState}}</td><td>{{.LastUsageBP}} · {{.LastEvidenceAt}}</td><td>{{.LastStatus}}</td></tr>{{else}}<tr><td colspan="4">No open capacity incidents recorded; this does not establish fleet health.</td></tr>{{end}}</table><h2>Cleared warning history ({{len .History}})</h2>{{range .History}}<p>{{.DeviceID}} · {{.ID}} · {{.Source}} · {{.ClosedAt}} · warning cleared, fix not verified</p>{{else}}<p>No cleared warnings.</p>{{end}}</html>`))

func (a *app) incidentsPage(w http.ResponseWriter, r *http.Request) {
	if v, ok := a.readIncidents(w, r); ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = incidentsTemplate.Execute(w, v)
	}
}

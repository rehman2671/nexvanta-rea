package main

import (
	"errors"
	"html/template"
	"math"
	"net/http"
	"sort"
	"time"
)

const capacityRetention = 14 * 24 * time.Hour
const capacityThreshold = 9500
const capacityMaxBuckets = 337 // 14 days plus boundary hour

// Keep the latest observation in each UTC hour; never mutate the old slice.
// This is a lab summary, not a durable raw telemetry store.
func mergeCapacityHistory(old, incoming []PerformanceSample, now time.Time) ([]PerformanceSample, error) {
	if len(old) > capacityMaxBuckets {
		return nil, errors.New("history overflow")
	}
	buckets := map[int64]PerformanceSample{}
	seen := map[int64]PerformanceSample{}
	for _, group := range [][]PerformanceSample{old, incoming} {
		for _, p := range group {
			if p.At.IsZero() {
				return nil, errors.New("invalid observation timestamp")
			}
			if p.At.Before(now.Add(-capacityRetention)) {
				continue
			}
			if p.At.After(now.Add(2*time.Minute)) || p.CPU < 0 || p.CPU > 10000 || p.RAM < 0 || p.RAM > 10000 || p.Disk < 0 || p.Disk > 10000 {
				return nil, errors.New("invalid observation")
			}
			k := p.At.UnixNano()
			if v, ok := seen[k]; ok && (v.Disk != p.Disk || v.CPU != p.CPU || v.RAM != p.RAM) {
				return nil, errors.New("conflicting sample")
			}
			seen[k] = p
			h := p.At.Unix() / 3600
			if v, ok := buckets[h]; !ok || p.At.After(v.At) {
				buckets[h] = p
			}
		}
	}
	out := make([]PerformanceSample, 0, len(buckets))
	for _, p := range buckets {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	if len(out) > capacityMaxBuckets {
		return nil, errors.New("history overflow")
	}
	return out, nil
}

type CapacityReport struct {
	DeviceID        string     `json:"device_id"`
	Source          string     `json:"source"`
	Status          string     `json:"status"`
	Reason          string     `json:"reason"`
	Warning         bool       `json:"warning"`
	ThresholdBP     int        `json:"threshold_bp"`
	CurrentBP       *int       `json:"current_bp,omitempty"`
	Observations    int        `json:"hourly_observations"`
	FirstAt         *time.Time `json:"first_at,omitempty"`
	LastAt          *time.Time `json:"last_at,omitempty"`
	GrowthBPPerDay  *float64   `json:"growth_bp_per_day,omitempty"`
	R2              *float64   `json:"r_squared,omitempty"`
	DaysToThreshold *float64   `json:"days_to_threshold,omitempty"`
	Limitation      string     `json:"limitation"`
}

func capacityForecast(id string, p *StoredPerformance, history []PerformanceSample, now time.Time) CapacityReport {
	out := CapacityReport{DeviceID: id, Status: "insufficient_data", Reason: "no current observation", ThresholdBP: capacityThreshold, Limitation: "Conditional linear estimate, not a calibrated prediction. OS-volume identity and total capacity changes are not tracked; disk usage is not physical disk health. No external notification or remediation. Historical points are latest per UTC hour, not hourly averages."}
	if p == nil || p.Snapshot.DeviceID != id {
		return out
	}
	out.Source = p.Snapshot.Source
	if p.Snapshot.CollectedAt.IsZero() || validatePerformance(p.Snapshot, p.Snapshot.CollectedAt) != nil {
		out.Status = "invalid_resource_evidence"
		out.Reason = "invalid retained performance snapshot"
		return out
	}
	latest := p.Snapshot.Samples[len(p.Snapshot.Samples)-1]
	if latest.At.After(now) || now.Sub(latest.At) > 2*time.Minute || p.Snapshot.CollectedAt.After(now) {
		out.Status = "stale_or_future"
		out.Reason = "fresh observation required"
		return out
	}
	out.CurrentBP = &latest.Disk
	h, err := mergeCapacityHistory(history, p.Snapshot.Samples, now)
	if err != nil || len(h) == 0 || !h[len(h)-1].At.Equal(latest.At) {
		out.Status = "invalid_history"
		out.Reason = "history inconsistent with latest sample"
		return out
	}
	out.Observations = len(h)
	first, last := h[0].At, h[len(h)-1].At
	out.FirstAt = &first
	out.LastAt = &last
	if latest.Disk >= capacityThreshold {
		out.Status = "threshold_reached"
		out.Reason = "latest observation at or above 95%"
		out.Warning = true
		return out
	}
	if len(h) < 36 || last.Sub(first) < 72*time.Hour {
		out.Reason = "need 36 hourly observations across at least 72 hours"
		return out
	}
	for i := 1; i < len(h); i++ {
		if h[i].At.Sub(h[i-1].At) > 6*time.Hour {
			out.Reason = "history has a gap over six hours"
			return out
		}
	}
	// Least squares using days relative to the first timestamp.
	var sx, sy float64
	for _, v := range h {
		sx += v.At.Sub(first).Hours() / 24
		sy += float64(v.Disk)
	}
	mx, my := sx/float64(len(h)), sy/float64(len(h))
	var xx, xy, yy float64
	for _, v := range h {
		x := v.At.Sub(first).Hours()/24 - mx
		y := float64(v.Disk) - my
		xx += x * x
		xy += x * y
		yy += y * y
	}
	if xx <= 0 || yy <= 0 {
		out.Status = "no_rising_trend"
		out.Reason = "constant or degenerate history"
		return out
	}
	slope := xy / xx
	r2 := math.Min(1, xy*xy/(xx*yy))
	out.GrowthBPPerDay = &slope
	out.R2 = &r2
	if slope < 10 {
		out.Status = "no_rising_trend"
		out.Reason = "growth below 0.1 percentage point/day"
		return out
	}
	if r2 < 0.8 || math.Abs(float64(latest.Disk)-(my+slope*(last.Sub(first).Hours()/24-mx))) > 300 {
		out.Status = "unstable_trend"
		out.Reason = "linear fit or latest residual outside lab quality gate"
		return out
	}
	days := float64(capacityThreshold-latest.Disk) / slope
	if days > 7 {
		out.Status = "outside_warning_horizon"
		out.Reason = "estimated crossing beyond seven-day horizon"
		return out
	}
	out.DaysToThreshold = &days
	out.Status = "projected_threshold"
	out.Warning = true
	out.Reason = "conditional crossing within seven days if trend persists"
	return out
}

func (a *app) readCapacity(w http.ResponseWriter, r *http.Request) (CapacityReport, bool) {
	if !a.admin(w, r) {
		return CapacityReport{}, false
	}
	id := r.PathValue("id")
	a.s.mu.Lock()
	d, ok := a.s.s.Devices[id]
	a.s.mu.Unlock()
	if !ok {
		fail(w, 404, "device not found")
		return CapacityReport{}, false
	}
	return capacityForecast(id, d.Performance, d.CapacityHistory, time.Now().UTC()), true
}
func (a *app) getCapacity(w http.ResponseWriter, r *http.Request) {
	if v, ok := a.readCapacity(w, r); ok {
		jsonOut(w, 200, v)
	}
}

var capacityTemplate = template.Must(template.New("capacity").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>Capacity intelligence</title><style>body{font:16px system-ui;max-width:800px;margin:2rem auto;padding:1rem;color:#172337}dt{font-weight:bold;margin-top:1rem}dd{margin:0}</style><a href="/">Dashboard</a><h1>Capacity intelligence</h1><p>Device {{.DeviceID}} · {{.Source}}</p><dl><dt>Status</dt><dd>{{.Status}} — {{.Reason}}</dd><dt>Warning flag</dt><dd>{{.Warning}}</dd><dt>Hourly observations</dt><dd>{{.Observations}}</dd><dt>Threshold</dt><dd>95%</dd>{{if .CurrentBP}}<dt>Current (basis points)</dt><dd>{{.CurrentBP}}</dd>{{end}}{{if .DaysToThreshold}}<dt>Conditional days to threshold</dt><dd>{{printf "%.2f" .DaysToThreshold}}</dd>{{end}}</dl><p>{{.Limitation}}</p>{{if .Warning}}<p>Review growth, retention and available storage; verify volume identity and recent capacity changes before acting.</p>{{end}}</html>`))

func (a *app) capacityPage(w http.ResponseWriter, r *http.Request) {
	if v, ok := a.readCapacity(w, r); ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = capacityTemplate.Execute(w, v)
	}
}

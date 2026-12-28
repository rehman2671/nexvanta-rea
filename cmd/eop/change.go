package main

import (
	"html/template"
	"net/http"
	"sort"
	"time"
)

const changeVersion = "change-correlation-lab.1"
const changeLookback = 24 * time.Hour

type ChangeLink struct {
	Channel                   string    `json:"channel"`
	Observation               string    `json:"observation"`
	At                        time.Time `json:"at"`
	Records                   []uint64  `json:"record_ids"`
	PriorUpdateRecords        []uint64  `json:"nearest_prior_system_update_record_ids"`
	PriorUpdateAt             time.Time `json:"nearest_prior_update_at"`
	GapSeconds                int64     `json:"gap_seconds"`
	CandidateUpdateCount      int       `json:"candidate_update_count"`
	App                       string    `json:"app,omitempty"`
	Module                    string    `json:"module,omitempty"`
	Exception                 string    `json:"exception,omitempty"`
	EarlierMatchingAppRecords []uint64  `json:"earlier_matching_application_record_ids"`
}
type ChangeReport struct {
	DeviceID               string             `json:"device_id"`
	Version                string             `json:"version"`
	SystemStatus           string             `json:"system_status"`
	ApplicationStatus      string             `json:"application_status"`
	SystemSource           string             `json:"system_source"`
	ApplicationSource      string             `json:"application_source"`
	SystemCollectedAt      *time.Time         `json:"system_collected_at,omitempty"`
	ApplicationCollectedAt *time.Time         `json:"application_collected_at,omitempty"`
	UpdateMarkers          []ReliabilityEvent `json:"system_update_markers"`
	Links                  []ChangeLink       `json:"temporal_associations"`
	RootCause              string             `json:"root_cause"`
	Limitation             string             `json:"limitation"`
	NextChecks             []string           `json:"next_checks"`
}

func changeQuality(collected, now time.Time, truncated bool) string {
	if collected.IsZero() || collected.After(now) || now.Sub(collected) > 15*time.Minute {
		return "stale_or_future_snapshot"
	}
	if truncated {
		return "incomplete_snapshot"
	}
	return "eligible_snapshot"
}
func orderedEvents(e []ReliabilityEvent) []ReliabilityEvent {
	ev := append([]ReliabilityEvent{}, e...)
	sort.Slice(ev, func(i, j int) bool {
		if ev[i].At.Equal(ev[j].At) {
			return ev[i].RecordID < ev[j].RecordID
		}
		return ev[i].At.Before(ev[j].At)
	})
	return ev
}

// Link observation time, not inferred failure onset. Only strict prior updates
// in the bounded window are candidates. Keep tied nearest records and report
// all candidate counts, so recency is not presented as causal ranking.
func findChangeLink(updates []ReliabilityEvent, at, start time.Time, channel, kind string, records []uint64) (ChangeLink, bool) {
	l := ChangeLink{Channel: channel, Observation: kind, At: at, Records: records, PriorUpdateRecords: []uint64{}, EarlierMatchingAppRecords: []uint64{}}
	for _, u := range updates {
		if u.At.Before(start) || !u.At.Before(at) || at.Sub(u.At) > changeLookback {
			continue
		}
		l.CandidateUpdateCount++
		if u.At.After(l.PriorUpdateAt) {
			l.PriorUpdateAt = u.At
			l.PriorUpdateRecords = []uint64{u.RecordID}
		} else if u.At.Equal(l.PriorUpdateAt) {
			l.PriorUpdateRecords = append(l.PriorUpdateRecords, u.RecordID)
		}
	}
	if l.CandidateUpdateCount == 0 {
		return l, false
	}
	l.GapSeconds = int64(at.Sub(l.PriorUpdateAt) / time.Second)
	return l, true
}

func makeChangeReport(id string, sys *StoredReliability, app *StoredApplication, now time.Time) ChangeReport {
	r := ChangeReport{DeviceID: id, Version: changeVersion, SystemStatus: "no_snapshot", ApplicationStatus: "no_snapshot", SystemSource: "none", ApplicationSource: "none", UpdateMarkers: []ReliabilityEvent{}, Links: []ChangeLink{}, RootCause: "unknown", Limitation: "Temporal association only; boot time is not failure onset. Event 19 identifies an installation marker, not a verified update identity or cause. No driver inventory, hardware data, dumps, complete history or unaffected cohort comparison. Sources are client-reported. No association does not establish health.", NextChecks: []string{"Verify installed update identity and change history on the authorized endpoint.", "Compare prior failure signatures and unaffected systems; collect authorized dump, driver and hardware evidence.", "Do not roll back or remediate based on timing alone; verify an approved fix and monitor recurrence."}}
	if app != nil {
		r.ApplicationSource = app.Snapshot.Source
		t := app.Snapshot.CollectedAt
		r.ApplicationCollectedAt = &t
		switch {
		case app.Snapshot.DeviceID != id:
			r.ApplicationStatus = "identity_mismatch"
		case !applicationEvidenceValid(app.Snapshot):
			r.ApplicationStatus = "invalid_event_evidence"
		default:
			r.ApplicationStatus = changeQuality(t, now, app.Snapshot.Truncated)
		}
	}
	if sys == nil {
		if r.ApplicationStatus == "eligible_snapshot" {
			r.ApplicationStatus = "system_snapshot_required"
		}
		return r
	}
	s := sys.Snapshot
	t := s.CollectedAt
	r.SystemCollectedAt = &t
	r.SystemSource = s.Source
	r.SystemStatus = changeQuality(t, now, s.Truncated)
	if s.DeviceID != id {
		r.SystemStatus = "identity_mismatch"
		if r.ApplicationStatus == "eligible_snapshot" {
			r.ApplicationStatus = "system_snapshot_ineligible"
		}
		return r
	}
	if !reliabilityEvidenceValid(s) {
		r.SystemStatus = "invalid_event_evidence"
		if r.ApplicationStatus == "eligible_snapshot" {
			r.ApplicationStatus = "system_snapshot_ineligible"
		}
		return r
	}
	for _, e := range orderedEvents(s.Events) {
		if eventKind(e.Provider, e.EventID) == "update_marker" && !e.At.After(t) && !e.At.Before(t.Add(-48*time.Hour)) {
			r.UpdateMarkers = append(r.UpdateMarkers, e)
		}
	}
	if r.SystemStatus != "eligible_snapshot" {
		if r.ApplicationStatus == "eligible_snapshot" {
			r.ApplicationStatus = "system_snapshot_ineligible"
		}
		return r
	}
	// Use only unambiguous boot candidates; any unmatched selected failure marker
	// suppresses system links. Other eligible application observations are independent.
	b := correlateBoots(s.Events, t, now, s.Truncated)
	if b.Status == "candidate_associations" && len(b.Unassigned) == 0 {
		for _, c := range b.Candidates {
			if c.Classification != "bugcheck_associated" && c.Classification != "unclean_associated" {
				continue
			}
			if c.At.Before(t.Add(-24*time.Hour)) || c.At.After(t) {
				continue
			}
			records := append([]uint64{}, c.BootRecords...)
			seen := map[uint64]bool{}
			for _, id := range records {
				seen[id] = true
			}
			for _, group := range [][]uint64{c.UncleanRecords, c.BugcheckRecords} {
				for _, id := range group {
					if !seen[id] {
						records = append(records, id)
						seen[id] = true
					}
				}
			}
			if l, ok := findChangeLink(r.UpdateMarkers, c.At, t.Add(-48*time.Hour), "System", c.Classification, records); ok {
				r.Links = append(r.Links, l)
			}
		}
	} else {
		r.SystemStatus = "boot_correlation_ineligible"
	}
	if app == nil || r.ApplicationStatus != "eligible_snapshot" {
		return r
	}
	a := app.Snapshot
	if a.DeviceID != id {
		r.ApplicationStatus = "identity_mismatch"
		return r
	}
	if !((s.Source == sourceFixture && a.Source == sourceFixture) || (s.Source == sourceWindows && a.Source == sourceApplication)) {
		r.ApplicationStatus = "mixed_or_unsupported_sources"
		return r
	}
	delta := a.CollectedAt.Sub(t)
	if delta > 5*time.Minute || delta < -5*time.Minute {
		r.ApplicationStatus = "snapshot_time_mismatch"
		return r
	}
	end := t
	if a.CollectedAt.Before(end) {
		end = a.CollectedAt
	}
	start := t.Add(-48 * time.Hour)
	if a.CollectedAt.Add(-48 * time.Hour).After(start) {
		start = a.CollectedAt.Add(-48 * time.Hour)
	}
	ev := orderedEvents(a.Events)
	for _, e := range ev {
		k := applicationKind(e.Provider, e.EventID)
		if k != "crash_marker" && k != "hang_marker" {
			continue
		}
		if e.At.Before(end.Add(-24*time.Hour)) || e.At.After(end) {
			continue
		}
		l, ok := findChangeLink(r.UpdateMarkers, e.At, start, "Application", k, []uint64{e.RecordID})
		if !ok {
			continue
		}
		if e.App != "" && e.Module != "" && e.Exception != "" {
			l.App = e.App
			l.Module = e.Module
			l.Exception = e.Exception
			for _, p := range ev {
				if p.At.Before(start) || !p.At.Before(l.PriorUpdateAt) {
					continue
				}
				if applicationKind(p.Provider, p.EventID) == "crash_marker" && p.App == e.App && p.Module == e.Module && p.Exception == e.Exception {
					l.EarlierMatchingAppRecords = append(l.EarlierMatchingAppRecords, p.RecordID)
				}
			}
		}
		r.Links = append(r.Links, l)
	}
	sort.SliceStable(r.Links, func(i, j int) bool {
		if r.Links[i].At.Equal(r.Links[j].At) {
			return r.Links[i].Channel < r.Links[j].Channel
		}
		return r.Links[i].At.Before(r.Links[j].At)
	})
	return r
}
func (a *app) readChange(w http.ResponseWriter, r *http.Request) (ChangeReport, bool) {
	if !a.admin(w, r) {
		return ChangeReport{}, false
	}
	id := r.PathValue("id")
	a.s.mu.Lock()
	d, ok := a.s.s.Devices[id]
	a.s.mu.Unlock()
	if !ok {
		fail(w, 404, "device not found")
		return ChangeReport{}, false
	}
	return makeChangeReport(id, d.Reliability, d.Application, time.Now().UTC()), true
}
func (a *app) getChange(w http.ResponseWriter, r *http.Request) {
	if rep, ok := a.readChange(w, r); ok {
		jsonOut(w, 200, rep)
	}
}

var changePageTemplate = template.Must(template.New("change").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>Change intelligence lab</title><style>body{font:16px system-ui;color:#182c43;max-width:1100px;margin:32px auto;padding:0 20px}td,th{padding:10px;border-bottom:1px solid #ccc;text-align:left}aside{background:#edf3f7;padding:16px}table{width:100%;border-collapse:collapse}</style><a href="/">All devices</a><h1>Change intelligence</h1><p>{{.DeviceID}} · {{.Version}}</p><aside>System: {{.SystemSource}} / {{.SystemStatus}}<br>Application: {{.ApplicationSource}} / {{.ApplicationStatus}}<p>Root cause: {{.RootCause}}</p>{{.Limitation}}</aside><h2>Observed installation markers (System)</h2><table><tr><th>UTC</th><th>Record ID</th></tr>{{range .UpdateMarkers}}<tr><td>{{.At}}</td><td>{{.RecordID}}</td></tr>{{else}}<tr><td colspan="2">No selected markers; coverage not established.</td></tr>{{end}}</table><h2>Prior update associations — not causal</h2><table><tr><th>Observation UTC</th><th>Channel and records</th><th>Observation</th><th>Nearest prior System update records</th><th>Gap (seconds)</th><th>Candidate count</th><th>Earlier matching Application records</th></tr>{{range .Links}}<tr><td>{{.At}}</td><td>{{.Channel}} {{.Records}}</td><td>{{.Observation}} {{.App}} {{.Module}} {{.Exception}}</td><td>{{.PriorUpdateRecords}} / {{.PriorUpdateAt}}</td><td>{{.GapSeconds}}</td><td>{{.CandidateUpdateCount}}</td><td>{{.EarlierMatchingAppRecords}}</td></tr>{{else}}<tr><td colspan="7">No eligible temporal association; not a health verdict.</td></tr>{{end}}</table><h2>Next checks</h2><ul>{{range .NextChecks}}<li>{{.}}</li>{{end}}</ul></html>`))

func (a *app) changePage(w http.ResponseWriter, r *http.Request) {
	if rep, ok := a.readChange(w, r); ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = changePageTemplate.Execute(w, rep)
	}
}

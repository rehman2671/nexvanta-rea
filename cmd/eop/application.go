package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"eop.local/s1lab/internal/telemetry"
)

const sourceApplication = "windows_application_snapshot"

var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,79}$`)
var exceptionRE = regexp.MustCompile(`^[0-9a-f]{8}$`)

func safeName(s string) bool { return nameRE.MatchString(s) && !strings.Contains(s, "..") }
func applicationKind(p string, id int) string {
	switch {
	case p == "Application Error" && id == 1000:
		return "crash_marker"
	case p == "Windows Error Reporting" && id == 1001:
		return "wer_marker"
	case p == "Application Hang" && id == 1002:
		return "hang_marker"
	}
	return ""
}

type ApplicationSnapshot ReliabilitySnapshot
type StoredApplication struct {
	Snapshot   ApplicationSnapshot `json:"snapshot"`
	ReceivedAt time.Time           `json:"received_at"`
}

func validateApplication(s ApplicationSnapshot, now time.Time) error {
	if !uuidRE.MatchString(s.DeviceID) || s.CollectedAt.IsZero() || s.CollectedAt.Before(now.Add(-10*time.Minute)) || s.CollectedAt.After(now.Add(2*time.Minute)) {
		return errors.New("invalid snapshot envelope")
	}
	return telemetry.ValidateApplication(sharedEvents(s.Source,s.Events,s.Truncated),s.CollectedAt)
}
func (a *app) ingestApplication(w http.ResponseWriter, r *http.Request) {
	if r.TLS == nil || len(r.TLS.VerifiedChains) == 0 || len(r.TLS.PeerCertificates) == 0 {
		fail(w, 401, "device certificate required")
		return
	}
	c := r.TLS.PeerCertificates[0]
	id := c.Subject.CommonName
	var in ApplicationSnapshot
	if !decode(w, r, &in) {
		return
	}
	if id != in.DeviceID {
		fail(w, 403, "device identity mismatch")
		return
	}
	now := time.Now().UTC()
	if validateApplication(in, now) != nil {
		fail(w, 422, "invalid application snapshot")
		return
	}
	a.s.mu.Lock()
	defer a.s.mu.Unlock()
	d, ok := a.s.s.Devices[id]
	if !ok || d.Disabled || !equal(d.Fingerprint, digest(c.Raw)) || now.Before(c.NotBefore) || now.After(c.NotAfter) {
		fail(w, 403, "device not authorized")
		return
	}
	if d.Application != nil && !in.CollectedAt.After(d.Application.Snapshot.CollectedAt) {
		fail(w, 409, "snapshot must be newer")
		return
	}
	d.Application = &StoredApplication{in, now}
	n := clone(a.s.s)
	if err := evaluateDiagnosticIncident(&n, &d, "application", now); err != nil {
		fail(w, 503, "notification outbox unavailable")
		return
	}
	updateRecovery(&d, "application", now)
	d = retainEarlyWarnings(d, "application", now)
	n.Devices[id] = d
	if err := evaluateFleetIncidents(&n, now); err != nil {
		fail(w, 503, "fleet notification outbox unavailable")
		return
	}
	if a.s.save(n) != nil {
		fail(w, 503, "persistence unavailable")
		return
	}
	jsonOut(w, 200, map[string]string{"status": "accepted"})
}

type FaultGroup struct {
	App       string   `json:"app"`
	Module    string   `json:"module"`
	Exception string   `json:"exception"`
	RecordIDs []uint64 `json:"record_ids"`
	Repeated  bool     `json:"repeated_marker_pattern"`
}
type ApplicationReport struct {
	DeviceID     string             `json:"device_id"`
	Source       string             `json:"source"`
	CollectedAt  time.Time          `json:"collected_at"`
	Status       string             `json:"status"`
	RootCause    string             `json:"root_cause"`
	CrashMarkers int                `json:"crash_markers"`
	HangMarkers  int                `json:"hang_markers"`
	WERMarkers   int                `json:"wer_markers"`
	Groups       []FaultGroup       `json:"groups"`
	Evidence     []ReliabilityEvent `json:"evidence"`
	NextChecks   []string           `json:"next_checks"`
	Limitation   string             `json:"limitation"`
}

func makeApplicationReport(id string, s *StoredApplication, now time.Time) ApplicationReport {
	r := ApplicationReport{DeviceID: id, Source: "none", Status: "no_snapshot", RootCause: "unknown", Groups: []FaultGroup{}, Evidence: []ReliabilityEvent{}, NextChecks: []string{"Collect an authorized Application log snapshot."}, Limitation: "Record counts are not distinct failures; WER records are not added to crash counts. A faulting module is not proof of root cause. Bounded 48-hour query; completeness not established."}
	if s == nil {
		return r
	}
	r.Source = s.Snapshot.Source
	r.CollectedAt = s.Snapshot.CollectedAt
	if s.Snapshot.DeviceID != id {
		r.Status = "identity_mismatch"
		return r
	}
	if !applicationEvidenceValid(s.Snapshot) {
		r.Status = "invalid_event_evidence"
		return r
	}
	r.Status = "recent_snapshot"
	if s.Snapshot.Truncated {
		r.Status = "incomplete_snapshot"
	}
	if now.Sub(r.CollectedAt) > 15*time.Minute || r.CollectedAt.After(now) {
		r.Status = "stale_or_future_snapshot"
	}
	r.Evidence = append(r.Evidence, s.Snapshot.Events...)
	sort.Slice(r.Evidence, func(i, j int) bool {
		if r.Evidence[i].At.Equal(r.Evidence[j].At) {
			return r.Evidence[i].RecordID < r.Evidence[j].RecordID
		}
		return r.Evidence[i].At.Before(r.Evidence[j].At)
	})
	groups := map[[3]string]*FaultGroup{}
	for _, e := range r.Evidence {
		switch applicationKind(e.Provider, e.EventID) {
		case "crash_marker":
			r.CrashMarkers++
			if e.App != "" && !e.At.Before(r.CollectedAt.Add(-24*time.Hour)) && !e.At.After(r.CollectedAt) {
				k := [3]string{e.App, e.Module, e.Exception}
				g := groups[k]
				if g == nil {
					g = &FaultGroup{App: e.App, Module: e.Module, Exception: e.Exception}
					groups[k] = g
				}
				g.RecordIDs = append(g.RecordIDs, e.RecordID)
			}
		case "hang_marker":
			r.HangMarkers++
		case "wer_marker":
			r.WERMarkers++
		}
	}
	for _, g := range groups {
		g.Repeated = r.Status == "recent_snapshot" && len(g.RecordIDs) >= 2
		r.Groups = append(r.Groups, *g)
	}
	sort.Slice(r.Groups, func(i, j int) bool {
		a, b := r.Groups[i], r.Groups[j]
		if a.App != b.App {
			return a.App < b.App
		}
		if a.Module != b.Module {
			return a.Module < b.Module
		}
		return a.Exception < b.Exception
	})
	r.NextChecks = []string{"Verify the faulting application/module version and recent changes.", "Review authorized dump metadata and vendor guidance; exception codes do not establish cause.", "Confirm repeated records correspond to independent crashes and verify recovery after an approved fix."}
	return r
}
func (a *app) readApplication(w http.ResponseWriter, r *http.Request) (ApplicationReport, bool) {
	if !a.admin(w, r) {
		return ApplicationReport{}, false
	}
	id := r.PathValue("id")
	a.s.mu.Lock()
	defer a.s.mu.Unlock()
	d, ok := a.s.s.Devices[id]
	if !ok {
		fail(w, 404, "device not found")
		return ApplicationReport{}, false
	}
	return makeApplicationReport(id, d.Application, time.Now().UTC()), true
}
func (a *app) getApplication(w http.ResponseWriter, r *http.Request) {
	if rep, ok := a.readApplication(w, r); ok {
		jsonOut(w, 200, rep)
	}
}

var appPage = template.Must(template.New("application").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>Application reliability lab</title><style>body{font:16px system-ui;max-width:960px;margin:32px auto;padding:0 20px;color:#182c43}td,th{padding:10px;border-bottom:1px solid #ccc;text-align:left}aside{background:#edf3f7;padding:16px}</style><a href="/">All devices</a><h1>Application reliability</h1><p>{{.DeviceID}} · Isolated lab · {{.Source}} · {{.Status}}</p><aside>Crash markers: {{.CrashMarkers}} · Hang markers: {{.HangMarkers}} · WER markers: {{.WERMarkers}}<p>Root cause: {{.RootCause}}</p>{{.Limitation}}</aside><h2>24-hour fault signature groups</h2><table><tr><th>Application</th><th>Module</th><th>Exception</th><th>Record IDs</th><th>Repeated marker pattern</th></tr>{{range .Groups}}<tr><td>{{.App}}</td><td>{{.Module}}</td><td>0x{{.Exception}}</td><td>{{.RecordIDs}}</td><td>{{.Repeated}}</td></tr>{{else}}<tr><td colspan="5">No usable signature groups.</td></tr>{{end}}</table><h2>Supporting records</h2><table><tr><th>UTC</th><th>Provider</th><th>ID</th><th>Record</th></tr>{{range .Evidence}}<tr><td>{{.At}}</td><td>{{.Provider}}</td><td>{{.EventID}}</td><td>{{.RecordID}}</td></tr>{{end}}</table><h2>Next checks</h2><ul>{{range .NextChecks}}<li>{{.}}</li>{{end}}</ul></html>`))

func (a *app) applicationPage(w http.ResponseWriter, r *http.Request) {
	if rep, ok := a.readApplication(w, r); ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = appPage.Execute(w, rep)
	}
}
func submitApplication(dir, fixture string) error {
	now := time.Now().UTC()
	source := sourceApplication
	var raw []byte
	var e error
	if fixture != "" {
		source = sourceFixture
		f, err := os.Open(fixture)
		if err != nil {
			return err
		}
		defer f.Close()
		raw, e = io.ReadAll(io.LimitReader(f, xmlLimit+1))
	} else {
		raw, e = collectApplicationEvents()
	}
	if e != nil {
		return e
	}
	events, tr, e := parseChannel(raw, now, "Application", applicationKind)
	if e != nil {
		return e
	}
	id, e := read(dir, "device-id")
	if e != nil {
		return e
	}
	cert, e := tls.LoadX509KeyPair(filepath.Join(dir, "agent.pem"), filepath.Join(dir, "agent.key"))
	if e != nil {
		return e
	}
	c, e := client(dir, &cert)
	if e != nil {
		return e
	}
	defer c.CloseIdleConnections()
	var ack map[string]string
	if e = post(c, origin+"/lab/agent/application", "", ApplicationSnapshot{string(id), source, now, events, tr}, &ack, 200); e != nil {
		return e
	}
	fmt.Printf("Application snapshot accepted: %d selected records; source=%s\n", len(events), source)
	return nil
}

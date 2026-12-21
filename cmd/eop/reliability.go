package main

import (
	"bytes"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"eop.local/s1lab/internal/telemetry"
	"unicode/utf16"
)

const eventLimit = 100
const xmlLimit = 1 << 20
const sourceWindows = "windows_system_snapshot"
const sourceFixture = "synthetic_fixture"

// Keep the buffer private so io.Copy cannot bypass the limit via a promoted ReadFrom.
type cappedOutput struct{ buf bytes.Buffer }

func (b *cappedOutput) Write(p []byte) (int, error) {
	if len(p) > xmlLimit-b.buf.Len() {
		return 0, errors.New("collector output limit")
	}
	return b.buf.Write(p)
}

type ReliabilityEvent struct {
	Provider  string    `json:"provider"`
	EventID   int       `json:"event_id"`
	RecordID  uint64    `json:"record_id"`
	At        time.Time `json:"at"`
	Bugcheck  *uint32   `json:"bugcheck,omitempty"`
	App       string    `json:"app,omitempty"`
	Module    string    `json:"module,omitempty"`
	Exception string    `json:"exception,omitempty"`
}

// Require exact nested fields and reject duplicates/null before typed decoding.
func (e *ReliabilityEvent) UnmarshalJSON(raw []byte) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	t, err := d.Token()
	if err != nil || t != json.Delim('{') {
		return errors.New("event object required")
	}
	seen := map[string]bool{}
	for d.More() {
		t, err = d.Token()
		k, ok := t.(string)
		if err != nil || !ok || seen[k] {
			return errors.New("duplicate or invalid event field")
		}
		switch k {
		case "provider", "event_id", "record_id", "at", "bugcheck", "app", "module", "exception":
		default:
			return errors.New("unknown event field")
		}
		seen[k] = true
		var value json.RawMessage
		if d.Decode(&value) != nil || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return errors.New("null or invalid event field")
		}
	}
	if _, err = d.Token(); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return errors.New("trailing event data")
	}
	for _, k := range []string{"provider", "event_id", "record_id", "at"} {
		if !seen[k] {
			return errors.New("required event field missing")
		}
	}
	type plain ReliabilityEvent
	var v plain
	if err = json.Unmarshal(raw, &v); err != nil {
		return err
	}
	*e = ReliabilityEvent(v)
	return nil
}

type ReliabilitySnapshot struct {
	DeviceID    string             `json:"device_id"`
	Source      string             `json:"source"`
	CollectedAt time.Time          `json:"collected_at"`
	Events      []ReliabilityEvent `json:"events"`
	Truncated   bool               `json:"truncated"`
}
type StoredReliability struct {
	Snapshot   ReliabilitySnapshot `json:"snapshot"`
	ReceivedAt time.Time           `json:"received_at"`
}

func eventKind(p string, id int) string {
	switch {
	case p == "Microsoft-Windows-WHEA-Logger" && (id == 17 || id == 18 || id == 19):
		return "hardware_error_marker"
	case (p == "disk" || p == "Disk") && (id == 7 || id == 51 || id == 153):
		return "storage_error_marker"
	case p == "Microsoft-Windows-Kernel-Power" && id == 41:
		return "unclean_marker"
	case p == "EventLog" && id == 6008:
		return "unclean_shutdown_marker"
	case p == "User32" && id == 1074:
		return "initiated_marker"
	case p == "Microsoft-Windows-WER-SystemErrorReporting" && id == 1001:
		return "bugcheck_marker"
	case p == "Microsoft-Windows-WindowsUpdateClient" && id == 19:
		return "update_marker"
	case p == "Microsoft-Windows-Kernel-General" && id == 12:
		return "boot_marker"
	}
	return ""
}
func validateSnapshot(s ReliabilitySnapshot, now time.Time) error {
	if !uuidRE.MatchString(s.DeviceID) || s.CollectedAt.IsZero() || s.CollectedAt.Before(now.Add(-10*time.Minute)) || s.CollectedAt.After(now.Add(2*time.Minute)) {
		return errors.New("invalid snapshot envelope")
	}
	return telemetry.ValidateSystem(sharedEvents(s.Source,s.Events,s.Truncated),s.CollectedAt)
}
func (a *app) ingestReliability(w http.ResponseWriter, r *http.Request) {
	if r.TLS == nil || len(r.TLS.VerifiedChains) == 0 || len(r.TLS.PeerCertificates) == 0 {
		fail(w, 401, "device certificate required")
		return
	}
	c := r.TLS.PeerCertificates[0]
	id := c.Subject.CommonName
	var in ReliabilitySnapshot
	if !decode(w, r, &in) {
		return
	}
	if id != in.DeviceID {
		fail(w, 403, "device identity mismatch")
		return
	}
	now := time.Now().UTC()
	if validateSnapshot(in, now) != nil {
		fail(w, 422, "invalid reliability snapshot")
		return
	}
	a.s.mu.Lock()
	defer a.s.mu.Unlock()
	d, ok := a.s.s.Devices[id]
	if !ok || d.Disabled || !equal(d.Fingerprint, digest(c.Raw)) || now.Before(c.NotBefore) || now.After(c.NotAfter) {
		fail(w, 403, "device not authorized")
		return
	}
	if d.Reliability != nil && !in.CollectedAt.After(d.Reliability.Snapshot.CollectedAt) {
		fail(w, 409, "snapshot must be newer")
		return
	}
	d.Reliability = &StoredReliability{in, now}
	n := clone(a.s.s)
	if err := evaluateDiagnosticIncident(&n, &d, "restart", now); err != nil {
		fail(w, 503, "notification outbox unavailable")
		return
	}
	updateRecovery(&d, "restart", now)
	d = retainEarlyWarnings(d, "restart", now)
	d = retainHardwareMaintenance(d,"system",now)
	if err:=queueHardwareOpening(&n,a.s.s.Devices[id],d,now);err!=nil {fail(w,503,"hardware notification outbox unavailable");return}
	n.Devices[id] = d
	if a.s.save(n) != nil {
		fail(w, 503, "persistence unavailable")
		return
	}
	jsonOut(w, 200, map[string]string{"status": "accepted"})
}

type ReliabilityReport struct {
	DeviceID        string             `json:"device_id"`
	Source          string             `json:"source"`
	Coverage        string             `json:"coverage"`
	CollectedAt     time.Time          `json:"collected_at"`
	Freshness       string             `json:"freshness"`
	State           string             `json:"state"`
	RootCause       string             `json:"root_cause"`
	Event41Count    int                `json:"event_41_count"`
	BugcheckMarkers int                `json:"bugcheck_markers"`
	Evidence        []ReliabilityEvent `json:"evidence"`
	NextChecks      []string           `json:"next_checks"`
	Correlation     *BootCorrelation   `json:"boot_correlation,omitempty"`
}

func makeReport(id string, s *StoredReliability, now time.Time) ReliabilityReport {
	r := ReliabilityReport{DeviceID: id, Source: "none", Coverage: "No collected evidence", Freshness: "unknown", State: "no_snapshot", RootCause: "unknown", Evidence: []ReliabilityEvent{}, NextChecks: []string{"Collect an authorized System event snapshot."}}
	if s == nil {
		return r
	}
	r.Source = s.Snapshot.Source
	r.CollectedAt = s.Snapshot.CollectedAt
	r.Coverage = "Bounded 48-hour query, at most 100 selected records; completeness not proven"
	r.Freshness = "recent_snapshot"
	if now.Sub(r.CollectedAt) > 15*time.Minute {
		r.Freshness = "stale_snapshot"
	}
	if s.Snapshot.Truncated {
		r.Coverage = "Record cap reached; snapshot may be incomplete"
	}
	r.Evidence = append(r.Evidence, s.Snapshot.Events...)
	sort.Slice(r.Evidence, func(i, j int) bool { return r.Evidence[i].At.Before(r.Evidence[j].At) })
	unclean := false
	initiated := false
	for _, e := range r.Evidence {
		switch eventKind(e.Provider, e.EventID) {
		case "unclean_marker":
			r.Event41Count++
			unclean = true
			if e.Bugcheck != nil && *e.Bugcheck != 0 {
				r.BugcheckMarkers++
			}
		case "unclean_shutdown_marker":
			unclean = true
		case "bugcheck_marker":
			r.BugcheckMarkers++
		case "initiated_marker":
			initiated = true
		}
	}
	r.State = "no_selected_markers_observed"
	if len(r.Evidence) > 0 {
		r.State = "context_markers_observed"
	}
	if initiated {
		r.State = "initiated_restart_markers_observed"
	}
	if unclean || r.BugcheckMarkers > 0 {
		r.State = "restart_or_crash_markers_observed"
	}
	if r.Event41Count >= 2 {
		r.State = "repeated_unclean_restart_markers"
	}
	correlation := correlateBoots(r.Evidence, r.CollectedAt, now, s.Snapshot.Truncated)
	r.Correlation = &correlation
	r.NextChecks = []string{"Correlate records to distinct OS boot sessions before counting restarts.", "Review bugcheck and authorized dump metadata, recent driver/update changes and power/thermal evidence; cause is not established.", "Check log coverage and timestamp consistency; absence of events does not prove health."}
	return r
}
func (a *app) readReport(w http.ResponseWriter, r *http.Request) (ReliabilityReport, bool) {
	if !a.admin(w, r) {
		return ReliabilityReport{}, false
	}
	id := r.PathValue("id")
	a.s.mu.Lock()
	defer a.s.mu.Unlock()
	d, ok := a.s.s.Devices[id]
	if !ok {
		fail(w, 404, "device not found")
		return ReliabilityReport{}, false
	}
	return makeReport(id, d.Reliability, time.Now().UTC()), true
}
func (a *app) getReliability(w http.ResponseWriter, r *http.Request) {
	if rep, ok := a.readReport(w, r); ok {
		jsonOut(w, 200, rep)
	}
}

var reliabilityPage = template.Must(template.New("reliability").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>EOP reliability lab</title><style>body{font:16px system-ui;max-width:1000px;margin:32px auto;padding:0 20px;color:#182c43}table{border-collapse:collapse;width:100%}td,th{padding:10px;border-bottom:1px solid #d4dde6;text-align:left}h1,h2{color:#123d5b}aside{background:#edf3f7;padding:16px}small{color:#526070}</style><a href="/">All devices</a><h1>Reliability evidence report</h1><p>Device {{.DeviceID}} · Isolated lab</p><aside><b>Observation:</b> {{.State}}<br><b>Root cause:</b> {{.RootCause}}<br><b>Source:</b> {{.Source}} · {{.Freshness}}<br>{{.Coverage}}<br>Collected: {{.CollectedAt}}</aside><p>Event 41 records: {{.Event41Count}} · Bugcheck markers: {{.BugcheckMarkers}}. Marker counts are not distinct crash or reboot counts.</p>{{if .Correlation}}<h2>Boot correlation (candidate associations)</h2><p>{{.Correlation.Status}} · 24-hour unexpected candidates: {{.Correlation.Unexpected24h}} · Repeated pattern: {{.Correlation.RepeatedPattern}}</p><p>{{.Correlation.Limitation}}</p><table><tr><th>Boot UTC</th><th>Anchor IDs</th><th>Classification</th><th>Unclean / Bugcheck / Intent IDs</th></tr>{{range .Correlation.Candidates}}<tr><td>{{.At}}</td><td>{{.BootRecords}}</td><td>{{.Classification}}</td><td>{{.UncleanRecords}} / {{.BugcheckRecords}} / {{.InitiatedRecords}}</td></tr>{{else}}<tr><td colspan="4">No usable boot anchors.</td></tr>{{end}}</table><p>Unassigned restart record IDs: {{.Correlation.Unassigned}}</p><h2>Evidence-linked failure-mode candidates</h2>{{range .Correlation.Hypotheses}}<p><b>{{.Finding}}</b> · {{.Confidence}} · Records {{.Evidence}}<br>{{.Limitation}}</p>{{else}}<p>No supported failure-mode hypothesis.</p>{{end}}{{end}}<h2>Supporting records</h2><table><tr><th>UTC</th><th>Provider</th><th>Event ID</th><th>Record ID</th><th>Bugcheck code (decimal)</th></tr>{{range .Evidence}}<tr><td>{{.At}}</td><td>{{.Provider}}</td><td>{{.EventID}}</td><td>{{.RecordID}}</td><td>{{if .Bugcheck}}{{.Bugcheck}}{{else}}Not collected{{end}}</td></tr>{{else}}<tr><td colspan="5">No selected records available.</td></tr>{{end}}</table><h2>Recommended diagnostic checks</h2><ul>{{range .NextChecks}}<li>{{.}}</li>{{end}}</ul><small>Deterministic report, no LLM or automated remediation. Synthetic fixtures are not real device observations.</small></html>`))

func (a *app) reportPage(w http.ResponseWriter, r *http.Request) {
	if rep, ok := a.readReport(w, r); ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = reliabilityPage.Execute(w, rep)
	}
}

type xmlEvent struct {
	System struct {
		Provider struct {
			Name string `xml:"Name,attr"`
		} `xml:"Provider"`
		EventID  int    `xml:"EventID"`
		RecordID uint64 `xml:"EventRecordID"`
		Channel  string `xml:"Channel"`
		Time     struct {
			At string `xml:"SystemTime,attr"`
		} `xml:"TimeCreated"`
	} `xml:"System"`
	Data []struct {
		Name  string `xml:"Name,attr"`
		Value string `xml:",chardata"`
	} `xml:"EventData>Data"`
}

func parseEvents(raw []byte, now time.Time) ([]ReliabilityEvent, bool, error) {
	return parseChannel(raw, now, "System", eventKind)
}

func parseChannel(raw []byte, now time.Time, channel string, classify func(string, int) string) ([]ReliabilityEvent, bool, error) {
	if len(raw) > xmlLimit {
		return nil, false, errors.New("event XML exceeds limit")
	}
	if len(raw) >= 2 && (bytes.Equal(raw[:2], []byte{255, 254}) || bytes.Equal(raw[:2], []byte{254, 255})) {
		var order binary.ByteOrder = binary.LittleEndian
		if raw[0] == 254 {
			order = binary.BigEndian
		}
		raw = raw[2:]
		if len(raw)%2 != 0 {
			return nil, false, errors.New("invalid UTF16")
		}
		units := make([]uint16, len(raw)/2)
		for i := range units {
			units[i] = order.Uint16(raw[i*2:])
		}
		raw = []byte(string(utf16.Decode(units)))
	}
	raw = bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})
	// /e:Events yields a root element; allow a UTF-16 declaration after conversion.
	d := xml.NewDecoder(bytes.NewReader(raw))
	d.CharsetReader = func(label string, in io.Reader) (io.Reader, error) {
		if label == "UTF-16" || label == "utf-16" {
			return in, nil
		}
		return nil, errors.New("unsupported XML encoding")
	}
	out := []ReliabilityEvent{}
	seen := map[uint64]bool{}
	count := 0
	root := false
	closed := false
	for {
		tok, e := d.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, false, e
		}
		switch t := tok.(type) {
		case xml.Directive:
			return nil, false, errors.New("XML directives not allowed")
		case xml.StartElement:
			if !root {
				if t.Name.Local != "Events" {
					return nil, false, errors.New("expected Events root")
				}
				root = true
				continue
			}
			if closed || t.Name.Local != "Event" {
				return nil, false, errors.New("unexpected XML element")
			}
			count++
			if count > eventLimit {
				return nil, false, errors.New("event count exceeded")
			}
			var v xmlEvent
			if e = d.DecodeElement(&v, &t); e != nil {
				return nil, false, e
			}
			if v.System.Channel != channel || classify(v.System.Provider.Name, v.System.EventID) == "" {
				continue
			}
			at, e := time.Parse(time.RFC3339Nano, v.System.Time.At)
			if e != nil || v.System.RecordID == 0 || seen[v.System.RecordID] {
				return nil, false, errors.New("invalid event record")
			}
			seen[v.System.RecordID] = true
			if at.Before(now.Add(-48*time.Hour)) || at.After(now.Add(2*time.Minute)) {
				continue
			}
			item := ReliabilityEvent{Provider: v.System.Provider.Name, EventID: v.System.EventID, RecordID: v.System.RecordID, At: at.UTC()}
			if channel == "Application" && item.EventID == 1000 {
				names := map[string]string{}
				dup := false
				for _, x := range v.Data {
					switch x.Name {
					case "AppName", "ModuleName", "ExceptionCode":
						if _, exists := names[x.Name]; exists {
							dup = true
						}
						names[x.Name] = strings.ToLower(strings.TrimSpace(x.Value))
					}
				}
				a, m, c := names["AppName"], names["ModuleName"], strings.TrimPrefix(names["ExceptionCode"], "0x")
				if !dup && safeName(a) && safeName(m) && exceptionRE.MatchString(c) {
					item.App = a
					item.Module = m
					item.Exception = c
				}
			}
			if channel == "System" && item.EventID == 41 {
				for _, x := range v.Data {
					if x.Name == "BugcheckCode" {
						n, e := strconv.ParseUint(x.Value, 10, 32)
						if e != nil {
							return nil, false, errors.New("invalid bugcheck code")
						}
						code := uint32(n)
						item.Bugcheck = &code
						break
					}
				}
			}
			out = append(out, item)
		case xml.EndElement:
			if t.Name.Local == "Events" {
				closed = true
			}
		case xml.CharData:
			if len(bytes.TrimSpace(t)) != 0 {
				return nil, false, errors.New("unexpected XML text")
			}
		}
	}
	if !root || !closed {
		return nil, false, errors.New("incomplete XML")
	}
	return out, count == eventLimit, nil
}
func submitReliability(dir, fixture string) error {
	now := time.Now().UTC()
	var raw []byte
	var e error
	source := sourceWindows
	if fixture != "" {
		source = sourceFixture
		f, err := os.Open(fixture)
		if err != nil {
			return err
		}
		defer f.Close()
		raw, e = io.ReadAll(io.LimitReader(f, xmlLimit+1))
	} else {
		raw, e = collectWindowsEvents()
	}
	if e != nil {
		return e
	}
	events, truncated, e := parseEvents(raw, now)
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
	if e = post(c, origin+"/lab/agent/reliability", "", ReliabilitySnapshot{string(id), source, now, events, truncated}, &ack, 200); e != nil {
		return e
	}
	fmt.Printf("Reliability snapshot accepted: %d selected records; source=%s\n", len(events), source)
	return nil
}

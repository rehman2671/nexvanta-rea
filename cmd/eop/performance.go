package main

import (
		"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"eop.local/s1lab/internal/telemetry"
)

const performanceWindows = telemetry.PerformanceWindows
const performanceLimit = telemetry.PerformanceLimit
const performanceWindow = telemetry.PerformanceWindow

// Percentages in basis points (10000 = 100%). Disk is Windows OS-volume capacity,
// not I/O utilization, physical device health, or a failure predictor.
// Keep the v1 local named type for existing composite literals and JSON API.
type PerformanceSample telemetry.PerformanceSample

func (s *PerformanceSample) UnmarshalJSON(b []byte) error {
	return (*telemetry.PerformanceSample)(s).UnmarshalJSON(b)
}

func sharedPerformance(source string, samples []PerformanceSample) telemetry.Performance {
	p:=telemetry.Performance{Source:source}
	if samples!=nil {
		p.Samples=make([]telemetry.PerformanceSample,len(samples))
		for i,s:=range samples {p.Samples[i]=telemetry.PerformanceSample(s)}
	}
	return p
}

type PerformanceSnapshot struct {
	DeviceID    string              `json:"device_id"`
	Source      string              `json:"source"`
	CollectedAt time.Time           `json:"collected_at"`
	Samples     []PerformanceSample `json:"samples"`
}
type StoredPerformance struct {
	Snapshot   PerformanceSnapshot `json:"snapshot"`
	ReceivedAt time.Time           `json:"received_at"`
}

func validatePerformance(s PerformanceSnapshot, now time.Time) error {
	if !uuidRE.MatchString(s.DeviceID) || s.CollectedAt.Before(now.Add(-10*time.Minute)) || s.CollectedAt.After(now.Add(2*time.Minute)) {
		return errors.New("invalid performance envelope")
	}
	return telemetry.ValidatePerformance(sharedPerformance(s.Source,s.Samples),s.CollectedAt)
}
func (a *app) ingestPerformance(w http.ResponseWriter, r *http.Request) {
	if r.TLS == nil || len(r.TLS.VerifiedChains) == 0 || len(r.TLS.PeerCertificates) == 0 {
		fail(w, 401, "device certificate required")
		return
	}
	c := r.TLS.PeerCertificates[0]
	id := c.Subject.CommonName
	var in PerformanceSnapshot
	if !decode(w, r, &in) {
		return
	}
	if id != in.DeviceID {
		fail(w, 403, "device identity mismatch")
		return
	}
	now := time.Now().UTC()
	if validatePerformance(in, now) != nil {
		fail(w, 422, "invalid performance snapshot")
		return
	}
	a.s.mu.Lock()
	defer a.s.mu.Unlock()
	d, ok := a.s.s.Devices[id]
	if !ok || d.Disabled || !equal(d.Fingerprint, digest(c.Raw)) || now.Before(c.NotBefore) || now.After(c.NotAfter) {
		fail(w, 403, "device not authorized")
		return
	}
	if d.Performance != nil && (!in.CollectedAt.After(d.Performance.Snapshot.CollectedAt) || in.Source != d.Performance.Snapshot.Source) {
		fail(w, 409, "newer snapshot of same source required")
		return
	}
	newSample := true
	if d.Performance != nil {
		old := d.Performance.Snapshot.Samples
		if len(old) > 0 && in.Samples[len(in.Samples)-1].At.Before(old[len(old)-1].At) {
			fail(w, 409, "sample time regression")
			return
		}
		if len(old) > 0 && in.Samples[len(in.Samples)-1].At.Equal(old[len(old)-1].At) {
			newSample = false
		}
	}
	history, err := mergeCapacityHistory(d.CapacityHistory, in.Samples, now)
	if err != nil {
		fail(w, 409, "conflicting capacity observations")
		return
	}
	before := d
	d.CapacityHistory = history
	d.Performance = &StoredPerformance{in, now}
	if newSample {
		d = evaluateCapacityIncident(d, now)
		d = retainEarlyWarnings(d, "performance", now)
		d = retainHardwareMaintenance(d,"performance",now)
	}
	n := clone(a.s.s)
	if err:=queueHardwareOpening(&n,before,d,now);err!=nil {fail(w,503,"hardware notification outbox unavailable");return}
	n.Devices[id] = d
	if err := queueIncidentTransition(&n, before, d, now); err != nil {
		fail(w, 503, "notification outbox full; transition not committed")
		return
	}
	if a.s.save(n) != nil {
		fail(w, 503, "persistence unavailable")
		return
	}
	jsonOut(w, 200, map[string]string{"status": "accepted"})
}

type PreBootEvidence struct {
	BootAt      time.Time           `json:"boot_observed_at"`
	BootRecords []uint64            `json:"boot_records"`
	Samples     []PerformanceSample `json:"prior_samples"`
	Status      string              `json:"status"`
}
type PerformanceReport struct {
	DeviceID   string              `json:"device_id"`
	Status     string              `json:"status"`
	Source     string              `json:"source"`
	Samples    []PerformanceSample `json:"samples"`
	PreBoot    []PreBootEvidence   `json:"pre_boot_evidence"`
	RootCause  string              `json:"root_cause"`
	Limitation string              `json:"limitation"`
}

func makePerformanceReport(id string, p *StoredPerformance, r *StoredReliability, now time.Time) PerformanceReport {
	out := PerformanceReport{DeviceID: id, Status: "no_snapshot", Samples: []PerformanceSample{}, PreBoot: []PreBootEvidence{}, RootCause: "unknown", Limitation: "Bounded, client-reported samples; prior to boot observation is not necessarily prior to failure. Gaps, missing sensors and no sample do not establish health. No hardware failure or causal inference."}
	if p == nil {
		return out
	}
	s := p.Snapshot
	out.Source = s.Source
	if s.DeviceID != id {
		out.Status = "identity_mismatch"
		return out
	}
	if !performanceEvidenceValid(s) {
		out.Status = "invalid_resource_evidence"
		return out
	}
	out.Samples = s.Samples
	if s.CollectedAt.After(now) || now.Sub(s.CollectedAt) > 15*time.Minute || len(s.Samples) == 0 || now.Sub(s.Samples[len(s.Samples)-1].At) > 2*time.Minute {
		out.Status = "stale_or_future_snapshot"
		return out
	}
	out.Status = "available"
	if r == nil || r.Snapshot.DeviceID != id || r.Snapshot.Truncated || !reliabilityEvidenceValid(r.Snapshot) || r.Snapshot.Source != s.Source || r.Snapshot.CollectedAt.After(now) || now.Sub(r.Snapshot.CollectedAt) > 15*time.Minute {
		return out
	}
	if (s.Source == sourceFixture) != (r.Snapshot.Source == sourceFixture) {
		return out
	}
	corr := correlateBoots(r.Snapshot.Events, r.Snapshot.CollectedAt, now, false)
	if corr.Status != "candidate_associations" || len(corr.Unassigned) != 0 {
		return out
	}
	for _, b := range corr.Candidates {
		if b.Classification != "bugcheck_associated" && b.Classification != "unclean_associated" {
			continue
		}
		e := PreBootEvidence{b.At, b.BootRecords, []PerformanceSample{}, "no_prior_samples"}
		for _, m := range s.Samples {
			if m.At.Before(b.At) && !m.At.Before(b.At.Add(-performanceWindow)) {
				e.Samples = append(e.Samples, m)
			}
		}
		if len(e.Samples) > 0 {
			e.Status = "partial_prior_observations"
		}
		out.PreBoot = append(out.PreBoot, e)
	}
	return out
}
func (a *app) readPerformance(w http.ResponseWriter, r *http.Request) (PerformanceReport, bool) {
	if !a.admin(w, r) {
		return PerformanceReport{}, false
	}
	id := r.PathValue("id")
	a.s.mu.Lock()
	d, ok := a.s.s.Devices[id]
	a.s.mu.Unlock()
	if !ok {
		fail(w, 404, "device not found")
		return PerformanceReport{}, false
	}
	return makePerformanceReport(id, d.Performance, d.Reliability, time.Now().UTC()), true
}
func (a *app) getPerformance(w http.ResponseWriter, r *http.Request) {
	if v, ok := a.readPerformance(w, r); ok {
		jsonOut(w, 200, v)
	}
}

var performancePage = template.Must(template.New("performance").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>Performance evidence</title><style>body{font:16px system-ui;max-width:960px;margin:2rem auto;padding:1rem;color:#172337}td,th{padding:.5rem;border-bottom:1px solid #ddd;text-align:left}</style><a href="/">Dashboard</a><h1>Performance evidence</h1><p>Device {{.DeviceID}} · {{.Source}} · {{.Status}}</p><p>{{.Limitation}}</p><p>Root cause: {{.RootCause}}. GPU, temperature, SMART/NVMe, disk I/O: not collected.</p><table><tr><th>UTC sample time</th><th>CPU (bp)</th><th>RAM (bp)</th><th>OS volume used (bp)</th></tr>{{range .Samples}}<tr><td>{{.At}}</td><td>{{.CPU}}</td><td>{{.RAM}}</td><td>{{.Disk}}</td></tr>{{end}}</table><p>100 basis points = 1 percentage point.</p><h2>Prior to candidate boot observation</h2>{{range .PreBoot}}<p>{{.BootAt}} · {{.Status}} · {{len .Samples}} sample(s) · boot records {{.BootRecords}}</p>{{else}}<p>No eligible association.</p>{{end}}</html>`))

func (a *app) performancePage(w http.ResponseWriter, r *http.Request) {
	if v, ok := a.readPerformance(w, r); ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = performancePage.Execute(w, v)
	}
}

// Local bounded recorder: explicit single-writer lab operation only. Persist before
// network send so a failed request does not discard the most recent observation.
func appendPerformance(old []PerformanceSample, p PerformanceSample) ([]PerformanceSample, error) {
	if len(old) > performanceLimit {
		return nil, errors.New("invalid local history")
	}
	if len(old) > 0 && !p.At.After(old[len(old)-1].At) {
		return nil, errors.New("clock moved backwards; history not overwritten")
	}
	out := make([]PerformanceSample, 0, performanceLimit)
	for _, m := range old {
		if !m.At.Before(p.At.Add(-performanceWindow)) {
			out = append(out, m)
		}
	}
	out = append(out, p)
	if len(out) > performanceLimit {
		out = out[len(out)-performanceLimit:]
	}
	return out, nil
}
func readPerformanceFile(path string) ([]PerformanceSample, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, maxBody+1))
	if e != nil || len(b) > maxBody {
		return nil, errors.New("invalid history file size")
	}
	var samples []PerformanceSample
	if json.Unmarshal(b, &samples) != nil || samples == nil || len(samples) > performanceLimit {
		return nil, errors.New("invalid history file")
	}
	return samples, nil
}
func savePerformanceFile(dir string, s []PerformanceSample) error {
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, "performance-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), filepath.Join(dir, "performance-history.json"))
}
func submitPerformance(dir, fixture string) error {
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
	in := PerformanceSnapshot{DeviceID: string(id), Source: performanceWindows}
	if fixture != "" {
		in.Source = sourceFixture
		in.Samples, e = readPerformanceFile(fixture)
		in.CollectedAt = time.Now().UTC()
	} else {
		p, err := collectPerformance()
		if err != nil {
			return err
		}
		in.CollectedAt = p.At
		old, err := readPerformanceFile(filepath.Join(dir, "performance-history.json"))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if len(old) > 0 {
			check := PerformanceSnapshot{string(id), performanceWindows, old[len(old)-1].At, old}
			if validatePerformance(check, check.CollectedAt) != nil {
				return errors.New("invalid local history")
			}
		}
		in.Samples, e = appendPerformance(old, p)
		if e == nil {
			if e = validatePerformance(in, time.Now().UTC()); e == nil {
				e = savePerformanceFile(dir, in.Samples)
			}
		}
	}
	if e != nil {
		return e
	}
	if e = validatePerformance(in, time.Now().UTC()); e != nil {
		return e
	}
	var ack map[string]string
	if e = post(c, origin+"/lab/agent/performance", "", in, &ack, 200); e != nil {
		return e
	}
	fmt.Printf("Performance snapshot accepted: %d observations; source=%s\n", len(in.Samples), in.Source)
	return nil
}

func usedBasisPoints(total, free uint64) (int, error) {
	if total == 0 || free > total {
		return 0, errors.New("invalid capacity counters")
	}
	return int(float64(total-free)/float64(total)*10000 + 0.5), nil
}
func cpuBasisPoints(i, k, u, i2, k2, u2 uint64) (int, error) {
	if i2 < i || k2 < k || u2 < u {
		return 0, errors.New("counter reset")
	}
	dk, du, di := k2-k, u2-u, i2-i
	if di > dk || dk > ^uint64(0)-du {
		return 0, errors.New("invalid CPU counters")
	}
	return usedBasisPoints(dk+du, di)
}

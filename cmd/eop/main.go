package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"eop.local/s1lab/internal/telemetry"
	"eop.local/s1lab/internal/deliveryaudit"
	"eop.local/s1lab/internal/channelhealth"
	"eop.local/s1lab/internal/backloghealth"
	"eop.local/s1lab/internal/selfhealth"
	"eop.local/s1lab/internal/diagnosticsession"
 "eop.local/s1lab/internal/evidencerequest"
 "eop.local/s1lab/internal/problemmanagement"
 "eop.local/s1lab/internal/restartknowledge"
)

const addr = "127.0.0.1:8443"
const origin = "https://" + addr
const version = "s5-lab.5-candidate"
const maxBody = 32768
const interval = 30 * time.Second
const staleAfter = 90 * time.Second

var uuidRE = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func randomBytes(n int) []byte {
	b := make([]byte, n)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return b
}
func uuid() string {
	b := randomBytes(16)
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	s := hex.EncodeToString(b)
	return s[:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}
func secret() string         { return hex.EncodeToString(randomBytes(32)) }
func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func equal(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }
func must(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func read(dir, name string) ([]byte, error)  { return os.ReadFile(filepath.Join(dir, name)) }
func write(dir, name string, b []byte) error { return os.WriteFile(filepath.Join(dir, name), b, 0600) }
func serial() *big.Int                       { return new(big.Int).SetBytes(append([]byte{1}, randomBytes(19)...)) }
func makeCA(cn string) (*x509.Certificate, ed25519.PrivateKey, []byte, error) {
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		return nil, nil, nil, e
	}
	now := time.Now()
	t := &x509.Certificate{SerialNumber: serial(), Subject: pkix.Name{CommonName: cn}, NotBefore: now.Add(-time.Minute), NotAfter: now.Add(7 * 24 * time.Hour), IsCA: true, BasicConstraintsValid: true, MaxPathLenZero: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign}
	der, e := x509.CreateCertificate(rand.Reader, t, t, pub, key)
	if e != nil {
		return nil, nil, nil, e
	}
	cert, e := x509.ParseCertificate(der)
	return cert, key, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), e
}
func keyPEM(k ed25519.PrivateKey) ([]byte, error) {
	b, e := x509.MarshalPKCS8PrivateKey(k)
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: b}), e
}
func certPEM(der []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}
func leaf(ca *x509.Certificate, key ed25519.PrivateKey, pub ed25519.PublicKey, cn string, server bool) ([]byte, error) {
	now := time.Now()
	t := &x509.Certificate{SerialNumber: serial(), Subject: pkix.Name{CommonName: cn}, NotBefore: now.Add(-time.Minute), NotAfter: now.Add(24 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, BasicConstraintsValid: true, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
	if server {
		t.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
		t.IPAddresses = []net.IP{net.ParseIP("127.0.0.1")}
	}
	return x509.CreateCertificate(rand.Reader, t, ca, pub, key)
}

type Device struct {
	ThermalHealth *StoredThermalHealth `json:"thermal_health,omitempty"`
	StorageHealth *StoredStorageHealth `json:"storage_health,omitempty"`
	MaintenanceTasks []MaintenanceTask `json:"maintenance_tasks,omitempty"`
	EarlyWarnings []EarlyWarningRecord `json:"early_warnings,omitempty"`
	Software                *StoredSoftware      `json:"software,omitempty"`
	PreviousSoftware        *StoredSoftware      `json:"previous_software,omitempty"`
	Drivers                 *StoredDrivers       `json:"drivers,omitempty"`
	PreviousDrivers         *StoredDrivers       `json:"previous_drivers,omitempty"`
	Inventory               *StoredInventory     `json:"inventory,omitempty"`
	DiagnosticIncidents     []DiagnosticIncident `json:"diagnostic_incidents,omitempty"`
	ID                      string               `json:"id"`
	Fingerprint             string               `json:"fingerprint"`
	Disabled                bool                 `json:"disabled"`
	LastSeen                *time.Time           `json:"last_seen"`
	Version                 string               `json:"version"`
	Reliability             *StoredReliability   `json:"reliability,omitempty"`
	Application             *StoredApplication   `json:"application,omitempty"`
	Performance             *StoredPerformance   `json:"performance,omitempty"`
	CapacityHistory         []PerformanceSample  `json:"capacity_history,omitempty"`
	CapacityIncident        *CapacityIncident    `json:"capacity_incident,omitempty"`
	CapacityIncidentHistory []CapacityIncident   `json:"capacity_incident_history,omitempty"`
}
type State struct {
	ClusterWorkspaces []restartknowledge.ClusterWorkspace `json:"cluster_workspaces,omitempty"`
	DiagnosticSessions diagnosticsession.Ledger `json:"diagnostic_sessions,omitempty"`
 ProblemObjectives problemmanagement.Objectives `json:"problem_objectives,omitempty"`
 EndpointEvidence evidencerequest.Ledger `json:"endpoint_evidence,omitempty"`
 WorkerRecovery WorkerRecoveryLedger `json:"worker_recovery,omitempty"`
 PlatformActions selfhealth.ActionLedger `json:"platform_actions,omitempty"`
 PlatformPreventive selfhealth.PreventiveLedger `json:"platform_preventive,omitempty"`
 PlatformIncidents selfhealth.Ledger `json:"platform_incidents,omitempty"`
	DeliveryArchive deliveryaudit.Archive `json:"delivery_archive"`
	DeliveryChannel channelhealth.State `json:"delivery_channel_health,omitempty"`
	DeliveryChannelHistory channelhealth.History `json:"delivery_channel_history,omitempty"`
	NotificationBacklog []backloghealth.Sample `json:"notification_backlog,omitempty"`
	AIPolicy AIPolicy `json:"ai_policy"`
	AIAudit []AIAuditRecord `json:"ai_audit,omitempty"`
	SecurityIncidents []SecurityIncident `json:"security_incidents,omitempty"`
	SecurityEvaluation *SecurityEvaluation `json:"security_evaluation,omitempty"`
	AdvisoryRisk map[string]AdvisoryRiskSet `json:"advisory_risk,omitempty"`
	AdvisoryMappings map[string]AdvisoryMappingSet `json:"advisory_mappings,omitempty"`
	AdvisoryCatalogs map[string]AdvisoryCatalog `json:"advisory_catalogs,omitempty"`
	FleetIncidents []FleetIncident `json:"fleet_incidents,omitempty"`
	FleetEvaluation *FleetEvaluation `json:"fleet_evaluation,omitempty"`
	Tenant        string            `json:"tenant"`
	Site          string            `json:"site"`
	TokenHash     string            `json:"token_hash"`
	TokenExpires  time.Time         `json:"token_expires"`
	AdminHash     string            `json:"admin_hash"`
	Devices       map[string]Device `json:"devices"`
	Notifications []Notification    `json:"notifications,omitempty"`
}
type store struct {
 evidenceCampaignScanAt time.Time
 evidenceCampaignScanStatus string
 objectiveScanAt time.Time
 objectiveScanStatus string
 caseScanAt time.Time
 caseScanStatus string
 recovery workerRecoveryRuntime
	health selfhealth.Registry
 healthEpoch string
 incidentScanAt time.Time
 incidentScanStatus string
 preventiveScanAt time.Time
 preventiveScanStatus string
	mu  sync.Mutex
	dir string
	s   State
}

func (s *store) save(next State) (err error) {
	start := time.Now()
	s.health.Begin(selfhealth.Persistence,start)
	defer func(){outcome:=selfhealth.OK; if err!=nil{outcome=selfhealth.Failed};s.health.Finish(selfhealth.Persistence,outcome,start,time.Now())}()
	return s.saveRaw(next)
}
func(s *store)saveRaw(next State)error{
 b, e := json.MarshalIndent(next, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(s.dir, "state-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	if e = os.Rename(f.Name(), filepath.Join(s.dir, "state.json")); e != nil {
		return e
	}
	s.s = next
	return nil
}
func clone(s State) State {
	n := s
	n.Devices = make(map[string]Device, len(s.Devices))
	for k, v := range s.Devices {
		n.Devices[k] = v
	}
	return n
}
func loadStore(dir string) (*store, error) {
	b, e := read(dir, "state.json")
	if e != nil {
		return nil, e
	}
	var s State
	e = json.Unmarshal(b, &s)
	if e != nil {
		return nil, e
	}
	if s.Devices == nil || s.Tenant == "" || s.Site == "" {
		return nil, errors.New("invalid state")
	}
	return &store{dir: dir, s: s}, nil
}
func initLab(dir string) error {
	if e := os.Mkdir(dir, 0700); e != nil {
		return e
	}
	serverCA, sk, sp, e := makeCA("EOP disposable server CA")
	if e != nil {
		return e
	}
	deviceCA, dk, dp, e := makeCA("EOP disposable device CA")
	if e != nil {
		return e
	}
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		return e
	}
	der, e := leaf(serverCA, sk, pub, "EOP loopback", true)
	if e != nil {
		return e
	}
	kp, e := keyPEM(key)
	if e != nil {
		return e
	}
	dkey, e := keyPEM(dk)
	if e != nil {
		return e
	}
	_ = deviceCA
	tok, admin := secret(), secret()
	for n, b := range map[string][]byte{"server-ca.pem": sp, "device-ca.pem": dp, "device-ca.key": dkey, "server.pem": certPEM(der), "server.key": kp, "enrollment-token": []byte(tok), "admin-password": []byte(admin)} {
		if e = write(dir, n, b); e != nil {
			return e
		}
	}
	s := &store{dir: dir}
	return s.save(State{Tenant: uuid(), Site: uuid(), TokenHash: digest([]byte(tok)), TokenExpires: time.Now().Add(time.Hour), AdminHash: digest([]byte(admin)), Devices: map[string]Device{}})
}
func loadCA(dir string) (*x509.Certificate, ed25519.PrivateKey, error) {
	b, e := read(dir, "device-ca.pem")
	if e != nil {
		return nil, nil, e
	}
	p, _ := pem.Decode(b)
	if p == nil {
		return nil, nil, errors.New("invalid CA")
	}
	c, e := x509.ParseCertificate(p.Bytes)
	if e != nil {
		return nil, nil, e
	}
	b, e = read(dir, "device-ca.key")
	if e != nil {
		return nil, nil, e
	}
	p, _ = pem.Decode(b)
	if p == nil {
		return nil, nil, errors.New("invalid key")
	}
	k, e := x509.ParsePKCS8PrivateKey(p.Bytes)
	if e != nil {
		return nil, nil, e
	}
	dk, ok := k.(ed25519.PrivateKey)
	if !ok {
		return nil, nil, errors.New("invalid CA key type")
	}
	return c, dk, nil
}
func pool(dir, name string) (*x509.CertPool, error) {
	b, e := read(dir, name)
	if e != nil {
		return nil, e
	}
	p := x509.NewCertPool()
	if !p.AppendCertsFromPEM(b) {
		return nil, errors.New("invalid CA PEM")
	}
	return p, nil
}

type Enrollment struct {
	CSR   string `json:"csr_pem"`
	Proof string `json:"proof"`
}
type Credential struct {
	DeviceID  string    `json:"device_id"`
	Cert      string    `json:"certificate_pem"`
	CAChain   string    `json:"ca_chain_pem"`
	ExpiresAt time.Time `json:"expires_at"`
}
type Heartbeat struct {
	DeviceID       string   `json:"device_id"`
	BootID         string   `json:"boot_id"`
	Version        string   `json:"version"`
	Capabilities   []string `json:"capabilities"`
	PolicyRevision int      `json:"policy_revision"`
	SpoolDepth     int      `json:"spool_depth"`
}
type Presence struct {
	DeviceID       string    `json:"device_id"`
	Received       time.Time `json:"received_at"`
	PolicyRevision int       `json:"policy_revision"`
}

func proofMessage(token string, der []byte) []byte {
	return []byte("EOP-S1-enrollment-v1\n" + digest([]byte(token)) + "\n" + digest(der))
}
func jsonOut(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, msg string) {
	jsonOut(w, status, map[string]string{"code": http.StatusText(status), "message": msg, "request_id": uuid()})
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if r.Header.Get("Content-Type") != "application/json" {
		fail(w, 400, "JSON required")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	b, e := io.ReadAll(r.Body)
	if e != nil {
		var m *http.MaxBytesError
		if errors.As(e, &m) {
			fail(w, 413, "payload too large")
		} else {
			fail(w, 400, "invalid body")
		}
		return false
	}
	// Reject missing/null/duplicate top-level fields before typed decoding.
	var fields []string
	optional := map[string]bool{}
	switch v.(type) {
	case *Enrollment:
		fields = []string{"csr_pem", "proof"}
	case *ReliabilitySnapshot, *ApplicationSnapshot:
		fields = []string{"device_id", "source", "collected_at", "events", "truncated"}
	case *SoftwareSnapshot:
		fields = []string{"device_id", "source", "collected_at", "complete", "software"}
	case *DriverSnapshot:
		fields = []string{"device_id", "source", "collected_at", "complete", "drivers"}
	case *ThermalHealthSnapshot:
		fields = []string{"device_id", "source", "collected_at", "truncated", "zones"}
	case *StorageHealthSnapshot:
		fields = []string{"device_id", "source", "collected_at", "truncated", "disks"}
	case *InventorySnapshot:
		fields = []string{"device_id", "source", "collected_at", "process_visible_logical_cpus", "os_visible_ram_bytes", "os_volume_caller_total_bytes"}
	case *PerformanceSnapshot:
		fields = []string{"device_id", "source", "collected_at", "samples"}
	case *AdvisoryRiskImport:
		fields = []string{"expected_revision", "source", "catalog_revision", "records"}
	case *AdvisoryMappingImport:
		fields = []string{"expected_revision", "source", "catalog_revision", "mappings"}
	case *AdvisoryImport:
		fields = []string{"expected_revision", "source", "as_of", "advisories"}
	case *AIPolicyRequest:
		fields = []string{"expected_revision", "approve_minimized_sharing"}
	case *DiagnosticSessionOpen:
		fields = []string{"scope"}
	case *diagnosticsession.Change:
		fields = []string{"expected_revision", "action", "note"}
	case *EvidenceCampaignOpen:
  fields=[]string{"device_ids","stream","hypothesis"}
 case *AgentEvidenceBatchPoll:
  fields=[]string{"streams"}
 case *AgentEvidencePoll:
  fields=[]string{"stream"}
 case *AgentEvidenceResult:
  fields=[]string{"id","claimed_at","outcome"}
 case *EvidenceRequestOpen:
  fields=[]string{"source","stream","hypothesis"}
 case *EvidenceRetryOpen:
  fields=[]string{"expected_revision"}
 case *EvidenceRequestTransition:
  fields=[]string{"expected_revision","action"}
 case *ObjectiveOpen:
		fields = []string{"case_id", "owner"}
	case *ObjectiveFinish:
		fields = []string{"expected_revision"}
	case *diagnosticsession.ResponsibilityRequest:
		fields = []string{"expected_revision", "action", "label"}
	case *CaseClosureRequest:
		fields = []string{"expected_revision", "confirm"}
	case *diagnosticsession.CaseOperation:
		fields = []string{"expected_revision", "action", "owner", "milestone"}
	case *DiagnosticCaseAttach:
		fields = []string{"expected_revision", "incident_id", "task_id"}
	case *diagnosticsession.AssessmentRequest:
		fields = []string{"expected_revision", "classification", "rationale"}
	case *DiagnosticAssistantRequest:
		fields = []string{"question", "device_id"}
		case *WorkerRecoveryRequest:
		fields = []string{"policy", "expected_stop_token", "confirm"}
	case *RecoveryReviewRequest:
		fields = []string{"expected_sequence", "expected_review_count", "reason", "confirm"}
	case *selfhealth.PlaybookProposalRequest:
		fields = []string{"task_id", "task_revision", "action", "playbook_id"}
	case *selfhealth.ProposalRequest:
		fields = []string{"task_id", "task_revision", "action"}
	case *selfhealth.ProposalTransition:
		fields = []string{"expected_revision", "action"}
 case *NotificationRedriveRequest:
		fields = []string{"expected_revision","reason"}
	case *restartknowledge.WorkspaceRequest:
		fields = []string{"expected_revision", "action", "device_id", "finding"}
	case *MaintenanceRequest:
		fields = []string{"expected_revision", "action", "assignee", "disposition"}
	case *MaintenanceFindingRequest:
		fields = []string{"expected_revision", "action", "assignee", "disposition", "finding"}
		optional["finding"] = true
	case *SecurityWorkflowRequest:
		fields = []string{"expected_revision", "action", "assignee", "disposition"}
	case *LifecycleRequest:
		fields = []string{"expected_revision", "action", "note"}
	case *selfhealth.PreventiveAction:
		fields = []string{"expected_revision", "action", "assignee"}
		optional["assignee"] = true
	case *Heartbeat:
		fields = []string{"device_id", "boot_id", "version", "capabilities", "policy_revision", "spool_depth"}
	default:
		fail(w, 400, "unknown input type")
		return false
	}
	check := json.NewDecoder(bytes.NewReader(b))
	start, err := check.Token()
	if err != nil || start != json.Delim('{') {
		fail(w, 400, "object required")
		return false
	}
	seen := map[string]bool{}
	for check.More() {
		key, err := check.Token()
		name, ok := key.(string)
		if err != nil || !ok || seen[name] {
			fail(w, 400, "invalid or duplicate field")
			return false
		}
		var raw json.RawMessage
		if check.Decode(&raw) != nil || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			fail(w, 400, "invalid or null field")
			return false
		}
		seen[name] = true
	}
	if len(seen) > len(fields) {
		fail(w, 400, "required fields mismatch")
		return false
	}
	for _, field := range fields {
		if !seen[field] && !optional[field] {
			fail(w, 400, "required field missing")
			return false
		}
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if e = d.Decode(v); e != nil {
		fail(w, 400, "invalid JSON")
		return false
	}
	if d.Decode(new(any)) != io.EOF {
		fail(w, 400, "trailing JSON")
		return false
	}
	return true
}

type app struct {
	aiGateway *AIGateway
	s   *store
	ca  *x509.Certificate
	key ed25519.PrivateKey
}

func newApp(dir string) (*app, *tls.Config, error) {
	s, e := loadStore(dir)
	if e != nil {
		return nil, nil, e
	}
	ca, k, e := loadCA(dir)
	if e != nil {
		return nil, nil, e
	}
	p, e := pool(dir, "device-ca.pem")
	if e != nil {
		return nil, nil, e
	}
	c, e := tls.LoadX509KeyPair(filepath.Join(dir, "server.pem"), filepath.Join(dir, "server.key"))
	if e != nil {
		return nil, nil, e
	}
	return &app{s:s, ca:ca, key:k}, &tls.Config{MinVersion: tls.VersionTLS13, ClientAuth: tls.VerifyClientCertIfGiven, ClientCAs: p, Certificates: []tls.Certificate{c}}, nil
}
func (a *app) enroll(w http.ResponseWriter, r *http.Request) {
	auth := r.Header.Get("Authorization")
	token, ok := strings.CutPrefix(auth, "Bearer ")
	if !ok || len(token) != 64 {
		fail(w, 401, "invalid enrollment")
		return
	}
	var in Enrollment
	if !decode(w, r, &in) {
		return
	}
	if len(in.CSR) > 16384 || len(in.Proof) > 8192 {
		fail(w, 400, "invalid enrollment")
		return
	}
	p, rest := pem.Decode([]byte(in.CSR))
	if p == nil || p.Type != "CERTIFICATE REQUEST" || len(bytes.TrimSpace(rest)) != 0 {
		fail(w, 400, "invalid CSR")
		return
	}
	csr, e := x509.ParseCertificateRequest(p.Bytes)
	if e != nil || csr.CheckSignature() != nil {
		fail(w, 400, "invalid CSR signature")
		return
	}
	pub, ok := csr.PublicKey.(ed25519.PublicKey)
	sig, e := base64.StdEncoding.DecodeString(in.Proof)
	if !ok || e != nil || !ed25519.Verify(pub, proofMessage(token, p.Bytes), sig) {
		fail(w, 403, "invalid possession proof")
		return
	}
	a.s.mu.Lock()
	defer a.s.mu.Unlock()
	s := a.s.s
	if s.TokenHash == "" || time.Now().After(s.TokenExpires) || !equal(s.TokenHash, digest([]byte(token))) {
		fail(w, 401, "invalid or consumed enrollment")
		return
	}
	id := uuid()
	der, e := leaf(a.ca, a.key, pub, id, false)
	if e != nil {
		fail(w, 503, "certificate unavailable")
		return
	}
	n := clone(s)
	n.TokenHash = ""
	n.Devices[id] = Device{ID: id, Fingerprint: digest(der)}
	if e = a.s.save(n); e != nil {
		fail(w, 503, "persistence unavailable")
		return
	}
	issued, err := x509.ParseCertificate(der)
	if err != nil {
		fail(w, 503, "certificate unavailable")
		return
	}
	jsonOut(w, 201, Credential{id, string(certPEM(der)), string(certPEM(a.ca.Raw)), issued.NotAfter})
}
func (a *app) heartbeat(w http.ResponseWriter, r *http.Request) {
	if r.TLS == nil || len(r.TLS.VerifiedChains) == 0 || len(r.TLS.PeerCertificates) == 0 {
		fail(w, 401, "device certificate required")
		return
	}
	c := r.TLS.PeerCertificates[0]
	id := c.Subject.CommonName
	var h Heartbeat
	if !decode(w, r, &h) {
		return
	}
	if h.DeviceID != id {
		fail(w, 403, "device identity mismatch")
		return
	}
	if telemetry.ValidateHeartbeat(telemetry.Heartbeat{BootID:h.BootID,Version:h.Version,Capabilities:h.Capabilities,PolicyRevision:h.PolicyRevision,SpoolDepth:h.SpoolDepth})!=nil {
		fail(w,422,"invalid heartbeat")
		return
	}
	a.s.mu.Lock()
	defer a.s.mu.Unlock()
	d, ok := a.s.s.Devices[id]
	if !ok || d.Disabled || !equal(d.Fingerprint, digest(c.Raw)) || time.Now().Before(c.NotBefore) || time.Now().After(c.NotAfter) {
		fail(w, 403, "device not authorized")
		return
	}
	now := time.Now().UTC()
	d.LastSeen = &now
	d.Version = h.Version
	n := clone(a.s.s)
	n.Devices[id] = d
	if e := a.s.save(n); e != nil {
		fail(w, 503, "persistence unavailable")
		return
	}
	jsonOut(w, 200, Presence{id, now, 0})
}

type assetView struct {
	ID       string     `json:"id"`
	LastSeen *time.Time `json:"last_seen"`
	Version  string     `json:"version"`
	Presence string     `json:"presence"`
}

func (a *app) views() []assetView {
	a.s.mu.Lock()
	defer a.s.mu.Unlock()
	out := []assetView{}
	now := time.Now()
	for _, d := range a.s.s.Devices {
		p := "unknown"
		if d.LastSeen != nil {
			p = "stale"
			if now.Sub(*d.LastSeen) <= staleAfter {
				p = "online"
			}
		}
		if d.Disabled {
			p = "disabled"
		}
		out = append(out, assetView{d.ID, d.LastSeen, d.Version, p})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func (a *app) admin(w http.ResponseWriter, r *http.Request) bool {
	u, p, ok := r.BasicAuth()
	a.s.mu.Lock()
	h := a.s.s.AdminHash
	a.s.mu.Unlock()
	if !ok || u != "lab-admin" || !equal(h, digest([]byte(p))) {
		w.Header().Set("WWW-Authenticate", `Basic realm="EOP disposable lab"`)
		fail(w, 401, "lab administrator required")
		return false
	}
	return true
}

var page = template.Must(template.New("dashboard").Parse(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>EOP S4 Lab</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337;margin:0}main{max-width:1000px;margin:auto;padding:32px}header{background:#14263d;color:white;padding:24px 32px}h1{margin:0;font-size:24px}p{line-height:1.5}table{border-collapse:collapse;width:100%;background:white}td,th{padding:14px;border-bottom:1px solid #dae1e9;text-align:left;overflow-wrap:anywhere}th{background:#e8edf4}small{color:#596a7e}a{color:#195c9c}</style></head><body><header><h1>EOP / Endpoint presence</h1>Isolated lab · S4 candidate</header><main><p><b>{{len .}} registered device(s)</b> · Presence only, not system health. Online means a heartbeat received in the previous 90 seconds.</p><p><a href="/lab/operations-center-report">Intelligent operations center</a> · <a href="/">Refresh</a> · <a href="/lab/assets">Read-only JSON</a> · <a href="/lab/incidents-report">Capacity incidents</a> · <a href="/lab/diagnostic-incidents-report">Diagnostic incidents</a> · <a href="/lab/fleet-proactive-report">Fleet proactive review</a> · <a href="/lab/fleet-hardware-report">Fleet hardware review</a> · <a href="/lab/alert-center-report">Alert center</a> · <a href="/lab/notifications">Notification outbox JSON</a> · <a href="/lab/notification-operations-report">Notification operations</a> · <a href="/lab/delivery-channel-health-report">Delivery channel health</a> · <a href="/lab/platform-health-report">Platform self-health</a></p><table><thead><tr><th>Device ID</th><th>Presence</th><th>Last heartbeat (UTC)</th><th>Agent version</th></tr></thead><tbody>{{range .}}<tr><td>{{.ID}} · <a href="/lab/unified-diagnostics-report/{{.ID}}">Unified diagnostics</a> · <a href="/lab/early-warnings-report/{{.ID}}">Early warnings</a> · <a href="/lab/reports/{{.ID}}">Reliability report</a> · <a href="/lab/application-report/{{.ID}}">Application report</a> · <a href="/lab/change-report/{{.ID}}">Change report</a> · <a href="/lab/performance-report/{{.ID}}">Performance report</a> · <a href="/lab/capacity-report/{{.ID}}">Capacity forecast</a></td><td>{{.Presence}}</td><td>{{if .LastSeen}}{{.LastSeen}}{{else}}Not received{{end}}</td><td>{{.Version}}</td></tr>{{else}}<tr><td colspan="4">No registered devices.</td></tr>{{end}}</tbody></table><p><small>Not a production console. Reliability reports are bounded lab snapshots; no production inventory, vulnerability or AI results.</small></p></main></body></html>`))

func (a *app) routes() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("POST /agent/v1/enroll", a.enroll)
	m.HandleFunc("POST /agent/v1/heartbeat", a.heartbeat)
	m.HandleFunc("POST /lab/agent/reliability", a.ingestReliability)
	m.HandleFunc("POST /lab/agent/application", a.ingestApplication)
	m.HandleFunc("POST /lab/agent/performance", a.ingestPerformance)
	m.HandleFunc("POST /lab/agent/evidence/poll",a.pollAgentEvidence)
	m.HandleFunc("POST /lab/agent/evidence/poll-batch",a.pollAgentEvidenceBatch)
	m.HandleFunc("POST /lab/agent/evidence/result",a.reportAgentEvidence)
	m.HandleFunc("GET /lab/performance/{id}", a.getPerformance)
	m.HandleFunc("GET /lab/incidents", a.getIncidents)
	m.HandleFunc("GET /lab/cohorts", a.getCohorts)
	m.HandleFunc("GET /lab/update-associations", a.getUpdateAssociations)
	m.HandleFunc("POST /lab/agent/thermal-health", a.ingestThermalHealth)
	m.HandleFunc("GET /lab/thermal-health/{id}", a.getThermalHealth)
	m.HandleFunc("POST /lab/agent/storage-health", a.ingestStorageHealth)
	m.HandleFunc("GET /lab/storage-health/{id}", a.getStorageHealth)
	m.HandleFunc("POST /lab/agent/inventory", a.ingestInventory)
	m.HandleFunc("GET /lab/inventory/{id}", a.getInventory)
	m.HandleFunc("POST /lab/agent/drivers", a.ingestDrivers)
	m.HandleFunc("GET /lab/drivers/{id}", a.getDrivers)
	m.HandleFunc("POST /lab/agent/software", a.ingestSoftware)
	m.HandleFunc("GET /lab/software/{id}", a.getSoftware)
	m.HandleFunc("GET /lab/fleet", a.getFleet)
	m.HandleFunc("GET /lab/fleet-incidents", a.getFleetIncidents)
	m.HandleFunc("GET /lab/operations-center", a.getOperationsCenter)
	m.HandleFunc("GET /lab/operations-center-report", a.operationsCenterPage)
	m.HandleFunc("GET /lab/management", a.getManagement)
	m.HandleFunc("POST /lab/advisories", a.importAdvisories)
	m.HandleFunc("GET /lab/advisories", a.getAdvisories)
	m.HandleFunc("POST /lab/advisory-mappings", a.importAdvisoryMappings)
	m.HandleFunc("GET /lab/advisory-mappings", a.getAdvisoryMappings)
	m.HandleFunc("GET /lab/advisory-matches/{id}", a.getAdvisoryMatches)
	m.HandleFunc("GET /lab/advisory-exposure", a.getAdvisoryExposure)
	m.HandleFunc("POST /lab/advisory-risk", a.importAdvisoryRisk)
	m.HandleFunc("GET /lab/advisory-risk", a.getAdvisoryRisk)
	m.HandleFunc("GET /lab/security-priorities", a.getSecurityPriorities)
	m.HandleFunc("GET /lab/security-incidents", a.getSecurityIncidents)
	m.HandleFunc("GET /lab/security-incidents-report", a.securityWorkflowPage)
	m.HandleFunc("GET /lab/security-dashboard", a.getSecurityDashboard)
	m.HandleFunc("GET /lab/security-dashboard-report", a.securityDashboardPage)
	m.HandleFunc("GET /lab/security-sla", a.getSecuritySLA)
	m.HandleFunc("GET /lab/security-sla-report", a.securitySLAPage)
	m.HandleFunc("GET /lab/security-incidents/{id}/reassessment", a.getSecurityReassessment)
	m.HandleFunc("GET /lab/security-incidents/{id}/knowledge", a.getSecurityKnowledge)
	m.HandleFunc("POST /lab/security-incidents/{id}/workflow", a.changeSecurityWorkflow)
	m.HandleFunc("GET /lab/advisory-exposure-report", a.advisoryExposurePage)
	m.HandleFunc("GET /lab/management-report", a.managementPage)
	m.HandleFunc("GET /lab/diagnostic-incidents", a.getDiagnosticIncidents)
	m.HandleFunc("GET /lab/diagnostic-incidents/{device}/{incident}/knowledge", a.getKnowledge)
	m.HandleFunc("POST /lab/diagnostic-incidents/{device}/{incident}/lifecycle", a.changeDiagnosticLifecycle)
	m.HandleFunc("GET /lab/diagnostic-incidents-report", a.diagnosticIncidentsPage)
	m.HandleFunc("GET /lab/delivery-archive", a.getDeliveryArchive)
	m.HandleFunc("GET /lab/incident-delivery", a.getIncidentDelivery)
	m.HandleFunc("GET /lab/delivery-archive-report", a.deliveryArchivePage)
	m.HandleFunc("GET /lab/delivery-channel-health", a.getDeliveryChannelHealth)
	m.HandleFunc("GET /lab/delivery-channel-history", a.getDeliveryChannelHistory)
	m.HandleFunc("GET /lab/notification-backlog", a.getBacklog)
	m.HandleFunc("GET /lab/notification-operations", a.getNotificationOperations)
	m.HandleFunc("GET /lab/notification-operations-report", a.notificationOperationsPage)
	m.HandleFunc("GET /lab/platform-health", a.getPlatformHealth)
 m.HandleFunc("GET /lab/platform-command",a.getPlatformCommand)
 m.HandleFunc("GET /lab/platform-actions",a.getPlatformActions)
 m.HandleFunc("GET /lab/platform-remediation",a.getWorkerRecovery)
 m.HandleFunc("GET /lab/platform-remediation-knowledge",a.getRemediationKnowledge)
 m.HandleFunc("GET /lab/platform-remediation-knowledge-report",a.remediationKnowledgePage)
 m.HandleFunc("GET /lab/platform-playbooks",a.getPlaybooks)
 m.HandleFunc("GET /lab/platform-playbooks-report",a.playbooksPage)
 m.HandleFunc("POST /lab/platform-playbooks/proposals",a.proposePlaybookAction)
 m.HandleFunc("GET /lab/platform-remediation-report",a.workerRecoveryPage)
 m.HandleFunc("POST /lab/platform-remediation",a.executeWorkerRecovery)
	m.HandleFunc("POST /lab/platform-remediation/review",a.reviewWorkerRecovery)
 m.HandleFunc("GET /lab/platform-actions-report",a.platformActionsPage)
 m.HandleFunc("POST /lab/platform-actions",a.proposePlatformAction)
 m.HandleFunc("POST /lab/platform-actions/{id}/transition",a.advancePlatformAction)
 m.HandleFunc("GET /lab/platform-command-report",a.platformCommandPage)
 m.HandleFunc("GET /lab/platform-risk",a.getPlatformRisk)
 m.HandleFunc("GET /lab/platform-preventive",a.getPlatformPreventive)
 m.HandleFunc("GET /lab/platform-preventive-report",a.platformPreventivePage)
 m.HandleFunc("POST /lab/platform-preventive/{id}/workflow",a.changePlatformPreventive)
 m.HandleFunc("GET /lab/platform-risk-report",a.platformRiskPage)
 m.HandleFunc("GET /lab/platform-incidents",a.getPlatformIncidents)
 m.HandleFunc("GET /lab/platform-correlation",a.getPlatformCorrelation)
 m.HandleFunc("GET /lab/platform-incidents-report",a.platformIncidentPage)
	m.HandleFunc("GET /lab/platform-health-report", a.platformHealthPage)
	m.HandleFunc("GET /lab/notification-backlog-report", a.backlogPage)
	m.HandleFunc("GET /lab/delivery-channel-health-report", a.deliveryChannelHealthPage)
	m.HandleFunc("GET /lab/alert-center", a.getAlertCenter)
	m.HandleFunc("GET /lab/alert-center-report", a.alertCenterPage)
	m.HandleFunc("GET /lab/notifications", a.getNotifications)
	m.HandleFunc("POST /lab/notifications/{id}/redrive", a.redriveNotification)
	m.HandleFunc("GET /lab/incidents-report", a.incidentsPage)
	m.HandleFunc("GET /lab/capacity/{id}", a.getCapacity)
	m.HandleFunc("GET /lab/capacity-report/{id}", a.capacityPage)
	m.HandleFunc("GET /lab/performance-report/{id}", a.performancePage)
	m.HandleFunc("GET /lab/application/{id}", a.getApplication)
	m.HandleFunc("GET /lab/change/{id}", a.getChange)
	m.HandleFunc("GET /lab/change-report/{id}", a.changePage)
	m.HandleFunc("GET /lab/application-report/{id}", a.applicationPage)
	m.HandleFunc("GET /lab/reliability/{id}", a.getReliability)
	m.HandleFunc("GET /lab/reports/{id}", a.reportPage)
	m.HandleFunc("GET /lab/unified-diagnostics/{id}", a.getUnifiedDiagnostics)
	m.HandleFunc("GET /lab/unified-diagnostics-export/{id}", a.exportUnifiedDiagnostics)
	m.HandleFunc("GET /lab/diagnostic-hypotheses/{id}", a.getDiagnosticHypotheses)
	m.HandleFunc("GET /lab/ai-governance", a.getAIGovernance)
	m.HandleFunc("GET /lab/ai-governance-report", a.aiGovernancePage)
	m.HandleFunc("POST /lab/ai-policy", a.changeAIPolicy)
	m.HandleFunc("GET /lab/ai-gateway-status", a.getAIGatewayStatus)
	m.HandleFunc("POST /lab/diagnostic-assistant", a.askDiagnosticAssistant)
	m.HandleFunc("GET /lab/diagnostic-assistant", a.diagnosticAssistantPage)
	m.HandleFunc("GET /lab/diagnostic-sessions", a.getDiagnosticSessions)
	m.HandleFunc("POST /lab/diagnostic-sessions", a.openDiagnosticSession)
	m.HandleFunc("GET /lab/diagnostic-sessions/{id}", a.getDiagnosticSession)
	m.HandleFunc("POST /lab/diagnostic-sessions/{id}/transition", a.changeDiagnosticSession)
	m.HandleFunc("GET /lab/diagnostic-sessions-report", a.diagnosticSessionsPage)
	m.HandleFunc("GET /lab/diagnostic-session-report/{id}", a.diagnosticSessionPage)
	m.HandleFunc("POST /lab/diagnostic-sessions/{id}/case", a.attachDiagnosticCase)
	m.HandleFunc("POST /lab/diagnostic-sessions/{id}/operations", a.changeCaseOperations)
	m.HandleFunc("POST /lab/diagnostic-sessions/{id}/responsibility", a.changeCaseResponsibility)
	m.HandleFunc("POST /lab/diagnostic-sessions/{id}/reviewed-close", a.closeReviewedCase)
	m.HandleFunc("GET /lab/diagnostic-sessions/{id}/closure-review", a.getCaseClosurePreflight)
	m.HandleFunc("GET /lab/diagnostic-case-queue", a.getCaseQueue)
	m.HandleFunc("GET /lab/platform-problems", a.getPlatformProblems)
	m.HandleFunc("GET /lab/platform-management", a.getPlatformManagementReport)
	m.HandleFunc("GET /lab/platform-management-report", a.platformManagementPage)
	m.HandleFunc("GET /lab/executive-scorecard", a.getExecutiveReport)
	m.HandleFunc("GET /lab/executive-scorecard-report", a.executivePage)
	m.HandleFunc("GET /lab/endpoint-attention", a.getEndpointAttention)
	m.HandleFunc("GET /lab/endpoint-attention-report", a.endpointAttentionPage)
	m.HandleFunc("GET /lab/endpoint-workbench/{id}", a.getEndpointWorkbench)
	m.HandleFunc("GET /lab/endpoint-workbench-report/{id}", a.endpointWorkbenchPage)
	m.HandleFunc("GET /lab/endpoint-evidence/{id}", a.getEndpointEvidence)
	m.HandleFunc("GET /lab/evidence-campaigns", a.getEvidenceCampaigns)
	m.HandleFunc("GET /lab/evidence-groups", a.getEvidenceGroup)
	m.HandleFunc("POST /lab/evidence-groups", a.openAutomaticEvidenceGroup)
	m.HandleFunc("GET /lab/evidence-campaigns-report", a.evidenceCampaignsPage)
	m.HandleFunc("POST /lab/evidence-campaigns", a.openEvidenceCampaign)
	m.HandleFunc("POST /lab/evidence-campaigns/{id}/transition", a.transitionEvidenceCampaign)
	m.HandleFunc("GET /lab/endpoint-evidence-report/{id}", a.endpointEvidencePage)
	m.HandleFunc("POST /lab/endpoint-evidence/{id}", a.openEndpointEvidence)
	m.HandleFunc("POST /lab/endpoint-evidence/{id}/{request}/transition", a.transitionEndpointEvidence)
	m.HandleFunc("POST /lab/endpoint-evidence/{id}/{request}/retry", a.retryEndpointEvidence)
	m.HandleFunc("GET /lab/platform-objectives", a.getObjectives)
	m.HandleFunc("GET /lab/platform-objectives-report", a.objectivesPage)
	m.HandleFunc("POST /lab/platform-objectives", a.openProblemObjective)
	m.HandleFunc("POST /lab/platform-objectives/{id}/finish", a.finishProblemObjective)
	m.HandleFunc("POST /lab/platform-objectives/{id}/cancel", a.cancelProblemObjective)
	m.HandleFunc("GET /lab/platform-problems-report", a.platformProblemsPage)
	m.HandleFunc("GET /lab/diagnostic-case-queue-report", a.caseQueuePage)
	m.HandleFunc("POST /lab/diagnostic-sessions/{id}/assessment", a.assessDiagnosticCase)
	m.HandleFunc("GET /lab/diagnostic-sessions/{id}/dossier", a.getDiagnosticDossier)
	m.HandleFunc("GET /lab/diagnostic-dossier-report/{id}", a.diagnosticDossierPage)
	m.HandleFunc("GET /lab/endpoint-knowledge/{id}", a.getEndpointKnowledge)
	m.HandleFunc("GET /lab/endpoint-knowledge-report/{id}", a.endpointKnowledgePage)
	m.HandleFunc("GET /lab/hardware-sla", a.getHardwareSLA)
	m.HandleFunc("GET /lab/hardware-sla-report", a.hardwareSLAPage)
	m.HandleFunc("GET /lab/maintenance-tasks", a.getMaintenance)
	m.HandleFunc("GET /lab/maintenance-tasks/{id}", a.getMaintenance)
	m.HandleFunc("GET /lab/maintenance-report", a.maintenancePage)
	m.HandleFunc("GET /lab/maintenance-report/{id}", a.maintenancePage)
	m.HandleFunc("POST /lab/maintenance-tasks/{id}/{task}/workflow", a.changeMaintenance)
	m.HandleFunc("GET /lab/fleet-hardware", a.getFleetHardware)
	m.HandleFunc("GET /lab/fleet-hardware-report", a.fleetHardwarePage)
	m.HandleFunc("GET /lab/fleet-proactive", a.getFleetProactive)
	m.HandleFunc("GET /lab/fleet-proactive-report", a.fleetProactivePage)
	m.HandleFunc("GET /lab/fleet-cluster/{source}/{code}", a.getFleetClusterDetail)
	m.HandleFunc("GET /lab/fleet-cluster-report/{source}/{code}", a.fleetClusterDetailPage)
	m.HandleFunc("GET /lab/fleet-workspace/{source}/{code}", a.getFleetWorkspace)
	m.HandleFunc("POST /lab/fleet-workspace/{source}/{code}", a.changeFleetWorkspace)
	m.HandleFunc("GET /lab/fleet-workspace-report/{source}/{code}", a.fleetWorkspacePage)
	m.HandleFunc("GET /lab/early-warnings/{id}", a.getEarlyWarnings)
	m.HandleFunc("GET /lab/early-warnings-report/{id}", a.earlyWarningPage)
	m.HandleFunc("GET /lab/restart-case-history/{id}", a.getRestartCaseHistory)
	m.HandleFunc("GET /lab/restart-case-history-report/{id}", a.restartCaseHistoryPage)
	m.HandleFunc("GET /lab/unified-diagnostics-report/{id}", a.unifiedDiagnosticsPage)
	m.HandleFunc("GET /lab/assets", func(w http.ResponseWriter, r *http.Request) {
		if a.admin(w, r) {
			jsonOut(w, 200, a.views())
		}
	})
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if a.admin(w, r) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_ = page.Execute(w, a.views())
		}
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		a.serveObservedIngestion(m,w,r)
	})
}
func client(caDir string, cert *tls.Certificate) (*http.Client, error) {
	p, e := pool(caDir, "server-ca.pem")
	if e != nil {
		return nil, e
	}
	tc := &tls.Config{RootCAs: p, MinVersion: tls.VersionTLS13}
	if cert != nil {
		tc.Certificates = []tls.Certificate{*cert}
	}
	return &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{TLSClientConfig: tc}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, nil
}
func post(c *http.Client, url, token string, in, out any, status int) error {
	b, e := json.Marshal(in)
	if e != nil {
		return e
	}
	r, e := http.NewRequest("POST", url, bytes.NewReader(b))
	if e != nil {
		return e
	}
	r.Header.Set("Content-Type", "application/json")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	res, e := c.Do(r)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode != status {
		return fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(out)
}
func enrollment(token string) (Enrollment, ed25519.PrivateKey, error) {
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	_ = pub
	if e != nil {
		return Enrollment{}, nil, e
	}
	der, e := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{}, key)
	if e != nil {
		return Enrollment{}, nil, e
	}
	return Enrollment{string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der})), base64.StdEncoding.EncodeToString(ed25519.Sign(key, proofMessage(token, der)))}, key, nil
}
func enrollAgent(lab, agent string) error {
	if e := os.Mkdir(agent, 0700); e != nil {
		return e
	}
	tok, e := read(lab, "enrollment-token")
	if e != nil {
		return e
	}
	c, e := client(lab, nil)
	if e != nil {
		return e
	}
	in, k, e := enrollment(string(tok))
	if e != nil {
		return e
	}
	kp, e := keyPEM(k)
	if e != nil {
		return e
	}
	if e = write(agent, "agent.key", kp); e != nil {
		return e
	}
	var out Credential
	if e = post(c, origin+"/agent/v1/enroll", string(tok), in, &out, 201); e != nil {
		return e
	}
	if !uuidRE.MatchString(out.DeviceID) {
		return errors.New("invalid device ID")
	}
	if _, e = tls.X509KeyPair([]byte(out.Cert), kp); e != nil {
		return e
	}
	if e = write(agent, "agent.pem", []byte(out.Cert)); e != nil {
		return e
	}
	b, e := read(lab, "server-ca.pem")
	if e != nil {
		return e
	}
	if e = write(agent, "server-ca.pem", b); e != nil {
		return e
	}
	return write(agent, "device-id", []byte(out.DeviceID))
}
func runAgent(dir string, once bool) error {
	c, e := tls.LoadX509KeyPair(filepath.Join(dir, "agent.pem"), filepath.Join(dir, "agent.key"))
	if e != nil {
		return e
	}
	cl, e := client(dir, &c)
	if e != nil {
		return e
	}
	defer cl.CloseIdleConnections()
	id, e := read(dir, "device-id")
	if e != nil {
		return e
	}
	h := Heartbeat{string(id), uuid(), version, []string{"heartbeat"}, 0, 0}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	for {
		var p Presence
		e = post(cl, origin+"/agent/v1/heartbeat", "", h, &p, 200)
		if e != nil {
			if once {
				return e
			}
			log.Print("heartbeat failed: ", e)
		} else {
			log.Print("heartbeat accepted for ", p.DeviceID)
		}
		if once {
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(interval):
		}
	}
}
func main() {
	log.SetFlags(0)
	args := os.Args[1:]
	if len(args) < 2 {
		log.Fatal("usage: eop init LAB | serve LAB | serve-notify LAB RECEIVER | serve-ai LAB PLANNER MODEL | enroll LAB AGENT | heartbeat AGENT | run AGENT | monitor AGENT | collect-reliability AGENT | import-reliability-fixture AGENT XML | collect-application AGENT | import-application-fixture AGENT XML | collect-software AGENT | collect-drivers AGENT | collect-inventory AGENT | collect-storage-health AGENT | collect-thermal-health AGENT | collect-performance AGENT | import-performance-fixture AGENT JSON")
	}
	switch args[0] {
	case "init":
		must(initLab(args[1]))
		fmt.Println("Disposable lab initialized. Read admin-password locally; do not share credentials.")
	case "serve", "serve-notify", "serve-ai":
		if (args[0] == "serve" && len(args) != 2) || (args[0] == "serve-notify" && len(args) != 3) || (args[0] == "serve-ai" && len(args) != 4) {
			log.Fatal("serve LAB | serve-notify LAB http://127.0.0.1:PORT/notifications | serve-ai LAB http://127.0.0.1:PORT/diagnostic-plan MODEL")
		}
		a, t, e := newApp(args[1])
		must(e)
		if args[0]=="serve-ai" {
			a.aiGateway,e=newAIGateway(args[2],args[3]);must(e)
		}
		s := &http.Server{Addr: addr, Handler: a.routes(), TLSConfig: t, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
		if args[0] == "serve-notify" {
			c, err := notificationClient(args[2])
			must(err)
			// Acquire the listening socket before starting server workers.
			listener, err := net.Listen("tcp", addr)
			must(err)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			a.s.health.Expect(selfhealth.SecuritySLA,time.Now())
		go runSecuritySLAWorker(ctx, a.s)
		a.s.health.Expect(selfhealth.HardwareSLA,time.Now())
		go runHardwareSLAWorker(ctx, a.s)
		a.s.health.Expect(selfhealth.Backlog,time.Now())
		go runBacklogWorker(ctx, a.s)
 go runPlatformIncidentWorker(ctx,a.s)
			configureNotificationRecovery(ctx,a.s,c,args[2])
			log.Print("Loopback-only lab with notification worker: ", origin)
			must(s.ServeTLS(listener, "", ""))
			return
		}
		listener, err := net.Listen("tcp", addr)
		must(err)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		a.s.health.Expect(selfhealth.SecuritySLA,time.Now())
		go runSecuritySLAWorker(ctx, a.s)
		a.s.health.Expect(selfhealth.HardwareSLA,time.Now())
		go runHardwareSLAWorker(ctx, a.s)
		a.s.health.Expect(selfhealth.Backlog,time.Now())
		go runBacklogWorker(ctx, a.s)
 go runPlatformIncidentWorker(ctx,a.s)
		log.Print("Loopback-only lab: ", origin)
		must(s.ServeTLS(listener, "", ""))
	case "enroll":
		if len(args) != 3 {
			log.Fatal("enroll LAB AGENT")
		}
		must(enrollAgent(args[1], args[2]))
		fmt.Println("Device enrolled")
	case "v2-security-notify":
		if len(args)!=2 {log.Fatal("v2-security-notify once|loop")}
		must(securityNotifierV2Lab(args[1]))
	case "v2-notify":
		if len(args)!=2 {log.Fatal("v2-notify once|loop")}
		must(notifierV2Lab(args[1]))
	case "v2-evaluate":
		if len(args)!=2 {log.Fatal("v2-evaluate once|loop")}
		must(evaluatorV2Lab(args[1]))
	case "v2-security-evaluate":
		if len(args)!=2 {log.Fatal("v2-security-evaluate once|loop")}
		must(securityEvaluatorLab(args[1]))
	case "v2-advisory-fleet":
		if len(args)!=3 {log.Fatal("v2-advisory-fleet TENANT native|synthetic")}
		must(fleetV2AdvisoryLab(args[1],args[2]))
	case "v2-advisory-publish":
		if len(args)!=4 {log.Fatal("v2-advisory-publish TENANT EXPECTED_REVISION BUNDLE_JSON")}
		must(publishV2AdvisoryLab(args[1],args[2],args[3]))
	case "v2-advisory-stored-review":
		if len(args)!=4 {log.Fatal("v2-advisory-stored-review TENANT DEVICE native|synthetic")}
		must(storedV2AdvisoryLab(args[1],args[2],args[3]))
	case "v2-advisory-review":
		if len(args)!=5 {log.Fatal("v2-advisory-review TENANT DEVICE native|synthetic BUNDLE_JSON")}
		must(advisoryV2Lab(args[1],args[2],args[3],args[4]))
	case "v2-issue-assistant":
		if len(args)!=5 {log.Fatal("v2-issue-assistant DEVICE reliability|security native|synthetic ISSUE")}
		must(issueAssistantV2Lab(args[1],args[2],args[3],args[4]))
	case "v2-diagnostics":
		if len(args)!=4 {log.Fatal("v2-diagnostics TENANT DEVICE native|synthetic")}
		must(diagnosticsV2Lab(args[1],args[2],args[3]))
	case "v2-capture":
		if len(args)!=3 {log.Fatal("v2-capture AGENT heartbeat|performance|system|application|inventory|drivers|software")}
		must(captureV2(args[1],args[2],collectPerformance))
	case "spool-enqueue", "spool-replay":
		must(spoolLab(args))
	case "monitor":
		if len(args) != 2 {
			log.Fatal("monitor AGENT")
		}
		must(monitorAgent(args[1]))
	case "collect-software":
		if len(args) != 2 {
			log.Fatal("collect-software AGENT")
		}
		must(withCollectionLock(args[1], func() error { return submitSoftware(args[1]) }))
	case "collect-drivers":
		if len(args) != 2 {
			log.Fatal("collect-drivers AGENT")
		}
		must(withCollectionLock(args[1], func() error { return submitDrivers(args[1]) }))
	case "collect-thermal-health":
		if len(args)!=2 {log.Fatal("collect-thermal-health AGENT")}
		must(withCollectionLock(args[1],func()error{return submitThermalHealth(args[1])}))
	case "collect-storage-health":
		if len(args)!=2 {log.Fatal("collect-storage-health AGENT")}
		must(withCollectionLock(args[1],func()error{return submitStorageHealth(args[1])}))
	case "collect-inventory":
		if len(args) != 2 {
			log.Fatal("collect-inventory AGENT")
		}
		must(withCollectionLock(args[1], func() error { return submitInventory(args[1]) }))
	case "collect-performance":
		if len(args) != 2 {
			log.Fatal("collect-performance AGENT")
		}
		must(withCollectionLock(args[1], func() error { return submitPerformance(args[1], "") }))
	case "import-performance-fixture":
		if len(args) != 3 {
			log.Fatal("import-performance-fixture AGENT JSON")
		}
		must(withCollectionLock(args[1], func() error { return submitPerformance(args[1], args[2]) }))
	case "collect-application":
		if len(args) != 2 {
			log.Fatal("collect-application AGENT")
		}
		must(withCollectionLock(args[1], func() error { return submitApplication(args[1], "") }))
	case "import-application-fixture":
		if len(args) != 3 {
			log.Fatal("import-application-fixture AGENT XML")
		}
		must(withCollectionLock(args[1], func() error { return submitApplication(args[1], args[2]) }))
	case "collect-reliability":
		if len(args) != 2 {
			log.Fatal("collect-reliability AGENT")
		}
		must(withCollectionLock(args[1], func() error { return submitReliability(args[1], "") }))
	case "import-reliability-fixture":
		if len(args) != 3 {
			log.Fatal("import-reliability-fixture AGENT XML")
		}
		must(withCollectionLock(args[1], func() error { return submitReliability(args[1], args[2]) }))
	case "heartbeat":
		must(withCollectionLock(args[1], func() error { return runAgent(args[1], true) }))
	case "run":
		must(withCollectionLock(args[1], func() error { return runAgent(args[1], false) }))
	default:
		log.Fatal("unknown command")
	}
}

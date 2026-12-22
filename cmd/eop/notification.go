package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const notificationLimit = 256
const notificationAttempts = 5

type Notification struct {
	SecuritySLADueAt *time.Time `json:"security_sla_due_at,omitempty"`
	SecurityCVE string `json:"security_cve,omitempty"`
	SecurityMatched int `json:"security_matched,omitempty"`
	FleetAffected  int       `json:"fleet_affected,omitempty"`
	Rule           string    `json:"rule,omitempty"`
	ID             string    `json:"id"`
	IncidentID     string    `json:"incident_id"`
	DeviceID       string    `json:"device_id"`
	Source         string    `json:"source"`
	Kind           string    `json:"kind"`
	Severity       string    `json:"severity"`
	UsageBP        int       `json:"usage_bp"`
	ForecastStatus string    `json:"forecast_status"`
	EvidenceAt     time.Time `json:"evidence_at"`
	CreatedAt      time.Time `json:"created_at"`
	Status         string    `json:"status"`
	Attempts       int       `json:"attempts"`
	NextAttempt    time.Time `json:"next_attempt"`
	LastResult     string    `json:"last_result,omitempty"`
}

// Called under store mutex, before the same commit as incident transition.
// Never evict unsent or failed notifications. Delivered entries may be pruned.
func queueIncidentTransition(n *State, before, after Device, now time.Time) error {
	var v *CapacityIncident
	var kind string
	old, cur := before.CapacityIncident, after.CapacityIncident
	switch {
	case old == nil && cur != nil:
		v, kind = cur, "opened"
	case old != nil && cur != nil && old.ID == cur.ID && old.Severity == "warning" && cur.Severity == "high":
		v, kind = cur, "severity_increased"
	case old != nil && cur == nil && len(after.CapacityIncidentHistory) > 0:
		last := after.CapacityIncidentHistory[len(after.CapacityIncidentHistory)-1]
		if last.ID == old.ID && last.Status == "warning_cleared" {
			v, kind = &last, "warning_cleared"
		}
	}
	if v == nil {
		return nil
	}
	return appendNotification(n, Notification{ID: v.ID + ":" + kind, IncidentID: v.ID, DeviceID: v.DeviceID, Source: v.Source, Kind: kind, Severity: v.Severity, UsageBP: v.LastUsageBP, ForecastStatus: v.LastStatus, EvidenceAt: v.LastEvidenceAt, CreatedAt: now, Status: "pending", NextAttempt: now})
}

// A replay may have a new enqueue time, but it cannot change the event
// represented by a retained idempotency key. Keep original delivery metadata.
func sameNotificationEvent(a, b Notification) bool {
	if (a.SecuritySLADueAt == nil) != (b.SecuritySLADueAt == nil) {
		return false
	}
	if a.SecuritySLADueAt != nil && !a.SecuritySLADueAt.Equal(*b.SecuritySLADueAt) {
		return false
	}
	return a.ID == b.ID && a.IncidentID == b.IncidentID && a.DeviceID == b.DeviceID &&
		a.Source == b.Source && a.Kind == b.Kind && a.Severity == b.Severity &&
		a.UsageBP == b.UsageBP && a.ForecastStatus == b.ForecastStatus && a.EvidenceAt.Equal(b.EvidenceAt) &&
		a.Rule == b.Rule && a.SecurityCVE == b.SecurityCVE && a.SecurityMatched == b.SecurityMatched &&
		a.FleetAffected == b.FleetAffected
}

func appendNotification(n *State, item Notification) error {
	// Reject invalid new events before deduplication, pruning or incident commit.
	if !notificationPayloadValid(item) || item.Status != "pending" || item.Attempts != 0 || item.LastResult != "" || !item.NextAttempt.Equal(item.CreatedAt) {
		return errors.New("invalid new notification")
	}
	q := append([]Notification(nil), n.Notifications...)
	for _, old := range q {
		if old.ID == item.ID {
			if !sameNotificationEvent(old, item) {
				return errors.New("notification identity conflict")
			}
			return nil
		}
	}
	if len(q) >= notificationLimit {
		remove := -1
		for i, old := range q {
			if old.Status == "delivered" {
				remove = i
				break
			}
		}
		if remove < 0 {
			return errors.New("notification outbox full")
		}
		q = append(q[:remove], q[remove+1:]...)
	}
	n.Notifications = append(q, item)
	return nil
}

// Only explicit loopback HTTP receiver, no proxy, redirect, DNS, or arbitrary URL.
func notificationClient(raw string) (*http.Client, error) {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Path != "/notifications" || u.RawPath != "" {
		return nil, errors.New("receiver must be http://127.0.0.1:PORT/notifications")
	}
	p, e := strconv.Atoi(u.Port())
	if e != nil || p < 1024 || p > 65535 {
		return nil, errors.New("invalid lab port")
	}
	return &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{Proxy: nil, DialContext: (&net.Dialer{Timeout: 2 * time.Second}).DialContext, DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, nil
}

type notificationResult struct {
	accepted, retry bool
	label           string
}

func sendNotification(ctx context.Context, c *http.Client, target string, n Notification) notificationResult {
	if !notificationPayloadValid(n) {
		return notificationResult{label: "invalid_payload"}
	}
	// Do not send queue bookkeeping, passwords, raw logs or other device data.
	payload := struct {
		ID             string    `json:"notification_id"`
		IncidentID     string    `json:"incident_id"`
		DeviceID       string    `json:"device_id"`
		Source         string    `json:"source"`
		Kind           string    `json:"kind"`
		Severity       string    `json:"severity"`
		UsageBP        int       `json:"usage_bp"`
		ForecastStatus string    `json:"forecast_status"`
		EvidenceAt     time.Time `json:"evidence_at"`
		CreatedAt      time.Time `json:"created_at"`
		Limitation     string    `json:"limitation"`
	}{n.ID, n.IncidentID, n.DeviceID, n.Source, n.Kind, n.Severity, n.UsageBP, n.ForecastStatus, n.EvidenceAt, n.CreatedAt, "Lab capacity warning only; warning cleared does not verify a fix."}
	var body any = payload
	if n.Rule == securitySLARule {
		body = map[string]any{"notification_id": n.ID, "incident_id": n.IncidentID, "scope": "security_sla", "source": n.Source, "kind": n.Kind, "severity": n.Severity, "rule": n.Rule, "cve_id": n.SecurityCVE, "due_at": n.SecuritySLADueAt, "created_at": n.CreatedAt, "limitation": "Historical workflow deadline breach, not a current vulnerability determination. Check current incident status."}
	} else if n.Rule == securityIncidentRule {
		body = map[string]any{"notification_id": n.ID, "incident_id": n.IncidentID, "scope": "security_review", "source": n.Source, "kind": n.Kind, "severity": n.Severity, "rule": n.Rule, "cve_id": n.SecurityCVE, "devices_with_potential_match": n.SecurityMatched, "evidence_at": n.EvidenceAt, "created_at": n.CreatedAt, "limitation": "Potential exact advisory match; vulnerability and exploitability not verified."}
	} else if n.Rule == fleetIncidentRule {
		body = map[string]any{"notification_id": n.ID, "incident_id": n.IncidentID, "scope": "fleet", "source": n.Source, "kind": n.Kind, "severity": n.Severity, "rule": n.Rule, "affected_devices": n.FleetAffected, "evidence_at": n.EvidenceAt, "created_at": n.CreatedAt, "limitation": "Common observed crash signature; root cause unknown. Review authorized fleet incident report."}
	} else if n.Rule != "" {
		body = map[string]any{"notification_id": n.ID, "incident_id": n.IncidentID, "device_id": n.DeviceID, "source": n.Source, "kind": n.Kind, "severity": n.Severity, "rule": n.Rule, "evidence_at": n.EvidenceAt, "created_at": n.CreatedAt, "limitation": "Repeated diagnostic markers; root cause unknown. Review authorized diagnostic incident report."}
	}
	b, e := json.Marshal(body)
	if e != nil {
		return notificationResult{label: "encode_error"}
	}
	req, e := http.NewRequestWithContext(ctx, "POST", target, bytes.NewReader(b))
	if e != nil {
		return notificationResult{label: "request_error"}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", n.ID)
	resp, e := c.Do(req)
	if e != nil {
		return notificationResult{retry: true, label: "transport_error"}
	}
	resp.Body.Close()
	code := resp.StatusCode
	label := "http_" + strconv.Itoa(code)
	return notificationResult{accepted: code >= 200 && code < 300, retry: code == 408 || code == 429 || code >= 500, label: label}
}

// Validate delivery bookkeeping, not the domain-specific notification payload.
func validateNotificationDeliveryQueue(q []Notification) error {
	if len(q) > notificationLimit {
		return errors.New("invalid notification queue size")
	}
	seen := make(map[string]bool, len(q))
	for _, n := range q {
		if n.ID == "" || seen[n.ID] || n.IncidentID == "" {
			return errors.New("invalid notification identity")
		}
		seen[n.ID] = true
		switch n.Status {
		case "pending":
			if n.Attempts < 0 || n.Attempts >= notificationAttempts || n.NextAttempt.IsZero() {
				return errors.New("invalid pending notification retry state")
			}
		case "delivered", "failed":
			// Terminal entries are never dispatched.
		default:
			return errors.New("invalid notification status")
		}
	}
	return nil
}

// One worker per serving process; server directory must have one writer.
// An accepted HTTP request followed by process failure before commit can replay.
func deliverOne(ctx context.Context, s *store, c *http.Client, target string, now time.Time) (bool, error) {
	s.mu.Lock()
	// Fail closed before dispatch: a malformed retained queue can bypass ordering
	// or the retry limit. Keep the records intact for authorized review.
	if err := validateNotificationDeliveryQueue(s.s.Notifications); err != nil {
		s.mu.Unlock()
		return false, err
	}
	var selected *Notification
	for _, n := range s.s.Notifications {
		if n.Status == "pending" && !n.NextAttempt.After(now) {
			// Preserve order per incident while a preceding notification is pending.
			blocked := false
			for _, earlier := range s.s.Notifications {
				if earlier.ID == n.ID {
					break
				}
				if earlier.IncidentID == n.IncidentID && earlier.Status == "pending" {
					blocked = true
					break
				}
			}
			if !blocked {
				v := n
				selected = &v
				break
			}
		}
	}
	s.mu.Unlock()
	if selected == nil {
		return false, nil
	}
	result := sendNotification(ctx, c, target, *selected)
	s.mu.Lock()
	defer s.mu.Unlock()
	next := clone(s.s)
	next.Notifications = append([]Notification(nil), s.s.Notifications...)
	for i, n := range next.Notifications {
		if n.ID != selected.ID {
			continue
		}
		if n.Status != "pending" || n.Attempts != selected.Attempts {
			return true, errors.New("notification changed concurrently")
		}
		n.Attempts++
		n.LastResult = result.label
		if result.accepted {
			n.Status = "delivered"
			n.NextAttempt = time.Time{}
		} else if !result.retry || n.Attempts >= notificationAttempts {
			n.Status = "failed"
			n.NextAttempt = time.Time{}
		} else {
			n.NextAttempt = now.Add(time.Duration(1<<uint(n.Attempts-1)) * 5 * time.Second)
		}
		next.Notifications[i] = n
		return true, s.save(next)
	}
	return true, errors.New("notification missing")
}
func (a *app) getNotifications(w http.ResponseWriter, r *http.Request) {
	if !a.admin(w, r) {
		return
	}
	a.s.mu.Lock()
	defer a.s.mu.Unlock()
	q := append([]Notification{}, a.s.s.Notifications...)
	jsonOut(w, 200, q)
}

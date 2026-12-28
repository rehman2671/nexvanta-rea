package main

import (
	"bytes"
	"context"
	"eop.local/s1lab/internal/deliveryaudit"
	"eop.local/s1lab/internal/channelhealth"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const notificationLimit = 256
const notificationAttempts = deliveryaudit.MaxAttempts

type Notification struct {
 CaseSLADueAt *time.Time `json:"case_sla_due_at,omitempty"`
 PlatformPreventiveDueAt *time.Time `json:"platform_preventive_due_at,omitempty"`
	DeliveryAudit deliveryaudit.Audit `json:"delivery_audit"`
	HardwareSLADueAt *time.Time `json:"hardware_sla_due_at,omitempty"`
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

func appendNotification(n *State, item Notification) error {
	if !notificationPayloadValid(item) || item.Status != "pending" || item.Attempts != 0 || item.LastResult != "" ||
		!item.NextAttempt.Equal(item.CreatedAt) || item.DeliveryAudit.Revision != 0 || item.DeliveryAudit.Redrives != 0 || len(item.DeliveryAudit.History) != 0 {
		return errors.New("invalid new notification")
	}
	if len(n.DeliveryArchive.Records)>deliveryaudit.ArchiveLimit {return errors.New("delivery archive exceeds limit")}
	for _,old:=range n.DeliveryArchive.Records {if old.ID==item.ID{return errors.New("notification identity retained in archive")}}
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
		archive,e:=n.DeliveryArchive.Add(projectDeliveryRecord(q[remove]),item.CreatedAt)
		if e!=nil{return e}
		n.DeliveryArchive=archive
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
	channelOutcome  channelhealth.Outcome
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
	if n.Rule == caseSLARule {
  body=map[string]any{"notification_id":n.ID,"incident_id":n.IncidentID,"scope":"diagnostic_case_sla","source":n.Source,"kind":n.Kind,"severity":n.Severity,"rule":n.Rule,"due_at":n.CaseSLADueAt,"created_at":n.CreatedAt,"limitation":"Historical investigation deadline observation. Review current case status; not proof of fault, repair or human acknowledgment."}
 } else if n.Rule == platformPreventiveRule {
  body=map[string]any{"notification_id":n.ID,"incident_id":n.IncidentID,"scope":"platform_preventive","source":n.Source,"kind":n.Kind,"severity":n.Severity,"rule":n.Rule,"due_at":n.PlatformPreventiveDueAt,"created_at":n.CreatedAt,"limitation":"Historical preventive maintenance deadline breach. Review current task status; not proof of fault or repair."}
 } else if n.Rule == securitySLARule {
		body = map[string]any{"notification_id": n.ID, "incident_id": n.IncidentID, "scope": "security_sla", "source": n.Source, "kind": n.Kind, "severity": n.Severity, "rule": n.Rule, "cve_id": n.SecurityCVE, "due_at": n.SecuritySLADueAt, "created_at": n.CreatedAt, "limitation": "Historical workflow deadline breach, not a current vulnerability determination. Check current incident status."}
	} else if n.Rule == securityIncidentRule {
		body = map[string]any{"notification_id": n.ID, "incident_id": n.IncidentID, "scope": "security_review", "source": n.Source, "kind": n.Kind, "severity": n.Severity, "rule": n.Rule, "cve_id": n.SecurityCVE, "devices_with_potential_match": n.SecurityMatched, "evidence_at": n.EvidenceAt, "created_at": n.CreatedAt, "limitation": "Potential exact advisory match; vulnerability and exploitability not verified."}
	} else if n.Rule == fleetIncidentRule {
		body = map[string]any{"notification_id": n.ID, "incident_id": n.IncidentID, "scope": "fleet", "source": n.Source, "kind": n.Kind, "severity": n.Severity, "rule": n.Rule, "affected_devices": n.FleetAffected, "evidence_at": n.EvidenceAt, "created_at": n.CreatedAt, "limitation": "Common observed crash signature; root cause unknown. Review authorized fleet incident report."}
	} else if isHardwareOpeningRule(n.Rule) && isHardwareSLAMilestone(n.Kind) {
		body = map[string]any{"notification_id":n.ID,"incident_id":n.IncidentID,"maintenance_task_id":n.IncidentID,"device_id":n.DeviceID,"scope":"hardware_sla","source":n.Source,"kind":n.Kind,"severity":n.Severity,"rule":n.Rule,"due_at":n.HardwareSLADueAt,"created_at":n.CreatedAt,"limitation":"Historical investigation workflow deadline breach, not a current hardware fault. Review current task status."}
	} else if isHardwareOpeningRule(n.Rule) {
		body = map[string]any{"notification_id":n.ID,"incident_id":n.IncidentID,"maintenance_task_id":n.IncidentID,"device_id":n.DeviceID,"scope":"hardware_investigation","source":n.Source,"kind":n.Kind,"severity":n.Severity,"rule":n.Rule,"evidence_at":n.EvidenceAt,"created_at":n.CreatedAt,"limitation":"Historical correlated hardware investigation proposal; not a confirmed fault or prediction. Review current authorized maintenance evidence."}
	} else if n.Rule != "" {
		body = map[string]any{"notification_id": n.ID, "incident_id": n.IncidentID, "device_id": n.DeviceID, "source": n.Source, "kind": n.Kind, "severity": n.Severity, "rule": n.Rule, "evidence_at": n.EvidenceAt, "created_at": n.CreatedAt, "limitation": "Repeated diagnostic markers; root cause unknown. Review authorized diagnostic incident report."}
	}
	b, e := json.Marshal(body)
	if e != nil {
		return notificationResult{label: "encode_error", channelOutcome: channelhealth.NotSent}
	}
	req, e := http.NewRequestWithContext(ctx, "POST", target, bytes.NewReader(b))
	if e != nil {
		return notificationResult{label: "request_error", channelOutcome: channelhealth.NotSent}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", n.ID)
	resp, e := c.Do(req)
	if e != nil {
		return notificationResult{retry: true, label: "transport_error", channelOutcome: channelhealth.Unavailable}
	}
	resp.Body.Close()
	code := resp.StatusCode
	label := "http_" + strconv.Itoa(code)
	outcome := channelhealth.Rejected
	if code >= 200 && code < 300 {
		outcome = channelhealth.Accepted
	} else if code == 408 || code == 429 || code >= 500 {
		outcome = channelhealth.Unavailable
	}
	return notificationResult{accepted: outcome == channelhealth.Accepted, retry: code == 408 || code == 429 || code >= 500, label: label, channelOutcome: outcome}
}

// One worker per serving process; server directory must have one writer.
// An accepted HTTP request followed by process failure before commit can replay.
func deliverOne(ctx context.Context, s *store, c *http.Client, target string, now time.Time) (bool, error) {
	s.mu.Lock()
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
				if !deliveryaudit.CanAttempt(n.DeliveryAudit, n.Attempts, now) {
					s.mu.Unlock()
					return false, errors.New("invalid delivery audit; worker stopped")
				}
				v := n
				selected = &v
				break
			}
		}
	}
	if selected == nil {
		s.mu.Unlock()
		return false, nil
	}
	if !notificationPayloadValid(*selected) {
		s.mu.Unlock()
		return false, errors.New("invalid notification payload; worker stopped")
	}

	// Persist a single channel-wide lease before network I/O. A second worker
	// cannot dispatch while this lease is active; an expired lease is recoverable.
	next := clone(s.s)
	receiverKey := digest([]byte(target))
	if next.DeliveryChannel.ReceiverKey != receiverKey && !next.DeliveryChannel.InFlightUntil.IsZero() && now.Before(next.DeliveryChannel.InFlightUntil) {
		s.mu.Unlock()
		return false, nil
	}
	boundChannel, err := channelhealth.Bind(next.DeliveryChannel, receiverKey)
	if err != nil {
		s.mu.Unlock()
		return false, err
	}
	channel, attempt, allowed, err := channelhealth.Begin(boundChannel, selected.ID, now)
	if err != nil {
		s.mu.Unlock()
		return false, err
	}
	if !allowed {
		s.mu.Unlock()
		return false, nil
	}
	next.DeliveryChannel = channel
	next.DeliveryChannelHistory, err = channelhealth.BindHistory(next.DeliveryChannelHistory, receiverKey, now)
	if err != nil { s.mu.Unlock(); return false, err }
	if err = s.save(next); err != nil {
		s.mu.Unlock()
		return false, err
	}
	s.mu.Unlock()

	result := sendNotification(ctx, c, target, *selected)

	s.mu.Lock()
	defer s.mu.Unlock()
	next = clone(s.s)
	next.Notifications = append([]Notification(nil), s.s.Notifications...)
	if next.DeliveryChannel.ReceiverKey != receiverKey { return true, errors.New("notification receiver changed") }
	channel, err = channelhealth.Complete(next.DeliveryChannel, attempt, result.channelOutcome, now)
	if err != nil {
		return true, err
	}
	next.DeliveryChannel = channel
	next.DeliveryChannelHistory, err = channelhealth.Observe(next.DeliveryChannelHistory, receiverKey, selected.IncidentID, result.channelOutcome, channel.Circuit, now)
	if err != nil { return true, err }
	for i, n := range next.Notifications {
		if n.ID != selected.ID {
			continue
		}
		if n.Status != "pending" || n.Attempts != selected.Attempts || n.DeliveryAudit.Revision != selected.DeliveryAudit.Revision {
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
		audit, e := deliveryaudit.RecordAttempt(n.DeliveryAudit, selected.Attempts, n.Status, result.label, now)
		if e != nil {
			return true, e
		}
		n.DeliveryAudit = audit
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

package main

import "time"

const recoveryWindow = 30 * time.Minute
const recoveryGap = 10 * time.Minute
const recoveryFresh = 2 * time.Minute
const recoveryMinSamples = 7

// Observation is a bounded summary, not proof of log continuity, workload or fix.
// A recurrence latches until an operator records another corrective action.
type RecoveryObservation struct {
	ActionRevision int               `json:"action_revision"`
	ActionAt       time.Time         `json:"action_at"`
	Status         string            `json:"status"`
	FirstAt        time.Time         `json:"first_at"`
	LastAt         time.Time         `json:"last_at"`
	FirstReceived  time.Time         `json:"first_received"`
	LastReceived   time.Time         `json:"last_received"`
	Samples        int               `json:"samples"`
	Recurrence     *ReliabilityEvent `json:"recurrence,omitempty"`
}

func recoverySnapshot(d Device, rule string) (ReliabilitySnapshot, time.Time, bool) {
	switch rule {
	case "REL-002":
		if d.Reliability != nil {
			return d.Reliability.Snapshot, d.Reliability.ReceivedAt, true
		}
	case "REL-003":
		if d.Application != nil {
			return ReliabilitySnapshot(d.Application.Snapshot), d.Application.ReceivedAt, true
		}
	}
	return ReliabilitySnapshot{}, time.Time{}, false
}

func postActionFailure(rule string, e ReliabilityEvent) bool {
	if rule == "REL-002" {
		k := eventKind(e.Provider, e.EventID)
		return k == "unclean_marker" || k == "unclean_shutdown_marker" || k == "bugcheck_marker"
	}
	// Aggregate application incident: any selected crash/hang/WER blocks a quiet-window claim.
	return rule == "REL-003" && applicationKind(e.Provider, e.EventID) != ""
}

func recoveryEvidenceValid(rule string, s ReliabilitySnapshot) bool {
	if !uuidRE.MatchString(s.DeviceID) || s.CollectedAt.IsZero() || len(s.Events) >= eventLimit {
		return false
	}
	if len(s.Events) == 0 {
		if rule == "REL-002" { return s.Source == sourceWindows || s.Source == sourceFixture }
		if rule == "REL-003" { return s.Source == sourceApplication || s.Source == sourceFixture }
		return false
	}
	if rule == "REL-002" { return reliabilityEvidenceValid(s) }
	if rule == "REL-003" { return applicationEvidenceValid(ApplicationSnapshot(s)) }
	return false
}

func observeRecovery(v DiagnosticIncident, d Device, now time.Time) DiagnosticIncident {
	if v.Status != "awaiting_verification" || v.Recovery == nil {
		return v
	}
	q := *v.Recovery
	if q.Status == "recurrence_observed" {
		return v
	}
	s, received, ok := recoverySnapshot(d, v.Rule)
	if !ok || !received.After(q.LastReceived) {
		return v
	}
	reset := func(status string) {
		q.Status = status
		q.Recurrence = nil
		q.FirstAt = time.Time{}
		q.LastAt = time.Time{}
		q.FirstReceived = time.Time{}
		q.Samples = 0
	}
	prevReceived := q.LastReceived
	q.LastReceived = received
	validSnapshot := recoveryEvidenceValid(v.Rule, s)
	if d.Disabled || s.DeviceID != d.ID || !validSnapshot || s.Source != v.Source || !s.CollectedAt.After(q.ActionAt) || !received.After(q.ActionAt) || received.After(now) || s.CollectedAt.After(received) || received.Sub(s.CollectedAt) > recoveryFresh || now.Sub(received) > recoveryFresh {
		reset("insufficient_evidence")
	} else {
		// A recurrence must be a distinct, strictly post-action record. Reused
		// opening IDs and records exactly on the action boundary are not proof.
		used := map[uint64]bool{}
		for _, evidence := range v.Evidence {
			if evidence.RecordID != 0 { used[evidence.RecordID] = true }
		}
		boundaryMarker, reusedMarker := false, false
		for _, e := range s.Events {
			if !postActionFailure(v.Rule, e) { continue }
			if e.At.Equal(q.ActionAt) {
				boundaryMarker = true
				continue
			}
			if !e.At.After(q.ActionAt) { continue }
			if used[e.RecordID] {
				reusedMarker = true
				continue
			}
			reset("recurrence_observed")
			x := e
			q.Recurrence = &x
			break
		}
		if q.Status != "recurrence_observed" && (boundaryMarker || reusedMarker) {
			reset("insufficient_evidence")
		}
		if q.Status != "recurrence_observed" && q.Status != "insufficient_evidence" {
			invalid := s.Truncated || len(s.Events) >= eventLimit
			for _, e := range s.Events {
				if e.At.After(s.CollectedAt) {
					invalid = true
				}
			}
			if invalid {
				reset("insufficient_evidence")
			} else {
				if !s.CollectedAt.After(q.LastAt) || s.CollectedAt.Sub(q.LastAt) > recoveryGap || received.Sub(prevReceived) > recoveryGap {
					reset("observing")
				}
				if q.Samples == 0 {
					q.FirstAt = s.CollectedAt
					q.FirstReceived = received
				}
				q.LastAt = s.CollectedAt
				if q.Samples < recoveryMinSamples {
					q.Samples++
				}
				q.Status = "observing"
				if q.Samples >= recoveryMinSamples && q.LastAt.Sub(q.FirstAt) >= recoveryWindow && received.Sub(q.FirstReceived) >= recoveryWindow {
					q.Status = "quiet_window_observed"
				}
			}
		}
	}
	v.Recovery = &q
	return v
}

func updateRecovery(d *Device, stream string, now time.Time) {
	rule := "REL-002"
	if stream == "application" {
		rule = "REL-003"
	}
	episodes := append([]DiagnosticIncident(nil), d.DiagnosticIncidents...)
	for i, v := range episodes {
		if v.Rule == rule {
			episodes[i] = observeRecovery(v, *d, now)
		}
	}
	d.DiagnosticIncidents = episodes
}

func recoveryView(v DiagnosticIncident, d Device, now time.Time) string {
	if v.Recovery == nil {
		return "not_started"
	}
	if v.Status != "awaiting_verification" {
		return "inactive"
	}
	if v.Recovery.Status == "recurrence_observed" {
		return "recurrence_observed"
	}
	if d.Disabled {
		return "device_disabled"
	}
	if v.Recovery.LastReceived.IsZero() {
		return "awaiting_observations"
	}
	if now.Before(v.Recovery.LastReceived) || now.Sub(v.Recovery.LastReceived) > recoveryGap {
		return "stale_observations"
	}
	return v.Recovery.Status
}

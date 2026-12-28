package main

import (
	"testing"
	"time"
)

func TestRecoveryEvidenceBoundary(t *testing.T) {
	action := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	id := "00000000-0000-4000-8000-000000000001"
	marker := func(record uint64, at time.Time) ReliabilityEvent {
		return ReliabilityEvent{Provider: "Microsoft-Windows-Kernel-Power", EventID: 41, RecordID: record, At: at}
	}
	v := DiagnosticIncident{ID: "00000000-0000-4000-8000-000000000002", DeviceID: id, Rule: "REL-002", Channel: "System", Source: sourceFixture, Status: "open", OpenedAt: action.Add(-time.Hour), Evidence: []ReliabilityEvent{marker(1, action.Add(-time.Hour))}}
	for i, name := range []string{"acknowledge", "investigate", "record_action"} {
		next, status := transitionLifecycle(v, LifecycleRequest{ExpectedRevision: v.Revision, Action: name, Note: "synthetic review"}, action.Add(time.Duration(i-2)*time.Minute))
		if status != 200 {
			t.Fatal(status)
		}
		v = next
	}
	for _, tc := range []struct {
		name           string
		events         []ReliabilityEvent
		want, decision string
		record         uint64
	}{
		{"equal action time", []ReliabilityEvent{marker(2, action)}, "insufficient_evidence", "resolve_observation_gaps", 0},
		{"reused opening ID", []ReliabilityEvent{marker(1, action.Add(time.Second))}, "insufficient_evidence", "resolve_observation_gaps", 0},
		{"zero ID", []ReliabilityEvent{marker(0, action.Add(time.Second))}, "insufficient_evidence", "resolve_observation_gaps", 0},
		{"older marker", []ReliabilityEvent{marker(1, action.Add(-time.Second))}, "observing", "continue_observation", 0},
		{"valid marker", []ReliabilityEvent{marker(2, action.Add(time.Second))}, "selected_failure_observed", "review_subsequent_failure", 2},
		{"boundary before valid marker", []ReliabilityEvent{marker(2, action), marker(3, action.Add(time.Second))}, "selected_failure_observed", "review_subsequent_failure", 3},
		{"reused ID before valid marker", []ReliabilityEvent{marker(1, action.Add(time.Second)), marker(3, action.Add(2*time.Second))}, "selected_failure_observed", "review_subsequent_failure", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := action.Add(5 * time.Minute)
			d := Device{ID: id, Reliability: &StoredReliability{Snapshot: ReliabilitySnapshot{DeviceID: id, Source: sourceFixture, CollectedAt: now, Events: tc.events}, ReceivedAt: now}}
			observed := observeRecovery(v, d, now)
			row, ok := restartProgressItem(id, observed, now)
			if !ok || row.Recovery.Status != tc.want || row.Decision.Code != tc.decision || row.Recovery.RecurrenceRecord != tc.record || row.Decision.RecurrenceRecord != tc.record || row.Recovery.Verified {
				t.Fatal(observed.Recovery, row)
			}
			if tc.want == "insufficient_evidence" && (observed.Recovery.Recurrence != nil || observed.Recovery.Samples != 0) {
				t.Fatal(observed.Recovery)
			}
			if tc.record != 0 && observed.Recovery.Status != "recurrence_observed" {
				t.Fatal(observed.Recovery)
			}
			if v.Recovery.Status != "awaiting_observations" || v.Recovery.Samples != 0 {
				t.Fatal("mutated input")
			}
		})
	}
}

func TestRecoveryBoundaryApplication(t *testing.T) {
	action := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	marker := func(record uint64, at time.Time) ReliabilityEvent {
		return ReliabilityEvent{Provider: "Application Error", EventID: 1000, RecordID: record, At: at}
	}
	v := DiagnosticIncident{Rule: "REL-003", Source: sourceFixture, Status: "awaiting_verification", Evidence: []ReliabilityEvent{marker(1, action.Add(-time.Hour))}, Recovery: &RecoveryObservation{ActionRevision: 1, ActionAt: action, Status: "awaiting_observations"}}
	now := action.Add(5 * time.Minute)
	id := "00000000-0000-4000-8000-000000000003"
	for _, tc := range []struct {
		events []ReliabilityEvent
		want   string
	}{
		{[]ReliabilityEvent{marker(2, action)}, "insufficient_evidence"},
		{[]ReliabilityEvent{marker(1, action.Add(time.Second))}, "insufficient_evidence"},
		{[]ReliabilityEvent{marker(2, action), marker(3, action.Add(time.Second))}, "recurrence_observed"},
	} {
		d := Device{ID: id, Application: &StoredApplication{Snapshot: ApplicationSnapshot(ReliabilitySnapshot{DeviceID: id, Source: sourceFixture, CollectedAt: now, Events: tc.events}), ReceivedAt: now}}
		got := observeRecovery(v, d, now)
		if got.Recovery.Status != tc.want {
			t.Fatal(got.Recovery)
		}
	}
}

func TestRecoveryBoundaryResetsQuietWindow(t *testing.T) {
	action := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	v := DiagnosticIncident{Rule: "REL-002", Source: sourceFixture, Status: "awaiting_verification", Recovery: &RecoveryObservation{ActionRevision: 1, ActionAt: action, Status: "awaiting_observations"}}
	id := "00000000-0000-4000-8000-000000000004"
	observe := func(v DiagnosticIncident, at time.Time, events []ReliabilityEvent) DiagnosticIncident {
		d := Device{ID: id, Reliability: &StoredReliability{Snapshot: ReliabilitySnapshot{DeviceID: id, Source: sourceFixture, CollectedAt: at, Events: events}, ReceivedAt: at}}
		return observeRecovery(v, d, at)
	}
	for i := 1; i <= recoveryMinSamples; i++ {
		v = observe(v, action.Add(time.Duration(i)*5*time.Minute), nil)
	}
	if v.Recovery.Status != "quiet_window_observed" {
		t.Fatal(v.Recovery)
	}
	v = observe(v, action.Add(40*time.Minute), []ReliabilityEvent{{Provider: "Microsoft-Windows-Kernel-Power", EventID: 41, RecordID: 7, At: action}})
	if v.Recovery.Status != "insufficient_evidence" || v.Recovery.Samples != 0 || v.Recovery.Recurrence != nil {
		t.Fatal(v.Recovery)
	}
	v = observe(v, action.Add(45*time.Minute), nil)
	if v.Recovery.Status != "observing" || v.Recovery.Samples != 1 || v.Status != "awaiting_verification" {
		t.Fatal(v)
	}
}

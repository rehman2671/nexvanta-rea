package main

import (
	"sort"
	"time"
)

const correlationVersion = "boot-correlation-lab.1"

type BootCandidate struct {
	At               time.Time `json:"at"`
	BootRecords      []uint64  `json:"boot_records"`
	UncleanRecords   []uint64  `json:"unclean_records"`
	BugcheckRecords  []uint64  `json:"bugcheck_records"`
	InitiatedRecords []uint64  `json:"initiated_records"`
	Classification   string    `json:"classification"`
}

type DiagnosticHypothesis struct {
	Finding    string   `json:"finding"`
	Confidence string   `json:"confidence"`
	Evidence   []uint64 `json:"evidence_record_ids"`
	Limitation string   `json:"limitation"`
}

type BootCorrelation struct {
	Version         string                 `json:"version"`
	Status          string                 `json:"status"`
	Candidates      []BootCandidate        `json:"boot_candidates"`
	Unassigned      []uint64               `json:"unassigned_records"`
	Unexpected24h   int                    `json:"unexpected_candidates_24h"`
	RepeatedPattern bool                   `json:"repeated_pattern"`
	Hypotheses      []DiagnosticHypothesis `json:"hypotheses"`
	Limitation      string                 `json:"limitation"`
}

func correlationEvidenceValid(events []ReliabilityEvent, collected time.Time) bool {
	if collected.IsZero() {
		return false
	}
	seen := map[uint64]bool{}
	for _, e := range events {
		k := eventKind(e.Provider, e.EventID)
		if k == "" {
			continue
		}
		if e.RecordID == 0 || e.At.IsZero() || seen[e.RecordID] {
			return false
		}
		seen[e.RecordID] = true
		// A future boot anchor or update marker invalidates the snapshot. Future
		// failure markers remain explicitly unassigned rather than being linked.
		if (k == "boot_marker" || k == "update_marker") && e.At.After(collected) {
			return false
		}
	}
	return true
}

// All results are candidate associations, not an authoritative OS boot-session ID.
// Multiple boot anchors close together are retained as an ambiguous cluster.
// A marker with multiple plausible anchors is never assigned arbitrarily.
func correlateBoots(events []ReliabilityEvent, collected, now time.Time, truncated bool) BootCorrelation {
	c := BootCorrelation{Version: correlationVersion, Status: "no_boot_anchors", Candidates: []BootCandidate{}, Unassigned: []uint64{}, Hypotheses: []DiagnosticHypothesis{}, Limitation: "Time-window associations only; boot identity, log continuity and root cause are not established. Missing records are not evidence of health."}
	if !correlationEvidenceValid(events, collected) {
		c.Status = "invalid_event_evidence"
		return c
	}
	ev := append([]ReliabilityEvent(nil), events...)
	sort.Slice(ev, func(i, j int) bool {
		if ev[i].At.Equal(ev[j].At) {
			return ev[i].RecordID < ev[j].RecordID
		}
		return ev[i].At.Before(ev[j].At)
	})
	var lastBoot time.Time
	for _, e := range ev {
		if eventKind(e.Provider, e.EventID) != "boot_marker" || e.At.After(collected) {
			continue
		}
		if len(c.Candidates) > 0 && e.At.Sub(lastBoot) <= 2*time.Minute {
			b := &c.Candidates[len(c.Candidates)-1]
			b.BootRecords = append(b.BootRecords, e.RecordID)
		} else {
			c.Candidates = append(c.Candidates, BootCandidate{At: e.At, BootRecords: []uint64{e.RecordID}, UncleanRecords: []uint64{}, BugcheckRecords: []uint64{}, InitiatedRecords: []uint64{}, Classification: "unknown"})
		}
		lastBoot = e.At
	}
	for _, e := range ev {
		k := eventKind(e.Provider, e.EventID)
		if k != "unclean_marker" && k != "unclean_shutdown_marker" && k != "bugcheck_marker" && k != "initiated_marker" {
			continue
		}
		matches := []int{}
		if !e.At.After(collected) {
			for i, b := range c.Candidates {
				var delta time.Duration
				// For ambiguous clusters, conservatively consider each constituent anchor.
				for _, anchor := range ev {
					if eventKind(anchor.Provider, anchor.EventID) != "boot_marker" {
						continue
					}
					found := false
					for _, id := range b.BootRecords {
						if id == anchor.RecordID {
							found = true
							break
						}
					}
					if !found {
						continue
					}
					delta = e.At.Sub(anchor.At)
					if (k == "initiated_marker" && delta < 0 && delta >= -30*time.Minute) || (k != "initiated_marker" && delta >= -5*time.Minute && delta <= 10*time.Minute) {
						matches = append(matches, i)
						break
					}
				}
			}
		}
		if len(matches) != 1 || len(c.Candidates[matches[0]].BootRecords) != 1 {
			c.Unassigned = append(c.Unassigned, e.RecordID)
			continue
		}
		b := &c.Candidates[matches[0]]
		switch k {
		case "unclean_marker", "unclean_shutdown_marker":
			b.UncleanRecords = append(b.UncleanRecords, e.RecordID)
			if k == "unclean_marker" && e.Bugcheck != nil && *e.Bugcheck != 0 {
				b.BugcheckRecords = append(b.BugcheckRecords, e.RecordID)
			}
		case "bugcheck_marker":
			b.BugcheckRecords = append(b.BugcheckRecords, e.RecordID)
		case "initiated_marker":
			b.InitiatedRecords = append(b.InitiatedRecords, e.RecordID)
		}
	}
	if len(c.Candidates) > 0 {
		c.Status = "candidate_associations"
	}
	if truncated {
		c.Status = "incomplete_snapshot"
	}
	if now.Sub(collected) > 15*time.Minute || collected.After(now) {
		c.Status = "stale_or_future_snapshot"
	}
	for i := range c.Candidates {
		b := &c.Candidates[i]
		unexpected := len(b.UncleanRecords) > 0 || len(b.BugcheckRecords) > 0
		switch {
		case len(b.BootRecords) != 1:
			b.Classification = "ambiguous_boot_anchors"
		case unexpected && len(b.InitiatedRecords) > 0:
			b.Classification = "conflicting_restart_evidence"
		case len(b.BugcheckRecords) > 0:
			b.Classification = "bugcheck_associated"
		case unexpected:
			b.Classification = "unclean_associated"
		case len(b.InitiatedRecords) > 0:
			b.Classification = "restart_intent_observed"
		}
		if (b.Classification == "bugcheck_associated" || b.Classification == "unclean_associated") && !b.At.Before(collected.Add(-24*time.Hour)) {
			c.Unexpected24h++
		}
		if len(b.BugcheckRecords) > 0 {
			c.Hypotheses = append(c.Hypotheses, DiagnosticHypothesis{"OS bugcheck is a supported failure-mode candidate", "supported_marker_only", append([]uint64(nil), b.BugcheckRecords...), "Does not identify the faulty driver, hardware or software. Inspect authorized dump metadata and changes."})
		} else if len(b.UncleanRecords) > 0 {
			c.Hypotheses = append(c.Hypotheses, DiagnosticHypothesis{"Unclean shutdown is a supported observation; cause unresolved", "supported_marker_only", append([]uint64(nil), b.UncleanRecords...), "Power loss, hang, thermal shutdown and other causes cannot be distinguished from these records."})
		}
	}
	// A candidate warning is deliberately suppressed when the snapshot is stale,
	// truncated, or any selected restart marker cannot be associated uniquely.
	unresolved := false
	for _, b := range c.Candidates {
		if b.Classification == "ambiguous_boot_anchors" || b.Classification == "conflicting_restart_evidence" {
			unresolved = true
			break
		}
	}
	c.RepeatedPattern = c.Status == "candidate_associations" && len(c.Unassigned) == 0 && !unresolved && c.Unexpected24h >= 2
	return c
}

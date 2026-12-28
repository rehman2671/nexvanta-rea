package main

// Validate retained snapshots at the point where cross-stream reports consume
// them. Ingestion-time validation alone does not protect persisted state from
// later corruption or identity mismatch.
func reliabilityEvidenceValid(s ReliabilitySnapshot) bool {
	if s.CollectedAt.IsZero() || validateSnapshot(s, s.CollectedAt) != nil {
		return false
	}
	for _, event := range s.Events {
		if event.At.After(s.CollectedAt) {
			return false
		}
	}
	return true
}

func performanceEvidenceValid(s PerformanceSnapshot) bool {
	if s.CollectedAt.IsZero() || validatePerformance(s, s.CollectedAt) != nil {
		return false
	}
	for _, sample := range s.Samples {
		if sample.At.After(s.CollectedAt) {
			return false
		}
	}
	return true
}

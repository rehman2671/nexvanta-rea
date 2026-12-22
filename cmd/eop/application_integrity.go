package main

// Retained snapshots must satisfy the ingest metadata contract. Use the
// collection time as the validation reference so historical read-side reports
// can still describe valid stale observations. Future events cannot support
// a report even within the ingestion clock-skew tolerance.
func applicationEvidenceValid(s ApplicationSnapshot) bool {
 if validateApplication(s, s.CollectedAt) != nil { return false }
 for _, e := range s.Events {
  if e.At.After(s.CollectedAt) { return false }
 }
 return true
}

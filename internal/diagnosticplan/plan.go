// Package diagnosticplan defines an offline, minimized planner contract.
// It has no transport, credentials, provider approval or execution capability.
package diagnosticplan

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
)

const MaxResponse = 1024
const Version = "nexvanta-check-order-v1"

// Context contains only closed vocabulary and coarse availability flags.
// It must be derived from an authorized local assessment, never a user prompt.
type Context struct {
 Category string `json:"category"`
 Evidence string `json:"evidence"`
 History bool `json:"history_available"`
 PeerSignal bool `json:"peer_signal_observed"`
}

type Request struct {
 Version string `json:"version"`
 Context Context `json:"context"`
 Checks []string `json:"check_codes"`
}

// Build returns canonical bytes and their correlation digest. No endpoint,
// tenant, CVE, timestamp, exact count, source label, raw text or identifier.
func Build(c Context) ([]byte, string, error) {
 var checks []string
 if c.Evidence != "positive" && c.Evidence != "no_positive_unverified" && c.Evidence != "unavailable" {
  return nil, "", errors.New("invalid evidence state")
 }
 if c.Evidence == "unavailable" { checks = append(checks, "refresh_authorized_evidence") }
 switch c.Category {
 case "restart": checks = append(checks, "review_boot_shutdown_bugcheck", "review_configuration_changes")
 case "application": checks = append(checks, "review_application_fault_tuple", "review_configuration_changes")
 case "cpu", "ram": checks = append(checks, "review_resource_sample_continuity", "review_workload_context")
 case "security": checks = append(checks, "verify_vendor_applicability", "review_approved_maintenance_policy")
 default: return nil, "", errors.New("invalid issue category")
 }
 if c.History { checks = append(checks, "review_unverified_action_history") }
 if c.PeerSignal { checks = append(checks, "compare_peer_evidence_without_causal_inference") }
 b, err := json.Marshal(Request{Version:Version, Context:c, Checks:checks})
 if err != nil { return nil, "", err }
 sum := sha256.Sum256(b)
 return b, hex.EncodeToString(sum[:]), nil
}

// AcceptOrder accepts only a full permutation of approved check indices.
// The digest binds the response to the exact request content; it does not
// authenticate the provider or imply approval. Invalid responses keep the
// local order. Evidence, caveats and mandatory checks cannot be omitted.
func AcceptOrder(c Context, raw []byte) ([]string, bool) {
 body, digest, err := Build(c)
 if err != nil { return nil, false }
 var req Request
 if json.Unmarshal(body, &req) != nil { return nil, false }
 fallback := req.Checks
 if len(raw) == 0 || len(raw) > MaxResponse { return fallback, false }
 d := json.NewDecoder(bytes.NewReader(raw))
 tok, err := d.Token()
 if err != nil || tok != json.Delim('{') { return fallback, false }
 seen := map[string]bool{}
 var order []int
 for d.More() {
  k, err := d.Token(); name, ok := k.(string)
  if err != nil || !ok || seen[name] { return fallback, false }
  seen[name] = true
  switch name {
  case "request_sha256":
   var value string
   if d.Decode(&value) != nil || value != digest { return fallback, false }
  case "check_order":
   var entries []json.RawMessage
   if d.Decode(&entries) != nil || len(entries) != len(fallback) { return fallback, false }
   used := map[int]bool{}
   for _, entry := range entries {
    var i int
    if bytes.Equal(bytes.TrimSpace(entry), []byte("null")) || json.Unmarshal(entry, &i) != nil || i < 0 || i >= len(fallback) || used[i] { return fallback, false }
    used[i] = true; order = append(order, i)
   }
  default: return fallback, false
  }
 }
 tok, err = d.Token()
 if err != nil || tok != json.Delim('}') || len(seen) != 2 || d.Decode(new(any)) != io.EOF { return fallback, false }
 // Fresh evidence is a prerequisite, not merely another sortable check.
 if c.Evidence == "unavailable" && order[0] != 0 { return fallback, false }
 result := make([]string, 0, len(order))
 for _, i := range order { result = append(result, fallback[i]) }
 return result, true
}

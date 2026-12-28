package diagnosticplan

import (
 "encoding/json"
 "fmt"
 "reflect"
 "testing"
)

func TestPlannerContextMatrix(t *testing.T) {
 type fixture struct { context Context; digest string; checks []string }
 var cases []fixture
 seen := map[string]bool{}
 total, accepted, rejected := 0, 0, 0
 for _, category := range []string{"restart", "application", "cpu", "ram", "security"} {
  for _, evidence := range []string{"positive", "no_positive_unverified", "unavailable"} {
   for _, history := range []bool{false, true} {
    for _, peer := range []bool{false, true} {
     c := Context{Category: category, Evidence: evidence, History: history, PeerSignal: peer}
     body, digest, err := Build(c)
     if err != nil || seen[digest] { t.Fatal("invalid or duplicate context digest", c, err) }
     seen[digest] = true
     var req Request
     if json.Unmarshal(body, &req) != nil || req.Context != c || req.Version != Version { t.Fatal("context mismatch", c) }
     want := 2
     if history { want++ }; if peer { want++ }; if evidence == "unavailable" { want++ }
     if len(req.Checks) != want { t.Fatal("wrong checklist length", c) }
     if evidence == "unavailable" && req.Checks[0] != "refresh_authorized_evidence" { t.Fatal("missing refresh prerequisite") }
     cases = append(cases, fixture{c, digest, req.Checks})
     order := make([]int, want)
     for i := range order { order[i] = i }
     var visit func(int)
     visit = func(k int) {
      if k == len(order) {
       total++
       b, err := json.Marshal(order); if err != nil { t.Fatal(err) }
       raw := []byte(fmt.Sprintf(`{"request_sha256":%q,"check_order":%s}`, digest, b))
       got, ok := AcceptOrder(c, raw)
       eligible := evidence != "unavailable" || order[0] == 0
       if ok != eligible { t.Fatal("incorrect permutation decision", c, order, ok) }
       expected := req.Checks
       if eligible {
        accepted++
        expected = make([]string, len(order))
        for i, v := range order { expected[i] = req.Checks[v] }
       } else { rejected++ }
       if !reflect.DeepEqual(got, expected) { t.Fatal("unexpected checks", c, order, got) }
       return
      }
      for j := k; j < len(order); j++ { order[k], order[j] = order[j], order[k]; visit(k+1); order[k], order[j] = order[j], order[k] }
     }
     visit(0)
    }
   }
  }
 }
 mismatches := 0
 for _, a := range cases {
  identity := make([]int, len(a.checks)); for i := range identity { identity[i] = i }
  b, err := json.Marshal(identity); if err != nil { t.Fatal(err) }
  for _, other := range cases {
   if a.context == other.context { continue }
   raw := []byte(fmt.Sprintf(`{"request_sha256":%q,"check_order":%s}`, other.digest, b))
   got, ok := AcceptOrder(a.context, raw)
   if ok || !reflect.DeepEqual(got, a.checks) { t.Fatal("cross-context digest accepted", a.context, other.context) }
   mismatches++
  }
 }
 if len(cases) != 60 || total != 1250 || accepted != 570 || rejected != 680 || mismatches != 3540 { t.Fatal("incomplete test matrix", len(cases), total, accepted, rejected, mismatches) }
 t.Logf("contexts=%d permutations=%d accepted=%d prerequisite_rejected=%d mismatched_digest_rejected=%d", len(cases), total, accepted, rejected, mismatches)
}

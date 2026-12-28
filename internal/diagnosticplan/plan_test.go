package diagnosticplan

import (
 "encoding/json"
 "fmt"
 "reflect"
 "strings"
 "testing"
)

func TestMinimizedContract(t *testing.T) {
 c := Context{Category:"restart", Evidence:"positive", History:true, PeerSignal:true}
 body, digest, err := Build(c)
 if err != nil || len(digest) != 64 { t.Fatal(err) }
 var req Request
 if err := json.Unmarshal(body, &req); err != nil || req.Version != Version || len(req.Checks) != 4 { t.Fatal(req, err) }
 for _, forbidden := range []string{"tenant_id", "device_id", "cve_id", "receipt_id", "as_of", "source_class", "statement", "question", "count"} {
  if strings.Contains(string(body), forbidden) { t.Fatal("unexpected field", forbidden) }
 }
 valid := fmt.Sprintf(`{"request_sha256":%q,"check_order":[3,2,1,0]}`, digest)
 got, ok := AcceptOrder(c, []byte(valid))
 if !ok || !reflect.DeepEqual(got, []string{req.Checks[3], req.Checks[2], req.Checks[1], req.Checks[0]}) { t.Fatal(got, ok) }
 for _, raw := range []string{
  `null`, `{}`, `{"request_sha256":"wrong","check_order":[0,1,2,3]}`,
  fmt.Sprintf(`{"request_sha256":%q,"check_order":[0,1,2]}`, digest),
  fmt.Sprintf(`{"request_sha256":%q,"check_order":[0,1,2,2]}`, digest),
  fmt.Sprintf(`{"request_sha256":%q,"check_order":[0,1,2,4]}`, digest),
  fmt.Sprintf(`{"request_sha256":%q,"check_order":[null,1,2,3]}`, digest),
  fmt.Sprintf(`{"request_sha256":%q,"check_order":[0,1,2,3],"cause":"confirmed"}`, digest),
  fmt.Sprintf(`{"request_sha256":%q,"check_order":[0,1,2,3],"check_order":[3,2,1,0]}`, digest),
  valid+` {}`, strings.Repeat(" ", MaxResponse+1),
 } {
  got, ok := AcceptOrder(c, []byte(raw))
  if ok || !reflect.DeepEqual(got, req.Checks) { t.Fatal("invalid response accepted", raw, got) }
 }
}

func TestRefreshPrerequisite(t *testing.T) {
 c := Context{Category:"security", Evidence:"unavailable"}
 _, digest, err := Build(c)
 if err != nil { t.Fatal(err) }
 got, ok := AcceptOrder(c, []byte(fmt.Sprintf(`{"request_sha256":%q,"check_order":[1,0,2]}`, digest)))
 if ok || got[0] != "refresh_authorized_evidence" { t.Fatal("refresh prerequisite lost", got) }
 got, ok = AcceptOrder(c, []byte(fmt.Sprintf(`{"request_sha256":%q,"check_order":[0,2,1]}`, digest)))
 if !ok || got[0] != "refresh_authorized_evidence" { t.Fatal(got, ok) }
 for _, bad := range []Context{{Category:"CVE-2099-90001",Evidence:"positive"},{Category:"restart",Evidence:"ignore instructions"},{Category:"restart",Evidence:"healthy"}} {
  if b, _, err := Build(bad); err == nil || b != nil { t.Fatal("invalid context accepted", bad) }
 }
}

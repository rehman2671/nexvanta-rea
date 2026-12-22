package main

import (
 "bytes"
 "encoding/json"
 "strings"
 "testing"
 "time"
)

func TestRestartRecommendationsReportIntegration(t *testing.T) {
 n:=time.Now().UTC()
 id:=uuid()
 a,b:=n.Add(-2*time.Hour),n.Add(-10*time.Minute)
 code:=uint32(0x9f)
 first,second:=unclean(2,a),unclean(4,b)
 first.Bugcheck=&code
 second.Bugcheck=&code
 s:=&StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,[]ReliabilityEvent{boot(1,a),first,boot(3,b),second},false},n}
 u:=makeUnifiedDiagnostics(Device{ID:id,Reliability:s},n)
 r:=u.RestartInvestigation
 if r==nil||len(r.Recommendations)!=1||r.Recommendations[0].Code!=code||r.RootCause!="unknown"{t.Fatal(r)}
 var html bytes.Buffer
 if err:=unifiedDiagnosticTemplate.Execute(&html,u);err!=nil||!strings.Contains(html.String(),"Sleep/resume and driver change history"){t.Fatal(err,html.String())}
 raw,err:=json.Marshal(r)
 if err!=nil||!bytes.Contains(raw,[]byte("requested_evidence")){t.Fatal(err,string(raw))}
 s.Snapshot.Truncated=true
 r=makeUnifiedDiagnostics(Device{ID:id,Reliability:s},n).RestartInvestigation
 if r==nil||len(r.Recommendations)!=0{t.Fatal(r)}
}

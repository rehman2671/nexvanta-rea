package main

import (
 "bytes"
 "encoding/json"
 "testing"
 "time"
)

func TestRestartEvidenceQualityReportIntegration(t *testing.T){
 n:=time.Now().UTC()
 id:=uuid()
 a:=n.Add(-time.Hour)
 code:=uint32(159)
 marker:=unclean(2,a);marker.Bugcheck=&code
 s:=&StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,[]ReliabilityEvent{boot(1,a),marker},false},n}
 d:=Device{ID:id,Reliability:s}
 u:=makeUnifiedDiagnostics(d,n)
 r:=u.RestartInvestigation
 if r==nil||r.EvidenceQuality.Status!="bounded_observations"||r.EvidenceQuality.SourceClass!="synthetic"||len(r.EvidenceQuality.SignatureRecords)!=1||r.EvidenceQuality.SignatureRecords[0]!=2||r.EvidenceQuality.RootCauseStatus!="unverified"{t.Fatal(r)}
 var html bytes.Buffer
 if err:=unifiedDiagnosticTemplate.Execute(&html,u);err!=nil||!bytes.Contains(html.Bytes(),[]byte("Diagnostic evidence quality")){t.Fatal(err)}
 raw,err:=json.Marshal(r)
 if err!=nil||!bytes.Contains(raw,[]byte("evidence_quality")){t.Fatal(err)}
 s.Snapshot.Truncated=true
 r=makeUnifiedDiagnostics(d,n).RestartInvestigation
 if r==nil||r.EvidenceQuality.Status!="evidence_unavailable"||len(r.EvidenceQuality.BootRecords)!=0{t.Fatal(r)}
}

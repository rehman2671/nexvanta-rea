package main

import (
 "testing"
 "time"
)

func TestRestartInvalidEvidenceIntegration(t *testing.T) {
 n:=time.Now().UTC()
 id:=uuid()
 a,b:=n.Add(-2*time.Hour),n.Add(-time.Hour)
 code:=uint32(159)
 x,y:=unclean(2,a),unclean(4,b)
 x.Bugcheck=&code;y.Bugcheck=&code
 d:=Device{ID:id,Reliability:&StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,[]ReliabilityEvent{boot(1,a),x,boot(3,b),y},false},n}}
 if r:=makeUnifiedDiagnostics(d,n).RestartInvestigation;r==nil||len(r.RecurrenceIntervals)!=1{t.Fatal(r)}
 d.Reliability.Snapshot.Events[3].RecordID=2
 u:=makeUnifiedDiagnostics(d,n)
 // The unified reader validates stored snapshots before correlation.
 if len(u.Coverage)<2||u.Coverage[1].Stream!="system"||u.Coverage[1].Status!="invalid"||len(u.Findings)!=0{t.Fatal(u)}
 r:=u.RestartInvestigation
 if r==nil||r.Status!="evidence_unavailable"||r.Unexpected24h!=0||len(r.Boots)!=0||len(r.RecurrenceIntervals)!=0||len(r.RepeatedSignatures)!=0||len(r.Recommendations)!=0||r.Summary.Status!="evidence_unavailable"||r.Plan.Status!="evidence_unavailable"{t.Fatal(r)}
}

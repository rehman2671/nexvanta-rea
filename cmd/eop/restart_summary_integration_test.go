package main

import (
 "bytes"
 "encoding/json"
 "strings"
 "testing"
 "time"
)

func TestRestartExecutiveSummaryIntegration(t *testing.T){
 n:=time.Now().UTC()
 id:=uuid()
 code:=uint32(0x9f)
 events:=[]ReliabilityEvent{}
 for i,hours:=range []int{23,20,17,8,7,6}{
  at:=n.Add(-time.Duration(hours)*time.Hour)
  marker:=unclean(uint64(2*i+2),at)
  marker.Bugcheck=&code
  events=append(events,boot(uint64(2*i+1),at),marker)
 }
 stored:=&StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,events,false},n}
 u:=makeUnifiedDiagnostics(Device{ID:id,Reliability:stored},n)
 r:=u.RestartInvestigation
 if r==nil||r.Summary.Status!="bounded_recurrence_review"||r.Summary.RootCauseStatus!="unverified"||len(r.Summary.Items)!=1{t.Fatal(r)}
 item:=r.Summary.Items[0]
 if item.Code!=code||item.IntervalCount!=5||item.SpacingStatus!="recent_observed_gaps_shorter"||len(item.RequestedEvidence)==0||r.Summary.BootRecordCount!=6{t.Fatal(r.Summary)}
 raw,err:=json.Marshal(r);if err!=nil||!bytes.Contains(raw,[]byte("executive_summary")){t.Fatal(err,string(raw))}
 var html bytes.Buffer
 if err:=unifiedDiagnosticTemplate.Execute(&html,u);err!=nil||!strings.Contains(html.String(),"Consolidated restart investigation summary"){t.Fatal(err,html.String())}
 stored.Snapshot.Truncated=true
 r=makeUnifiedDiagnostics(Device{ID:id,Reliability:stored},n).RestartInvestigation
 if r==nil||r.Summary.Status!="evidence_unavailable"||len(r.Summary.Items)!=0{t.Fatal(r)}
}

package main

import (
 "bytes"
 "encoding/json"
 "strings"
 "testing"
 "time"
)

func TestRestartSpacingReportIntegration(t *testing.T){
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
 s:=&StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,events,false},n}
 u:=makeUnifiedDiagnostics(Device{ID:id,Reliability:s},n)
 r:=u.RestartInvestigation
 if r==nil||r.Spacing.Status!="bounded_spacing_comparison"||len(r.Spacing.Items)!=1{t.Fatal(r)}
 x:=r.Spacing.Items[0]
 if x.Code!=code||x.Status!="recent_observed_gaps_shorter"||x.EarlierCount!=2||x.RecentCount!=2||x.EarlierMin!=10800||x.RecentMax!=3600{t.Fatal(x)}
 raw,err:=json.Marshal(r);if err!=nil||!bytes.Contains(raw,[]byte("spacing_review")){t.Fatal(err,string(raw))}
 var html bytes.Buffer
 if err:=unifiedDiagnosticTemplate.Execute(&html,u);err!=nil||!strings.Contains(html.String(),"recent_observed_gaps_shorter"){t.Fatal(err,html.String())}
 s.Snapshot.Truncated=true
 r=makeUnifiedDiagnostics(Device{ID:id,Reliability:s},n).RestartInvestigation
 if r==nil||r.Spacing.Status!="evidence_unavailable"||len(r.Spacing.Items)!=0{t.Fatal(r)}
}

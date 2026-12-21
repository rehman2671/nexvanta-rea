package main

import (
 "bytes"
 "encoding/json"
 "fmt"
 "strings"
 "testing"
 "time"
 "eop.local/s1lab/internal/telemetry"
)
func TestHardwareEventCollectionAndValidation(t *testing.T){
 n:=time.Now().UTC()
 var xml strings.Builder
 xml.WriteString("<Events>")
 for i,x:=range []struct{p string;id int}{{"Microsoft-Windows-WHEA-Logger",17},{"Microsoft-Windows-WHEA-Logger",18},{"Microsoft-Windows-WHEA-Logger",19},{"disk",7},{"disk",51},{"Disk",153},{"OtherProvider",18},{"disk",999}}{
  fmt.Fprintf(&xml,`<Event><System><Provider Name="%s"/><EventID>%d</EventID><EventRecordID>%d</EventRecordID><TimeCreated SystemTime="%s"/><Channel>System</Channel></System><EventData><Data Name="Private">SECRET_HARDWARE_PAYLOAD</Data></EventData></Event>`,x.p,x.id,i+1,n.Add(-time.Minute).Format(time.RFC3339Nano))
 }
 xml.WriteString("</Events>")
 ev,tr,e:=parseEvents([]byte(xml.String()),n)
 if e!=nil||tr||len(ev)!=6{t.Fatal(ev,tr,e)}
 raw,e:=json.Marshal(sharedEvents(sourceFixture,ev,false))
 if e!=nil||bytes.Contains(raw,[]byte("SECRET_HARDWARE_PAYLOAD"))||telemetry.ValidateStream("system",raw,n)!=nil{t.Fatal(string(raw),e)}
 ev[0].Provider="OtherProvider"
 raw,_=json.Marshal(sharedEvents(sourceFixture,ev,false))
 if telemetry.ValidateStream("system",raw,n)==nil{t.Fatal("unknown provider accepted")}
}
func TestHardwareEventReview(t *testing.T){
 n:=time.Now().UTC();id:=uuid();at:=n.Add(-10*time.Minute)
 marker:=func(i uint64,event int,when time.Time)ReliabilityEvent{return ReliabilityEvent{Provider:"Microsoft-Windows-WHEA-Logger",EventID:event,RecordID:i,At:when}}
 s:=&StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,[]ReliabilityEvent{boot(1,at),unclean(2,at),marker(3,17,at.Add(-3*time.Minute)),marker(4,19,at.Add(-2*time.Minute)),marker(5,17,at.Add(-time.Minute)),marker(6,18,at.Add(time.Second)),{Provider:"disk",EventID:153,RecordID:7,At:at.Add(-time.Minute)},marker(8,18,n.Add(-25*time.Hour))},false},n}
 d:=Device{ID:id,Reliability:s}
 u:=makeUnifiedDiagnostics(d,n);r:=u.HardwareEvents
 if r==nil||r.Status!="review_markers_available"||len(r.Groups)!=3||len(r.BootContext)!=4{t.Fatal(r)}
 if r.Groups[0].Code!="whea_18_review"||len(r.Groups[0].Records)!=1||r.Groups[1].Priority!="repeated_marker_review"{t.Fatal(r.Groups)}
 var out bytes.Buffer
 if e:=unifiedDiagnosticTemplate.Execute(&out,u);e!=nil||!strings.Contains(out.String(),"Hardware event intelligence"){t.Fatal(e)}
 // A second nearby candidate makes the preceding markers ambiguous.
 other:=at.Add(15*time.Minute)
 // Keep the second boot in the eligible snapshot and outside marker association overlap.
 s.Snapshot.CollectedAt=n.Add(10*time.Minute);s.ReceivedAt=s.Snapshot.CollectedAt
 s.Snapshot.Events=append(s.Snapshot.Events,boot(9,other),unclean(10,other))
 r=makeUnifiedDiagnostics(d,s.Snapshot.CollectedAt).HardwareEvents
 if r==nil||len(r.BootContext)!=1||r.BootContext[0].EventRecord!=6{t.Fatal(r)}
 s.Snapshot.Truncated=true
 r=makeUnifiedDiagnostics(d,s.Snapshot.CollectedAt).HardwareEvents
 if r.Status!="evidence_unavailable"||len(r.Groups)!=0{t.Fatal(r)}
 d.Disabled=true
 if makeUnifiedDiagnostics(d,n).HardwareEvents!=nil{t.Fatal("disabled")}
}

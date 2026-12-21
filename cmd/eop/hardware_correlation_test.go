package main

import (
 "bytes"
 "strings"
 "testing"
 "time"
 "eop.local/s1lab/internal/thermal"
)
func TestHardwareCorrelationReportIntegration(t *testing.T){
 n:=time.Now().UTC();id:=uuid();bootAt:=n.Add(-10*time.Minute)
 rows,_,e:=parseStorageReadings([]byte("["+storageTestRow+"]"));if e!=nil{t.Fatal(e)}
 zones,_,e:=thermal.Parse([]byte(`[{"active":true,"current_deci_k":3482,"passive_deci_k":3532,"critical_deci_k":3732}]`));if e!=nil{t.Fatal(e)}
 sys:=&StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,[]ReliabilityEvent{boot(1,bootAt),unclean(2,bootAt),{Provider:"Microsoft-Windows-WHEA-Logger",EventID:18,RecordID:3,At:bootAt.Add(-time.Minute)},{Provider:"disk",EventID:153,RecordID:4,At:n.Add(-2*time.Minute)}},false},n}
 perf:=PerformanceSnapshot{id,sourceFixture,n,[]PerformanceSample{{n.Add(-3*time.Minute),9400,1000,1000},{n.Add(-2*time.Minute),9500,1000,1000},{n.Add(-time.Minute),9600,1000,1000}}}
 d:=Device{ID:id,Reliability:sys,Performance:&StoredPerformance{perf,n},StorageHealth:&StoredStorageHealth{StorageHealthSnapshot{id,sourceFixture,n,false,rows},n},ThermalHealth:&StoredThermalHealth{ThermalHealthSnapshot{id,sourceFixture,n,false,zones},n}}
 u:=makeUnifiedDiagnostics(d,n);r:=u.HardwareCorrelation
 if r==nil||r.Status!="correlated_review_findings"||len(r.Findings)!=3{t.Fatal(r)}
 for _,f:=range r.Findings{if f.Source!="synthetic"{t.Fatal(f)}}
 var out bytes.Buffer
 if e=unifiedDiagnosticTemplate.Execute(&out,u);e!=nil||!strings.Contains(out.String(),"Preventive hardware investigation"){t.Fatal(e)}
 d.ThermalHealth.Snapshot.Source=thermalSource
 r=makeUnifiedDiagnostics(d,n).HardwareCorrelation
 if len(r.Findings)!=2{t.Fatal("mixed source thermal correlation",r)}
 d.StorageHealth.Snapshot.CollectedAt=n.Add(-16*time.Minute)
 d.StorageHealth.ReceivedAt=d.StorageHealth.Snapshot.CollectedAt
 r=makeUnifiedDiagnostics(d,n).HardwareCorrelation
 if len(r.Findings)!=1||r.Findings[0].Code!="whea_and_unexpected_boot"{t.Fatal("stale storage",r)}
 d.Disabled=true
 if makeUnifiedDiagnostics(d,n).HardwareCorrelation!=nil{t.Fatal("disabled")}
}

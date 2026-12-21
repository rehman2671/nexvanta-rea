package main

import (
 "bytes"
 "strings"
 "testing"
 "time"
)
func TestHardwarePressureRuns(t *testing.T){
 n:=time.Now().UTC()
 samples:=[]PerformanceSample{{n.Add(-8*time.Minute),9300,9500,2000},{n.Add(-7*time.Minute),9100,9500,2000},{n.Add(-6*time.Minute),9700,1000,2000},{n.Add(-time.Minute),9900,9500,9500},{n,9900,9500,9500}}
 r:=hardwarePressureRuns(samples)
 if len(r)!=1||r[0].Metric!="cpu"||r[0].Samples!=3||r[0].PeakBP!=9700{t.Fatal(r)}
 if len(hardwarePressureRuns(samples[3:]))!=0{t.Fatal("two samples counted")}
}
func TestHardwareDriverReviewTimeline(t *testing.T){
 n:=time.Now().UTC();id:=uuid()
 first,second,third:=n.Add(-3*time.Hour),n.Add(-90*time.Minute),n.Add(-10*time.Minute)
 sys:=&StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,[]ReliabilityEvent{boot(1,first),unclean(2,first),boot(3,second),unclean(4,second),boot(5,third),unclean(6,third)},false},n}
 old:=driverInput(id,n.Add(-2*time.Hour));latest:=driverInput(id,n.Add(-time.Hour))
 latest.Drivers[0].Version="3.0"
 d:=Device{ID:id,Reliability:sys,Drivers:&StoredDrivers{latest,latest.CollectedAt},PreviousDrivers:&StoredDrivers{old,old.CollectedAt},Inventory:&StoredInventory{inventoryInput(id,n),n}}
 u:=makeUnifiedDiagnostics(d,n);r:=u.HardwareDriver
 if r==nil||r.Status!="review_findings"||len(r.Sources)!=1{t.Fatal(r)}
 s:=r.Sources[0]
 if s.Inventory==nil||s.DriverChanges==nil||len(s.DriverChanges.Groups)!=1||len(s.BootContext)!=3{t.Fatal(s)}
 g:=s.DriverChanges.Groups[0]
 if g.INF!="oem1.inf"||len(g.Added)!=1||g.Added[0]!="3.0"||len(g.Removed)!=1||g.Removed[0]!="1.2.3.4"{t.Fatal(g)}
 for i,want:=range []string{"boot_before_both_snapshots","boot_within_or_at_interval","difference_observed_before_boot"}{if s.BootContext[i].Relation!=want{t.Fatal(s.BootContext)}}
 var out bytes.Buffer
 if e:=unifiedDiagnosticTemplate.Execute(&out,u);e!=nil||!strings.Contains(out.String(),"Hardware and driver evidence review")||!strings.Contains(out.String(),"oem1.inf"){t.Fatal(e)}
 sys.Snapshot.Source=sourceWindows
 r=makeUnifiedDiagnostics(d,n).HardwareDriver
 if len(r.Sources)!=1||len(r.Sources[0].BootContext)!=0{t.Fatal("mixed source",r)}
 d.PreviousDrivers.Snapshot.Complete=false
 r=makeUnifiedDiagnostics(d,n).HardwareDriver
 if r.Sources[0].DriverChanges!=nil{t.Fatal("incomplete comparison")}
 d.Disabled=true
 if makeUnifiedDiagnostics(d,n).HardwareDriver!=nil{t.Fatal("disabled")}
}
